# Upstream provenance

Lapis Relay is maintained from:

- Repository: `https://github.com/unicitynetwork/unicity-relay.git`
- Imported commit: `6c89860dbb1fd2d5cb628cf3978c78cb2dbb7999`
- Imported on: 2026-09-01
- License: MIT, retained in `LICENSE`

The full upstream Git history is retained. The upstream source still uses the
historical `zooid` Go module and package names; Lapis-specific naming is kept at
the repository, executable, image, configuration, and documentation boundary
so upstream updates remain reviewable.

Lapis's Buzz HTTP transport is isolated in `internal/buzzcompat` and connected
through `zooid/buzz_compat.go`. The upstream-derived `zooid/instance.go` should
retain only the adapter registration and calls to the shared authenticated
pubkey accessor. During an upstream update, preserve that narrow seam and avoid
moving Buzz route behavior into the core relay handlers.

The remaining Buzz module is pinned to `block/buzz` commit
`cec5c8fd9280d30f56effac701e1e19d5cfe6fea` in
`modules/buzzagents/UPSTREAM_VERSION`. It keeps presence and the membership
notification kinds the relay still emits. `scripts/update-buzz-agent-upstream.sh`
verifies the downloaded archive against that pin and runs the module tests.
Do not copy ACP runtime, model, context, or tool-execution code into the relay.

The local patch map is:

- `internal/buzzcompat`: Buzz HTTP and Blossom spellings. It contains no Git
  or agent-bunker routes.
- `internal/auth`: accounts and sessions, GitHub and Google login, Nostr login,
  encrypted managed keys, passkeys, user NIP-46 connections, and custody
  transfer. Provider SDK types stay in this package.
- `internal/presence` and `modules/buzzagents/presence`: connection presence.
- `zooid/instance.go`: relay composition, NIP-29 policy, and callback wiring.
- migrations `016`-`019`: accounts and signer bindings, login/session/provider
  state, GitHub login credentials, encrypted passkeys, and custody transfer.
- migration `027`: drops the retired forge, replica, project-task, and
  managed-agent tables. Historical migrations stay in place.
- `Dockerfile` and `docker-compose.yml`: the relay image and a private
  PostgreSQL dependency. Only the relay publishes a host port.

The Buzz HTTP checklist lives in `spec/src/compatibility/buzz-desktop.md`.
During an upstream update, keep NIP-29 authorization in Zooid and HTTP route
registration in `internal/buzzcompat`. Never move Lapis behavior under
`internal/khatru`.

When updating, fetch the upstream remote with Jujutsu, review the complete
upstream range, rebase or merge it into a dedicated update change, and rerun
the unit, integration, and container acceptance lanes before committing.

An upstream refresh that moves the imported commit must also regenerate the
architecture gate's exclusion manifest, because the set of inherited `.go`
paths changes with it. Run `./scripts/update-architecture-baseline.sh --update`
and review the diff: `internal/architecture/upstream-paths.txt` follows the new
pin, and `internal/architecture/baseline.json` may only lower or remove a
budget. `--check` fails on drift, and both CI `verify` jobs check out full
history so the pin stays readable. See
`spec/src/maintenance/architecture-budgets.md`.
