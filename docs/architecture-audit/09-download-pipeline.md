# Download and restoration

[Projection download lookup](../../backend/projection/download.go) resolves file and part metadata. [File downloads](../../backend/services/file/download_file.go), [download staging](../../backend/services/file/download_staging.go) and [folder downloads](../../backend/services/file/folder_download.go) separate retrieval from publication. [Resumable downloads](../../backend/services/file/resumable_download.go) and [run loop](../../backend/services/file/resumable_download_run.go) maintain durable local progress for their supported path.

```mermaid
sequenceDiagram
  participant D as Download service
  participant P as SQLite projection
  participant T as Telegram
  participant L as Local destination
  D->>P: Resolve ordered content references
  D->>T: Retrieve document or part bytes
  T-->>D: Stored bytes
  D->>D: Reconstruct stream and decrypt if required
  D->>L: Stage then publish restored output
```

A successful restore of an original document preserves embedded metadata insofar as it preserves the original bytes. The projected name is used for output and may reflect later renames. A Telegram document or ciphertext stream does not constitute an archive of local ownership, permissions, ACLs, xattrs, or original directory timestamps. Size/bounds and encrypted AEAD checks are distinct from comparing a persisted SHA-256 of plaintext. Staging is important because an error can occur after producing a partial prefix.

Independent recovery is feasible for an ordinary plaintext document by saving the document in Telegram. The multipart path requires the correct part set and order from TDX1. An encrypted document also requires the TDE1 decoder and encryption config/password or recoverable master key. Missing ciphertext cannot be regenerated from an operation log. These are static conclusions, with no device-to-device restore run.
