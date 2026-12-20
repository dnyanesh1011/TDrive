# Database and persistence

[InitDB and TuneSQLite](../../backend/storage_sqlite.go#L21) open tdrive.db under [datadir.Dir](../../backend/datadir/datadir.go#L61). Mobile hosts supply platform paths. Backup opens photo-backup.db separately in [initPhotoBackup](../../internal/app/photo_backup.go#L109). The shared tuning pins one connection per handle, WAL, synchronous NORMAL, 5 s busy timeout, foreign keys and memory temp storage. A transaction held over network I/O would block that handle. WAL permits recovery and has sidecar files, so copying the main file alone while the owner runs is inadequate as a backup strategy.

| Family | DDL and migrations | Authority |
| --- | --- | --- |
| Channels, replay progress, reject/tamper records, encryption, pending joins | [projection schema](../../backend/projection/schema.go#L17) | Telegram history supplies accepted operations and documents. Local tracking is needed to read and reconcile efficiently. |
| Legacy folders/files and multipart | [schema and legacy constructors](../../backend/projection/schema.go#L592), [multipart](../../backend/projection/multipart.go) | Derived from remote history where it survives |
| Dirents, file revisions, trash, retention and hard-delete plans | [writable DDL](../../backend/projection/schema.go#L103) | Namespace projection plus some local work/recovery state |
| Gallery and derivative tracking | [gallery_schema.go](../../backend/projection/gallery_schema.go), [renditions.go](../../backend/projection/renditions.go) | Derived gallery and mixed reference/recovery state |
| Backup queue | [photobackup.Engine.createSchema](../../backend/photobackup/engine.go#L184) | Local source settings, queue, cursor and upload receipts |
| Durable transfer state | [resumable uploads](../../backend/services/file/resumable_upload.go#L73), [resumable downloads](../../backend/services/file/resumable_download.go#L97), [source-copy journal](../../backend/services/file/source_copy_journal.go#L63), [mount journal](../../backend/mountwrite/journal.go#L81) | Locally owned durable intent, staged paths, receipts and progress |
| Connected sources | [channelsource/sources.go](../../backend/channelsource/sources.go), [organization.go](../../backend/channelsource/organization.go) | Local selection and organizational metadata |

Backup settings key on account_id and drive_id and store enablement, type filters, Wi-Fi-only, destination, encryption, manual pause and receipt cursor. Sources add source_id and store kind, root, name, enablement and scan progress. Jobs add asset_id, version and resource_id to the source key and store staged/discovered identity fields, size, timestamps, state, retry counters, error and remote receipt. Counts aggregate by scope and status. Partial indexes accelerate ready FIFO, errors and receipt lookup. Desktop/mobile source identity and dedupe are discussed in [10](10-media-backup-engine.md).

```mermaid
erDiagram
  BACKUP_SETTINGS ||--o{ BACKUP_SOURCES : "scope"
  BACKUP_SOURCES ||--o{ BACKUP_JOBS : "source identity"
  BACKUP_SETTINGS ||--o{ BACKUP_COUNTS : "scope"
  CHANNELS ||--o{ REPLAY_LOG : "channel"
  CHANNELS ||--o{ DIRENTS : "channel"
  DIRENTS ||--o{ FILE_REVISIONS : "namespace identity"
  FILE_REVISIONS ||--o{ FILE_PARTS : "multipart upload identity"
```

Edges show logical relationships. Consult the DDL for actual SQL constraints. The [rebuild path](../../backend/projection/rebuild.go) rebuilds remote-derived state from available history. It cannot restore the backup ledger, absent Telegram attachments, local session material or staged recovery bytes. Other persistent surfaces include credentials and Telegram session files, device-unlock records, frontend preferences, logs and native picker state. See [security](13-security-and-encryption.md).

## DDL source index

A static search identified the production files below. Links jump to the first schema declaration or alteration found in each file.

- [backend/channelsource/organization.go](../../backend/channelsource/organization.go#L38) ? 2 matching declaration lines
- [backend/channelsource/photo.go](../../backend/channelsource/photo.go#L21) ? 3 matching declaration lines
- [backend/channelsource/service.go](../../backend/channelsource/service.go#L121) ? 1 matching declaration lines
- [backend/channelsource/sources.go](../../backend/channelsource/sources.go#L28) ? 3 matching declaration lines
- [backend/mountwrite/journal.go](../../backend/mountwrite/journal.go#L81) ? 5 matching declaration lines
- [backend/photobackup/engine.go](../../backend/photobackup/engine.go#L52) ? 19 matching declaration lines
- [backend/projection/gallery_schema.go](../../backend/projection/gallery_schema.go#L26) ? 16 matching declaration lines
- [backend/projection/renditions.go](../../backend/projection/renditions.go#L62) ? 4 matching declaration lines
- [backend/projection/schema.go](../../backend/projection/schema.go#L17) ? 53 matching declaration lines
- [backend/projection/writable_schema.go](../../backend/projection/writable_schema.go#L25) ? 4 matching declaration lines
- [backend/services/file/resumable_download.go](../../backend/services/file/resumable_download.go#L97) ? 3 matching declaration lines
- [backend/services/file/resumable_upload.go](../../backend/services/file/resumable_upload.go#L73) ? 2 matching declaration lines
- [backend/services/file/source_copy_journal.go](../../backend/services/file/source_copy_journal.go#L63) ? 6 matching declaration lines
- [backend/services/file/source_copy_legacy.go](../../backend/services/file/source_copy_legacy.go#L23) ? 1 matching declaration lines
- [backend/sync/initial_scan_spool.go](../../backend/sync/initial_scan_spool.go#L36) ? 1 matching declaration lines
