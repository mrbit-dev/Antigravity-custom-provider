# Security posture

## Defaults

- Bind to `127.0.0.1`, not `0.0.0.0`.
- Do not log request bodies, authorization headers, API keys, OAuth tokens, or provider response bodies.
- Read provider API keys from environment variables; never store them in JSON config.
- Limit inbound bodies to 32 MiB by default, upstream response bodies to 16 MiB, SSE data to 16 MiB, Kiro frames to 4 MiB, and MCP lines to 2 MiB.
- Verify TLS certificates and use TLS 1.2 or newer.
- Reject remote plain HTTP, URL userinfo, control characters, redirects and invalid Cloud Code/JWKS endpoints.
- Sanitize provider error text before returning it to a client or stream.
- Keep telemetry in memory and operational-only.
- Keep Antigravity, plugin, MCP, service and Cloud Code mutation/exposure behind explicit dry-run, opt-in or admin gates.

## Threats considered

- SSRF through provider/Cloud Code/JWKS base URLs.
- Accidental public exposure of a local gateway or admin route.
- Credential leakage through logs, errors, URLs, settings, plugin files and telemetry.
- Oversized or malformed JSON, SSE, AWS event-stream and MCP payloads.
- Retry/fallback duplication of provider-side effects; tool-bearing requests are not replayed across stream candidates.
- Malformed upstream responses, stream commitment, client cancellation and active-stream capacity leaks.
- OAuth callback forgery, issuer/audience/nonce/expiry failures, JWKS key confusion and refresh-token rotation races.
- Concurrent configuration/settings/service writes and symlink attacks.
- Plugin path traversal, symlink overwrite, arbitrary shell execution and MCP tool expansion.

## Explicitly partial or gated

- Provider-specific ChatGPT/Codex/SIWC/Kiro browser authentication and OS-protected persistent token stores are not enabled by generic config.
- Antigravity sync writes are explicit `--apply`; JSONC comments are read but canonical JSON output may reformat them.
- Cloud Code proxy is opt-in and admin-gated; native gRPC/HTTP2/role injection is not claimed.
- Studio, MCP, plugin, and service surfaces are read-only/dry-run by default; actual OS service registration and control-plane mutation require additional review.
- Release signatures, SBOM, remote pinned installers and CI provenance remain release-gated.
