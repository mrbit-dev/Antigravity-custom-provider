# Compatibility matrix

| Surface | Status | Notes |
|---|---|---|
| Gemini `generateContent` | Partial | Unary text, media/tool normalization and configured routing. Thought signatures and complete tool-result replay remain partial. |
| Gemini `countTokens` | Partial | Deterministic local estimate, not a provider tokenizer result. |
| Gemini `streamGenerateContent` | Partial | Text/function-call/thinking deltas, flush and cancellation are fixture-tested; full usage/tool-result parity remains partial. |
| OpenAI Chat Completions | Partial | Unary and SSE text/tool/thinking/usage/error events; complete tool replay remains partial. |
| Anthropic Messages | Partial | Unary blocks/tool use and SSE text/thinking/error lifecycle; complete media parity remains partial. |
| OpenAI Responses | Partial | Mapping and `response.*` SSE including reasoning summary; encrypted reasoning/replay remains partial. |
| Kiro event stream | Partial | Explicit adapter, AWS CRC framing, text/thinking/tool/usage/done/error mapping and cancellation; provider auth remains partial. |
| SSE/event lifecycle | Partial | Bounded channels, terminal de-duplication, incomplete errors, flush, cancellation and stream-safe fallback. |
| Local OpenAI endpoints | Compatible when configured | Ollama/LM Studio/vLLM work through configured OpenAI-compatible endpoints; no automatic discovery. |
| Antigravity CLI/Hub/IDE sync | Partial | Dry-run/apply/remove, ownership filtering, comment-preserving JSONC replacement, lock, atomic write, backup and verification. Desktop hooks/certificates and OS registration remain gated. |
| OAuth/account pools | Partial | PKCE, state/nonce, config-driven profiles, bounded exchange, redacted metadata, refresh generation/single-flight, AES-GCM file storage, Windows DPAPI backend and OIDC/JWKS. Provider-specific identity contracts remain partial. |
| Cloud Code/AICode | Partial | Opt-in HTTPS proxy, credential stripping, catalog/experiment/config transforms and preserve-unknown fields. Native role injection, gRPC/HTTP2 and exact schemas remain partial. |
| Studio | Partial | Read-only shell plus admin-gated stats/activity/accounts/models; full sidecar/control panel remains partial. |
| MCP | Partial | Bounded stdio JSON-RPC and admin-gated bounded HTTP read-only bridge; full upstream tool parity remains partial. |
| Plugin | Partial | Atomic rollback-safe installer, symlink/path safety, hashed manifest and tamper/missing status; full sidecar/rules/skills lifecycle remains partial. |
| Service lifecycle | Partial | Descriptors, dry-run/apply files, ownership-safe backup/verify/uninstall/status and explicit platform registration/unregistration commands; actual OS mutation remains `--apply`-gated and platform-specific. |
| Release | Partial | Cross-builds, SHA-256 manifest/verify, provenance/SBOM metadata and Ed25519 sign/verify primitives; trusted key distribution/CI attestation remains partial. |
| Admin API | Partial | Loopback-first bearer-gated config/reload/accounts/stats/activity/plugin/MCP surfaces; reload reports restart-required. |
