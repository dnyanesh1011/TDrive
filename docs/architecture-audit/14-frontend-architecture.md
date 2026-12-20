# Frontend architecture

[main.ts](../../frontend/src/main.ts) applies platform classes, initializes theme and input modality, wires app actions and mounts the shell. Auth and drive state determine which app surface is shown. The shell combines Svelte components, reactive stores and TypeScript controllers, with lazy transfer/viewer code paths. [api.ts](../../frontend/src/api.ts) is the app adapter. [Generated app IPC](../../frontend/bindings/TDrive/internal/app/app.ts) and [typed event declarations](../../frontend/bindings/github.com/wailsapp/wails/v3/internal/eventdata.d.ts) bind runtime calls to Go receivers and DTOs.

```mermaid
flowchart TB
  Main["main.ts"] --> Shell["Application shell"]
  Shell --> Auth["Auth and drive setup"]
  Shell --> Files["File list, sidebar and search"]
  Shell --> Gallery["Gallery and backup panel"]
  Shell --> Transfers["Transfers, previews and player"]
  Gallery --> BackupController["Photo backup controller"]
  BackupController --> API["api/photo-backup.ts"]
  API --> Wails["Generated Go binding"]
  Wails --> Go["App backup service"]
  Go --> Events["Runtime events"]
  Events --> BackupController
  BackupController --> Native["Android/iOS native adapter"]
```

File list and navigation are in [modules](../../frontend/src/modules) and [ui/file-list](../../frontend/src/ui/file-list). [Gallery UI](../../frontend/src/ui/gallery/README.md) describes viewport-bounded pages and image ownership. [PhotoBackupPanel.svelte](../../frontend/src/ui/gallery/PhotoBackupPanel.svelte) is the settings and status surface. [API backup adapter](../../frontend/src/api/photo-backup.ts), [controller](../../frontend/src/modules/photo-backup/controller.ts) and [background lease](../../frontend/src/modules/photo-backup/background.ts) own changes, activation and native policy integration. Future scheduling settings should come from persistent Go policy with native scheduler outcomes surfaced as observable status.

[Mobile UI](../../frontend/src/ui/mobile) handles native geometry and responsive state. [Theme](../../frontend/src/ui/theme) and [Localization](../../frontend/src/ui/i18n) have dedicated stores/catalogs. Current desktop localization coverage is substantial. Localization coverage varies by surface, so new scheduling and restore statuses require explicit copy integration.
