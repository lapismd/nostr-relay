# Deployment and local testing

This is the operator runbook for the lean NIP-29 relay. The local stack is
PostgreSQL and the relay. Only the relay publishes a host port.

## Prepare the base deployment

Create an ignored `.env` from `.env.example` and replace the relay secret and
owner pubkey. Then start the stack:

```sh
docker compose up --build
```

A clean boot creates infrastructure and relay-owned state only. Application
data is published later as signed Nostr events.

## Public container image

Trusted pushes to `main`, semantic version tags `v*.*.*`, and explicitly
dispatched builds publish `ghcr.io/<repository-owner>/lapis-relay` for
`linux/amd64` and `linux/arm64`. Publication is gated on the same formatting,
unit, specification, patch-queue, tagged Docker integration, candidate image,
and Trivy high/critical checks as CI. The image is the Dockerfile `relay`
target, carries an OCI source link to this repository, and is published by
digest with BuildKit SBOM/provenance plus GitHub build provenance.

The default branch produces `edge`; every build produces
`sha-<40-character-commit>`; version tags additionally produce
`<major>.<minor>.<patch>`, `<major>.<minor>`, and `latest`. Pin production
Compose or orchestrator references to a digest.

The publish job grants package, attestation, artifact-metadata, and OIDC
write scopes only after verify succeeds. External Actions, the QEMU helper
image, and the BuildKit daemon image are pinned immutably. The final step
drops registry credentials and verifies the digest can be resolved
anonymously. GitHub keeps package visibility separate from repository
visibility, so an administrator must make the `lapis-relay` package public
after its first push; the anonymous-read gate fails until that is done.

Deploying a running service remains a manual operator gate after selecting a
published digest.

## Enable application authentication

Application auth is independent of relay NIP-42 enforcement and is disabled by
default. Create a 32-byte master wrapping key, encode it as hexadecimal or
base64, and place it in a deployment secret file. Keep that file outside the
repository and back it up separately from PostgreSQL. Losing it makes managed
Nostr keys, passkeys, provider tokens, and NIP-46 client keys unrecoverable.

Add the base overlay plus either or both provider overlays:

```sh
docker compose -f docker-compose.yml \
  -f docker-compose.auth.yml \
  -f docker-compose.auth-github.yml \
  -f docker-compose.auth-google.yml \
  config --quiet
```

Set `LAPIS_AUTH_PUBLIC_URL` to the relay's browser-facing HTTPS origin. Set
`LAPIS_AUTH_ALLOWED_BROWSER_ORIGINS` to a TOML array of exact browser HTTPS
origins, for example `'["https://community.example"]'`. Production deployments
that support the native Lapis Notes desktop app must also allow the configured
desktop renderer origin. If the renderer is served from a dynamic loopback
port, use the bounded loopback wildcard, for example
`'["https://community.example","http://127.0.0.1:*"]'`. Set
`LAPIS_AUTH_WEBAUTHN_RP_ID` to the application host or a shared parent domain
and `LAPIS_AUTH_WEBAUTHN_ORIGINS` to the exact origins that may create or
assert passkeys. Do not put loopback wildcards in WebAuthn origins. Local
sibling development uses `community.localhost` and
`'["http://community.localhost:5173"]'`. Register these provider callbacks:

```text
https://<relay>/api/auth/callback/github
https://<relay>/api/auth/callback/google
```

The GitHub client is an OAuth login client. Enable expiring user access tokens
so the relay receives refresh tokens. The Google client is a web OIDC client
with the relay callback in its authorized redirect URI list.

Mount the master key through `docker-compose.auth.yml`. Mount provider secrets
through their corresponding overlays.

The endpoint and transfer contract are documented in [Application
authentication and signing](../auth.md).

## Local image build

```sh
docker build --target relay --tag lapis-relay:local .
```

## Operational checks

- `docker compose ps` shows PostgreSQL and the relay healthy.
- `GET /health` returns success and `GET /` returns the NIP-11 document.
- Logs and support bundles do not include relay secrets, database passwords,
  provider credentials, or auth master keys.
