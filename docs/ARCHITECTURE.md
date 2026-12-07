# arg-luna architecture

## Scope

arg-luna is an independent local gateway. It accepts Gemini-compatible, OpenAI Chat/Responses, and Anthropic Messages request surfaces, normalizes them into `internal/protocol.ChatRequest`, routes to configured provider adapters, and translates responses back to the requested wire format. A configured Kiro event-stream adapter uses the same canonical event model.

The implementation is clean-room/original and local-first. It does not scrape unrelated credential databases, bypass provider entitlement controls, or copy upstream source/assets.

## Request path

1. `internal/server` validates method, path, request size, JSON shape, request ID, and admin authentication where required.
2. `internal/protocol` converts Gemini/OpenAI/Anthropic/Responses input to the canonical request model and parses bounded SSE/AWS event frames.
3. `internal/router` resolves aliases, checks provider circuit state, applies conservative retry/fallback policy, and holds concurrency capacity through stream EOF/close.
4. `internal/provider` constructs bounded upstream requests, applies environment-sourced credentials, and translates unary/streaming provider events.
5. The response is normalized and translated to Gemini, OpenAI Chat/Responses, or Anthropic wire format.
6. `internal/telemetry` records operational metadata only; prompt and credential bodies are not persisted.

## Integration surfaces

- `internal/cloudcode` is an opt-in HTTPS proxy. Catalog responses are fetched upstream first, native fields are retained, and `arg-luna/` models are injected. Authorization, Cookie, and API-key headers are stripped.
- `internal/antigravity` supports dry-run-first settings sync, ownership filtering, JSONC read, lock, atomic write, backup and verification. It refuses symlink targets.
- `internal/auth` provides PKCE, callback state/nonce checks, bounded token exchange, OIDC RS256/JWKS verification, mutex-safe memory storage and refresh single-flight. Provider-specific identity clients and OS keychains remain partial.
- `internal/mcp`, `internal/plugin`, and `internal/service` are read-only/default-off or dry-run-first control surfaces with bounds and ownership checks; service registration and unregistration are explicit `--apply` operations.

## Security boundaries

The default listener is loopback-only (`127.0.0.1:24180`). Provider and Cloud Code URLs are validated before use; redirects are disabled on provider HTTP clients; remote plain HTTP is rejected. Admin routes are disabled unless `ARG_LUNA_ADMIN_TOKEN` is set and a constant-time bearer check succeeds. Secrets are read from environment variables or explicit auth interfaces and are not serialized into config or telemetry.

## Partial compatibility

Native Cloud Code gRPC/HTTP2 role injection, provider-specific OAuth/browser flows, non-Windows OS-protected credential persistence, desktop certificate trust lifecycle, full Studio sidecar, trusted release-key distribution/attestation, and complete tool/reasoning/replay fidelity are intentionally partial. JSONC-preserving writes, Windows DPAPI, service registration adapters, and Ed25519/SBOM primitives are implemented but remain platform/release-policy gated. See [COMPATIBILITY.md](COMPATIBILITY.md).
