//go:build headlesspoc

// Package headlesspoc exercises the backup ledger without creating an app runtime.
package headlesspoc

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"

	"TDrive/backend"
	"TDrive/backend/photobackup"
)

var ErrBusy = errors.New("synthetic probe already running")
var runMu sync.Mutex

const payload = "synthetic backup fixture"
const receipt = 101

// Run owns a database in a directory reserved by the test runner. The gate
// covers opening, migration, work and close, including the first invocation.
func Run(ctx context.Context, dir, phase string) (err error) {
	if !runMu.TryLock() {
		return ErrBusy
	}
	defer runMu.Unlock()
	if err := ctx.Err(); err != nil {
		return err
	}

	db, err := sql.Open("sqlite", filepath.Join(dir, "synthetic.db"))
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, db.Close()) }()
	if err := backend.TuneSQLite(db); err != nil {
		return err
	}
	engine, err := photobackup.Open(db, photobackup.Options{})
	if err != nil {
		return err
	}
	if err := engine.Migrate(ctx); err != nil {
		return err
	}

	scope := photobackup.Scope{AccountID: "synthetic", DriveID: 1}
	source := photobackup.Source{Scope: scope, ID: "synthetic-source", Kind: "device-folder", Root: "synthetic", Name: "Synthetic", Enabled: true}
	asset := photobackup.Asset{ID: "asset", Version: "1", Name: "synthetic.jpg", MediaType: "photo", ResourceID: "resource", Size: int64(len(payload))}
	if err := engine.PutSettings(ctx, photobackup.Settings{Scope: scope, Enabled: true, Photos: true, Encrypt: true}); err != nil {
		return err
	}
	if err := engine.UpsertSource(ctx, source); err != nil {
		return err
	}
	if err := engine.ResetDiscovery(ctx, scope, source.ID); err != nil {
		return err
	}
	added, err := engine.CommitScanPage(ctx, scope, source.ID, "", "", []photobackup.Asset{asset})
	if err != nil {
		return err
	}

	switch phase {
	case "cancel":
		if added != 1 {
			return fmt.Errorf("initial page added %d jobs, want 1", added)
		}
		cancellable, cancel := context.WithCancel(ctx)
		defer cancel()
		result, err := engine.RunNext(cancellable, scope, func(ctx context.Context, _ photobackup.UploadRequest) (photobackup.UploadResult, error) {
			cancel()
			return photobackup.UploadResult{}, errors.Join(photobackup.ErrUploadNotStarted, ctx.Err())
		})
		if err != nil {
			return err
		}
		if !result.Claimed || !result.Deferred || result.Completed {
			return fmt.Errorf("canceled job result: %+v", result)
		}
		return checkJob(ctx, db, photobackup.Pending, 0)
	case "upload":
		if added != 0 {
			return fmt.Errorf("rediscovery added %d jobs, want 0", added)
		}
		staged, err := os.CreateTemp(dir, "stage-")
		if err != nil {
			return err
		}
		defer func() { err = errors.Join(err, os.Remove(staged.Name())) }()
		if _, err := staged.WriteString(payload); err != nil {
			return errors.Join(err, staged.Close())
		}
		if err := staged.Close(); err != nil {
			return err
		}
		calls := 0
		result, err := engine.RunNext(ctx, scope, func(ctx context.Context, request photobackup.UploadRequest) (photobackup.UploadResult, error) {
			calls++
			if err := ctx.Err(); err != nil {
				return photobackup.UploadResult{}, err
			}
			data, err := os.ReadFile(staged.Name())
			if err != nil {
				return photobackup.UploadResult{}, err
			}
			if string(data) != payload || request.Scope != scope || request.Asset.ID != asset.ID || request.Asset.Size != asset.Size || !request.Encrypt {
				return photobackup.UploadResult{}, errors.New("unexpected synthetic upload request")
			}
			return photobackup.UploadResult{RemoteMessageID: receipt}, nil
		})
		if err != nil {
			return err
		}
		if !result.Completed || calls != 1 {
			return fmt.Errorf("synthetic upload result: %+v, calls: %d", result, calls)
		}
		return checkJob(ctx, db, photobackup.Complete, receipt)
	case "verify":
		if added != 0 {
			return fmt.Errorf("reopened ledger added %d jobs, want 0", added)
		}
		if err := checkJob(ctx, db, photobackup.Complete, receipt); err != nil {
			return err
		}
		result, err := engine.RunNext(ctx, scope, func(context.Context, photobackup.UploadRequest) (photobackup.UploadResult, error) {
			return photobackup.UploadResult{}, errors.New("completed synthetic asset was reclaimed")
		})
		if err != nil {
			return err
		}
		if result.Claimed {
			return errors.New("completed synthetic asset was reclaimed")
		}
		return nil
	case "seed-interrupted":
		if added != 1 {
			return fmt.Errorf("interrupted fixture added %d jobs, want 1", added)
		}
		// Seed the durable state left when a process dies after claiming a job.
		_, err := db.ExecContext(ctx, "UPDATE photo_backup_jobs SET status = ?", photobackup.Uploading)
		return err
	case "recover":
		if added != 0 {
			return fmt.Errorf("recovery added %d jobs, want 0", added)
		}
		if err := engine.RecoverInterrupted(ctx, scope); err != nil {
			return err
		}
		return checkJob(ctx, db, photobackup.Paused, 0)
	default:
		return fmt.Errorf("unknown synthetic probe phase %q", phase)
	}
}

func checkJob(ctx context.Context, db *sql.DB, wantStatus photobackup.JobStatus, wantReceipt int) error {
	var count, messageID, attempts int
	var status photobackup.JobStatus
	err := db.QueryRowContext(ctx, "SELECT COUNT(*), status, remote_message_id, attempts FROM photo_backup_jobs").Scan(&count, &status, &messageID, &attempts)
	if err != nil {
		return err
	}
	if count != 1 || status != wantStatus || messageID != wantReceipt || attempts != 0 {
		return fmt.Errorf("job count=%d status=%s receipt=%d attempts=%d, want one %s job with receipt=%d and zero attempts", count, status, messageID, attempts, wantStatus, wantReceipt)
	}
	return nil
}
