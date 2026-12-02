# Build and release

[Root Taskfile](../../Taskfile.yml), [common build tasks](../../build/Taskfile.yml), [Windows tasks](../../build/windows/Taskfile.yml), [build guide](../../build/README.md), [CI](../../.github/workflows/ci.yml) and [release](../../.github/workflows/release.yml) define the baseline. Go is 1.26.11, CI uses Node 22 and Wails CLI matches v3.0.0-beta.22. Android CI uses JDK 21. The Android shell task discovers the latest installed NDK when no override is set and mentions 26.3.11579264 as an installation example. A suggested NDK and a CI-pinned NDK are different kinds of evidence. Android compile/target SDK 35 is the app manifest configuration. The iOS guide requires Xcode and iOS 16 minimum.

The following PowerShell commands are compatible with the repository's Windows build path, reviewed statically against the task and manifest. Execute only after dependencies and toolchain are approved and available.

```powershell
Set-Location X:\TDrive
npm ci --prefix frontend
wails3 task build
```

The task builds frontend assets, uses generated TypeScript bindings and compiles the embedded GUI. Windows uses WebView2. Packaging includes NSIS installer, portable distribution and a separate MSIX workflow. Linux uses GTK3 build tags and AppImage tooling. macOS has its own packaging and native media path. Android tasks build the Go shared library, stage JNI/web assets and invoke Gradle for the APK. iOS tasks use Xcode for simulator/device targets. Signing variables are injected through the build environment and CI secrets. Generated assets, bindings and packager inputs are distinct from runtime state. See [Android](11-android-architecture.md) and [Windows Store](../../build/windows/store/README.md).

Builds, tests and dependency installation were outside the verification performed for this documentation audit.
