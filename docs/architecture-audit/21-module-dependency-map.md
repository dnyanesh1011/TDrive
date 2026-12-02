# Module dependency map

This map groups ownership and control flow. The arrows combine calls and dependency injection.

```mermaid
flowchart TB
  GUI["internal/app"] --> Core["backend/core"]
  CLI["cmd/tdrive"] --> Daemon["backend/daemon"]
  Daemon --> Core
  Core --> Services["backend/services"]
  Core --> Sync["backend/livesync and sync"]
  Core --> Sources["backend/channelsource"]
  Core --> Media["backend/media"]
  GUI --> Backup["backend/photobackup"]
  GUI --> Mount["backend/mountcontroller"]
  Backup --> Upload["Injected backup uploader"]
  Upload --> Services
  Mount --> Services
  Services --> Projection["backend/projection"]
  Sync --> Projection
  Services --> Vault["backend/crypto"]
  Services --> Telegram["backend/tgclient"]
  Sources --> Telegram
  Sync --> Telegram
  Media --> Telegram
  Media --> Vault
```

[core.New](../../backend/core/engine.go#L163) is the composition point. [Service factories](../../backend/core/engine.go#L745) configure domain dependencies. Backup discovery is abstracted behind [photobackup.Adapter](../../backend/photobackup/types.go#L66) and uploading through a callback. The App host joins both to the platform and file service. [Daemon Run](../../backend/daemon/server.go#L106) is the alternative command host.
