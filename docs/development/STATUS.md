# Digital Vault Sync development status

## Objective and baseline

Android ARM64 baseline validation passed in the existing Ubuntu 24.04.3
x86-64 WSL 2 distribution at commit ae98157108329b9b03a5f8754d3af3b20c21471b.
The [synthetic headless proof of concept](05-headless-poc-plan.md) passed
runtime verification on a physical OnePlus 15R.

- WSL enumeration failed inside Codex with Wsl/E_ACCESSDENIED and succeeded
  outside the sandbox. No WSL reinstall, distro removal or security change.
- Ubuntu toolchain: Go 1.26.11, Wails v3.0.0-beta.22, Node 22.23.5 / npm 10.9.9,
  OpenJDK 21.0.13.1, GTK 3.24.41, WebKitGTK 2.52.6 and Gradle 9.2.1.
- Android SDK: command-line tools 22.0, API 35, build-tools 34.0.0,
  platform-tools 37.0.3 and NDK 26.3.11579264. CI selects its runner NDK.
- Portable tools are under ~/tdrive-tools. Windows Node 26 and Java 25 and
  Ubuntu NVM Node 24 were preserved.
- Isolated baseline: ~/tdrive-tools/baseline-ae981571. The ARM64 debug APK
  at build/bin/TDrive.apk passed signature and embedded-asset verification.
  SHA-256: d9bb8138265a5a2f0524a7dac27346b7751a3bf903c52c1798e792c155f5c5e2.
- Baseline passed: Android JVM (16 tests), Go ledger, Backup/Multipart and
  PhotoBackup suites, Vitest (81 tests), Chromium backup (11 tests), and the
  frontend build. Stock npm install altered lockfile libc metadata in the
  baseline build checkout. No application source changes were required.

## Headless JNI PoC

- Windows feature branch: feature/synthetic-headless-jni. WSL build checkout:
  ~/tdrive-tools/synthetic-headless-jni. The isolated baseline checkout stayed intact.
- The test-only JNI entry in libwails.so calls the existing backup ledger using
  a private fixture database, one synthetic asset and a fake receipt. The probe
  rejects overlapping invocations before opening SQLite and releases staged
  bytes and the database handle on exit. The opt-in debug APK uses a separate
  application ID. The instrument runner loads Go directly and rejects Activity
  creation. It does not use the Wails bridge.
- Linux Go tests passed five repetitions of the probe suite, including concurrent
  entry, cancellation before send, cleanup, repeated discovery and reconciliation
  of a seeded interrupted job. The backup ledger, Backup/Multipart and app
  PhotoBackup regressions passed.
- The ordinary ARM64 debug library had no probe symbol. The tagged library
  exported Java_com_wails_app_HeadlessProbe_nativeRun. Both APK signatures
  verified. Artifacts under the PoC checkout:
  - build/android/app/build/outputs/apk/debug/app-debug.apk
  - build/android/app/build/outputs/apk/androidTest/debug/app-debug-androidTest.apk
- App APK SHA-256: 3d4705866bf39ca5e16b535d9fe31c5f22e3c8c348fe76f8ec44b4d5b5ba2e51.
  Instrumentation APK SHA-256: bd7a941d58b9bc34b6d7bafdf724807ac51c9416308e79727e0079baf0b172da.
- Windows ADB 37.0.3 verified the OnePlus 15R (CPH2767, arm64-v8a, API 37)
  and both APK checksums. The first install failed Android package verification.
  Both isolated packages installed successfully on retry.
- Instrumentation passed with result code -1 in separate processes for
  `all` (14873), `prepare` (14927), `reopen` (14978) and a second cold
  `all` run (15914). The repeat logged a fresh process at 11:12:35.134,
  a successful libwails.so load at 11:12:35.337, and instrumentation exit at
  11:12:35.363. There were zero probe Activity lifecycle events and no bridge
  or WebView initialization markers in that process. A launcher Activity
  event after the first runs was outside their instrumentation lifetimes.
- Device checks passed for cancellation before fake send, one synthetic
  completion, persisted deduplication across process starts, and recovery
  of a seeded interrupted job. The isolated cache had zero probe fixtures
  after cleanup. Concurrent entry was exercised by host Go tests only.
- Scope remains synthetic. Live MediaStore, real uploads, vault access and
  scheduler integration were outside this validation.

## Shared runtime ownership

- Branch: `feature/shared-runtime-ownership` from the accepted PoC checkpoint
  `bd41320bf1dd0b1fbfe0e4ce8376d5293da74249`.
- GUI and daemon each enter through `core.OpenRuntime`. The first host takes
  the existing cross-process guard before opening the projection or constructing
  Telegram clients. In-process consumers attach to the existing owner.
- The runtime owns one lazily opened backup ledger and admits one backup cycle
  at a time. Shutdown and logout stop admission and drain consumer leases.
  Shutdown closes the engine and storage before releasing the process guard.
- WSL focused suites passed for core, process locking (including subprocess
  tests), daemon, backup ledger, app lifecycle and file transfer. The new
  runtime tests passed three runs with Go's race detector.
- A headless production host has yet to be wired to the owner. Application
  Context bootstrap, UI attachment to a cold headless owner, native media grants,
  vault access and real upload reconciliation remain follow-on work.

## Android runtime validation

- Ownership checkpoint: 4eb85290b44d5ce5954fa2b3602d3d3a4fbd593d.
- Ordinary ARM64 build and focused core, process-lock, daemon, photo-backup,
  PoC and app lifecycle tests passed in WSL. Verified both signed probe APKs
  under ~/tdrive-tools/runtime-android-validation/build/android/app/build/outputs/apk.
  The isolated com.jeetraj.tdrive.runtimeprobe app has no Internet permission.
- OnePlus 15R ARM64/API 37: foreground-first (31506) and headless-first (31744)
  both rendered onboarding in the actual MainActivity/WebView while using
  fake dependencies. JNI verified one projection, ledger and client initializer,
  rejected concurrent owner and backup attempts, and checked cancellation
  retained the backup lease until release. The real ServiceShutdown then
  released ownership, which JNI reacquired.
- Logcat recorded Wails bridge and page startup in both foreground phases.
  At 11:38:46.241, PID 31967 was deliberately killed with a durable uploading
  claim. PID 32019 reopened the guard and ledger, observed the uploading row,
  recovered it as paused without a send, and removed the isolated fixture.
- The pinned Wails Android Quit path did not run service shutdown on Activity
  finish alone. The probe invokes the service hook explicitly through test-only
  JNI. Production Activity behavior stayed unchanged.

## Android 16 KiB build and lifecycle status

- OnePlus 15R reports 4096-byte pages. The original NDK r26d-linked ARM64
  ELF had 0x1000 LOAD alignment. Its APK compressed the native library.
- The Android task now supplies lld's 16 KiB maximum and common page sizes.
  AGP 8.7 stores native libraries uncompressed. No dependency pins changed.
- The signed release and offline probe APKs contain only the expected ARM64
  libwails.so. All four packaged LOAD segments report 0x4000. Native data
  offsets 3964928 (release) and 5111808 (probe) are divisible by 16384.
- Focused WSL tests passed. The aligned probe passed OnePlus foreground-first
  (9555), headless-first (9947), explicit shutdown/reacquisition, and recovery
  (10318) after deliberate death with a claimed job (10207). Fixture cleanup
  passed. Execution on a 16 KiB device or emulator is still unverified.
- Activity replacement in the aligned offline app created a second Activity
  in the same task, then PID 10730 died at 11:49:30.570. No production
  lifecycle hooks were changed. See the [pinned Wails blocker and proposed
  lifecycle contract](04-runtime-ownership.md#production-android-lifecycle-boundary).

## Next action

Approve a Wails bridge rebind/detach strategy and a restartable Go service
boundary before implementing idle runtime release and Activity reattachment.
Verify the aligned APK separately on a 16 KiB Android target.
