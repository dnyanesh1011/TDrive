# Risk register

| Priority | Risk | Architectural response | Evidence needed |
| --- | --- | --- | --- |
| Critical | Uncertain Telegram commit duplicates an original or cleanup deletes a referenced part | Reconcile stable identities and persist the outcome before retry or cleanup | Kill or lose receipts at each publish edge with synthetic fixtures |
| Critical | Worker opens a second owner on the same database/session | Single owner arbitration independent of Activity lifecycle | Concurrent cold worker and GUI launch, account switch, logout |
| High | Unattended decryption protection weakens vault security | Explicit device-bound policy, scoped key leases and revocation | Key policy threat review and hardware tests before/after reboot and enrollment change |
| High | Incomplete media permission silently reduces backup coverage | Surface scope and permission status with remediation | Full, limited, revoked and changed media grants on API-specific devices |
| High | Android timing assumptions become product guarantees | Use observable state with platform scheduling and cancellation bounds | Doze, power loss, reboot, force-stop and representative OEM coverage |
| High | Metadata or part loss prevents restoration | Versioned reconstruction instructions, authenticated digests and missing-part diagnostics | Clean-machine restore with modified and missing documents |
| High | Existing clients interpret new topic/file records incorrectly | Additive compatible records or explicit isolated route | Legacy reader/replay and generated binding checks |
| Medium | Plaintext staging persists after interruption | Restrict staging ownership, budget, reconciliation and cleanup | Disk-full and crash testing across Android API levels |
| Medium | Payload or metadata exposure via logs or capabilities | Audit logging and capability lifecycle by data class | Synthetic secret redaction and capability invalidation tests |

See [backup](10-media-backup-engine.md), [security](13-security-and-encryption.md) and [feature gaps](18-feature-gap-analysis.md) for source evidence.
