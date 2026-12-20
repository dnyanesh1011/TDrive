# Upload pipeline

The [file service contract](../../backend/services/file/service.go) governs original publication, uncertainty and cleanup. Desktop uses native paths, imports can traverse a tree or extract an archive, and Android stages content URI data for Go consumption. [MainActivity](../../build/android/app/src/main/java/com/wails/app/MainActivity.java) and [android-folder.ts](../../frontend/src/modules/android-folder.ts) are separate integration points from automatic MediaStore backup.

[planUpload](../../backend/services/file/limits.go#L70) splits **only when stored bytes exceed 1,992,294,400** (1900 MiB). The comparison includes the ciphertext header and tags. There is a 40 GiB stored cap and a maximum of 32 parts. MaxUploadBytes is an internal service override used by tests. Normal resumable eligibility has a separate 2,000,000,000-byte boundary and the existing path is for eligible individual plaintext uploads.

```mermaid
sequenceDiagram
  participant U as UI and platform picker
  participant F as File service
  participant T as Telegram
  participant P as Projection
  U->>F: Staged source and destination
  F->>T: Send document with upload caption
  T-->>F: Receipt
  F->>P: Apply committed upload
```

```mermaid
sequenceDiagram
  participant F as File service
  participant T as Telegram
  loop Each stored part
    F->>T: Upload numbered part
    T-->>F: Part receipt
  end
  F->>T: Publish manifest
  T-->>F: Manifest receipt
  F->>F: Apply final file projection
```

```mermaid
sequenceDiagram
  participant F as Resumable file service
  participant J as Durable upload journal
  participant T as Telegram
  F->>J: Persist source and confirmed state
  F->>T: Send with stable identity
  T--xF: Receipt unavailable
  F->>J: Retain ownership and recovery state
  F->>T: Reconcile remote commit during recovery
```

```mermaid
sequenceDiagram
  participant F as File service
  participant C as Vault stream
  participant T as Telegram
  F->>C: Scoped key and plaintext stream
  C-->>F: Authenticated TDE1 bytes
  alt Fits part ceiling
    F->>T: Encrypted document
  else Exceeds ceiling
    F->>T: Encrypted parts followed by manifest
  end
```

[upload.go](../../backend/services/file/upload.go), [upload_single.go](../../backend/services/file/upload_single.go), [upload_control.go](../../backend/services/file/upload_control.go) and [resumable_run.go](../../backend/services/file/resumable_run.go) own transport orchestration. [upload_events.go](../../backend/services/file/upload_events.go) owns progress reporting. [upload_failures.go](../../backend/services/file/upload_failures.go) distinguishes failure outcomes. On an unresolved manifest send, retained parts may still be referenced by the committed file. Cleanup follows receipts and ownership. Source validation for resuming is distinct from a portable restoration digest.
