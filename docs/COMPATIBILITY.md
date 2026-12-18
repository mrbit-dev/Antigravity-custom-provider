# Compatibility matrix

| Surface | Status | Notes |
|---|---|---|
| Gemini `generateContent` | Supported | Unary text, multimodal (`image`/`audio`/`video`/`document`), `parametersJsonSchema`, schema normalization, `toolConfig`, `system_instruction`, `FunctionResponse` turn ordering, `thoughtSignature`, and `ThinkingConfig`. |
| Gemini `countTokens` | Partial | Deterministic local estimate supporting both `systemInstruction` and `system_instruction`, not a remote provider tokenizer result. |
| Gemini `streamGenerateContent` | Supported | Text, thinking (`thought: true`), fragmented OpenAI `tool_calls` accumulation into complete `functionCall` parts with `thoughtSignature`, `usageMetadata`, terminal `STOP`, flush, and cancellation. |
| OpenAI Chat Completions | Supported | Unary and SSE text/tool/thinking/usage/error events, multimodal image serialization, tool history repair, and effort clamping. |
| Anthropic Messages | Supported | Unary blocks/thinking/tool_use/tool_result/multimodal/cache-control and SSE text/thinking/error lifecycle. |
| OpenAI Responses | Supported | Unary and `response.*` SSE including reasoning items, citations, refusal handling, and token details. |
| Kiro event stream | Supported | Explicit adapter, AWS CRC framing, text/thinking/tool/usage/done/error mapping, pool token resolution, and cancellation. |
| SSE/event lifecycle | Supported | Bounded channels, terminal de-duplication, incomplete errors, flush, cancellation, and stream-safe fallback. |
| Local runtime discovery | Supported | Concurrent loopback probe for Ollama (`/v1/models` + `/api/tags`), LM Studio, vLLM, and llama.cpp with `--add` and `--sync`. |
| Provider presets | Supported | 19 built-in cloud and local presets via CLI (`presets`) and Studio UI (`GET /api/v1/presets`, `POST /api/v1/providers/from-preset`). |
| Antigravity CLI/Hub/App/IDE sync | Supported | Dry-run/apply/remove across `cli`, `hub`, `app`, `ide`, `gateway`, and `all` targets; `gemini-api://http://...` + `agy >= 1.5.30` format; Windows `HKCU\Environment` lifecycle + `launch-antigravity.cmd`; `UnlockOrchestrator`; JSONC preservation, lock, atomic write, backup, and `doctor`/`verify`/`agy` CLI checks. Desktop binary/asar patching remains intentionally disabled. |
| OAuth/account pools | Supported | Multi-account pool (`fill-first`, `round-robin`, sticky window, 429 cooldown failover, quota headers), PKCE/OIDC/JWKS, single-flight refresh, Windows DPAPI, AES-GCM encrypted file store, and explicit opt-in JSON import. |
| Cloud Code/AICode | Supported | Single-port HTTP + loopback TLS/HTTP2 multiplexer (`WrapLoopbackTLSMux`), Daily -> Prod fallback, allowlisted credential forwarding, `fetchAvailableModels` map-schema injection, `listExperiments` & `v1alpha:fetchConfig` role injection, and synthetic thought-signature sanitization without binary hooking. |
| Studio | Supported | Shared `internal/studioassets` 5-tab SPA (`Models`, `Usage`, `Connect`, `More`, `Advanced`) served on `/studio` and as Luna Studio Sidecar (`ui.html`), with Antigravity Light/Dark/Auto CSS tokens, bilingual `EN \| VI`, SVG traffic charts, confirmation modals, `Save & Apply`, redacted config transfer, and optional Bearer token. |
| MCP | Supported | Bounded stdio JSON-RPC and admin-gated HTTP read-only bridge exposing `arg_luna_*` tools (`arg_luna_status`, `arg_luna_stats`, `arg_luna_routes`). |
| Plugin | Supported | Official Antigravity plugin & sidecar bundle (`sidecars/luna_studio/{sidecar.json,main.mjs,ui.html}`, `mcp_config.json`, `README.md`, `rules/arg-luna.md`, `skills/arg-luna-gateway/SKILL.md`), default install under `~/.gemini/config/plugins/arg-luna` and registration in `~/.gemini/config/config.json`, atomic rollback-safe installer, symlink/path safety, hashed manifest, and tamper/missing status. |
| Service lifecycle | Supported | Cross-platform user startup descriptors (hidden Windows Startup `arg-luna.vbs`, macOS LaunchAgent, Linux `systemd --user` unit), dry-run/apply files, ownership-safe backup/verify/uninstall/status, and `install` / `uninstall` CLI lifecycle. |
| Release & updates | Supported | Prebuilt installers (`get.ps1`, `get.sh`) with fail-closed SHA-256 verification, 3-OS CI matrix, GitHub Release workflow, cached update checker (`update` CLI & Studio), provenance/SBOM metadata, and Ed25519 signing primitives. |
| Admin API | Supported | Loopback-first with CSRF Origin guard (or Bearer-gated when `ARG_LUNA_ADMIN_TOKEN` / `ARG_LUNA_REQUIRE_ADMIN_TOKEN=1` is set) plus live router/account hot-reload. |
