# arg-luna runtime parity milestone

## Delivered foundation

- Independent Go module and project identity `arg-luna`.
- Loopback-first Gemini, OpenAI Chat, Anthropic Messages and OpenAI Responses gateway routes.
- Gemini, OpenAI Chat, Anthropic and Responses SSE adapters with bounded parsing, flush, terminal de-duplication, incomplete-stream errors, thinking deltas and cancellation.
- Canonical text/media/tool/usage/thinking/provider-error protocol model.
- Alias routing, fallback/replay policy, breaker, RPM and active-stream concurrency accounting.
- Provider URL validation, body bounds, redirect rejection, TLS minimum and sanitized errors.
- Authenticated admin gate with redacted accounts, stats, activity, plugin status and bounded MCP HTTP endpoints.
- Cloud Code opt-in HTTPS proxy/catalog merge with credential stripping.
- Antigravity dry-run/apply/remove sync with ownership filtering, comment-preserving JSONC replacement, lock, atomic write, backup and verification.
- Generic PKCE/OIDC/JWKS foundations, redacted account metadata, refresh classification/generation/single-flight, and AES-GCM encrypted file storage.
- Explicit Kiro event-stream adapter with AWS CRC validation.
- Read-only bounded MCP stdio/HTTP bridge and safe hashed plugin installer/status.
- Cross-platform service descriptors, safe descriptor lifecycle/status and restart-required config reload semantics.
- Deterministic release manifest/checksum generation, local verification, provenance/SBOM metadata and Ed25519 manifest signing/verification primitives.
- Windows DPAPI platform token storage plus encrypted-file storage fallback; platform stores fail closed where native support is unavailable.
- Cross-platform service registration/unregistration command adapters, explicit `--apply` gating and ownership-safe lifecycle.
- Local unit/contract/fake-server fixtures for delivered trust boundaries.

## Still partial by design

- Provider-specific ChatGPT/Codex/SIWC/Kiro browser/IDE authentication and entitlement contracts.
- macOS Keychain/Linux libsecret persistent stores and any credential DB import.
- Full tool-call/result repair, multimodal audio/video/document fidelity, reasoning signatures, citations, cache/refusal metadata and replay/resume.
- Native Cloud Code/AICode role injection, exact release-specific schemas, gRPC bidirectional HTTP/2 and trailers.
- Desktop certificate trust/install lifecycle; service mutation remains explicit and platform-specific even though adapters exist.
- Full Studio sidecar, plugin rules/skills/update lifecycle and MCP upstream tool-name parity.
- Trusted release-key distribution, CI signing-key management, signed SBOM/external attestation, pinned remote installers and upgrade rollback.

Every partial item remains marked in [COMPATIBILITY.md](COMPATIBILITY.md); no universal 100% parity claim is made across changing provider/Antigravity releases.
