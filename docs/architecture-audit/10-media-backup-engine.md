# Media backup engine

## Ownership and discovery

[App.initPhotoBackup](../../internal/app/photo_backup.go#L109) opens a separate ledger. [photoBackupScope](../../internal/app/photo_backup.go#L152) binds settings and work to an authenticated account and personal drive. The desktop app periodically discovers files through [folder.go](../../backend/photobackup/folder.go) and the [desktop reconciliation loop](../../internal/app/photo_backup.go#L706). Desktop traversal excludes app data and skips symlinks. Mobile discovery is driven by [controller.ts](../../frontend/src/modules/photo-backup/controller.ts) and [native-adapter.ts](../../frontend/src/modules/photo-backup/native-adapter.ts), with Android queries through MainActivity and iOS sources backed by document picker bookmarks.

For Android the folder picker identifies an on-device volume/path. The actual discovery reads authorized image/video records from MediaStore. A cloud provider folder is refused, overlapping folders are rejected, and the directory scope includes indexed descendants. [MainActivity](../../build/android/app/src/main/java/com/wails/app/MainActivity.java#L1074) documents this split. Partial photo access can make discovery incomplete. Paged scans preserve continuation state with [CommitScanPage](../../backend/photobackup/engine.go#L384). A fresh scan compares discovered identity/version to the ledger. MediaStore versions use modification time and size. Desktop uses source-relative identity and version. This is metadata-based duplicate suppression, so indistinguishable metadata can miss an edit and independent duplicates with different identities can both upload.

[enqueuePageTx](../../backend/photobackup/engine.go#L428) skips missing identity/version and unsupported media types, checks native identity across source selections, and removes superseded pending or failed versions before inserting a new pending version. Completed receipts are retained. Source checkpoints and enqueuing share the commit boundary.

## Transfer and receipt boundary

[RunNext](../../backend/photobackup/engine.go#L616) claims work in a short transaction using [claimNext](../../backend/photobackup/claim.go#L32). [runPhotoBackupCycle](../../internal/app/photo_backup_run.go#L13) provides the uploader, staging budget and rendition worker. Two workers share the 4 GiB original staging budget. Android materialization revalidates identity/version and stages under the app-private files directory in TDrive/photo-backup-stage. Go validates the staged path and releases it through the native bridge. The destination resolver uses the selected personal-drive parent and device/source/relative folder hierarchy. The access gate keeps backup in My Drive and [uploadPhotoBackupWithRenditions](../../internal/app/photo_backup_upload.go#L13) forces encryption. The file service decides ciphertext splitting and publishes the original before optional renditions.

```mermaid
sequenceDiagram
  participant N as Native MediaStore adapter
  participant U as Foreground controller
  participant L as Scoped Go backup ledger
  participant A as App worker
  participant F as File service
  U->>N: List authorized folder page
  N-->>U: Assets and continuation cursor
  U->>L: Commit page and cursor atomically
  A->>L: Claim pending job
  A-->>U: Request resource by token
  U->>N: Materialize current asset version
  N-->>U: Staged file
  U->>A: Resolve token
  A->>F: Encrypt and publish original
  F-->>A: Remote receipt
  A->>L: Mark complete
  A-->>U: Release staged file
```

```mermaid
stateDiagram-v2
  [*] --> pending: Discovery
  pending --> uploading: Claim
  error --> uploading: Retry due
  uploading --> complete: Positive remote receipt
  uploading --> pending: Deferred before send
  uploading --> error: Retryable failure
  uploading --> paused: Ambiguous result or retry exhaustion
  uploading --> paused: Interrupted job recovery
  complete --> missing: Receipt target absent after reconciliation
  error --> pending: Explicit retry
  paused --> pending: Explicit retry
  missing --> pending: Explicit retry
```

Manual pause is a separate durable setting. It cancels active work and survives restarts until explicit resume. Backoff is exponential from failure completion with one-minute base and eight-attempt defaults. Ambiguous accepted sends are held because a fresh retry may duplicate the original. A positive remote receipt is still useful if the local file projection failed, but persisting the receipt itself is another failure boundary. [receipts.go](../../backend/photobackup/receipts.go) and [app reconciliation](../../internal/app/photo_backup_receipts.go) check projected presence including retained files. Removing a source or deleting a local photo does not mirror deletion to Telegram.

## Android lifecycle and execution

Foreground controller activity is necessary for MediaStore discovery and resource staging. With a native lease, already-started work may continue while the UI backgrounds. No next job is claimed under [photoBackupMayStartNextJob](../../internal/app/photo_backup_background.go#L126). Lease loss and deadlines can cancel active work. Android uses a visible data-sync service and a conservative 5 h 50 min Go deadline, with OS limits governing actual runtime. The iOS equivalent has a 20-second Go deadline.

After process termination, settings, jobs and checkpoints survive. In-memory unlock, workers and lease disappear. An interrupted uploading row is held on recovery. On cold launch, user authentication and vault state must permit the queue before work proceeds. The checkout has no headless backup initializer or reboot-triggered backup path. See [Android integration](11-android-architecture.md) and [key lifecycle](13-security-and-encryption.md).
