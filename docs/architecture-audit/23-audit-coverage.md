# Audit coverage and unresolved questions

## Evidence and review depth

The [source index](22-source-code-index.md) enumerates every tracked file from the baseline. The list establishes discovery coverage. The following table records major static inspection paths and the conclusions they support.

| Evidence inspected | Supported conclusion | Remaining validation |
| --- | --- | --- |
| main.go, internal/app/run.go, services.go, backend_startup.go, core/engine.go | Common core, GUI registrations and asynchronous startup boundary | Exact per-platform lifecycle and shutdown trace |
| go.mod, frontend manifests and lock, Android Gradle, CI definitions | gotd and Wails pins, SQLite driver and build selection | Full dependency reachability and advisories |
| projection/wire.go, types.go, schema.go, storage_sqlite.go | TDX1 grammar, SQLite ownership, namespace and backup DDL | Replay edge cases, every migration and table constraint |
| file/limits.go, upload.go, backup upload, download_file.go, resumable download and upload paths | Stored-byte split boundary, distinct recoverability and digest paths | Trace every normal/retry branch and verify byte restoration with fixtures |
| photobackup engine/claim/types, app backup run and background state, frontend controller/native adapter, MainActivity | Scoped ledger, MediaStore, UI-dependent staging, existing continuation lease | Exhaustive backup source and test review, native process death and reboot |
| Android manifest/Gradle, MainActivity, WailsJSBridge, WailsForegroundService | Activity ownership, native foreground-service and media topology | OEM behavior, cold worker prototype, platform key lifecycle |
| crypto/vault.go, stream.go, random_access.go and encryption-service boundaries | Key derivation and stream framing | Independent crypto review, logging audit and device-key verification |
| frontend main, API structure, generated bindings and backup modules | UI and event/binding boundary | Full component, test and paired Go binding inventory |
| Build and test instructions and workflow definitions | Supported validation layers and documented Windows command path | Execution, all release job branches and exact host prerequisites |

## Exclusions

- Untracked dependency caches, private directories, runtime database files, session data, keys and device media were outside repository discovery.
- Tracked images, video media, binary assets and the Gradle wrapper JAR were inventoried by path. Binary content received no detailed manual analysis.
- Generated Wails bindings were used for the IPC boundary. A function-by-function drift audit was not performed.
- Launch-video is inventoried as a distinct project. Rendering and detailed composition behavior were outside the application review.
- No dependencies were installed, scripts executed from the repository, builds run, live Telegram calls made or physical-device tests performed.

## Open questions

- Can a cold non-Activity native entry initialize the Go runtime safely while preserving the GUI's process ownership contract?
- Which backup commit/retry paths can reconcile an accepted send using stable identity after process death?
- What device-bound key policy is acceptable for unattended backups, and what restore contract applies after device loss?
- How should existing legacy, raw-attachment and writable histories reconcile cross-topic writes and missing/modified remote records?
- Which platform-specific metadata fields can be preserved without introducing unsafe restore semantics?
- Which exact package/tool combinations are available on the intended Windows and Android build hosts?

A static documentation check found all 25 requested Markdown files, no broken relative links or out-of-range linked line anchors, and balanced code fences. Git reported no tracked changes and only the audit directory as untracked.

The documentation is a broad static audit draft. File-by-file source verification, extended failure-path traces, Mermaid rendering and execution evidence remain open.
