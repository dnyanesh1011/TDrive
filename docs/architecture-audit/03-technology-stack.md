# Technology and dependency audit

Versions come from go.mod, the frontend lockfile and native manifests. These are checkout pins. Dependency maintenance posture requires separate advisory and upstream review.

| Dependency | Consumer and purpose | Replacement boundary |
| --- | --- | --- |
| Go 1.26.11 | Core, CLI, daemon, native mobile libraries | Platform build and runtime dependency |
| gotd/td 0.145.1 | backend/auth and backend/tgclient implement Telegram MTProto, RPCs and session ownership | Client interface isolates many consumers. A replacement must preserve send identity and history semantics. |
| Wails v3 3.0.0-beta.22 and matching @wailsio/runtime | internal/app and generated TypeScript bindings, WebViews, native lifecycle | Host replacement would affect binding, event, window and mobile integration |
| modernc.org/sqlite 1.45.0 | Pure Go database/sql driver in backend/storage_sqlite.go and backup ledger | Alternate driver must preserve SQL/migration and mobile build behavior |
| golang.org/x/crypto 0.57.0 | Argon2id, HKDF and XChaCha20-Poly1305 in backend/crypto | Wire compatibility is mandatory for existing vault data |
| mp4ff 0.56.0 | Go media code handles MP4 structures | Container behavior and seek tests constrain replacement |
| go-winio 0.6.2 | Windows local IPC | Windows-specific daemon transport boundary |
| google/uuid 1.6.0 | Stable namespace/upload identifiers | Persisted identity grammar matters |
| x/net 0.60.0, x/sys 0.48.0, x/sync 0.23.0, x/image 0.45.0, x/term 0.46.0, x/text 0.42.0 | Networking, native facilities, concurrency and media/terminal/text support | Review imports per package before replacement |
| Svelte, TypeScript and Vite | Components, static types, build pipeline | UI framework migration spans stores and controllers |
| DOMPurify, markdown-it, highlight.js, PDF.js, hls.js | Safe rendering boundary, format viewers and browser playback | Security-sensitive where untrusted user files are rendered |
| libphonenumber-js and Lucide | Phone parsing and UI icons | Localized input and UI asset boundaries |
| Vitest, happy-dom, Playwright and ESLint | Frontend verification | Test-only, with separate browser coverage |

Native boundaries include mpv on supported desktops, platform Android/iOS media APIs and platform biometric stores. The release media runtime is distinct from the Go media parser. Android Gradle dependencies and SDK choices are in [11](11-android-architecture.md).

## Frontend direct resolutions

| Package | Locked version |
| --- | --- |
| @eslint/js | 9.39.4 |
| @lucide/svelte | 1.34.0 |
| @playwright/test | 1.63.0 |
| @sveltejs/vite-plugin-svelte | 7.1.2 |
| @vitest/coverage-v8 | 4.1.11 |
| @wailsio/runtime | 3.0.0-beta.22 |
| dompurify | 3.4.16 |
| eslint | 9.39.4 |
| eslint-plugin-svelte | 3.19.0 |
| globals | 15.15.0 |
| happy-dom | 20.10.6 |
| highlight.js | 11.11.1 |
| hls.js | 1.6.14 |
| libphonenumber-js | 1.13.14 |
| markdown-it | 14.3.2 |
| pdfjs-dist | 6.2.108 |
| svelte | 5.56.4 |
| svelte-check | 4.7.0 |
| typescript | 5.9.3 |
| typescript-eslint | 8.61.0 |
| vite | 8.1.0 |
| vitest | 4.1.11 |
