# Shared runtime ownership

The first production boundary now lives in [core.Runtime](../../backend/core/runtime.go).
The GUI and daemon use it for process ownership. The GUI shares the runtime's
ledger and acquires an exclusive backup lease. `OpenRuntime` is for the owning
host. Use `Acquire` or `BeginBackup` with an existing runtime for in-process
work, then release after the work has joined. Cancellation alone does not
release a lease. `Close` drains leases and releases resources and the process
guard. The native headless host and headless-first UI attachment remain proposed.

## Production Android lifecycle boundary

The pinned Wails v3.0.0-beta.22 Android JNI entry replaces its process-global
Java bridge reference and starts the registered Go main again on every
`nativeInit`. It has no detach operation for that JNI reference. Go
`application.New` returns the existing singleton and a second `App.Run`
fails. Android `nativeShutdown` calls `App.Quit`, whose Android destroy
implementation is empty. TDrive's `ServiceShutdown` is terminal for the
registered App service instance.

The required production contract is a process-scoped frontend host and
restartable backend attachment underneath it. Each Activity attachment needs
its own generation and cancellable bridge calls. A stale detach can revoke
only its own generation. A worker lease must survive Activity detachment.
After the final UI/worker lease is gone, drain calls and jobs before closing
the engine and releasing the process guard. Reattachment after an idle close
requires a fresh runtime behind the same registered service surface.
Logout must stop admission and drain workers before account cleanup. On
process death, the OS releases the process guard and the next owner recovers
durable ledger state.

The pinned bridge cannot meet that contract through Activity hooks alone.
Adding a main-once guard would still leave stale JNI references and a terminal
Go service instance after shutdown. The next implementation needs a supported
bridge rebind/detach change and a restartable service boundary that drains
in-flight Wails calls. The existing opt-in probe continues to exercise explicit
shutdown without changing production Activity behavior.

## Ownership before this milestone

[App.ServiceStartup](../../internal/app/app.go#L840) and [daemon.Run](../../backend/daemon/server.go#L106) acquire a [process lock](../../backend/processlock/lock.go#L43) before opening the backend. core.Engine uses package-level [backend.DB](../../backend/storage_sqlite.go#L15) and shared auth paths. The lock arbitrates across processes. Each SQLite handle has a single connection. The app manages the separate backup handle and subscription/worker lifecycle. The current Engine.Close stops runtime services and clears encryption state, while the GUI closes the backup ledger separately. Engine.Close does not close the package-global projection handle. A reusable owner must close and clear that handle explicitly before releasing the process lock. See [ServiceShutdown](../../internal/app/app.go#L790), [Engine.Close](../../backend/core/engine.go#L336) and [closePhotoBackup](../../internal/app/photo_backup.go#L684) before extracting it.

## Proposed owner

One process-wide Android owner initializes the private root, acquires the existing lock, opens the projection and ledger once, and constructs the core. The GUI and future worker run in the same Android process and attach to it through reference-counted handles. Declare no separate worker android:process. The process lock still rejects unexpected second processes, and no second owner should fall back to another directory for the same account. Serialize startup with a mutex and an awaitable startup result. Publish the owner only after successful initialization, roll back partial resources in reverse order, and allow a later explicit retry. Request contexts only bound waiting and caller work. The owner carries its own lifetime context.

```mermaid
stateDiagram-v2
  [*] --> Stopped
  Stopped --> Starting: First attachment
  Starting --> Ready: Lock and resources acquired
  Starting --> Stopped: Failure and rollback
  Ready --> Draining: Last attachment or shutdown
  Draining --> Stopped: Workers joined and resources closed
```

| Boundary | Proposed invariant |
| --- | --- |
| Database and cleanup | Single owner for each handle and migration. Short claim and completion transactions. No SQLite transaction spans staging or Telegram. Run crash cleanup with exclusive ownership, never during Activity attachment. |
| Telegram authorization | One owner coordinates session storage and raw/authenticated transport lifecycle. Reuse existing gotd pooling as appropriate. Verify actor and saved personal drive, then stamp immutable account/drive/generation on work. Restore from existing private session paths and defer on auth failure. |
| GUI browsing drive | GUI drive switches do not retarget backup. Backup points to the validated personal drive for the active account. Distinguish a browsing change from a change to the actual personal-drive configuration. |
| Account switch and logout | Increment the generation and close admission, cancel and join old jobs, revoke keys and session access, then run existing logout/session mutation and reopen for the new account. Completion callbacks verify the starting generation and preserve any already-known receipt in the old scope before teardown. |
| Vault | Unlock and lock remain owner operations. Take narrow scoped key leases, copy/zero as existing service requires, and cancel/drain on revocation. Default headless behavior is defer until usable key. Automatic key access after cold start requires an explicit, reviewed, device-bound policy. User-authenticated biometric enrollment cannot be assumed to yield a key without UI. |
| Run concurrency | One discovery/run coordinator per active scope shared with the GUI. Preserve bounded worker concurrency and the core upload semaphore. Coalesce triggers and block a second claim pass while recovering interrupted rows. |
| Cancellation and shutdown | Host deadline or stop signal cancels Java staging and Go file work, joins goroutines/renditions/native callbacks and releases staging. Close ledger and core/global resources in their owning order before releasing the process lock. Stop the Cycle without tearing down a GUI attachment. |
| Process kill | No destructor or callback is guaranteed. Next start recovers from durable state, verifies scope and avoids assuming a failed request was never accepted. Pre-unlock storage/key unavailability defers background work. |

[Key lease](../../backend/services/encryption/key_lease.go#L28) · [App logout](../../internal/app/logout.go#L25) · [Vault lifecycle](../../internal/app/vault_session.go)

## Interrupted jobs and publication

[RecoverInterrupted](../../backend/photobackup/engine.go#L570) conservatively holds uploading rows. [Receipt reconciliation](../../backend/photobackup/receipts.go#L54) and the [App index comparison](../../internal/app/photo_backup_receipts.go#L25) repair the status of known receipts. They cannot identify an unrecorded accepted send automatically. Preserve these semantics in the proof of concept and initial headless execution. A positive remote receipt is authoritative even if local projection fails. An attempted multipart manifest may already exist, so retain its parts. [File service ownership contract](../../backend/services/file/service.go).

For automatic retry of interrupted sends, persist the stable publication identity and part/manifest ownership before the first send. Record receipts by account, drive, asset version and attempt, then reconcile authoritative history using a supported lookup before deciding to retry. If absence cannot be established, keep the job held. This needs specific design and fixtures for ordinary, encrypted and multipart backup paths. Do not infer cross-process replay guarantees from a random ID that only lives within one call.

Test concurrent cold open, initialization rollback, UI attachment/detachment during work, account switch and logout during staging and publication, change of personal drive, vault lease revocation, permission loss, kill before/after claims and receipts, and nonduplicate recovery. Validate with fake transport and file-backed SQLite before device tests.
