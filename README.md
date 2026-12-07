# Arg-Luna

Arg-Luna is an independent, local-first LLM gateway for connecting custom models to Antigravity-compatible Gemini settings. It runs on `127.0.0.1:24180`, translates supported Gemini/OpenAI/Anthropic requests, routes them to configured local or HTTPS providers, and synchronizes Arg-Luna model entries into an Antigravity settings file.

> Arg-Luna is not a universal replacement for every proprietary Antigravity, Cloud Code, OAuth, entitlement, or IDE behavior. Supported and partial surfaces are listed in [docs/COMPATIBILITY.md](docs/COMPATIBILITY.md).

---

## English

### What Arg-Luna provides

- A loopback gateway at `http://127.0.0.1:24180`.
- Gemini `generateContent`, `streamGenerateContent`, and local `countTokens` estimation.
- OpenAI Chat Completions, OpenAI Responses, Anthropic Messages, and configured Kiro event-stream adapters.
- Model aliases, fallback routing, bounded retries, RPM/concurrency limits, and a circuit breaker.
- Streaming text, thinking/reasoning, tool-call, usage, cancellation, and sanitized provider-error handling where supported.
- Antigravity custom-model synchronization with dry-run, ownership filtering, backup, atomic write, verification, and rollback.
- Opt-in HTTPS Cloud Code/catalog compatibility with credential stripping and response bounds.
- Authenticated admin status, accounts, activity, stats, plugin status, and bounded MCP bridge endpoints.
- Read-only MCP/plugin surfaces, cross-platform service descriptors, release manifests, checksums, SBOM metadata, and Ed25519 signing primitives.

Arg-Luna is designed to run **alongside** Antigravity. Native Antigravity traffic remains owned by Antigravity; custom models synchronized by Arg-Luna point to the local gateway. Arg-Luna does not patch `app.asar`, modify the Antigravity binary, scrape Google/IDE credential databases, or bypass entitlement checks.

### Compatibility at a glance

| Area | Current support |
| --- | --- |
| Operating systems | Windows, macOS, Linux source builds |
| Local runtimes | Ollama, LM Studio, vLLM, llama.cpp, or another OpenAI-compatible server |
| Remote providers | HTTPS OpenAI-compatible, OpenAI Responses, or Anthropic-compatible endpoints |
| Antigravity | CLI settings custom-model sync; dry-run first, `--apply` for mutation |
| Gateway API | Gemini, OpenAI Chat, OpenAI Responses, Anthropic Messages |
| Credentials | Environment variables, encrypted file storage, Windows DPAPI backend |
| Services | Descriptor lifecycle plus explicit platform registration adapters |
| Studio/plugin | Read-only or bounded lifecycle surfaces; not a full proprietary sidecar clone |

See [docs/COMPATIBILITY.md](docs/COMPATIBILITY.md) for the complete matrix and known partial features.

### Requirements

- Windows 10/11, macOS, or Linux.
- Go 1.22 or newer when building from source.
- A local model server such as Ollama, LM Studio, vLLM, or llama.cpp, or an HTTPS provider.
- Antigravity installed if you want to synchronize custom models into its settings.

### Installation from source

Arg-Luna currently provides source installers. They build locally and do not download or execute a remote installer script.

#### Windows PowerShell

Open PowerShell in the repository directory:

```powershell
.\install.ps1
```

The default output is:

```text
%LOCALAPPDATA%\arg-luna\bin\arg-luna.exe
```

To choose another directory:

```powershell
.\install.ps1 -InstallDir "$env:USERPROFILE\bin"
```

The installer does not automatically modify `PATH`. Add the selected directory to `PATH`, or invoke the executable using its full path.

#### macOS/Linux

```sh
chmod +x ./install.sh
./install.sh
```

The default output is `$HOME/.local/bin/arg-luna`. Add it to the current shell's `PATH` when needed:

```sh
export PATH="$HOME/.local/bin:$PATH"
```

#### Build directly with Go

```sh
go build -trimpath -ldflags '-s -w' -o ./arg-luna ./cmd/arg-luna
```

On Windows:

```powershell
go build -trimpath -ldflags '-s -w' -o .\arg-luna.exe .\cmd\arg-luna
```

### Configuration

Arg-Luna reads the configuration from the operating-system user config directory. Set `ARG_LUNA_CONFIG` to use an explicit path.

Default locations are normally:

- Windows: `%APPDATA%\arg-luna\config.json`
- macOS: `~/Library/Application Support/arg-luna/config.json`
- Linux: `~/.config/arg-luna/config.json`

The configuration contains providers, enabled models, model aliases, and routing defaults. Supported provider API values are `openai`, `openai-compatible`, `openai-responses`, `anthropic`, and `kiro`.

#### Common provider presets

| Runtime/provider | Base URL example | API value |
| --- | --- | --- |
| Ollama | `http://127.0.0.1:11434/v1` | `openai` |
| LM Studio | `http://127.0.0.1:1234/v1` | `openai` |
| vLLM | `http://127.0.0.1:8000/v1` | `openai` |
| llama.cpp server | `http://127.0.0.1:8080/v1` | `openai` |
| Anthropic-compatible service | `https://provider.example/v1` | `anthropic` |

Loopback/private HTTP is allowed for local development. Non-local providers must use HTTPS, and provider URLs must not contain embedded credentials.

#### Windows example: Ollama or another local OpenAI-compatible server

```powershell
$env:ARG_LUNA_CONFIG = "$env:USERPROFILE\.arg-luna\config.json"
New-Item -ItemType Directory -Force -Path (Split-Path $env:ARG_LUNA_CONFIG) | Out-Null
@'
{
  "schemaVersion": 1,
  "server": {
    "host": "127.0.0.1",
    "port": 24180
  },
  "providers": [
    {
      "id": "local-openai",
      "api": "openai",
      "baseUrl": "http://127.0.0.1:11434/v1",
      "models": [
        {
          "id": "llama3.2",
          "alias": "luna-local",
          "enabled": true
        }
      ],
      "enabled": true
    }
  ],
  "routing": {
    "defaultModel": "luna-local",
    "fallbackEnabled": true
  }
}
'@ | Set-Content -Encoding utf8 $env:ARG_LUNA_CONFIG
```

#### macOS/Linux example

```sh
export ARG_LUNA_CONFIG="$HOME/.config/arg-luna/config.json"
mkdir -p "$(dirname "$ARG_LUNA_CONFIG")"
cat > "$ARG_LUNA_CONFIG" <<'JSON'
{
  "schemaVersion": 1,
  "server": { "host": "127.0.0.1", "port": 24180 },
  "providers": [
    {
      "id": "local-openai",
      "api": "openai",
      "baseUrl": "http://127.0.0.1:11434/v1",
      "models": [
        { "id": "llama3.2", "alias": "luna-local", "enabled": true }
      ],
      "enabled": true
    }
  ],
  "routing": { "defaultModel": "luna-local", "fallbackEnabled": true }
}
JSON
```

For a remote provider, keep the secret in an environment variable and reference that variable with `apiKeyEnv`; never write the actual key into `config.json`:

```powershell
$env:OPENROUTER_API_KEY = 'replace-with-your-key'
```

```json
{
  "id": "openrouter",
  "api": "openai",
  "baseUrl": "https://openrouter.ai/api/v1",
  "apiKeyEnv": "OPENROUTER_API_KEY",
  "models": [{ "id": "replace/model", "alias": "remote-model", "enabled": true }],
  "enabled": true
}
```

### First run

Check the configuration:

```powershell
arg-luna doctor --json
arg-luna status
arg-luna version
```

Start the gateway:

```powershell
arg-luna serve
```

On macOS/Linux, use the same commands after installing the binary. Verify the gateway from another terminal:

```powershell
Invoke-WebRequest http://127.0.0.1:24180/healthz
```

```sh
curl --fail http://127.0.0.1:24180/healthz
```

### Connect Arg-Luna to Antigravity

1. Install and configure Arg-Luna.
2. Start the gateway with `arg-luna serve`.
3. Confirm that at least one provider and model has `enabled: true`.
4. Run the Antigravity synchronization in dry-run mode:

   ```powershell
   arg-luna sync-antigravity
   ```

5. Review the JSON result. The default settings target is:

   ```text
   %USERPROFILE%\.gemini\antigravity-cli\settings.json
   ```

   On macOS/Linux the equivalent default is under the user home directory at `.gemini/antigravity-cli/settings.json`.

6. Apply only after reviewing the dry-run:

   ```powershell
   arg-luna sync-antigravity --apply
   ```

7. Restart Antigravity, or reload its model list if the application supports it.
8. Select the generated `Luna <model>` entry in the Antigravity model picker.

Arg-Luna-owned model endpoints use this form:

```text
gemini-api://127.0.0.1:24180/models/<alias-or-model-id>
```

Use a custom settings path when required:

```powershell
arg-luna sync-antigravity --path="C:\path\to\settings.json"
arg-luna sync-antigravity --path="C:\path\to\settings.json" --apply
```

Remove only Arg-Luna-owned custom models and preserve unrelated custom models:

```powershell
arg-luna sync-antigravity --remove --apply
```

The sync command creates a backup when changing an existing file, refuses symlinks, preserves supported JSONC comments around the custom-model block, writes atomically, and verifies the result. Always run the dry-run first.

> This integration synchronizes an Antigravity-compatible settings file. It does not bypass entitlement, install desktop certificates, inject proprietary Cloud Code roles, or reproduce undocumented IDE login flows.

### Gateway endpoints

With the server running:

- `POST /v1beta/models/<model>:generateContent` — Gemini-compatible unary request.
- `POST /v1beta/models/<model>:streamGenerateContent` — Gemini-compatible stream.
- `POST /v1/chat/completions` — OpenAI Chat Completions.
- `POST /v1/responses` — OpenAI Responses.
- `POST /v1/messages` — Anthropic Messages.
- `GET /v1/models` or `GET /models` — configured model listing.
- `GET /healthz` — liveness.
- `GET /readyz` — readiness and route status.
- `GET /studio` — read-only local Studio shell.

Admin/control endpoints require the configured `ARG_LUNA_ADMIN_TOKEN`. Cloud Code compatibility is disabled unless an explicit HTTPS upstream is configured.

### Main commands

```text
arg-luna version
arg-luna doctor --json
arg-luna status
arg-luna serve
arg-luna sync-antigravity
arg-luna sync-antigravity --apply
arg-luna sync-antigravity --remove --apply
arg-luna mcp
arg-luna service-descriptor
arg-luna service-install
arg-luna service-install --apply
arg-luna service-status
arg-luna service-uninstall
arg-luna service-uninstall --apply
arg-luna install-plugin
arg-luna install-plugin --apply
```

`sync-antigravity`, `service-install`, `service-uninstall`, and plugin installation are non-mutating by default. `--apply` is required for the corresponding mutation.

Arg-Luna intentionally does not provide `chatgpt login`, Google credential import, entitlement unlock, or remote self-update commands. Those provider-specific flows require exact contracts and are not guessed or bypassed.

### Troubleshooting

- `doctor --json` prints the config path and configured provider count.
- `status` prints normalized server and provider state.
- If Antigravity does not show a model, confirm the gateway is running, the provider/model is enabled, and synchronization returned a model entry. Restart Antigravity after applying settings.
- If a request fails, verify `baseUrl`, `api`, model `id`, and the environment variable named by `apiKeyEnv`.
- Remote HTTP is rejected; use HTTPS for non-local providers.
- A symlink, malformed JSON/JSONC file, ownership mismatch, or failed verification causes Arg-Luna to refuse the settings mutation.
- `go test -race ./...` on Windows may require a CGO-capable compiler; the CI race job runs on a CGO-enabled runner.

### Security defaults

- Loopback binding by default; public binding is not enabled by configuration validation.
- HTTPS required for non-local upstreams.
- API keys are read from environment variables and are not written to config.
- Prompt bodies are not logged or persisted by default.
- Provider errors are sanitized before being returned or recorded.
- Settings, token, plugin, and service writes use validation, ownership checks, atomic writes, and rollback where applicable.
- No arbitrary shell/process execution is exposed through MCP or plugin surfaces.

### Development

```sh
gofmt -w $(find cmd internal -name '*.go')
go test ./...
go vet ./...
go test -race ./...
```

Read [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md), [docs/SECURITY.md](docs/SECURITY.md), [docs/THREAT-MODEL.md](docs/THREAT-MODEL.md), and [docs/RELEASE.md](docs/RELEASE.md) before changing integrations.

---

## Tiếng Việt

### Arg-Luna cung cấp gì?

Arg-Luna là LLM gateway độc lập, ưu tiên chạy local, dùng để kết nối custom model vào settings tương thích với Antigravity. Gateway chạy tại `127.0.0.1:24180`, chuyển đổi request Gemini/OpenAI/Anthropic được hỗ trợ, định tuyến tới provider local hoặc HTTPS, rồi đồng bộ model Arg-Luna vào file settings của Antigravity.

> Arg-Luna không tuyên bố thay thế 100% mọi hành vi proprietary của Antigravity, Cloud Code, OAuth, entitlement hoặc IDE. Xem ma trận đầy đủ tại [docs/COMPATIBILITY.md](docs/COMPATIBILITY.md).

### Chức năng chính

- Gateway loopback tại `http://127.0.0.1:24180`.
- Gemini `generateContent`, `streamGenerateContent` và ước lượng `countTokens` local.
- OpenAI Chat Completions, OpenAI Responses, Anthropic Messages và Kiro event stream đã cấu hình.
- Model alias, fallback routing, retry có giới hạn, giới hạn RPM/concurrent và circuit breaker.
- Hỗ trợ text stream, thinking/reasoning, tool call, usage, cancellation và provider error đã sanitize trong các adapter tương ứng.
- Đồng bộ custom model vào settings Antigravity với dry-run, ownership filter, backup, atomic write, verify và rollback.
- Cloud Code/catalog proxy HTTPS opt-in, có lọc credential và giới hạn response.
- Admin API có xác thực cho status, account, activity, stats, plugin status và MCP bridge giới hạn.
- MCP/plugin read-only, service descriptor đa nền tảng, release manifest, checksum, SBOM metadata và primitive ký Ed25519.

Arg-Luna chạy **song song** với Antigravity. Traffic native vẫn do Antigravity quản lý; custom model được đồng bộ bởi Arg-Luna sẽ trỏ vào gateway local. Arg-Luna không patch `app.asar`, không sửa binary Antigravity, không đọc database credential Google/IDE và không bypass entitlement.

### Yêu cầu

- Windows 10/11, macOS hoặc Linux.
- Go 1.22 trở lên nếu build từ source.
- Ollama, LM Studio, vLLM, llama.cpp hoặc provider HTTPS tương thích OpenAI/Anthropic.
- Đã cài Antigravity nếu muốn đồng bộ custom model.

### Cài đặt Windows

Mở PowerShell trong thư mục repository:

```powershell
.\install.ps1
```

Binary mặc định nằm tại:

```text
%LOCALAPPDATA%\arg-luna\bin\arg-luna.exe
```

Đổi thư mục cài:

```powershell
.\install.ps1 -InstallDir "$env:USERPROFILE\bin"
```

Installer build trực tiếp từ source local, không tải/chạy remote installer và không tự sửa `PATH`.

### Cài đặt macOS/Linux

```sh
chmod +x ./install.sh
./install.sh
export PATH="$HOME/.local/bin:$PATH"
```

Binary mặc định là `$HOME/.local/bin/arg-luna`.

### Cấu hình provider

Đường dẫn config mặc định thường là:

- Windows: `%APPDATA%\arg-luna\config.json`
- macOS: `~/Library/Application Support/arg-luna/config.json`
- Linux: `~/.config/arg-luna/config.json`

Có thể dùng `ARG_LUNA_CONFIG` để chỉ định file khác. API provider hỗ trợ gồm `openai`, `openai-compatible`, `openai-responses`, `anthropic` và `kiro`.

Các local runtime phổ biến:

| Runtime | Base URL | API |
| --- | --- | --- |
| Ollama | `http://127.0.0.1:11434/v1` | `openai` |
| LM Studio | `http://127.0.0.1:1234/v1` | `openai` |
| vLLM | `http://127.0.0.1:8000/v1` | `openai` |
| llama.cpp | `http://127.0.0.1:8080/v1` | `openai` |

HTTP chỉ được phép cho local/private development. Provider remote phải dùng HTTPS và URL không được chứa credential.

Ví dụ config:

```json
{
  "schemaVersion": 1,
  "server": { "host": "127.0.0.1", "port": 24180 },
  "providers": [
    {
      "id": "local-openai",
      "api": "openai",
      "baseUrl": "http://127.0.0.1:11434/v1",
      "models": [
        { "id": "llama3.2", "alias": "luna-local", "enabled": true }
      ],
      "enabled": true
    }
  ],
  "routing": { "defaultModel": "luna-local", "fallbackEnabled": true }
}
```

Nếu dùng provider remote, đặt key trong environment variable, không ghi key vào config:

```powershell
$env:OPENROUTER_API_KEY = 'your-key'
```

Sau đó đặt `apiKeyEnv` của provider thành `OPENROUTER_API_KEY`.

### Chạy lần đầu

```powershell
arg-luna doctor --json
arg-luna status
arg-luna version
arg-luna serve
```

Kiểm tra gateway:

```powershell
Invoke-WebRequest http://127.0.0.1:24180/healthz
```

### Kết nối Arg-Luna với Antigravity

1. Cài và cấu hình Arg-Luna.
2. Chạy `arg-luna serve`.
3. Đảm bảo provider và model có `enabled: true`.
4. Chạy dry-run trước:

   ```powershell
   arg-luna sync-antigravity
   ```

5. Review JSON output. File mặc định là:

   ```text
   %USERPROFILE%\.gemini\antigravity-cli\settings.json
   ```

6. Nếu đúng, áp dụng:

   ```powershell
   arg-luna sync-antigravity --apply
   ```

7. Restart Antigravity hoặc reload model list.
8. Chọn model `Luna <model>` trong model picker.

Endpoint được tạo có dạng:

```text
gemini-api://127.0.0.1:24180/models/<alias-hoac-model-id>
```

Chỉ định settings path khác:

```powershell
arg-luna sync-antigravity --path="C:\path\to\settings.json"
arg-luna sync-antigravity --path="C:\path\to\settings.json" --apply
```

Gỡ riêng model do Arg-Luna sở hữu:

```powershell
arg-luna sync-antigravity --remove --apply
```

Lệnh sync tạo backup, từ chối symlink, giữ comment JSONC trong vùng hỗ trợ, ghi atomic và verify sau khi ghi. Luôn chạy dry-run trước `--apply`.

> Tích hợp này chỉ đồng bộ file settings tương thích với Antigravity. Nó không bypass entitlement, không cài desktop certificate, không inject Cloud Code role proprietary và không giả lập login IDE undocumented.

### Lệnh chính

```text
arg-luna version
arg-luna doctor --json
arg-luna status
arg-luna serve
arg-luna sync-antigravity
arg-luna sync-antigravity --apply
arg-luna sync-antigravity --remove --apply
arg-luna mcp
arg-luna service-descriptor
arg-luna service-install
arg-luna service-install --apply
arg-luna service-status
arg-luna service-uninstall
arg-luna service-uninstall --apply
arg-luna install-plugin
arg-luna install-plugin --apply
```

Các lệnh mutation đều dry-run hoặc read-only mặc định. Cần truyền `--apply` mới thay đổi settings, service hoặc plugin.

Arg-Luna cố ý chưa có `chatgpt login`, import Google credential, entitlement unlock hoặc remote self-update. Các flow này cần contract chính xác và không được đoán/bypass.

### Xử lý lỗi

- `doctor --json` in config path và số provider.
- `status` in trạng thái server/provider đã normalize.
- Nếu Antigravity không thấy model, kiểm tra gateway đang chạy, provider/model đã enable, sync trả về model entry và restart Antigravity.
- Nếu request lỗi, kiểm tra `baseUrl`, `api`, model `id` và environment variable của `apiKeyEnv`.
- Provider remote dùng HTTP sẽ bị từ chối; dùng HTTPS.
- Symlink, JSON/JSONC hỏng, ownership mismatch hoặc verify thất bại sẽ khiến Arg-Luna từ chối mutation.
- `go test -race ./...` trên Windows có thể cần compiler hỗ trợ CGO; CI chạy race test trên runner có CGO.

### Mặc định bảo mật

- Bind loopback mặc định; validation không cho public binding.
- HTTPS bắt buộc với upstream không local.
- API key đọc từ environment variable, không ghi vào config.
- Prompt không được log hoặc persist mặc định.
- Provider error được sanitize.
- Settings, token, plugin và service write có validation, ownership check, atomic write và rollback nếu phù hợp.
- MCP/plugin không cung cấp arbitrary shell/process execution.

### Phát triển

```sh
gofmt -w $(find cmd internal -name '*.go')
go test ./...
go vet ./...
go test -race ./...
```

Đọc [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md), [docs/SECURITY.md](docs/SECURITY.md), [docs/THREAT-MODEL.md](docs/THREAT-MODEL.md), [docs/RELEASE.md](docs/RELEASE.md) trước khi thay đổi integration.

---

## License / Giấy phép

MIT. Xem [LICENSE](LICENSE). Implementation được viết độc lập, không sao chép source code upstream; xem [NOTICE](NOTICE).
