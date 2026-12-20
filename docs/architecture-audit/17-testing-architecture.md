# Testing architecture

[TESTING.md](../../TESTING.md) and [CI](../../.github/workflows/ci.yml) distinguish Go unit tests, real SQLite persistence tests, browser integration, generated-binding drift and platform compilation. Review fixtures at the boundary where failure occurs.

| Contract | Representative test evidence |
| --- | --- |
| Backup ledger transitions, receipts and claim cost | [engine_test](../../backend/photobackup/engine_test.go), [run_test](../../backend/photobackup/run_test.go), [receipts_test](../../backend/photobackup/receipts_test.go), [claim benchmark](../../backend/photobackup/claim_benchmark_test.go) |
| Backup activation, native handoff and pause | [frontend controller tests](../../frontend/src/modules/photo-backup/controller.test.ts), [background tests](../../internal/app/photo_backup_background_test.go), [browser contract](../../frontend/e2e/photo-backup.spec.ts) |
| Replay and single-connection safety | [sync test](../../backend/sync/sync_test.go), [connection hold](../../backend/sync/connection_hold_test.go), [migration tests](../../backend/projection/migration_test.go) |
| Transfer failure and durability | [upload retry](../../backend/services/file/upload_retry_test.go), [download publish](../../backend/services/file/download_publish_test.go), [mount coordinator](../../backend/mountwrite/coordinator_test.go) |
| Platform-local key policy | Android Java unit tests under [app/src/test](../../build/android/app/src/test), [Go biometric service tests](../../backend/services/encryption/biometric_test.go) |
| Vault and random access | [stream](../../backend/crypto/stream_test.go), [vault](../../backend/crypto/vault_test.go), [random access](../../backend/crypto/random_access_test.go) |

Fake Telegram tests distinguish remote acceptance with a lost receipt from pre-send failure. Browser tests can prove the frontend-to-mock contract, while native permission, process death, reboot, hardware key availability and actual MTProto behavior require other evidence. No tests or benchmarks were executed.
