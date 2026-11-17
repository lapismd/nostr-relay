# Non-NIP protocols and Lapis extensions

These interfaces are intentionally kept outside the NIP inventory. A NIP-11
identifier is never assigned to them, and accepting their events does not make
them Nostr standards.

| Interface | Purpose and authority | Lapis support | Compatibility boundary |
| --- | --- | --- | --- |
| [Blossom BUDs](../buds/index.md) | Content-addressed media upload and retrieval, authorized by signed Nostr events | Mixed; see the per-BUD inventory | Resource hashes, sizes, publisher signatures, and registry policy remain authoritative; a successful upload is not plugin approval. |
| Buzz-compatible HTTP bridge | Authenticated query, count, event publication, and presence projection over HTTP | Relay implemented; Community primarily uses WebSocket transport | NIP-98 authenticates calls, while route shapes and response bodies are application contracts. |
| Lapis plugin registry events | Signed release manifests, publisher authorization, curator decisions, and deterministic registry heads | Relay implemented | These are application schemas carried by NIP-29 events. Relay membership does not establish catalog authority. |

Implementation details are linked from [Relay surfaces](../relay/surfaces.md)
and [Plugin registry policy](../protocol/plugin-registry.md).
Re-audit this page whenever an extension is advertised through NIP-11 or is
submitted to an upstream standards process.
