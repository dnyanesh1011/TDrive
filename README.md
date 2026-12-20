<div align="center">

# TDrive

**Telegram-backed storage, engineered for recoverability.**

A cross-platform file management application combining Telegram-backed storage, rebuildable local state, encrypted media backup and experimental headless Android execution.

![Go](https://img.shields.io/badge/Go-00ADD8?style=flat-square&logo=go&logoColor=white)
![Wails](https://img.shields.io/badge/Wails_v3-DF0000?style=flat-square)
![Telegram](https://img.shields.io/badge/Telegram_API-26A5E4?style=flat-square&logo=telegram&logoColor=white)
![SQLite](https://img.shields.io/badge/SQLite-003B57?style=flat-square&logo=sqlite&logoColor=white)
![Android](https://img.shields.io/badge/Android_JNI-3DDC84?style=flat-square&logo=android&logoColor=white)
![License](https://img.shields.io/badge/License-MIT-238636?style=flat-square)
![Status](https://img.shields.io/badge/Android_extensions-Experimental-D97706?style=flat-square)

[Overview](#overview) · [Engineering](#engineering-highlights) · [Architecture](#architecture) · [Verification](#verification) · [Getting started](#getting-started)

</div>

## Overview

TDrive organizes files, folders and media around a user's Telegram account. Instead of operating a dedicated remote storage server, it uses Telegram channels and document messages for storage, with a local SQLite projection providing a filesystem-like experience.

This repository is an independently maintained continuation of [Jeetraj's original TDrive project](https://github.com/jeetrex17/TDrive), extended by [Dnyanesh Fulsundar](https://github.com/dnyanesh1011) with an emphasis on Android headless execution, runtime ownership, concurrency and backup recovery.

The central engineering challenge is not simply uploading files: it is maintaining consistent local state and reliable transfer ownership when network requests fail, processes terminate, or multiple application entry points compete for the same resources.

> [!IMPORTANT]
> TDrive is an educational project, not affiliated with Telegram. Follow Telegram's terms and maintain an independent copy of irreplaceable data.

## Product capabilities

The following capabilities originate from the upstream application unless explicitly identified as extensions.

| Area | Capabilities |
| --- | --- |
| Storage | Personal and shared drives, nested folders, search, rename, move and delete |
| Transfers | Concurrent uploads, cancellation, retries, multipart files and selected resumable uploads |
| Media | Gallery, file previews, streaming and native desktop mpv playback |
| Backup | Encrypted photo and video backup, persistent queue and confirmed-upload tracking |
| Recovery | Rebuildable SQLite projection from Telegram history |
| Automation | Desktop CLI, local daemon, structured JSON commands and WebDAV mounting |
| Android extensions | Experimental headless JNI execution, shared runtime ownership and durable job recovery probes |

## Engineering highlights

### Storage and synchronization — upstream foundation

- Telegram document messages hold file bodies; large files are represented by multiple immutable parts.
- `TDX1` metadata messages represent filesystem operations, policies and encryption information.
- SQLite provides a local projection that can be rebuilt by replaying Telegram history.
- Transfer cancellation, retries and supported multipart resume workflows handle interrupted operations.
- Client-side XChaCha20-Poly1305 encryption protects personal-drive file contents, with explicit metadata and shared-drive limitations.

### Headless Android execution — redevelopment

- Added a synthetic JNI entry point to exercise Go backup logic without starting an Activity or WebView.
- Established an Android instrumentation workflow for testing headless execution in separate processes.
- Exercised completion, cancellation before sending, duplicate prevention and interrupted-job recovery using synthetic fixtures.
- Kept experimental validation separate from live Telegram backup operations.

### Runtime ownership and concurrency — redevelopment

- Centralized backend ownership to coordinate foreground and headless consumers.
- Introduced runtime guards and shared backup-ledger ownership to reduce competing access to persistent state.
- Validated foreground-first and headless-first acquisition scenarios against shared local state.
- Exercised cancellation and draining, durable claims after process termination, and subsequent ownership reacquisition.

### Native build compatibility — redevelopment

- Added explicit native linker alignment configuration for Android ARM64 builds.
- Inspected packaged ELF load segments for 16 KiB alignment.
- Distinguished static binary compatibility checks from actual execution on a 16 KiB-page device.

## Architecture

```mermaid
flowchart TD
    UI[Wails desktop and mobile UI] --> CORE[Go application backend]
    CLI[Desktop CLI and daemon] --> CORE
    JNI[Experimental Android headless JNI] --> OWNER[Runtime ownership guard]
    UI -. Android runtime path .-> OWNER
    OWNER --> CORE
    CORE --> FS[Filesystem and synchronization services]
    CORE --> BACKUP[Backup queue and transfer services]
    FS --> DB[(SQLite drive projection)]
    BACKUP --> LEDGER[(Persistent backup state)]
    FS --> TG[Telegram API]
    BACKUP --> CRYPTO[Client-side content encryption]
    CRYPTO --> TG
    TG --> REMOTE[(Telegram channels and document messages)]
    REMOTE -. History replay .-> FS
```

This is a conceptual component diagram, not a literal call graph. The desktop GUI and CLI daemon are alternative owners of the same backend state, not unrestricted concurrent clients. The experimental Android ownership path coordinates foreground and headless consumers; a complete restartable native lifecycle remains under development.

### Telegram as remote storage

| Component | Responsibility |
| --- | --- |
| Personal drive | Private Telegram channel owned by the user |
| Shared drive | Telegram megagroup supporting collaborative organization |
| Document messages | File payloads and multipart storage |
| Metadata messages | Logical namespace and filesystem operations |
| SQLite projection | Local queryable representation of remote drive history |
| Backup ledger | Persistent queue and recovery-related state |

Telegram history is the remote basis for rebuilding the drive projection. Do not manually edit or delete `TDX1` messages: doing so can damage filesystem consistency.

### Android runtime ownership

```mermaid
flowchart LR
    FG[Foreground application] --> GUARD[Shared runtime guard]
    BG[Headless JNI probe] --> GUARD
    GUARD --> RT[Backend runtime]
    RT --> DB[(Shared projection and backup state)]
    RT --> JOB[Backup execution]
```

The ownership guard addresses competing initialization and access to persistent resources. Synthetic probes test ownership acquisition, cancellation and recovery independently of the graphical interface. This does not yet establish a production background scheduler or exactly-once remote delivery.

## Technology stack

| Layer | Technology |
| --- | --- |
| Backend | Go |
| Application shell | Wails v3, pinned CLI v3.0.0-beta.22 |
| Frontend | Web frontend, Node.js 22, npm |
| Remote storage | Telegram API |
| Local persistence | SQLite |
| Native Android | Java, JNI, Gradle, Android SDK and NDK |
| Encryption | XChaCha20-Poly1305 |
| Media and integration | mpv, WebDAV, desktop CLI and daemon |
| Quality | Go tests and race detector, Android instrumentation, frontend tests, Playwright |

## Verification

The following are historical development results from the Android engineering work, not live CI results or release certification. Test groups may overlap across milestones.

| Verification | Recorded result |
| --- | --- |
| Baseline Android ARM64 debug build | Built successfully |
| Baseline Go test suites | 3 suites passed |
| Android JVM tests | 16 passed |
| Frontend Vitest tests | 81 passed |
| Chromium backup tests | 11 passed |
| Headless JNI physical-device runs | 4 separate-process runs validated |
| Shared runtime ownership tests | Passed with Go race detector |
| Android runtime probes | Foreground-first and headless-first scenarios validated |
| Native ELF load alignment | 0x4000 (16 KiB) inspected |

Physical-device probes were performed on a OnePlus 15R. The device used 4 KiB memory pages, so the alignment inspection is not proof of execution on a 16 KiB-page device.

The merged implementation requires integrated regression verification; no passing CI status is claimed for the merge. Synthetic recovery tests do not establish uninterrupted real-account backup or production reliability.

## Getting started

### Prerequisites

- Git and the Go version declared in [go.mod](go.mod).
- Node.js 22 and npm.
- Wails v3 and platform-specific native build dependencies.
- Android SDK, NDK and compatible Java tooling for Android development.
- A personal Telegram API ID and API hash for live-account usage only.

### Build from source

```bash
git clone https://github.com/dnyanesh1011/TDrive.git
cd TDrive
go install github.com/wailsapp/wails/v3/cmd/wails3@v3.0.0-beta.22
npm --prefix frontend ci
npm --prefix frontend run build
wails3 dev
```

Build the desktop application or CLI:

```bash
wails3 task build
wails3 task package
go build -o build/bin/tdrive ./cmd/tdrive
```

See the [build guide](build/README.md) for platform dependencies and [mobile build instructions](build/README.md#mobile). On Linux, use the documented GTK3 build configuration.

### Run verification

```bash
go test ./...
go vet ./...
npm --prefix frontend run typecheck
npm --prefix frontend run lint
npm --prefix frontend run test:coverage
npm --prefix frontend run build
```

Run the Android-specific probes using the relevant development documentation and instrumentation configuration in the source tree. Native prerequisites are required; these commands are inherited from upstream and have not been rerun for this README.

### Connect a Telegram account

Create personal API credentials at [my.telegram.org/apps](https://my.telegram.org/apps), enter them in the application setup screen, authenticate and select or create a personal-drive channel. Never publish API hashes, login sessions, vault passwords or private databases. Use synthetic fixtures for experimental runtime validation.

For original application downloads and usage documentation, see the [upstream project](https://github.com/jeetrex17/TDrive). Upstream releases are not builds of this redevelopment.

## Repository structure

```text
backend/           Go services, persistence and transfer logic
build/             Platform build configuration and native integration
cmd/               Desktop command-line entry points
frontend/          Application presentation layer
internal/          Application integration and headless experiments
internal/headlesspoc/  Synthetic Android headless execution probes
docs/              Architecture and engineering documentation
scripts/           Build and verification tooling
assets/            Application media and visual assets
infra/             Infrastructure configuration
```

## Security and operational boundaries

- Personal-drive content encryption does not conceal filenames, folder names, sizes or all operational metadata.
- Shared-drive contents do not receive the same personal-drive encryption guarantees.
- Telegram availability, account access and rate limits remain external dependencies.
- The upstream application may include usage reporting when configured with a collector endpoint; review the configuration and [upstream privacy documentation](https://github.com/jeetrex17/TDrive#usage-statistics-and-privacy) before using a live account.
- Local credentials, sessions, backup databases and signing keys must remain outside public version control.
- Mobile backup requires local staging capacity and appropriate permissions. Existing upstream backup cannot continue after process termination.

## Project status

**Experimental Android redevelopment — not production-qualified.**

Headless JNI probes, shared runtime ownership validation and native alignment work form the published engineering baseline. Restartable Android bridge and backend lifecycle management remain ongoing work and are not presented as completed functionality.

Remaining work includes integrated regression testing, lifecycle reattachment and shutdown validation, real-device 16 KiB-page testing, production scheduling and real-account backup qualification. No signed release or production reliability guarantee is made for this redevelopment.

## Attribution and license

- **Original project:** [Jeetraj (jeetrex17)](https://github.com/jeetrex17) — [TDrive upstream repository](https://github.com/jeetrex17/TDrive).
- **Android and backend redevelopment:** [Dnyanesh Fulsundar](https://github.com/dnyanesh1011).
- **Original contributors:** All original commit authors and their Git history are retained.

TDrive is distributed under the [MIT License](LICENSE). The original copyright and license notices are preserved. This independent repository is derived from the upstream project and does not claim authorship of its original implementation.

---

<div align="center">

**TDrive — recoverable state, coordinated execution.**

</div>
