# arg-luna threat model

## Trust boundaries

The inference gateway is loopback-only by default. Any process on the local machine may be able to connect to loopback, so provider credentials must be treated as spendable secrets. Control-plane/admin routes are disabled unless `ARG_LUNA_ADMIN_TOKEN` is set and a matching `Authorization: Bearer ...` header is supplied.

Cloud Code passthrough, Antigravity settings mutation, plugin installation and service descriptor writes are separate trust boundaries. Cloud Code is opt-in and HTTPS-only; settings/plugin/service writes are dry-run by default and use ownership, symlink, atomic-write and verification checks.

OAuth/OIDC is a library boundary, not a production login flow by itself. Generic code validates PKCE callback state/nonce, RS256 ID-token signatures, issuer, audience, expiry and JWKS provenance. No unrelated credential database is read or exported.

## Protected operations

Configuration writes, reload, local provider discovery, Cloud Code passthrough, Antigravity synchronization, plugin installation and service lifecycle files are control-plane actions. They must not be exposed on the unauthenticated inference surface. Settings/plugin/service mutation requires explicit CLI apply flags or an authenticated admin route where provided.

## Main threats and controls

- SSRF/credential forwarding: validate provider, Cloud Code and JWKS URLs; reject URL userinfo and remote plain HTTP; disable redirects; strip browser/provider credentials from Cloud Code forwarding.
- Public exposure: keep loopback binding; authenticated remote mode is not enabled by default.
- Credential leakage: read API keys from environment, redact errors, never place tokens in URLs or telemetry, and keep persistent credential storage behind a reviewed interface.
- Settings corruption: ownership prefixes, JSONC-safe read, lock files, one-time backup, atomic replacement, symlink refusal, dry-run and post-write verification.
- Streaming resource exhaustion: bounded bodies/channels, cancellation propagation, active-stream accounting, terminal-event de-duplication and bounded frame parsing.
- Retry side effects: do not retry/fallback requests with tools or tool results unless an explicit idempotency contract exists.
- OAuth callback forgery: PKCE S256, state/nonce checks, issuer/audience/time checks, RS256/JWKS allowlist and single-flight refresh.
- Plugin/MCP execution: read-only assets/tools, capability allowlists, request/output bounds and no arbitrary shell execution.

This document describes implemented controls and remaining limitations; it is not a guarantee that every upstream feature is complete. Consult [COMPATIBILITY.md](COMPATIBILITY.md) for current status.
