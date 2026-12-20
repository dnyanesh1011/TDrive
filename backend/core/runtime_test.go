package core

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
	"time"

	"TDrive/backend"
	"TDrive/backend/datadir"
	"TDrive/backend/processlock"
	"TDrive/backend/tgclient"

	"github.com/gotd/td/telegram"
)

func isolatedRuntimeConfig(t *testing.T) Config {
	t.Helper()
	datadir.Set(t.TempDir())
	datadir.SetCache(t.TempDir())
	t.Cleanup(func() {
		datadir.Set("")
		datadir.SetCache("")
	})
	return Config{
		TG:      &tgclient.Fake{},
		Connect: func() (*telegram.Client, error) { return nil, nil },
	}
}

func TestRuntimeInitializesOnceAndReleasesProcessLock(t *testing.T) {
	cfg := isolatedRuntimeConfig(t)
	var connects atomic.Int32
	entered, proceed := make(chan struct{}), make(chan struct{})
	cfg.Connect = func() (*telegram.Client, error) {
		if connects.Add(1) == 1 {
			close(entered)
			<-proceed
		}
		return nil, nil
	}
	type result struct {
		owner *Runtime
		err   error
	}
	started := make(chan result, 1)
	go func() {
		owner, err := OpenRuntime(t.Context(), "gui", cfg)
		started <- result{owner, err}
	}()
	select {
	case <-entered:
	case first := <-started:
		if first.owner != nil {
			_ = first.owner.Close()
		}
		t.Fatalf("first startup exited before constructing the client: %v", first.err)
	case <-time.After(5 * time.Second):
		close(proceed)
		t.Fatal("first startup did not reach client construction")
	}
	duplicate, err := OpenRuntime(t.Context(), "daemon", cfg)
	close(proceed)
	first := <-started
	if err == nil {
		defer duplicate.Close()
	}
	if first.err != nil {
		t.Fatal(first.err)
	}
	t.Cleanup(func() { _ = first.owner.Close() })
	if !errors.Is(err, processlock.ErrAlreadyRunning) || connects.Load() != 1 {
		t.Fatalf("second startup: %v, %d client initializations", err, connects.Load())
	}
	db := backend.DB
	if err := first.owner.Close(); err != nil {
		t.Fatal(err)
	}
	if backend.DB != nil || db.Ping() == nil {
		t.Fatal("projection database remained open")
	}
	second, err := OpenRuntime(t.Context(), "daemon", cfg)
	if err != nil {
		t.Fatal(err)
	}
	if err := second.Close(); err != nil {
		t.Fatal(err)
	}
}

func TestRuntimeDrainsWorkBeforeClosingStorage(t *testing.T) {
	r, err := OpenRuntime(t.Context(), "gui", isolatedRuntimeConfig(t))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = r.Close() })
	ledger, err := r.PhotoBackup(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if second, err := r.PhotoBackup(t.Context()); err != nil || second != ledger {
		t.Fatalf("ledger acquisition: %v, same = %t", err, second == ledger)
	}
	ctx, release, err := r.BeginBackup(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	defer release()
	attached, detach, err := r.Acquire(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	defer detach()
	if _, extraRelease, err := r.BeginBackup(t.Context()); !errors.Is(err, ErrBackupRunning) {
		if extraRelease != nil {
			extraRelease()
		}
		t.Fatalf("second backup: %v", err)
	}
	if err := r.ClosePhotoBackup(); err == nil {
		t.Fatal("backup ledger could be closed before draining")
	}
	closed := make(chan error, 1)
	go func() { closed <- r.Close() }()
	select {
	case <-ctx.Done():
	case <-time.After(5 * time.Second):
		t.Fatal("shutdown did not cancel backup")
	}
	if err := backend.DB.Ping(); err != nil {
		t.Fatalf("storage closed before the backup released it: %v", err)
	}
	if _, _, err := r.Acquire(t.Context()); !errors.Is(err, ErrRuntimeStopping) {
		t.Fatalf("acquire while draining: %v", err)
	}
	if lock, err := processlock.Acquire("contender"); !errors.Is(err, processlock.ErrAlreadyRunning) {
		if lock != nil {
			_ = lock.Release()
		}
		t.Fatalf("process lock during drain: %v", err)
	}
	release()
	if err := attached.Err(); !errors.Is(err, context.Canceled) {
		select {
		case <-attached.Done():
		case <-time.After(5 * time.Second):
			t.Fatal("shutdown did not cancel attached consumer")
		}
	}
	if err := r.ClosePhotoBackup(); err == nil {
		t.Fatal("backup ledger closed while another consumer was attached")
	}
	detach()
	select {
	case err := <-closed:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("shutdown did not complete after release")
	}
}

func TestRuntimeStartupCancellationRollsBack(t *testing.T) {
	cfg := isolatedRuntimeConfig(t)
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	cfg.Connect = func() (*telegram.Client, error) { cancel(); return nil, nil }
	if _, err := OpenRuntime(ctx, "gui", cfg); !errors.Is(err, context.Canceled) {
		t.Fatalf("startup error: %v", err)
	}
	if backend.DB != nil {
		t.Fatal("failed startup retained projection")
	}
	fallback, err := processlock.Acquire("next owner")
	if err != nil {
		t.Fatal(err)
	}
	if err := fallback.Release(); err != nil {
		t.Fatal(err)
	}
}
