//go:build android && cgo && debug && headlesspoc

package headlesspoc

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"

	"TDrive/backend"
	"TDrive/backend/core"
	"TDrive/backend/datadir"
	"TDrive/backend/photobackup"
	"TDrive/backend/processlock"
	"TDrive/backend/tgclient"

	"github.com/gotd/td/telegram"
)

var (
	hostMu      sync.Mutex
	owner       *core.Runtime
	adopted     bool
	connects    atomic.Int32
	shutdownGUI func() error
)

func fakeConfig(cfg core.Config) core.Config {
	cfg.TG = &tgclient.Fake{}
	cfg.Connect = func() (*telegram.Client, error) {
		connects.Add(1)
		return nil, nil
	}
	return cfg
}

// OpenGUI gives the opt-in debug Activity ownership of either a fresh fake
// runtime or the one already acquired by native instrumentation.
func OpenGUI(ctx context.Context, cfg core.Config, shutdown func() error) (*core.Runtime, error) {
	hostMu.Lock()
	defer hostMu.Unlock()
	if adopted {
		return nil, errors.New("probe GUI already attached")
	}
	shutdownGUI = shutdown
	if owner != nil {
		adopted = true
		fmt.Println("Headless runtime probe: GUI adopted native owner")
		return owner, nil
	}
	r, err := core.OpenRuntime(ctx, "gui", fakeConfig(cfg))
	if err != nil {
		return nil, err
	}
	owner, adopted = r, true
	fmt.Println("Headless runtime probe: GUI opened owner")
	return r, nil
}

func RuntimePhase(ctx context.Context, dir, phase string) error {
	switch phase {
	case "runtime-prepare":
		hostMu.Lock()
		defer hostMu.Unlock()
		if owner != nil {
			return errors.New("probe runtime already opened")
		}
		datadir.Set(dir)
		datadir.SetCache(dir)
		var err error
		// This owner outlives the JNI call and is closed by the Activity.
		owner, err = core.OpenRuntime(context.WithoutCancel(ctx), "native-probe", fakeConfig(core.Config{}))
		return err
	case "runtime-check":
		hostMu.Lock()
		r, ready := owner, adopted
		hostMu.Unlock()
		if !ready {
			return errors.New("waiting for probe GUI")
		}
		return checkSharedRuntime(ctx, r)
	case "runtime-reacquire":
		r, err := core.OpenRuntime(ctx, "probe-reacquire", fakeConfig(core.Config{}))
		if errors.Is(err, processlock.ErrAlreadyRunning) {
			return errors.New("waiting for probe shutdown")
		}
		if err != nil {
			return err
		}
		if err := r.Close(); err != nil {
			return err
		}
		if connects.Load() != 2 {
			return fmt.Errorf("client construction count after reacquire = %d", connects.Load())
		}
		fmt.Println("Headless runtime probe: native reacquired after GUI shutdown")
		return nil
	case "runtime-shutdown":
		hostMu.Lock()
		shutdown := shutdownGUI
		hostMu.Unlock()
		if shutdown == nil {
			return errors.New("probe GUI shutdown hook unavailable")
		}
		return shutdown()
	case "runtime-crash", "runtime-recover":
		datadir.Set(dir)
		datadir.SetCache(dir)
		return interruptedRuntime(ctx, dir, phase == "runtime-recover")
	default:
		return fmt.Errorf("unknown runtime probe phase %q", phase)
	}
}

func checkSharedRuntime(ctx context.Context, r *core.Runtime) error {
	leased, release, err := r.Acquire(ctx)
	if err != nil {
		return err
	}
	defer release()
	db := backend.DB
	if err := db.PingContext(leased); err != nil {
		return err
	}
	ledger, err := r.PhotoBackup(leased)
	if err != nil {
		return err
	}
	backupCtx, cancel := context.WithCancel(leased)
	defer cancel()
	active, finish, err := r.BeginBackup(backupCtx)
	if err != nil {
		return err
	}
	defer finish()
	contender := make(chan error, 1)
	go func() {
		duplicate, openErr := core.OpenRuntime(leased, "probe-contender", fakeConfig(core.Config{}))
		if openErr == nil {
			_ = duplicate.Close()
		}
		_, done, backupErr := r.BeginBackup(leased)
		if done != nil {
			done()
		}
		if !errors.Is(openErr, processlock.ErrAlreadyRunning) || !errors.Is(backupErr, core.ErrBackupRunning) {
			contender <- fmt.Errorf("owner contention: %v; backup contention: %v", openErr, backupErr)
			return
		}
		contender <- nil
	}()
	if err := <-contender; err != nil {
		return err
	}
	cancel()
	<-active.Done()
	if _, done, err := r.BeginBackup(leased); !errors.Is(err, core.ErrBackupRunning) {
		if done != nil {
			done()
		}
		return fmt.Errorf("canceled backup released before worker joined: %v", err)
	}
	finish()
	_, next, err := r.BeginBackup(leased)
	if err != nil {
		return err
	}
	defer next()
	again, err := r.PhotoBackup(leased)
	if err != nil {
		return err
	}
	if again != ledger || backend.DB != db || connects.Load() != 1 {
		return errors.New("consumers did not share their projection, ledger and client")
	}
	fmt.Println("Headless runtime probe: one projection, ledger and client; contention and cancellation verified")
	return nil
}

func interruptedRuntime(ctx context.Context, dir string, recover bool) (resultErr error) {
	r, err := core.OpenRuntime(ctx, "native-recovery-probe", fakeConfig(core.Config{}))
	if err != nil {
		return err
	}
	defer func() { resultErr = errors.Join(resultErr, r.Close()) }()
	work, finish, err := r.BeginBackup(ctx)
	if err != nil {
		return err
	}
	defer finish()
	ledger, err := r.PhotoBackup(work)
	if err != nil {
		return err
	}
	scope := photobackup.Scope{AccountID: "synthetic", DriveID: 1}
	if recover {
		before, err := ledger.Status(work, scope)
		if err != nil || before.Uploading != 1 {
			return fmt.Errorf("claim after death: %+v, %v", before, err)
		}
		if err := ledger.RecoverInterrupted(work, scope); err != nil {
			return err
		}
		after, err := ledger.Status(work, scope)
		if err != nil || after.Uploading != 0 || after.Paused != 1 {
			return fmt.Errorf("recovered claim: %+v, %v", after, err)
		}
		fmt.Println("Headless runtime probe: interrupted claim recovered as paused")
		return nil
	}
	source := photobackup.Source{Scope: scope, ID: "fixture", Kind: "device-folder", Root: "synthetic", Name: "Synthetic", Enabled: true}
	if err := ledger.PutSettings(work, photobackup.Settings{Scope: scope, Enabled: true, Photos: true, Encrypt: true}); err != nil {
		return err
	}
	if err := ledger.UpsertSource(work, source); err != nil {
		return err
	}
	if _, err := ledger.CommitScanPage(work, scope, source.ID, "", "", []photobackup.Asset{
		{ID: "fixture", Version: "1", Name: "synthetic.jpg", MediaType: "photo", ResourceID: "synthetic", Size: 1},
	}); err != nil {
		return err
	}
	_, err = ledger.RunNext(work, scope, func(ctx context.Context, _ photobackup.UploadRequest) (photobackup.UploadResult, error) {
		if err := os.WriteFile(filepath.Join(dir, "claimed"), nil, 0o600); err != nil {
			return photobackup.UploadResult{}, err
		}
		<-ctx.Done()
		return photobackup.UploadResult{}, photobackup.ErrUploadNotStarted
	})
	return errors.Join(errors.New("process was not killed after claim"), err)
}
