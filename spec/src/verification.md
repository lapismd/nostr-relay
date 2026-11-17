# Verification

Validation starts with the narrowest test for the changed behavior and expands
in proportion to the affected boundary.

| Area | Evidence |
| --- | --- |
| NIP-94 file metadata | `TestNIP94AdvertisementAndValidation` covers numeric NIP-11 advertisement and strict core kind `1063` URL, MIME, digest, size and dimension validation; `TestInstanceAppliesNIP94Validation` proves the authenticated write path enforces it. |
| Blossom upload, retrieval and mirroring | Focused adapter tests cover exact and zero-byte upload plus preflight, duplicate/new status, GET/HEAD cache, range and descriptor-header parity, and strict mirror JSON, upstream status and size bounds, signed digest matching, durable storage callbacks and BUD-08 output. |
| Blossom media optimization | Focused tests cover bounded 2,048-pixel resizing, JPEG EXIF orientation, JPEG quality output, transparent/lossless PNG output, static WebP decoding, metadata-stripping re-encoding and NIP-94 original-hash attribution. |
| Asset lifecycle | `TestProfileReferencesProtectOwnedAssetsAndRecordHistory` covers authoritative current-profile replacement, stale-event rejection, non-owner anti-pinning, pre-storage deletion blocking, removal and cursor history; `TestProfileReferenceBackfillIsIdempotent` covers recoverable startup projection. Registry tests cover active manifest, artifact and artwork retention, cleared and deleted-head reconciliation, foreign-owner anti-pinning, strict manifest JSON, idempotent reconstruction, and startup clearing of invalid persisted active evidence. |
| Keytr storage | `TestKeytrStoragePolicy` and `TestKeytrRecordValidation` cover opt-in bootstrap, closed-relay denial, unchanged ordinary-write authentication, and malformed or forged records. |
| Specification | `just spec-check` builds the linked mdBook and validates local Markdown targets. The shared `lapis-relay-ci` image pins mdBook 0.5.4 with Go 1.27.4; `just ci` and GitHub Actions run `go test ./internal/specdocs`, `go test ./internal/architecture`, and the manifest `--check` scripts, then rebuild the book inside that image. |
| GitHub Actions | `.github/workflows/ci.yml` and `just ci` run the same scripts. Both `verify` jobs check out full history (`fetch-depth: 0`) because the architecture manifest check reads the pinned upstream commit. `scripts/ci-images.sh` builds `lapis-relay-ci:local` from `docker/Dockerfile.ci`. Verify runs inside that toolchain image through `scripts/ci-in-image.sh`; integration and the candidate `relay` image plus Trivy stay on the host Docker daemon. `.github/workflows/publish-image.yml` runs `scripts/ci.sh` on trusted `main` pushes, `v*.*.*` tags, and dispatch, then publishes attested `linux/amd64` and `linux/arm64` `ghcr.io/<owner>/lapis-relay` images and fails until the digest is anonymously readable. Run `just ci-images` and `just ci` locally before pushing workflow or integration changes. |
| Go unit and package behavior | Focused package tests, followed by `go test ./...`. |
| Architecture budgets and boundaries | `go test ./internal/architecture` enforces counted-line budgets over Lapis-authored sources, the package layer matrix, import-cycle freedom, and provider SDK containment. `scripts/update-architecture-baseline.sh --check` proves the upstream exclusion manifest still matches the pinned commit, which is why both CI jobs check out full history. Budgets may only shrink; see [Architecture budgets](maintenance/architecture-budgets.md). |
| Authentication and custody | Focused auth tests cover provider identity binding, safe allowlisted OAuth returns, exact credentialed browser CORS, WebAuthn RP-ID/origin compatibility and origin-aware capabilities, body-bound one-time NIP-98 login, opaque session storage across sibling origins, the Community event allowlist and tag/URL/time policy, managed and NIP-46 signing, NIP-44 operations, passkey user verification, encrypted custody export, restartable migration-pending transfer, same-pubkey proof, managed-key deletion, sanitized audit records, localhost-only fake-provider configuration, and authenticated NIP-17 gift-wrap delivery. |
| Presence | Focused presence tests cover connection presence and the websocket-only rejection used by the HTTP bridge. |
| Deployment topology | Compose configuration rendering and a local `relay` image build. |

Documentation-only changes do not alter a runtime contract, but must still run
`just spec-check` and the full Go suite. Tagged integrations and image builds
are required when their runtime, fixture, Compose, or documented executable
contract changes.

No validation command may print relay signing keys, database passwords,
provider credentials, service tokens, webhook secrets, or production
hostnames. Image publication is the GitHub Actions publish workflow after
those same gates. Deploying a running service remains an explicit manual
gate.
