# TDrive architecture audit

Baseline commit **ae98157108329b9b03a5f8754d3af3b20c21471b**. This is a static audit draft. The repository inventory and 24 chapter drafts are available. The [coverage review](23-audit-coverage.md) identifies remaining source verification and platform evidence.

## Executive summary

TDrive combines a Go domain engine, a Wails/Svelte client and a local CLI daemon with SQLite projections of a Telegram-backed operation log. The same file service supports ordinary documents, multipart uploads and encrypted streams. Existing operation replay, scoped transfer primitives and durable backup receipts are the most reusable pieces for Digital Vault Sync.

Android discovers authorized media through MediaStore. The current backup pipeline uses an Activity and WebView for discovery and staging. The foreground service can extend work already in progress, and the ledger persists through process death. Starting new work without the UI requires a headless native adapter, shared engine ownership, durable send reconciliation and a deliberate vault key policy. Telegram Topics can extend the existing route model after the backup and restore contracts are proven. The immediate priority is verifying a worker can cold-start and restore content safely without duplicating an uncertain send.

## Reading order

For Android feasibility, start with [backup](10-media-backup-engine.md), [Android](11-android-architecture.md), [encryption](13-security-and-encryption.md) and the [roadmap](19-digital-vault-sync-roadmap.md). For restoration, read [filesystem](06-virtual-filesystem.md), [TDX1](07-tdx1-protocol.md), [upload](08-upload-pipeline.md) and [download](09-download-pipeline.md).

## Index

- [00 audit scope](00-audit-scope.md)
- [01 repository map](01-repository-map.md)
- [02 system architecture](02-system-architecture.md)
- [03 technology stack](03-technology-stack.md)
- [04 application lifecycle](04-application-lifecycle.md)
- [05 telegram integration](05-telegram-integration.md)
- [06 virtual filesystem](06-virtual-filesystem.md)
- [07 tdx1 protocol](07-tdx1-protocol.md)
- [08 upload pipeline](08-upload-pipeline.md)
- [09 download pipeline](09-download-pipeline.md)
- [10 media backup engine](10-media-backup-engine.md)
- [11 android architecture](11-android-architecture.md)
- [12 database architecture](12-database-architecture.md)
- [13 security and encryption](13-security-and-encryption.md)
- [14 frontend architecture](14-frontend-architecture.md)
- [15 additional subsystems](15-additional-subsystems.md)
- [16 build and release](16-build-and-release.md)
- [17 testing architecture](17-testing-architecture.md)
- [18 feature gap analysis](18-feature-gap-analysis.md)
- [19 digital vault sync roadmap](19-digital-vault-sync-roadmap.md)
- [20 risk register](20-risk-register.md)
- [21 module dependency map](21-module-dependency-map.md)
- [22 source code index](22-source-code-index.md)
- [23 audit coverage](23-audit-coverage.md)
