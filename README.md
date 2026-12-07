# Arg-Luna

Arg-Luna is an independent, local-first LLM gateway for routing Google Antigravity-compatible Gemini requests to local or external model providers. It exposes a loopback Gemini API, guarded Cloud Code/catalog compatibility, dry-run-first Antigravity settings synchronization, provider-neutral OAuth/OIDC foundations, Kiro event streaming, read-only MCP/plugin surfaces, service descriptors, and deterministic release manifests.

> Arg-Luna is not a universal replacement for every proprietary Antigravity, Cloud Code, OAuth, entitlement, or IDE behavior. The supported and partial surfaces are listed in [docs/COMPATIBILITY.md](docs/COMPATIBILITY.md).

---

## English

### What it does

- Runs a local gateway at `http://127.0.0.1:24180`.
- Accepts Gemini `generateContent`, `streamGenerateContent`, and local `countTokens` compatibility requests.
- Supports OpenAI Chat Completions, Anthropic Messages, OpenAI Responses, and configured Kiro event-stream adapters.
- Routes configured model aliases to local or remote providers.
- Preserves supported streaming text, thinking/reasoning, tool-call, usage, cancellation, and error events.
- Adds custom Arg-Luna models to Antigravity-compatible settings through an explicit dry-run/apply command.
- Keeps credentials in environment variables instead of the configuration file.

### Requirements

- Windows 10/11, macOS, or Linux.
- Go 1.22 or newer when building from source.
- A local provider such as Ollama, LM Studio, or vLLM, or an HTTPS OpenAI-compatible provider.
- Antigravity installed if you want to use the Antigravity custom-model sync.

### Option A: install from source on Windows

Open PowerShell in this repository:

```powershell
.\install.ps1
```

The default install location is:

```text
%LOCALAPPDATA%\arg-luna\bin\arg-luna.exe
```

To choose another directory:

```powershell
.\install.ps1 -InstallDir "$env:USERPROFILE\bin"
```

The installer builds the binary locally. It does not download or execute a remote installer.

### Option B: install from source on macOS/Linux

```sh
chmod +x ./install.sh
./install.sh
```

The default install location is:

```text
$HOME/.local/bin/arg-luna
```

Add that directory to `PATH` if necessary:

```sh
export PATH="$HOME/.local/bin:$PATH"
```

### Configure a provider

Arg-Luna reads configuration from the operating-system user config directory. Set `ARG_LUNA_CONFIG` when you want an explicit path.

Windows PowerShell example using a local OpenAI-compatible provider:

```powershell
$env:ARG_LUNA_CONFIG = "$env:USERPROFILE\.arg-luna\config.json"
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

For a remote provider, use HTTPS and keep the secret in an environment variable:

```powershell
$env:OPENROUTER_API_KEY = 'replace-with-your-key'
```

Then set the provider's `apiKeyEnv` to `OPENROUTER_API_KEY` in the JSON configuration. Do not put the key itself in `config.json`.

Linux/macOS example:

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
      "models": [{ "id": "llama3.2", "alias": "luna-local", "enabled": true }],
      "enabled": true
    }
  ],
  "routing": { "defaultModel": "luna-local", "fallbackEnabled": true }
}
JSON
```

Check the configuration before starting the gateway:

```powershell
arg-luna doctor --json
arg-luna version
```

```sh
arg-luna doctor --json
arg-luna version
```

### Start Arg-Luna

```powershell
arg-luna serve
```

```sh
arg-luna serve
```

The default listener is loopback-only at `127.0.0.1:24180`. Keep this terminal running. Verify it from another terminal:

```powershell
Invoke-WebRequest http://127.0.0.1:24180/healthz
```

```sh
curl --fail http://127.0.0.1:24180/healthz
```

### Use Arg-Luna with Antigravity

1. Start and verify Arg-Luna.
2. Confirm that at least one provider and model is enabled in `config.json`.
3. Run the settings sync in dry-run mode first:

```powershell
arg-luna sync-antigravity
```

4. Review the JSON output. The default target is:

```text
%USERPROFILE%\.gemini\antigravity-cli\settings.json
```

5. Apply the custom models only after reviewing the dry-run result:

```powershell
arg-luna sync-antigravity --apply
```

6. Restart Antigravity or reload its model list if it was already open.
7. Select the generated `Luna <model>` entry in Antigravity.

Arg-Luna writes model endpoints in the form:

```text
gemini-api://127.0.0.1:24180/models/<alias-or-model-id>
```

To use another settings file, pass it explicitly:

```powershell
arg-luna sync-antigravity --path="C:\path\to\settings.json"
arg-luna sync-antigravity --path="C:\path\to\settings.json" --apply
```

To remove only Arg-Luna-owned custom models, without deleting unrelated custom models:

```powershell
arg-luna sync-antigravity --remove --apply
```

The sync operation creates a backup when it changes an existing file. It refuses symlinks and performs verification after an atomic write. Do not use `--apply` until the dry-run output is understood.

> The current command syncs an Antigravity-compatible custom-model settings file. Provider-specific Antigravity entitlement, proprietary Cloud Code gRPC behavior, desktop certificate trust, and undocumented IDE login flows are not bypassed or claimed as complete.

### Useful API endpoints

With Arg-Luna running:

- Gemini: `POST http://127.0.0.1:24180/v1beta/models/<model>:generateContent`
- Gemini streaming: `POST http://127.0.0.1:24180/v1beta/models/<model>:streamGenerateContent`
- OpenAI Chat: `POST http://127.0.0.1:24180/v1/chat/completions`
- Anthropic: `POST http://127.0.0.1:24180/v1/messages`
- OpenAI Responses: `POST http://127.0.0.1:24180/v1/responses`
- Health: `GET http://127.0.0.1:24180/healthz`
- Readiness: `GET http://127.0.0.1:24180/readyz`

Admin/control routes are protected when `ARG_LUNA_ADMIN_TOKEN` is configured. Cloud Code compatibility is opt-in and requires an explicitly configured HTTPS upstream.

### Service and plugin commands

These commands are dry-run or read-only unless `--apply` is explicitly supplied:

```powershell
arg-luna service-descriptor
arg-luna service-install
arg-luna service-install --apply
arg-luna service-status
arg-luna service-uninstall
arg-luna service-uninstall --apply
arg-luna install-plugin
arg-luna install-plugin --apply
```

Review [docs/SECURITY.md](docs/SECURITY.md) before enabling mutation commands.

### Security defaults

- Loopback binding by default.
- Remote upstreams require HTTPS; local development endpoints may use loopback HTTP.
- API keys are read from environment variables and are not written to config.
- Prompt bodies are not logged or persisted by default.
- Provider errors are sanitized before being returned or recorded.
- Settings, plugin, service, and token writes use validation, ownership checks, atomic writes, and rollback where applicable.

### Development and verification

```powershell
go test ./...
go vet ./...
go test -race ./...
```

A local Windows race run may require a CGO-capable compiler. CI runs the race job on a CGO-enabled runner. Read [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md), [docs/COMPATIBILITY.md](docs/COMPATIBILITY.md), and [docs/THREAT-MODEL.md](docs/THREAT-MODEL.md) before changing integrations.

---

## Tiếng Việt

### Arg-Luna làm gì?

Arg-Luna là LLM gateway độc lập, ưu tiên chạy local, dùng để chuyển tiếp request Gemini tương thích với Google Antigravity tới model provider local hoặc remote. Ứng dụng cung cấp API loopback, đồng bộ custom model cho Antigravity theo cơ chế dry-run trước, proxy Cloud Code có kiểm soát, nền tảng OAuth/OIDC, Kiro event stream, MCP/plugin read-only, service descriptor và release manifest.

> Arg-Luna không tuyên bố thay thế 100% mọi hành vi proprietary của Antigravity, Cloud Code, OAuth, entitlement hoặc IDE. Xem phạm vi cụ thể tại [docs/COMPATIBILITY.md](docs/COMPATIBILITY.md).

### Yêu cầu

- Windows 10/11, macOS hoặc Linux.
- Go 1.22 trở lên nếu build từ source.
- Một provider local như Ollama, LM Studio, vLLM hoặc provider OpenAI-compatible dùng HTTPS.
- Đã cài Antigravity nếu muốn dùng chức năng đồng bộ custom model.

### Cài đặt trên Windows

Mở PowerShell tại thư mục repository:

```powershell
.\install.ps1
```

File thực thi mặc định được cài vào:

```text
%LOCALAPPDATA%\arg-luna\bin\arg-luna.exe
```

Đổi thư mục cài đặt:

```powershell
.\install.ps1 -InstallDir "$env:USERPROFILE\bin"
```

Script build trực tiếp từ source local và không tải/chạy installer từ xa.

### Cài đặt trên macOS/Linux

```sh
chmod +x ./install.sh
./install.sh
```

Mặc định binary nằm tại `$HOME/.local/bin/arg-luna`. Nếu lệnh chưa được nhận diện, thêm thư mục đó vào `PATH`:

```sh
export PATH="$HOME/.local/bin:$PATH"
```

### Cấu hình provider

Arg-Luna đọc config từ thư mục config của user. Có thể chỉ định file rõ ràng bằng biến `ARG_LUNA_CONFIG`.

Ví dụ PowerShell dùng Ollama/OpenAI-compatible:

```powershell
$env:ARG_LUNA_CONFIG = "$env:USERPROFILE\.arg-luna\config.json"
```

Tạo `config.json` với nội dung tương tự:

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

Nếu dùng provider remote, đặt API key trong biến môi trường, không ghi key trực tiếp vào config:

```powershell
$env:OPENROUTER_API_KEY = 'your-key'
```

Sau đó đặt `apiKeyEnv` của provider là `OPENROUTER_API_KEY`.

Kiểm tra config:

```powershell
arg-luna doctor --json
arg-luna status
```

### Chạy gateway

```powershell
arg-luna serve
```

Mặc định gateway chỉ lắng nghe tại `127.0.0.1:24180`. Kiểm tra:

```powershell
Invoke-WebRequest http://127.0.0.1:24180/healthz
```

### Kết nối với Antigravity

1. Chạy Arg-Luna bằng `arg-luna serve`.
2. Đảm bảo provider và model trong `config.json` có `enabled: true`.
3. Chạy dry-run để xem trước thay đổi:

```powershell
arg-luna sync-antigravity
```

4. Kiểm tra output JSON và file đích mặc định:

```text
%USERPROFILE%\.gemini\antigravity-cli\settings.json
```

5. Nếu đúng, áp dụng thay đổi:

```powershell
arg-luna sync-antigravity --apply
```

6. Khởi động lại Antigravity hoặc reload danh sách model.
7. Chọn model có tên `Luna <model>` trong Antigravity.

Endpoint custom model được tạo theo dạng:

```text
gemini-api://127.0.0.1:24180/models/<alias-hoac-model-id>
```

Nếu cần chỉ định settings file khác:

```powershell
arg-luna sync-antigravity --path="C:\path\to\settings.json"
arg-luna sync-antigravity --path="C:\path\to\settings.json" --apply
```

Gỡ riêng các model do Arg-Luna tạo:

```powershell
arg-luna sync-antigravity --remove --apply
```

Arg-Luna tạo backup khi sửa file hiện có, từ chối symlink và verify sau khi ghi atomic. Luôn chạy dry-run trước khi dùng `--apply`.

> Chức năng hiện tại đồng bộ custom-model settings tương thích với Antigravity. Arg-Luna không bypass entitlement, không giả lập certificate trust, không tự lấy credential từ IDE và không tuyên bố đã hoàn thiện Cloud Code gRPC proprietary.

### Các endpoint chính

- Gemini: `POST http://127.0.0.1:24180/v1beta/models/<model>:generateContent`
- Gemini stream: `POST http://127.0.0.1:24180/v1beta/models/<model>:streamGenerateContent`
- OpenAI Chat: `POST http://127.0.0.1:24180/v1/chat/completions`
- Anthropic: `POST http://127.0.0.1:24180/v1/messages`
- OpenAI Responses: `POST http://127.0.0.1:24180/v1/responses`
- Health: `GET http://127.0.0.1:24180/healthz`
- Readiness: `GET http://127.0.0.1:24180/readyz`

### Service/plugin

Các lệnh sau là dry-run hoặc read-only nếu chưa truyền `--apply`:

```powershell
arg-luna service-descriptor
arg-luna service-install
arg-luna service-install --apply
arg-luna service-status
arg-luna service-uninstall
arg-luna service-uninstall --apply
arg-luna install-plugin
arg-luna install-plugin --apply
```

Đọc [docs/SECURITY.md](docs/SECURITY.md) trước khi bật các lệnh mutation.

### Phát triển và kiểm thử

```powershell
go test ./...
go vet ./...
go test -race ./...
```

Trên Windows, `go test -race ./...` có thể cần compiler hỗ trợ CGO. CI chạy race test trên runner có CGO. Xem [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md), [docs/COMPATIBILITY.md](docs/COMPATIBILITY.md) và [docs/THREAT-MODEL.md](docs/THREAT-MODEL.md).

---

## License / Giấy phép

MIT. Xem [LICENSE](LICENSE). Implementation ban đầu được viết độc lập, không sao chép source code upstream; xem [NOTICE](NOTICE).
