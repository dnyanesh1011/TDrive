# Virtual filesystem

The namespace is a projection over Telegram documents and control messages. Folder IDs and parent relationships give paths their hierarchy. Names are attributes that can change independently of content. The current writable namespace records dirents, file revisions and operation identities. Legacy files/folders and multipart tables coexist with it. See [schema](../../backend/projection/schema.go#L89), [namespace](../../backend/projection/namespace.go), [namespace reads](../../backend/projection/namespace_read.go) and [path helpers](../../backend/core/paths.go).

| Operation | Owning path |
| --- | --- |
| Read/list/search | [read service](../../backend/services/read), [projection reads](../../backend/projection/read.go) |
| Folder creation and hierarchy changes | [folder service](../../backend/services/folder), [projection apply](../../backend/projection/apply.go) |
| File rename/move/trash | [file mutations](../../backend/services/file/mutations.go), [writable operation application](../../backend/projection/namespace.go) |
| Copy | [shared copy](../../backend/services/file/shared_copy.go), [source copy journal](../../backend/services/file/source_copy_journal.go) |
| Mounted deletion | [durable mount journal](../../backend/mountwrite/journal.go), [hard-delete intents](../../backend/projection/hard_delete_intent.go) |
| Remote state | [Engine.EmitAndProjectContext](../../backend/core/engine.go#L448), [sync ingestion](../../backend/sync/sync.go) |

The live sibling unique index scopes name collisions to a channel and parent. Writable mutations can carry expected revisions. Account policy and peer access remain separate from namespace identity. Raw attachments have a separate projection path in [raw_attachment.go](../../backend/projection/raw_attachment.go). Personal-drive vault policy must remain bound to the personal drive.

Topics already have read-side implementation in [channelsource.ListSourceTopics and PageSourceByTopicScoped](../../backend/channelsource/topics.go#L63) and [Gotd.GetForumHistory](../../backend/tgclient/gotd_forum.go#L160). Adding topic-backed writes requires explicit routing and semantics for cross-topic moves, replay and part membership. A namespace replacement is avoidable if topic IDs remain an optional routing or browse dimension and identity stays stable.
