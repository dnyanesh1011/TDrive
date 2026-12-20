# Telegram integration

The client is **gotd/td v0.145.1**. [auth.ConnectWithOptions](../../backend/auth/auth.go#L118) constructs the raw client from locally persisted API ID/hash and session storage. [tgclient.Gotd](../../backend/tgclient/gotd.go) adapts the raw API to the [application client interface](../../backend/tgclient/client.go). The GUI and daemon have different entry points to authentication.

```mermaid
sequenceDiagram
  participant U as Auth UI
  participant A as App auth service
  participant G as gotd client
  participant T as Telegram
  U->>A: Save API settings and submit phone
  A->>G: Connect and StartLogin
  G->>T: Request login code
  U->>A: Submit code
  G->>T: Sign in
  opt Password required
    U->>A: Submit 2FA password
    G->>T: Password authentication
  end
  G-->>A: Authenticated session
  A-->>U: Account and drive selection
```

| Functionality | Evidence |
| --- | --- |
| UI flow, storage and login checks | [auth controller](../../frontend/src/modules/auth.ts), [auth service](../../backend/services/auth/service.go), [SaveImpCredentials, ConnectWithOptions, CheckLogin](../../backend/auth/auth.go#L79) |
| OTP and 2FA | [StartLogin and signInWithPassword](../../backend/auth/auth.go#L169) |
| Session persistence and private file handling | [session storage](../../backend/auth/session_storage.go), [private-file helpers](../../backend/auth/private_file.go) |
| Personal drive discovery and creation | [personal drive transport](../../backend/tgclient/personal_drive.go), [group helpers](../../backend/auth/group.go) |
| Peer resolution and message operations | [Engine.ChannelPeer](../../backend/core/engine.go#L406), [Gotd](../../backend/tgclient/gotd.go), [invites](../../backend/tgclient/invite.go) |
| Upload and download | [media RPC adapter](../../backend/tgclient/gotd_media.go), [download](../../backend/tgclient/download.go), [range reads](../../backend/tgclient/gotd_range.go) |
| Retry and throttling boundaries | [FloodWait](../../backend/tgclient/floodwait_retry.go), [transient errors](../../backend/tgclient/transient.go), [write coordinator](../../backend/tgclient/write_coordinator.go), [getFile limiter](../../backend/tgclient/getfile_limiter.go) |
| Updates and replay | [live coordinator](../../backend/livesync/coordinator.go), [sync](../../backend/sync/sync.go), [channel differences](../../backend/sync/difference.go) |

A Telegram write timeout is ambiguous. Retrying the same logical send requires its stable send identity. Replay uses channel-scoped message IDs and durable progress. See [wire and replay](07-tdx1-protocol.md).
