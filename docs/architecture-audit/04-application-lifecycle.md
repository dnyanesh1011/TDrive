# Application lifecycle

[main](../../main.go#L16) embeds frontend/dist, passes the stamped version to app.Run and fails on startup error. [run.go](../../internal/app/run.go) owns Wails assembly. [backend_startup.go](../../internal/app/backend_startup.go) owns GUI backend startup. [services.go](../../internal/app/services.go#L105) builds host services, then supplies the registration list to Wails. Backend readiness also depends on user setup, authentication and drive selection.

```mermaid
sequenceDiagram
  participant E as main
  participant A as app.Run
  participant H as Wails host
  participant C as core.Engine
  E->>A: Embedded assets and app version
  A->>H: Configure application and services
  H->>C: Host startup constructs backend
  C-->>H: Domain services and lifecycle
  H-->>H: Restore session or expose onboarding
```

| Host | Ownership and platform boundary |
| --- | --- |
| Desktop GUI | Wails window, Go engine, desktop picker and mount support. |
| Android | Activity hosts WebView and invokes the native Go library. Java supplies MediaStore access, staging, notifications and media integration. |
| iOS | UIKit/native host with document and background-task integration. Consult the platform task and tagged Go files for the native entry path. |
| CLI | cmd/tdrive sends requests over the daemon protocol. |
| Daemon | Owns the same core instead of the GUI. Process lock guards shared backend data. |

[core.Engine.Close](../../backend/core/engine.go#L336) owns engine cleanup. [PauseLiveSync and ResumeLiveSync](../../backend/core/engine.go#L319) are separate from the backup lease. [Runtime and platforms](../architecture/runtime-and-platforms.md) records the documented lifecycle contract.
