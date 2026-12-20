# Digital Vault Sync roadmap

All stages are proposals.

1. Establish fixtures for original-byte restore, missing parts, lost send receipts and Android process death. Freeze compatibility expectations for current TDX1 and TDE1.
2. Extract an Activity-independent backup host with native MediaStore enumeration and materialization. Keep a single account/session/database owner shared by the UI and scheduler. Make each run bounded and cancellation-aware.
3. Make durable send identity and receipt reconciliation robust enough to automate interrupted-job recovery. Test a worker and UI racing for the same asset. Keep existing uncertain work visible to the user until reconciliation is decisive.
4. Add opt-in key policy with explicit device-unlock or background-capable protection and revocation. Introduce scheduler integration and daily/hourly, Wi-Fi and charging controls after cold-start execution is proven.
5. Ship restoration improvements incrementally. Add versioned optional metadata, trusted digest coverage and a standalone recovery tool using synthetic compatibility fixtures.
6. Trial Topics in a separate opt-in storage route after replay, peer permission and deletion behavior is specified.

| Storage direction | Reuse benefit | Cost |
| --- | --- | --- |
| Extend the current namespace with optional topic routing | Reuses TDX1 identities, projections, folder trees, transfer policy and existing restore paths | Introduces topic routing in the transport and consistency rules for cross-topic operations |
| Independent Topics storage adapter | Natural Telegram forum browsing and a clean new namespace contract | Must rebuild indexing, concurrency, multipart, migration and recovery semantics or provide bridges between both stores |

Recommend the shared namespace path for Digital Vault Sync. Topics can remain an optional transport/view dimension. Use a separate adapter only if independently managed Telegram topics must define the authoritative namespace.
