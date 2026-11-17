# Architecture

A Lapis Relay process can serve multiple virtual relays. Each file in the
configured `CONFIG` directory defines a hostname, immutable PostgreSQL schema,
relay signing key, NIP-11 metadata, policy, groups, management methods, Blossom
support, and static roles for one virtual relay.

```text
Nostr and Buzz clients
        |
WebSocket + HTTP
        |
Lapis Relay (identity, validation, NIP-29 policy)
        |
PostgreSQL event store
```

## Ownership boundaries

- `internal/khatru` is the upstream-derived generic relay transport and is not
  the home for Lapis-specific policy.
- Zooid owns persistence, virtual-relay configuration, NIP-29 authorization,
  operational migrations, and HTTP orchestration.
- `internal/buzzcompat` adapts Buzz HTTP and Blossom spellings to the normal
  validation, storage, and policy pipeline.
- `internal/auth` owns human sessions, passkeys, GitHub and Google login, and
  user NIP-46 signing. Provider SDK types stay inside that package.
- `internal/presence` and `modules/buzzagents/presence` own connection presence.
  `modules/buzzagents/protocol` keeps the presence and membership-notification
  kinds the relay still emits.

These boundaries are machine-checked. `internal/architecture` ranks every
package as a layer and fails on an import that points horizontally or upward, on
an import cycle, and on a provider SDK imported outside its adapter. The
allowlist in `internal/architecture/allowlist.json` is empty and may only
shrink. See [Architecture budgets](maintenance/architecture-budgets.md).

PostgreSQL stores signed events and durable operational state, including
application-auth, presence, Blossom, and plugin-registry rows. Ordinary Nostr
events, including historical repository kinds, stay stored under normal relay
policy. The relay does not host Git, run forge workers, or manage agent
bunkers.

See [Relay surfaces](relay/surfaces.md), [NIP-29 groups and
policy](relay/groups-and-policy.md), and [Plugin registry
policy](protocol/plugin-registry.md) for the complete contracts.
