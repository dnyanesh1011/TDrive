// Runtime coordinates process ownership around Engine and the shared databases.
package core

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"path/filepath"
	"sync"

	"TDrive/backend"
	"TDrive/backend/applog"
	"TDrive/backend/datadir"
	"TDrive/backend/photobackup"
	"TDrive/backend/processlock"
)

var (
	ErrRuntimeStopping = errors.New("backend runtime is stopping")
	ErrBackupRunning   = errors.New("backup is already running")
)

// Runtime is opened once by the process host. In-process consumers use the
// same instance and must release their leases after joining their own work.
type Runtime struct {
	Engine *Engine

	ctx          context.Context
	cancel       context.CancelFunc
	workCtx      context.Context
	cancelWork   context.CancelFunc
	lock         *processlock.Lock
	db           *sql.DB
	mu           sync.Mutex
	stopping     bool
	drained      bool
	backupActive bool
	consumers    sync.WaitGroup
	ledger       *photobackup.Engine
	ledgerDB     *sql.DB
	closeOnce    sync.Once
	closeErr     error
}

// OpenRuntime acquires the process lock before touching the databases or
// constructing Telegram clients. The host must configure its data root first.
func OpenRuntime(ctx context.Context, role string, cfg Config) (*Runtime, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	lock, err := processlock.Acquire(role)
	if err != nil {
		return nil, fmt.Errorf("acquire backend lock: %w", err)
	}
	applog.Init()
	runCtx, cancel := context.WithCancel(ctx)
	workCtx, cancelWork := context.WithCancel(runCtx)
	r := &Runtime{ctx: runCtx, cancel: cancel, workCtx: workCtx, cancelWork: cancelWork, lock: lock}
	r.Engine, err = New(runCtx, cfg)
	if !cfg.SkipDBInit {
		r.db = backend.DB
	}
	if err == nil {
		err = runCtx.Err()
	}
	if err != nil {
		return nil, errors.Join(fmt.Errorf("initialize backend: %w", err), r.Close())
	}
	return r, nil
}

// Acquire pins the runtime while a consumer uses Engine or the backup ledger.
func (r *Runtime) Acquire(ctx context.Context) (context.Context, func(), error) {
	return r.acquire(ctx, false)
}

// BeginBackup admits one backup cycle for the whole process. Workers inside
// the admitted cycle can still use the existing bounded file pipeline.
func (r *Runtime) BeginBackup(ctx context.Context) (context.Context, func(), error) {
	return r.acquire(ctx, true)
}

func (r *Runtime) acquire(ctx context.Context, backup bool) (context.Context, func(), error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.stopping || r.ctx.Err() != nil {
		return nil, nil, ErrRuntimeStopping
	}
	if err := ctx.Err(); err != nil {
		return nil, nil, err
	}
	if backup && r.backupActive {
		return nil, nil, ErrBackupRunning
	}
	if backup {
		r.backupActive = true
	}
	r.consumers.Add(1)
	leased, cancel := context.WithCancel(ctx)
	unlink := context.AfterFunc(r.workCtx, cancel)
	release := sync.OnceFunc(func() {
		unlink()
		cancel()
		if backup {
			r.mu.Lock()
			r.backupActive = false
			r.mu.Unlock()
		}
		r.consumers.Done()
	})
	return leased, release, nil
}

// PhotoBackup opens the single process-owned ledger on first use.
func (r *Runtime) PhotoBackup(ctx context.Context) (*photobackup.Engine, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.stopping || r.ctx.Err() != nil {
		return nil, ErrRuntimeStopping
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if r.ledger != nil {
		return r.ledger, nil
	}
	dir, err := datadir.Dir()
	if err != nil {
		return nil, err
	}
	db, err := sql.Open("sqlite", filepath.Join(dir, "photo-backup.db"))
	if err != nil {
		return nil, err
	}
	if err := backend.TuneSQLite(db); err != nil {
		return nil, errors.Join(err, db.Close())
	}
	ledger, err := photobackup.Open(db, photobackup.Options{})
	if err == nil {
		err = ledger.Migrate(ctx)
	}
	if err != nil {
		return nil, errors.Join(err, db.Close())
	}
	r.ledger, r.ledgerDB = ledger, db
	return ledger, nil
}

// StopConsumers closes admission, cancels leases and waits for their release.
// The host retains the process lock and can finish its own shutdown or logout.
func (r *Runtime) StopConsumers() {
	r.mu.Lock()
	r.stopping = true
	r.cancelWork()
	r.mu.Unlock()
	r.consumers.Wait()
	r.mu.Lock()
	r.drained = true
	r.mu.Unlock()
}

// ClosePhotoBackup is used after draining consumers and detaching the GUI
// ledger, before logout can remove its files.
func (r *Runtime) ClosePhotoBackup() error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if !r.drained {
		return errors.New("drain backend consumers before closing the backup ledger")
	}
	if r.ledgerDB == nil {
		return nil
	}
	err := r.ledgerDB.Close()
	r.ledger, r.ledgerDB = nil, nil
	return err
}

func (r *Runtime) Close() error {
	r.closeOnce.Do(func() {
		r.cancel()
		r.StopConsumers()
		r.Engine.Close()
		r.closeErr = r.ClosePhotoBackup()
		if r.db != nil {
			r.closeErr = errors.Join(r.closeErr, r.db.Close())
			backend.DB = nil
		}
		applog.Close()
		r.closeErr = errors.Join(r.closeErr, r.lock.Release())
	})
	return r.closeErr
}
