# Relay surfaces

## Nostr transport

The root HTTP endpoint upgrades ordinary Nostr WebSocket connections and
supports authenticated `REQ`, `EVENT`, and related standard relay messages.
All reads and writes pass through the same virtual-relay and NIP-29 policy
hooks, regardless of transport.

## Buzz-compatible HTTP

The compatibility adapter exposes:

| Route | Purpose |
| --- | --- |
| `POST /query` | Query one or more Nostr filters; exact presence requests synthesize current relay-signed `20001` projections. |
| `POST /events` | Submit a signed durable event through the normal validation and storage path. |
| `POST /count` | Count unique events matching one or more filters. |
| `GET /info` | Return the same NIP-11 document as `GET /` with the Nostr JSON accept header. |
| `GET\|HEAD /media/{sha256_ext}` | Read a Blossom object through Buzz's media alias. |
| `PUT /media/upload` | Internal alias for the standard `PUT /upload` Blossom handler. |

The POST routes require a fresh NIP-98 authorization event whose URL, method,
and payload tags match the request. An authorization is accepted only inside
the configured short time window and cannot be replayed in the same process.

Kinds `20001` and `20002` require WebSocket connection semantics and are
rejected by `POST /events`. Kind `40902` is a query selector for the
relay-generated presence projection and cannot be published by a client.
Presence projection is used only when every `/query` filter has exactly one
kind (`20001` or `40902`), at least one author, and no `before_id`; mixed or
ordinary filters use durable storage normally.
Buzz Blossom tokens use unpadded Base64URL and authority-scoped BUD-11
`server` tags; the adapter verifies them before delegating to Blossom policy.

## Human authentication

`/api/auth/` serves sessions, passkeys, GitHub and Google login, and the user
NIP-46 signer bridge. That bridge is not an agent bunker.

## Service endpoints

`GET /metrics` exposes Prometheus metrics. An optional `PPROF_ADDR` opens a
separate profiling listener; it must bind to localhost or another private
interface and must never be exposed publicly.
