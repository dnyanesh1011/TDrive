# Windows desktop build readiness

Baseline: ae98157108329b9b03a5f8754d3af3b20c21471b. Observations were made in the Windows PowerShell workspace on December 2, 2026. Commands below are for an approved setup session.

| Item | Checkout requirement | Machine observation |
| --- | --- | --- |
| Go | 1.26.11 from go.mod | Absent from PATH and standard Program Files install |
| Wails | CLI v3.0.0-beta.22 matching the Go module and JS runtime | Absent from PATH and default user Go bin |
| Node/npm | Node 22 in CI. Use npm bundled with the matching Node distribution and the tracked lockfile. | Node 26.12.1 and npm 12.2.0. Different from CI, with compatibility untested. |
| Git | Used for source and module workflows | 2.56.1.windows.1 |
| WebView2 | Required to launch GUI | Evergreen application directory present. Runtime launch unverified. |
| C compiler | Windows desktop task defaults to CGO_ENABLED=0 | MinGW reports mingw32. It is unnecessary for the baseline executable and is unverified for amd64 race tests. |
| Windows SDK, PowerShell 7 and NSIS | Packaging tools as applicable to MSIX or NSIS, separate from exe compilation | pwsh, MakeAppx and SignTool absent from PATH. Off-PATH SDK availability and NSIS remain unverified. |
| Frontend | Dependencies and built assets | frontend/node_modules and frontend/dist absent |

[Go module](../../go.mod) · [Windows tasks](../../build/windows/Taskfile.yml) · [Build guide](../../build/README.md) · [CI](../../.github/workflows/ci.yml)

## Approved installation and build sequence

This example uses amd64 portable archives in a per-user development directory and modifies PATH for the current shell. Node 22.23.5 is a concrete selection within CI's Node 22 line. Use a fresh tools directory. Check each command's exit status before continuing.

```powershell
$tools = Join-Path $env:LOCALAPPDATA 'TDriveBuildTools'
New-Item -ItemType Directory -Force $tools | Out-Null
$goZip = Join-Path $tools 'go1.26.11.windows-amd64.zip'
Invoke-WebRequest 'https://go.dev/dl/go1.26.11.windows-amd64.zip' -OutFile $goZip
if ((Get-FileHash $goZip).Hash -ne '71ae086f0137e665f855a811cc119152b6a783e0bbc1b906e709f46d80141eb0') {
    throw 'Go archive checksum mismatch'
}
Expand-Archive $goZip (Join-Path $tools 'go1.26.11')
$nodeZip = Join-Path $tools 'node-v22.23.5-win-x64.zip'
$nodeBase = 'https://nodejs.org/dist/v22.23.5'
Invoke-WebRequest "$nodeBase/node-v22.23.5-win-x64.zip" -OutFile $nodeZip
$checksums = (Invoke-WebRequest -UseBasicParsing "$nodeBase/SHASUMS256.txt").Content
$expected = [regex]::Match($checksums, '(?m)^([a-f0-9]{64})\s+node-v22\.23\.5-win-x64\.zip\s*$').Groups[1].Value
if ((Get-FileHash $nodeZip).Hash -ne $expected) { throw 'Node archive checksum mismatch' }
Expand-Archive $nodeZip $tools
$env:GOBIN = Join-Path $tools 'bin'
$env:GOTOOLCHAIN = 'local'
$env:Path = "$tools\go1.26.11\go\bin;$tools\node-v22.23.5-win-x64;$env:GOBIN;$env:Path"
go version
node --version
npm.cmd --version
go install github.com/wailsapp/wails/v3/cmd/wails3@v3.0.0-beta.22
go version -m (Get-Command wails3).Source

Set-Location X:\TDrive
npm.cmd ci --prefix frontend
wails3 task windows:build ARCH=amd64
Get-Item build\bin\TDrive.exe
git status --short
```

Source commands reviewed, not executed. The task builds assets, regenerates bindings and produces Windows resources. It also runs module tidy, so run in a clean baseline checkout and inspect any generated or module diff. Optional packaging has distinct prerequisites in [Store guidance](../../build/windows/store/README.md). Official distributions: [Go archives](https://go.dev/dl/) and [Node 22 release index](https://nodejs.org/download/release/latest-jod/).

## Existing backup suites

Run from the same prepared shell. Keep verification offline with synthetic fixtures. Go compilation may fetch module dependencies. The browser installation is a separate approved download.

```powershell
$env:CGO_ENABLED = '0'
go test ./backend/photobackup
go test ./backend/services/file -run 'Backup|Multipart'
go test ./internal/app -run 'PhotoBackup'
Push-Location frontend
try {
    npm.cmd test -- src/api/photo-backup.test.ts src/modules/photo-backup src/ui/gallery/photo-backup-view.test.ts
    npx.cmd --no-install playwright install chromium
    npm.cmd run test:e2e -- --project=chromium e2e/photo-backup.spec.ts
} finally {
    Pop-Location
}
```

Playwright starts the Vite build and preview server and exercises mocked bridge contracts. Use the browser revision selected by the lockfile. Go race checks need CGO_ENABLED=1 and a compatible amd64 C toolchain. Android Java and JNI checks are in [Android readiness](02-android-build-readiness.md). Acceptance is a clean build with the expected executable, actual suite outputs, and an explained generated diff. [Testing guide](../../TESTING.md) · [Browser configuration](../../frontend/playwright.config.ts)
