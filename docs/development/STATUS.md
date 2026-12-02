# Digital Vault Sync development status

## Objective and baseline

Android ARM64 baseline validation passed in the existing Ubuntu 24.04.3
x86-64 WSL 2 distribution at commit ae98157108329b9b03a5f8754d3af3b20c21471b.
The [synthetic headless proof of concept](05-headless-poc-plan.md) is built.
Android runtime verification is pending.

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
- WSL ADB reported no devices. Windows ADB 37.0.3 detected the connected phone
  as unauthorized. Both APK checksums matched. No APK was installed, and cold
  JNI initialization and Activity-free execution are unverified.

## Next action

The OnePlus 15R installation is approved. Unlock the phone and accept its USB
debugging prompt. Confirm Windows ADB reports `device`, ARM64 and API 26 or
higher. Use the APK paths under the PoC checkout above, then install only
those two packages and run instrumentation without launching the app:

    adb install -r build/android/app/build/outputs/apk/debug/app-debug.apk
    adb install -r -t build/android/app/build/outputs/apk/androidTest/debug/app-debug-androidTest.apk
    adb shell am instrument -w -r com.jeetraj.tdrive.headlessprobe.test/com.wails.app.HeadlessProbe

Expect a passing stream result and the process ID. To test persistence across
process starts, run with the arguments below and confirm different process IDs
and passing results. Force-stop only the isolated probe package between calls.
The reopen phase removes the fixture.

    adb shell am instrument -w -r -e phase prepare -e fixture cold1 com.jeetraj.tdrive.headlessprobe.test/com.wails.app.HeadlessProbe
    adb shell am force-stop com.jeetraj.tdrive.headlessprobe
    adb shell am instrument -w -r -e phase reopen -e fixture cold1 com.jeetraj.tdrive.headlessprobe.test/com.wails.app.HeadlessProbe
