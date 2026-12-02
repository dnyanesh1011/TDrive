# Additional subsystems

| Subsystem | Ownership and relationship to backup |
| --- | --- |
| Streaming, previews and native playback | [media](../../backend/media), [nativeplayer](../../backend/nativeplayer), [thumbnail](../../backend/thumbnail), [media design](../architecture/media-streaming.md). Resolve projected content into scoped streaming sessions. Native playback and gallery leases are distinct from original backup work. |
| WebDAV and virtual drive | [mountdav](../../backend/mountdav), [mountcontroller](../../backend/mountcontroller), [mountwrite](../../backend/mountwrite). Wrap core storage with filesystem and OS integration and separate durable write/deletion semantics. |
| CLI and daemon | [cmd/tdrive](../../cmd/tdrive), [daemon](../../backend/daemon), [protocol](../../backend/daemon/protocol.go). Local command/API surface and alternative shared-core owner. The GUI currently owns automatic backup orchestration. |
| Shared drives and source media | [channel service](../../backend/services/channel/service.go), [channelsource](../../backend/channelsource), [shared copy](../../backend/services/file/shared_copy.go). Sharing and source imports have separate scoping and recovery. |
| Import, archive and export | [archive](../../backend/services/file/archive.go), [import](../../backend/services/file/import.go), [folder download](../../backend/services/file/folder_download.go), [Android export](../../build/android/app/src/main/java/com/wails/app/DownloadExport.java). These use shared file data paths and separate user-directed workflows. |
| Desktop updates | [updater](../../backend/updater), [design](../architecture/desktop-updates.md). Release manifest and package-specific installation policy. Android release APK updates are a different path. |
| Logs and configuration | [applog](../../backend/applog), [auth config](../../backend/auth/config.go), [datadir](../../backend/datadir/datadir.go). Local paths and runtime log boundaries. Typed operation results surface errors to UI and CLI. |

See [testing](17-testing-architecture.md) for the verification layers.
