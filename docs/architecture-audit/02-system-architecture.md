# System architecture

TDrive is a local-first client with an embedded Go backend and a remote Telegram-backed operation log and document store. The UI and the daemon assemble the same domain services through [core.New](../../backend/core/engine.go#L163). The Wails host adds platform lifecycle, pickers, native media, and WebView integration. The daemon exposes a local command protocol.

```mermaid
flowchart LR
  User --> UI["TDrive GUI: Svelte + WebView"]
  User --> CLI["tdrive CLI"]
  UI --> Host["Wails Go services"]
  CLI --> Daemon["Local daemon"]
  Host --> Core["Go core.Engine"]
  Daemon --> Core
  Core --> SQLite["SQLite projection and journals"]
  Core --> Telegram["Telegram via MTProto"]
  Host --> Backup["Photo backup ledger"]
  Backup --> Core
```

The GUI and daemon are alternative engine owners. The lock is a process boundary for shared local state. Within an owner, cancellation contexts govern long-lived services and transfer work. Channel-scoped operations capture a target before starting. Remote sends precede local projection, and history replay repairs a projection after a remote commit that could not be applied locally. The backup ledger uses a separate completion receipt.

```mermaid
flowchart TB
  subgraph App["GUI process"]
    Svelte --> API["TypeScript API adapter"]
    API --> Bindings["Generated Wails calls"]
    Bindings --> Services["internal/app service receivers"]
    Services --> Read["Read and projection services"]
    Services --> Write["File and folder services"]
    Services --> Policy["Encryption and session policy"]
    Services --> Backup["Backup scheduler and ledger"]
  end
  Write --> MTProto["tgclient.Client"]
  Read --> DB["SQLite"]
  MTProto --> Remote["Telegram channel"]
```

[App service registration](../../internal/app/services.go#L151) defines the bound surface. [EventSink](../../backend/core/engine.go#L79) separates Go event production from host delivery. The physical platform lifecycle is covered in [04](04-application-lifecycle.md).
