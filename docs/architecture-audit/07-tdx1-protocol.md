# TDX1 metadata protocol

[OpType](../../backend/projection/types.go#L19), [Parse](../../backend/projection/wire.go#L30) and [Format](../../backend/projection/wire.go#L334) define the caption/control grammar. TDX1 is the first line, pipe-delimited with t selecting an operation. Names, hints and selected other text fields are URL query-escaped. Empty p denotes root, d: denotes a folder and f: denotes a file. Telegram message IDs provide content and ordering context outside the header. u groups parts of one logical upload. pix is zero-based, pc is positive, sz is stored bytes and psz is plaintext bytes when supplied. ts is a bounded Unix-second timestamp. enc=1 marks encryption, with ev selecting the encryption version. The part-only rend extension carries optional derivative metadata.

Synthetic headers illustrate parser shape. The encfg bytes are placeholders and cannot unlock a vault. Writable examples presume existing referenced state when required.

```text
TDX1|t=f|p=|n=Example.bin|sz=32
TDX1|t=meta|obj=f:40|p=d:sample|n=Example.bin|sz=32
TDX1|t=mkdir|obj=d:sample|p=|n=Example
TDX1|t=rename|obj=f:40|n=Renamed.bin
TDX1|t=move|obj=f:40|p=d:sample
TDX1|t=rmdir|obj=d:sample
TDX1|t=tomb|obj=f:40
TDX1|t=part|u=13b963a3-4b33-4796-b112-97529febaa20|pix=0|sz=32
TDX1|t=manifest|u=13b963a3-4b33-4796-b112-97529febaa20|p=|n=Large.bin|pc=2|sz=64
TDX1|t=encfg|salt=AA|kdf={}|wrap=AA|check=AA|cv=2|hint=Example
TDX1|t=fcommit|v=1|oid=example-1|p=|n=Example.bin|cmid=40|sz=32
TDX1|t=dcommit|v=1|oid=example-2|obj=d:sample|p=|n=Example
TDX1|t=freplace|v=1|oid=example-3|obj=f:40|rev=1|cmid=41|retain=1800000000|sz=32
TDX1|t=relocate|v=1|oid=example-4|obj=f:40|rev=1|p=d:sample|n=Moved.bin
TDX1|t=trash|v=1|oid=example-5|obj=f:40|rev=1|del=1790000000|purge=1800000000
TDX1|t=harddel|v=1|oid=example-6|obj=f:40|rev=1
TDX1|t=untrash|v=1|oid=example-7|obj=f:40|rev=2|p=|n=Restored.bin
```

Writable records require v=1 and a nonempty oid. rev and drev supply expected revisions. Relocation can include ow, dst, drev, del and purge for overwrite behavior. Content references can use cmid or u/pc and may have a hash. Wire parsing is distinct from stateful validation in [writable_apply.go](../../backend/projection/writable_apply.go). Parse ignores unknown fields, while an unknown version or type yields an error. Repeated keys resolve to the last parsed value. u is checked for presence at the wire stage.

```mermaid
flowchart LR
  Telegram --> History["History or differences"]
  History --> Parse["Caption and message classification"]
  Parse --> Log["Replay log and tamper/rejection records"]
  Log --> Project["Apply scoped operation"]
  Project --> State["Namespace and content index"]
  Project --> Cursor["Durable sync progress"]
```

[sync/parse.go](../../backend/sync/parse.go), [replay log](../../backend/projection/log.go), [ProjectFromOp](../../backend/projection/apply.go) and [multipart](../../backend/projection/multipart.go) govern admission and replay. [ParseHistoryPageWithOptions](../../backend/sync/parse.go#L39) skips malformed TDX1-looking headers instead of adopting them as ordinary media. With personal-drive adoption enabled, other media can synthesize a root file operation. Missing size and time for file/meta records can be supplied by Telegram media size and message date. [SortAscending](../../backend/sync/parse.go#L103) sorts parsed history by message ID before replay. Same channel/message identity supports duplicate detection. A changed replayed header can be detected by its stored SHA-256, which is a local comparison and does not authenticate Telegram history. Missing parts prevent complete restoration. A manifest links ordered parts but cannot recreate a missing attachment. Stateful conflicts and out-of-order arrivals must be evaluated with authoritative replay, especially when legacy and writable records coexist. See [rebuild](../../backend/projection/rebuild.go) and [sync reconciliation tests](../../backend/sync/reconcile_test.go).
