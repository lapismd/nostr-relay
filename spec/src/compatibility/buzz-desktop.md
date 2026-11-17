# Buzz HTTP compatibility

The lean relay keeps the Buzz-compatible HTTP bridge:

| Endpoint | Behavior |
| --- | --- |
| `POST /events` | Publishes a signed event through the same validation and policy path as WebSocket `EVENT`. |
| `POST /query` | Queries ordinary event filters and supports Buzz's `before_id` pagination tie-breaker. Exact presence requests synthesize current relay-signed `20001` projections. |
| `POST /count` | Counts unique events matching one or more filters. |
| `GET /info` | Returns the same NIP-11 document as `GET /` with the Nostr JSON accept header. |
| `GET\|HEAD /media/{sha256_ext}` | Reads a Blossom object through Buzz's media alias. |
| `PUT /media/upload` | Internal alias for the standard `PUT /upload` Blossom handler. |

The POST routes require a fresh NIP-98 authorization event. Kinds `20001` and
`20002` are rejected on `POST /events` because they require a live WebSocket.
The relay does not host Git, repository browsing, pull-request diffs, or a
managed-agent bunker.

## Refresh procedure

When the Buzz HTTP client changes, re-check these routes against the current
Buzz client, then run `go test ./internal/buzzcompat ./zooid` and
`go test ./...`.
