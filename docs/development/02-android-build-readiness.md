# Android ARM64 build readiness

The unmodified [Android task](../../build/android/Taskfile.yml#L63) explicitly accepts Darwin and Linux and selects their NDK host directories. Windows PowerShell can drive a Linux host such as WSL2. Standalone Gradle on Windows cannot replace the Go cross-build and Wails overlay generation. On this machine WSL is discoverable, but distro enumeration returned Wsl/E_ACCESSDENIED, so distro presence and usability are unresolved. Java and javac are 25.0.5.1. Use JDK 21 to match CI. JAVA_HOME, ANDROID_HOME, ANDROID_SDK_ROOT and ANDROID_NDK_HOME were unset. No adb or sdkmanager was on PATH and the conventional Windows SDK directory was absent. A Linux SDK must be installed separately inside Linux.

| Input | Required or selected value |
| --- | --- |
| Go, frontend and Wails | Go 1.26.11, CI Node 22/npm, Wails CLI v3.0.0-beta.22 |
| Java and Gradle | CI uses JDK 21. Java source/target 11. Wrapper Gradle 9.2.1 with AGP 8.7.3. Test the exact combination before changing any pins. |
| Android SDK | Platform 35, build-tools resolved by AGP (34.0.0 is AGP 8.7 default), platform-tools for device validation, accepted SDK licenses |
| NDK | Task uses ANDROID_NDK_HOME or newest installed version. Select 26.3.11579264 as the repository's suggested reproducible local choice. |
| ARM64 compilation | GOOS=android, GOARCH=arm64, CGO_ENABLED=1, NDK aarch64-linux-android21-clang and matching clang++ |
| APK | compile/target 35, min 21. Gradle packages the staged Android ABI libraries and assets. An isolated checkout avoids stale x86_64 artifacts. |

[CI Android job](../../.github/workflows/ci.yml#L868) · [Gradle app configuration](../../build/android/app/build.gradle) · [SDK installation](https://developer.android.com/tools/sdkmanager) · [NDK installation](https://developer.android.com/studio/projects/install-ndk) · [AGP 8.7 compatibility](https://developer.android.com/build/releases/past-releases/agp-8-7-0-release-notes)

## Approved setup and build from PowerShell

If WSL becomes available, verify existing distros first. Use the install command only if absent and approved. A Linux host or the repo's existing Android CI job is the fallback. These commands assume x86-64 Ubuntu 24.04, an initialized Linux user, and a Linux filesystem checkout of the pinned commit. Distribute or copy the APK after the build. WSL may require Windows feature enablement or a restart.

```powershell
function Invoke-TDriveLinux([string]$Script) {
    # Encode the command for Windows PowerShell's native argument boundary.
    $encoded = [Convert]::ToBase64String([Text.Encoding]::UTF8.GetBytes($Script))
    wsl -d Ubuntu-24.04 -- bash -lc "echo $encoded | base64 -d | bash"
    if ($LASTEXITCODE -ne 0) { throw "Linux command failed ($LASTEXITCODE)" }
}
wsl --list --verbose
# If required and approved
wsl --install -d Ubuntu-24.04
Invoke-TDriveLinux 'sudo apt-get update && sudo apt-get install -y build-essential ca-certificates curl git unzip openjdk-21-jdk pkg-config libgtk-3-dev libwebkit2gtk-4.1-dev'
Invoke-TDriveLinux 'mkdir -p "$HOME/tdrive-tools" "$HOME/Android/Sdk"; cd "$HOME/tdrive-tools" && curl -fLO https://go.dev/dl/go1.26.11.linux-amd64.tar.gz && curl -fLO https://nodejs.org/dist/v22.23.5/node-v22.23.5-linux-x64.tar.xz && tar -xf go1.26.11.linux-amd64.tar.gz && tar -xf node-v22.23.5-linux-x64.tar.xz'
```

Download the official Linux command-line tools archive from the [Android SDK downloads](https://developer.android.com/studio), verify the published checksum, then set its actual Windows path in the following example. The extraction expects a fresh cmdline-tools directory. The repo task uses Linux executables even when the Windows SDK is separately installed.

```powershell
$archive = 'C:\Downloads\commandlinetools-linux.zip' # Replace with actual verified archive
$linuxArchive = (wsl -d Ubuntu-24.04 -- wslpath -u $archive).Trim()
$linuxArchiveEscaped = "'" + $linuxArchive.Replace("'", "'\" + "''") + "'"
Invoke-TDriveLinux ('set -e; tmp=$(mktemp -d); unzip ' + $linuxArchiveEscaped + ' -d "$tmp"; mkdir -p "$HOME/Android/Sdk/cmdline-tools"; mv "$tmp/cmdline-tools" "$HOME/Android/Sdk/cmdline-tools/latest"')

$linuxEnv = 'export JAVA_HOME=/usr/lib/jvm/java-21-openjdk-amd64 ANDROID_HOME="$HOME/Android/Sdk" GOTOOLCHAIN=local; export ANDROID_NDK_HOME="$ANDROID_HOME/ndk/26.3.11579264"; export PATH="$JAVA_HOME/bin:$HOME/tdrive-tools/go/bin:$HOME/tdrive-tools/node-v22.23.5-linux-x64/bin:$HOME/go/bin:$ANDROID_HOME/cmdline-tools/latest/bin:$ANDROID_HOME/platform-tools:$PATH"'
Invoke-TDriveLinux "$linuxEnv; sdkmanager --licenses"
Invoke-TDriveLinux "$linuxEnv; sdkmanager --install 'platform-tools' 'platforms;android-35' 'build-tools;34.0.0' 'ndk;26.3.11579264'"
Invoke-TDriveLinux "$linuxEnv; go install github.com/wailsapp/wails/v3/cmd/wails3@v3.0.0-beta.22"
Invoke-TDriveLinux "$linuxEnv; set -e; cd ~/TDrive; npm ci --prefix frontend; wails3 task android:build ARCH=arm64; wails3 task android:assemble:apk; unzip -l build/bin/TDrive.apk | grep lib/arm64-v8a/libwails.so"
Invoke-TDriveLinux "$linuxEnv; cd ~/TDrive/build/android && ./gradlew testReleaseUnitTest"
```

Prepare ~/TDrive as a clean checkout of the baseline before running the build and test commands.

```powershell
Invoke-TDriveLinux 'git clone https://github.com/jeetrex17/TDrive.git "$HOME/TDrive" && git -C "$HOME/TDrive" checkout --detach ae98157108329b9b03a5f8754d3af3b20c21471b'
```

Use an existing pinned checkout if the destination already exists. Prefer the debug APK for validation. The production task is `wails3 task android:package ARCH=arm64` and may use debug signing when no release keystore is supplied. For official signing, the Gradle guard uses ANDROID_REQUIRE_RELEASE_SIGNING, ANDROID_KEYSTORE_FILE, ANDROID_KEYSTORE_PASSWORD, ANDROID_KEY_ALIAS and ANDROID_KEY_PASSWORD. Optional ANDROID_VERSION_CODE and ANDROID_VERSION_NAME stamp package identity. Device testing additionally needs a supported USB or wireless ADB setup or an emulator with the corresponding ABI.

Acceptance is a real ARM64 APK containing libwails.so, Java test reports and signature verification with apksigner. Java unit tests exercise the biometric utility layer. They do not validate MediaStore, JNI cold start, background execution or hardware key policy. The Android build and tests were not run during this task.
