# arg-luna runtime parity milestone

## Delivered across Phases 1–5

- **Phase 1 — Core Foundation, Presets & Discovery**:
  - Unified build-time version injection (`internal/buildinfo`) across CLI, server overview, MCP, and plugin manifests.
  - 19 built-in cloud/local provider presets (`internal/presets`) and concurrent loopback discovery (`internal/discovery`) for Ollama, LM Studio, vLLM, and llama.cpp (`detect-local --add --sync`).
  - Full unary and streaming telemetry across Gemini, OpenAI Chat, OpenAI Responses, and Anthropic (`internal/telemetry`), including P50/P95 latency and token counts.
  - Live thread-safe config/router hot-reload (`/api/v1/reload`) and MCP read-only telemetry tools (`arg_luna_status`, `arg_luna_stats`, `arg_luna_routes`).
  - Multi-target Antigravity synchronization (`cli`, `hub`, `ide`, `all`) plus desktop hook generation (`desktop-hook`).
- **Phase 2 — Full Embedded Studio Control Plane**:
  - Embedded 5-tab SPA (`internal/server/studio_assets`) served at `/studio` with zero external CDN dependencies and `no-store` / `nosniff` security headers.
  - Loopback-ready UX on `127.0.0.1` with Origin CSRF checks, optional Bearer token unlock, and inline Quick-Confirm bar for mutations.
  - Provider CRUD, model enable/disable/alias/default toggles, live `/api/v1/probe`, `/api/v1/tool-test`, routing/guardrails/slot editors, and JSON/CSV usage export (`/api/v1/usage/export`).
- **Phase 3 — Multi-Account Pool, OAuth & Encrypted Storage**:
  - Extended config schema (`accounts`, `antigravity`) keeping raw secrets out of `config.json`.
  - Cross-platform `auth.Manager` (`internal/auth`) wired to `internal/provider` and `internal/router`: Fill-First, Round-Robin, sticky sessions, automatic HTTP 429 cooldown failover, rate-limit quota tracking, single-flight token refresh, Windows DPAPI + AES-GCM encrypted file stores, loopback PKCE callback listener, and explicit opt-in auth JSON import.
- **Phase 4 — Protocol Parity, Antigravity Slots & Companion Plugin**:
  - Tool-history repair (`RepairMessages`), reasoning-effort clamping (`ClampReasoningEffort`), bounded TTL `ReplayCache`, Gemini `FunctionResponse` / `thoughtSignature` / `ThinkingConfig`, Anthropic `thinking` / `tool_result` / `cache_control`, multimodal media mapping, and Responses reasoning/refusal/citations.
  - Virtual Antigravity slot aliases (`orchestrator`, `executor`, `swarm`, `subagent:<role>`) and opt-in Cloud Code role metadata injection.
  - Expanded companion plugin (`mcp_config.json`, `README.md`, `rules/arg-luna.md`, `skills/arg-luna-gateway/SKILL.md`) with nested path safety and `uninstall-plugin`.
- **Phase 5 — Prebuilt Installers, Release Automation & Update Checker**:
  - Cached GitHub Releases update checker (`internal/release/update.go`, CLI `update`, Studio `/api/v1/update/check`).
  - Fail-closed SHA-256 prebuilt installers (`get.ps1`, `get.sh`).
  - Native 3-OS CI matrix (`.github/workflows/ci.yml`) and tag-triggered release workflow (`.github/workflows/release.yml`) generating 6 cross-platform binaries, provenance/SBOM metadata, manifest, checksums, and optional Ed25519 signature.

## Intentional clean-room boundaries

- No patching of proprietary binaries (`app.asar` / `language_server`).
- No automatic scraping of external browser/IDE credential databases.
- Non-loopback exposure and remote plain HTTP remain rejected by configuration validation.
