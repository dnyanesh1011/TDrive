# Activity-independent Android Go proof of concept

## Objective

Demonstrate that an Android app process can cold-load the baseline c-shared library and make a bounded Go call before constructing MainActivity, WebView or the Wails host. Use only synthetic bytes, isolated SQLite and a fake uploader. This validates the runtime boundary first. Authenticated session restoration, MediaStore access, key availability and scheduling each need separate evidence.

## Proposed patch after approval

| File or area | Smallest change |
| --- | --- |
| internal/app or a new imported Android-only host package | Export one JNI symbol compiled under Android/cgo and an explicit proof-of-concept build tag. Call a context-bounded function and return a small result with status, counts and a run identifier. Keep JNI UI-independent and import it from the Android-linked package graph. |
| build/android/app/src/debug or a dedicated test source set | Add a test-only Java class that uses System.loadLibrary and calls the exported native method. Use an Android instrumentation runner that receives application Context and does not launch an Activity. Add the minimal Gradle test dependency/configuration only if required. |
| Go test or proof harness beside the native entry | Use a fresh child directory of the app-private cache supplied by the test. Open modernc SQLite, apply TuneSQLite, open/migrate photobackup, and create one synthetic account, drive, source and asset. A local fake verifies fixture bytes and returns a fixed positive message receipt. |
| Android task invocation | Pass the proof build tag through the Android build path. If the current Taskfile cannot carry that tag, add one isolated test task or use the existing overlay and explicit Go build flags. Confirm the symbol with the NDK's llvm-nm and confirm its absence from a normal release APK. |

The first milestone is a native round trip independent of Wails nativeInit. Then call [CommitScanPage](../../backend/photobackup/engine.go#L384) and [RunNext](../../backend/photobackup/engine.go#L616) with the fixture and fake callback. Reopen the same ledger in a fresh process, rediscover the identical version and confirm it stays complete. Test a canceled fake before send and seed an uploading row for process-restart recovery. Use the existing [engine tests](../../backend/photobackup/engine_test.go) and [run tests](../../backend/photobackup/run_test.go) for status expectations. A separate synthetic core.New trial can follow using an injected fake client **and** a non-network Connect stub, with isolated datadir roots and lock. Injecting TG alone does not suppress core.New's Connect call. [Core initialization](../../backend/core/engine.go#L163).

## Acceptance criteria

1. The instrumentation invocation starts a fresh app process without an Activity launch and leaves MainActivity.onCreate and WailsBridge.initialize uncalled. Record a test-only marker or equivalent instrumentation evidence.
2. The Android ARM64 artifact exports the intended JNI symbol and the JVM calls it without an unresolved symbol or crash. The call returns within a declared timeout and cancellation releases files and database handles.
3. A synthetic page creates exactly one job. The fake uploader sees the expected bytes once, returns a positive receipt, and a reopened ledger preserves completion and deduplicates rediscovery.
4. Cancellation before publication leaves retryable work according to the existing state machine. A previously uploading row is held after restart. Observe both using persisted rows.
5. Tests have no live credentials, original media, real Telegram calls, production DB access or dependency on WebView. Repository build and test reports identify which device/ABI was used.

## Follow-on gates

- Prove cold initialization of the shared owner with a fake client and concurrent UI attachment.
- Exercise Context-only MediaStore paging and staging against explicit synthetic device media, testing denial and revocation between enumeration and open.
- Prove scope and durable publish reconciliation under cancellation and process death before proposing automatic retries.
- Separately review vault policy and authorize any authenticated account integration. Keep WorkManager, Topics, rebranding and new UI outside this proof of concept.

Build the baseline first using [Android readiness](02-android-build-readiness.md). Implementation requires separate approval.
