<h1 align="center">ARG-LUNA</h1>

<p align="center">
  <strong>Bring your own model to Google Antigravity — pure Go standard library.</strong><br />
  Connect <strong>OpenAI-compatible</strong>, <strong>OpenAI Responses</strong>, <strong>Anthropic</strong>, <strong>Kiro</strong>, custom proxies, <strong>Ollama</strong>, <strong>LM Studio</strong>, <strong>vLLM</strong>, and <strong>llama.cpp</strong> into <strong>Google Antigravity</strong>'s model picker, Orchestrator, Executor, and <code>/swarm</code> — across App, IDE, and CLI.
</p>

<p align="center">
  <a href="https://github.com/mrbit-dev/Antigravity-custom-provider/actions/workflows/ci.yml"><img src="https://github.com/mrbit-dev/Antigravity-custom-provider/actions/workflows/ci.yml/badge.svg" alt="CI" /></a>
  <a href="https://github.com/mrbit-dev/Antigravity-custom-provider/releases/latest"><img src="https://img.shields.io/github/v/release/mrbit-dev/Antigravity-custom-provider?sort=semver" alt="Latest release" /></a>
  <a href="go.mod"><img src="https://img.shields.io/github/go-mod/go-version/mrbit-dev/Antigravity-custom-provider?logo=go" alt="Go version" /></a>
  <img src="https://img.shields.io/badge/stdlib-100%25%20pure%20Go-00ADD8.svg" alt="Pure Go stdlib" />
  <img src="https://img.shields.io/badge/platforms-Linux%20%7C%20macOS%20%7C%20Windows-lightgrey.svg" alt="Platforms: Linux, macOS, Windows" />
  <a href="LICENSE"><img src="https://img.shields.io/badge/License-MIT-blue.svg" alt="License: MIT" /></a>
</p>

<p align="center">
  <strong>English</strong> ·
  <a href="README.vi.md">Tiếng Việt</a> ·
  <a href="docs/COMPATIBILITY.md">Compatibility Matrix</a> ·
  <a href="docs/PROVENANCE.md">Provenance</a>
</p>

<p align="center">
  <a href="#install-in-one-command">Install</a> ·
  <a href="#luna-studio-screenshots">Screenshots</a> ·
  <a href="#what-it-does">What it does</a> ·
  <a href="#why-arg-luna">Why</a> ·
  <a href="#unlock-orchestrator-and-swarm">Orchestrator &amp; /swarm</a> ·
  <a href="#quickstart">Quickstart</a> ·
  <a href="#usage">Usage</a> ·
  <a href="#common-questions">FAQ</a> ·
  <a href="#account-safety-and-antigravity-terms">Security</a> ·
  <a href="#license--provenance">License</a>
</p>

<p align="center">
  <img src="docs/screenshots/studio-models.png" alt="Luna Studio — Model catalog with search, status filters, bulk toggles, and pagination" width="820" />
</p>

---

## Install in one command

**Build from source** (recommended from a checked-out repo, Go 1.22+ — no external Go modules required):

- **Windows (PowerShell):**
  ```powershell
  .\install.ps1 -Sync
  ```
- **Linux / macOS:**
  ```sh
  chmod +x ./install.sh && ./install.sh --sync
  ```

**Prebuilt release installer** (downloads a published GitHub Release for your OS/arch and enforces fail-closed SHA-256 verification against `SHA256SUMS.txt` before installing):

- **Windows (PowerShell):**
  ```powershell
  irm https://raw.githubusercontent.com/mrbit-dev/Antigravity-custom-provider/main/get.ps1 | iex
  ```
- **Linux / macOS:**
  ```sh
  curl -fsSL https://raw.githubusercontent.com/mrbit-dev/Antigravity-custom-provider/main/get.sh | sh
  ```

Adds `arg-luna` to your binary directory (`%LOCALAPPDATA%\arg-luna\bin` on Windows, `~/.local/bin` on Linux/macOS), sets up the background startup service, installs the official **Luna Studio** sidecar plugin (`~/.gemini/config/plugins/arg-luna`), and synchronizes Antigravity App, IDE, Hub, and CLI.

> [!NOTE]
> Something look wrong after setup? Run `arg-luna doctor` to probe live routes, `arg-luna verify` to inspect every link in the Antigravity picker chain, or open **Luna Studio** at `http://127.0.0.1:27128/studio`.

## Luna Studio Screenshots

> Embedded bilingual web UI (`EN | VI`, instant Light/Dark toggle, one-click Shutdown) served at `http://127.0.0.1:27128/studio` and inside Antigravity as an official sidecar plugin.

| **Catalog — Search, Filters, Bulk Toggles & Pagination** | **Providers — 19 Presets, Local Discovery, Proxy & OAuth Pool** |
| :---: | :---: |
| ![Luna Studio Catalog](docs/screenshots/studio-models.png) | ![Luna Studio Providers](docs/screenshots/studio-connect.png) |
| Filter by `All / Enabled / Disabled / Free`, bulk enable/disable large catalogs like OpenRouter (450+ models), 10-per-page pagination, live `Probe` & `Tool Test`. | 5 clear zones: Cloud/Local Presets, Ollama/LM Studio/vLLM auto-discovery, Custom Proxy, ChatGPT Web OAuth PKCE & Multi-Account Pool. |

| **Telemetry — Live KPIs, Traffic/Token Trends & Circuit Breakers** | **Orchestrate › Agent Bridge — Antigravity, Claude Code, Codex & OpenCode** |
| :---: | :---: |
| ![Luna Studio Telemetry](docs/screenshots/studio-usage.png) | ![Luna Studio Agent Bridge](docs/screenshots/studio-integration.png) |
| Real-time request/error KPIs, cache hit rate, P50/P95 latency, 24h/14d Requests & Tokens chart, token composition bar, top models, and JSON/CSV export. | Strictly opt-in 4-point Antigravity sync (Apply/Remove symmetry) plus one-click Preview/Apply/Remove for **Claude Code**, **OpenAI Codex CLI**, and **OpenCode**. |

## What it does

**Arg-Luna is an independent, clean-room local gateway and sidecar plugin for Google Antigravity**, built with **zero third-party Go dependencies** (pure Go 1.22+ standard library).

It runs on `127.0.0.1:27128` (with automatic single-port HTTP + loopback TLS/HTTP2 multiplexing for `CLOUD_CODE_URL` / `GOOGLE_GEMINI_BASE_URL` / `AICODE_ENDPOINT_URL`) and connects your custom APIs, proxies, and local LLMs into Antigravity **in Mixed Mode** alongside native Google models:

- **Never patches Antigravity binaries** (`Antigravity.app`, `app.asar`, `language_server` remain untouched so official auto-updates and signatures keep working).
- **Never reads or extracts Google OAuth tokens** — native Gemini/Claude traffic passes straight through to upstream Cloud Code (`daily-cloudcode-pa.googleapis.com` -> `cloudcode-pa.googleapis.com`) with your normal session while Arg-Luna merges your custom models into `fetchAvailableModels` and `orchestrator-model-roles`.
- **Full tool-calling & Gemini translation**: accepts Antigravity Gemini payloads (`parametersJsonSchema`, `system_instruction`, `toolConfig`, `safetySettings`), normalizes uppercase schema types, pairs multi-turn `functionResponse` turns cleanly, and assembles streamed OpenAI `tool_calls` fragments into complete Gemini `functionCall` parts with valid `thoughtSignature` and `finishReason: "STOP"`.
- **Official Sidecar Plugin (`Luna Studio`) + MCP bridge**: embedded 5-tab bilingual UI (`EN | VI`, Light/Dark/Auto Antigravity host theme) inside Antigravity Plugins or in a browser at `http://127.0.0.1:27128/studio`, plus `arg-luna mcp` read-only telemetry tools.

## Why Arg-Luna?

| | |
|---|---|
| **Zero-dependency pure Go** | Built exclusively on the Go 1.22+ standard library ([`go.mod`](go.mod) has zero third-party packages). Fast, auditable, small static binaries. |
| **Safe, checksum-verified installs** | `get.ps1` / `get.sh` enforce fail-closed SHA-256 verification against `SHA256SUMS.txt` and keep your local config during upgrades. |
| **Survives Antigravity updates** | No patching of `app.asar` or `language_server`: uses documented custom-model settings, environment variables while running, and an official sidecar plugin. |
| **Google login stays untouched** | Google OAuth tokens are never read, stored, or exported. Custom models run side-by-side in Mixed Mode; optional **Gateway Mode** lets you isolate custom-only models when desired. |
| **Many protocols, real pools** | Gemini (`generateContent`, `streamGenerateContent`, `countTokens`), OpenAI Chat Completions, OpenAI Responses, Anthropic Messages, and Kiro event streams — with multi-account rotation, 429 cooldowns, fallback routing, and circuit breakers. |
| **Unlock Orchestrator & `/swarm`** | Opt-in experiment/role injection (`orchestrator-model-roles` + `gemini-pro-orchestrator`) so custom models can lead Orchestrator, Executor, and `/swarm`. [How to enable](#unlock-orchestrator-and-swarm) |
| **Encrypted local vault** | API keys/tokens live in Windows DPAPI or AES-GCM encrypted storage (`tokens.dpapi.json` / `0600`), never leaked in redacted exports. |

## Unlock Orchestrator and `/swarm`

By default, custom models appear alongside native models in the picker. If your tier lacks a native Orchestrator slot or you want your own models in Orchestrator/Executor/`/swarm`, enable Unlock Orchestrator (**off by default**) via any of:

- **Luna Studio** → **More** → **Integration** → toggle **Unlock Orchestrator mode** → **Save modes** → **Apply integration**, then restart Antigravity.
- **CLI:**
  ```powershell
  arg-luna sync-antigravity --target=all --unlock-orchestrator --apply
  # or during install:
  arg-luna install --unlock-orchestrator
  ```
- **Config (`config.json`):** set `"antigravity": { "unlockOrchestrator": true }`.

You can also assign custom slot targets (`Orchestrator slot`, `Executor slot`, `Swarm slot`) under **Luna Studio → More → Routing**.

## Common questions

- **How do I add a provider or custom proxy?** Open **Luna Studio → Connect**, pick one of **19 built-in presets** or use **Custom Provider / Proxy** (`Provider ID`, `API Format`, `Base URL`, paste your `API Key` directly so it is stored encrypted, leave `API Key Env` empty unless using an OS env var, and keep **Auto-fetch `/models`** enabled).
- **Can I use Ollama, LM Studio, vLLM, or llama.cpp?** Yes: click **Detect local** in **Luna Studio → Connect**, or run `arg-luna detect-local --add --sync --json`.
- **My custom models do not show up in Antigravity.** Run `arg-luna doctor` and `arg-luna verify`, make sure the gateway (`arg-luna serve`) is running, re-apply **Integration** (`sync-antigravity --target=all --apply`), then **quit Antigravity completely and reopen it** (or launch via `%APPDATA%\arg-luna\launch-antigravity.cmd` on Windows / `arg-luna agy` for CLI).
- **I upgraded or modified `arg-luna` — why did requests fail with old behavior?** Check if an older `arg-luna serve` process is still listening on `127.0.0.1:27128`; stop it and restart the newly built binary, then quit and reopen Antigravity.
- **Antigravity shows `127.0.0.1:27128 ... actively refused it` after a restart:** Run `install.ps1` / `get.ps1` / `arg-luna serve` from a standalone PowerShell window (rather than an embedded Antigravity terminal) so the gateway survives Antigravity restarts. If the gateway is stopped while Windows env vars remain active, start `arg-luna serve` again or run `arg-luna uninstall --apply` to clear `HKCU\Environment` immediately.

## Quickstart

### Prerequisites

- **Google Antigravity** (Desktop App, IDE, or `agy` CLI), opened and signed in at least once.
- **Go 1.22+** if building from source (`install.ps1` / `install.sh` / `go build`), or PowerShell / `curl` for published releases.
- Port **`27128`** free on `127.0.0.1`.

### 1. Install

Run from the cloned repository:

```powershell
# Windows (builds %LOCALAPPDATA%\arg-luna\bin\arg-luna.exe, adds PATH, starts Startup service, installs plugin & syncs Antigravity)
.\install.ps1 -Sync
```

```sh
# Linux / macOS (builds ~/.local/bin/arg-luna, configures user service, installs plugin & syncs Antigravity)
chmod +x ./install.sh
./install.sh --sync
```

<details>
<summary><strong>Manual source build, config vault locations, control commands, and OS services</strong></summary>

**Build directly with Go / Make:**

```powershell
go build -trimpath -ldflags '-s -w' -o .\arg-luna.exe .\cmd\arg-luna
.\arg-luna.exe install --sync
```

```sh
make build            # or: go build -trimpath -ldflags '-s -w' -o ./arg-luna ./cmd/arg-luna
./arg-luna install --sync
```

**Configuration paths (`ARG_LUNA_CONFIG` overrides config file path):**

| Platform | Default `config.json` path |
|---|---|
| Windows | `%APPDATA%\arg-luna\config.json` |
| macOS | `~/Library/Application Support/arg-luna/config.json` |
| Linux | `~/.config/arg-luna/config.json` |

**OS background service:**

| Platform | Service artifact | Behavior |
|---|---|---|
| Windows | `%APPDATA%\Microsoft\Windows\Start Menu\Programs\Startup\arg-luna.vbs` | Hidden `WScript.Shell` launch of `arg-luna serve` (`0, False`) |
| macOS | `~/Library/LaunchAgents/com.arg-luna.gateway.plist` | LaunchAgent user service |
| Linux | `~/.config/systemd/user/arg-luna.service` | `systemd --user` unit |

**Lifecycle & diagnostic commands:**

```text
arg-luna serve                 # Run foreground gateway on 127.0.0.1:27128 (Ctrl+C cleans Windows HKCU env)
arg-luna status                # JSON summary of config path, server settings, and provider count
arg-luna doctor                # Inspect port 27128, Cloud Code catalog status, WinEnv, plugin & probe enabled models
arg-luna verify                # Verify picker chain across App, IDE, Hub, CLI, and `agy models`
arg-luna update [--force]      # Check GitHub Releases (with --repo=owner/repo override if needed)
arg-luna uninstall --apply     # Cleanly removes service, HKCU env, plugin & synced entries (keeps config unless --purge)
```

</details>

### 2. Connect models

Open **Luna Studio** directly inside Antigravity's **Plugins** panel or in your browser at **`http://127.0.0.1:27128/studio`**:

- **Built-in Presets (19):** Open **Providers**, choose a preset (`OpenAI`, `Anthropic`, `OpenRouter`, `DeepSeek`, `Gemini`, `Groq`, `Mistral`, `xAI`, `MiniMax`, `Qwen`, `Kimi`, `Kiro`, `Together`, `Fireworks`, `Cerebras`, `SambaNova`, `SiliconFlow`, `Hugging Face`, `Workers AI`, `Ollama`, `LM Studio`, `vLLM`, `llama.cpp`, etc.), enter your API key (stored encrypted) or env var name, and click **Add provider**.
- **Local Runtimes:** In Zone 2 (**Local Runtime Auto-Discovery**), click **Scan local** → **Quick Add Detected** / **Add & Sync All**, or run:
  ```powershell
  arg-luna detect-local --add --sync --json
  ```
- **Custom Provider / Proxy:** In Zone 3, fill in `Provider ID`, `API Format`, `Base URL`, optional encrypted `API Key` (or `API Key Env` var name), and keep **Auto-fetch `/models`** toggled on to pull available models automatically.
- **ChatGPT Web OAuth & Multi-Account Pool:** In Zone 4, sign in with a paid ChatGPT Plus/Pro/Team account via browser OAuth PKCE or pool multiple accounts per provider.

### 3. Sync & Restart Antigravity (or Other Agents)

- Click **Apply integration** in **Luna Studio → Orchestrate → Agent Bridge** (or run `arg-luna sync-antigravity --target=all --apply`). Clicking **Remove integration** cleanly detaches all 4 integration points (settings, Windows User Env, plugin + sidecar, and OS auto-start).
- In the same **Agent Bridge** view, you can also preview, apply, or remove independent integrations for **Claude Code** (`~/.claude/settings.json`), **OpenAI Codex CLI** (`~/.codex/config.toml`), and **OpenCode** (`~/.config/opencode/opencode.jsonc`).
- Quit Antigravity App/IDE completely and reopen it (or run `%APPDATA%\arg-luna\launch-antigravity.cmd` on Windows, or `arg-luna agy` for `agy` CLI).
- Pick your model (or `Luna <model>` / `arg-luna/...` route) in the Antigravity model selector.

## Account safety and Antigravity Terms

- **Official client only:** `Antigravity.app`, `app.asar`, and `language_server` are never modified or patched.
- **No Google credential harvesting:** Google OAuth tokens are never read, stored, decrypted, or exported; native model requests remain authentic.
- **Loopback-only by default:** Gateway listens strictly on `127.0.0.1:27128`. On Windows, `arg-luna serve` sets `CLOUD_CODE_URL`, `GOOGLE_GEMINI_BASE_URL`, `GEMINI_API_BASE_URL`, `AICODE_ENDPOINT_URL`, and default `GEMINI_API_KEY` (only when unset) in `HKCU\Environment` tracked via `ARG_LUNA_USER_ENV`, and removes only keys it owns cleanly upon exit (`ARG_LUNA_NO_USER_ENV=1` disables this completely).
- **Clean backups & uninstall:** Existing Antigravity settings are backed up once to `*.arg-luna.bak` before any edit, symlinks are rejected, writes are atomic, and `arg-luna uninstall --apply` reverses all synced entries, plugin files, and startup descriptors cleanly.
- **Optional Admin Auth:** Studio works seamlessly on `127.0.0.1` without requiring a Bearer token; set `ARG_LUNA_ADMIN_TOKEN` (or `ARG_LUNA_REQUIRE_ADMIN_TOKEN=1`) to enforce Bearer authentication alongside built-in CSRF origin checks.

## Usage

### Studio 5-Tab Workspace

| Tab | Capabilities |
|---|---|
| **Catalog** (`Danh mục`) | Search models/providers, filter by `All / Enabled / Disabled / Free`, bulk `Enable all / Disable all` for large catalogs (e.g. OpenRouter 450+ models), 10-per-page pagination, optimistic instant toggles, `Probe` (inference check) & `Tool Test` (real function-call check), set default model. |
| **Telemetry** (`Giám sát`) | 4 accented KPI cards with success rate badge, `24h`/`14d` SVG chart switching between **Requests** and **Tokens**, visual **Token composition** bar (`Input / Output / Cached`), **Top models** bars, **HTTP status / Endpoints / Circuit breakers** pills, **Provider performance**, recent requests table, `Reset breakers`, `Clear metrics`, `Export JSON / CSV`. |
| **Providers** (`Nguồn AI`) | 5 structured zones: **1. Quick Cloud & Local Presets** (19 presets), **2. Local Runtime Auto-Discovery** (Ollama/LM Studio/vLLM/llama.cpp), **3. Custom Provider / Proxy Gateway** with `/models` auto-fetch, **4. Accounts, ChatGPT Web OAuth & Multi-Account Pool** (`fill-first` / `round-robin`, 429 cooldowns), **5. Configured Providers**. |
| **Orchestrate** (`Điều phối`) | **Live Trace** (`Luồng thực thi` — filter `All / Errors / Stream`, search endpoints/models/errors); **Route & Slots** (`Tuyến & Vai trò` — 4-step pipeline, default/fallback chain, `Orchestrator`/`Executor`/`Swarm` slots, guardrails); **Agent Bridge** (`Cầu nối Agent` — 4-tile Antigravity sync with strict Apply/Remove symmetry + one-click Preview/Apply/Remove for **Claude Code**, **OpenAI Codex CLI**, and **OpenCode**). |
| **System** (`Hệ thống`) | Redacted config `Export` / `Import` (`JSON` or `Base64`, `Merge` or `Replace`), version update checker (`Check now`), `Hot Reload Config`, `Plugin Status`, **Shutdown Studio**, optional admin token box & raw diagnostic output. |

Top header supports **`EN | VI`** live language switching, instant **`Light ↔ Dark`** toggle, **`Refresh`**, **`Shutdown`** button, gateway status badge, and **`Save & Apply`**.

### Gateway HTTP APIs

- `POST /v1beta/models/<model>:generateContent` & `:streamGenerateContent` & `:countTokens` (`GET /v1beta/models` lists enabled models)
- `POST /v1/chat/completions` — OpenAI Chat Completions
- `POST /v1/responses` — OpenAI Responses API
- `POST /v1/messages` — Anthropic Messages API
- `GET /v1/models` & `GET /models` — Configured model catalog
- `POST /v1internal:*`, `POST /v1alpha:*`, `/aicode/*` — Mixed Mode Cloud Code / AICode pass-through & model/experiment injection (also served over loopback TLS on port `27128`)
- `GET /healthz`, `GET /readyz`, `GET /studio`

### CLI Reference

```text
arg-luna serve
arg-luna install [--sync|--no-sync] [--dry-run] [--no-start] [--unlock-orchestrator] [--gateway-mode]
arg-luna uninstall [--apply] [--purge]
arg-luna doctor
arg-luna verify
arg-luna status
arg-luna agy [agy-args...]
arg-luna presets [--json]
arg-luna detect-local [--add] [--sync] [--dry-run] [--json]
arg-luna sync-antigravity [--target=all|app|ide|cli|hub|gateway] [--unlock-orchestrator] [--gateway-mode] [--remove] [--apply]
arg-luna desktop-hook
arg-luna accounts status|add|import|strategy|remove|reset
arg-luna install-plugin [--apply] [--path=DIR]
arg-luna plugin-status [--path=DIR]
arg-luna uninstall-plugin [--apply] [--path=DIR]
arg-luna update [--force] [--repo=owner/repo]
arg-luna mcp
arg-luna version
```

## Documentation

- [Compatibility Matrix](docs/COMPATIBILITY.md)
- [Architecture](docs/ARCHITECTURE.md)
- [Security](docs/SECURITY.md)
- [Threat Model](docs/THREAT-MODEL.md)
- [Clean-Room Provenance](docs/PROVENANCE.md)
- [Release Guide](docs/RELEASE.md)
- [Milestones](docs/MILESTONE.md)

## License & Provenance

Released under the [MIT License](LICENSE). Arg-Luna is an independent Go standard library implementation — see [NOTICE](NOTICE) and [docs/PROVENANCE.md](docs/PROVENANCE.md).
