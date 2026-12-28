<h1 align="center">ARG-LUNA</h1>

<p align="center">
  <strong>Mang model của riêng bạn vào Google Antigravity — viết thuần Go standard library.</strong><br />
  Kết nối <strong>OpenAI-compatible</strong>, <strong>OpenAI Responses</strong>, <strong>Anthropic</strong>, <strong>Kiro</strong>, proxy tùy chỉnh, <strong>Ollama</strong>, <strong>LM Studio</strong>, <strong>vLLM</strong> và <strong>llama.cpp</strong> trực tiếp vào danh sách chọn model, Orchestrator, Executor và <code>/swarm</code> của <strong>Google Antigravity</strong> trên cả App, IDE và CLI.
</p>

<p align="center">
  <a href="https://github.com/mrbit-dev/Antigravity-custom-provider/actions/workflows/ci.yml"><img src="https://github.com/mrbit-dev/Antigravity-custom-provider/actions/workflows/ci.yml/badge.svg" alt="CI" /></a>
  <a href="https://github.com/mrbit-dev/Antigravity-custom-provider/releases/latest"><img src="https://img.shields.io/github/v/release/mrbit-dev/Antigravity-custom-provider?sort=semver" alt="Bản phát hành mới nhất" /></a>
  <a href="go.mod"><img src="https://img.shields.io/github/go-mod/go-version/mrbit-dev/Antigravity-custom-provider?logo=go" alt="Phiên bản Go" /></a>
  <img src="https://img.shields.io/badge/stdlib-100%25%20thu%E1%BA%A7n%20Go-00ADD8.svg" alt="Pure Go stdlib" />
  <img src="https://img.shields.io/badge/n%E1%BB%81n%20t%E1%BA%A3ng-Linux%20%7C%20macOS%20%7C%20Windows-lightgrey.svg" alt="Nền tảng: Linux, macOS, Windows" />
  <a href="LICENSE"><img src="https://img.shields.io/badge/License-MIT-blue.svg" alt="Giấy phép: MIT" /></a>
</p>

<p align="center">
  <a href="README.md">English</a> ·
  <strong>Tiếng Việt</strong> ·
  <a href="docs/COMPATIBILITY.md">Bảng tương thích</a> ·
  <a href="docs/PROVENANCE.md">Nguồn gốc Clean-room</a>
</p>

<p align="center">
  <a href="#cài-đặt-chỉ-một-lệnh">Cài đặt</a> ·
  <a href="#giao-diện-luna-studio">Ảnh giao diện</a> ·
  <a href="#tổng-quan">Tổng quan</a> ·
  <a href="#vì-sao-chọn-arg-luna">Vì sao chọn Arg-Luna</a> ·
  <a href="#mở-khóa-orchestrator-và-swarm">Orchestrator &amp; /swarm</a> ·
  <a href="#bắt-đầu-nhanh">Bắt đầu nhanh</a> ·
  <a href="#cách-dùng">Cách dùng</a> ·
  <a href="#câu-hỏi-thường-gặp">FAQ</a> ·
  <a href="#an-toàn-tài-khoản-và-điều-khoản-antigravity">Bảo mật</a> ·
  <a href="#giấy-phép--nguồn-gốc">Giấy phép</a>
</p>

<p align="center">
  <img src="docs/screenshots/studio-models.png" alt="Luna Studio — Quản lý danh mục model, bộ lọc, bật/tắt hàng loạt và phân trang" width="820" />
</p>

---

## Cài đặt chỉ một lệnh

**Build trực tiếp từ mã nguồn** (khuyên dùng khi đã clone repo, chỉ cần Go 1.22+ — không kéo thư viện ngoài):

- **Windows (PowerShell):**
  ```powershell
  .\install.ps1 -Sync
  ```
- **Linux / macOS:**
  ```sh
  chmod +x ./install.sh && ./install.sh --sync
  ```

**Cài đặt từ bản Release build sẵn** (tự tải binary đúng OS/kiến trúc từ GitHub Releases và bắt buộc **kiểm tra SHA-256 fail-closed** theo `SHA256SUMS.txt` trước khi cài):

- **Windows (PowerShell):**
  ```powershell
  irm https://raw.githubusercontent.com/mrbit-dev/Antigravity-custom-provider/main/get.ps1 | iex
  ```
- **Linux / macOS:**
  ```sh
  curl -fsSL https://raw.githubusercontent.com/mrbit-dev/Antigravity-custom-provider/main/get.sh | sh
  ```

Lệnh cài sẽ đưa `arg-luna` vào thư mục binary (`%LOCALAPPDATA%\arg-luna\bin` trên Windows, `~/.local/bin` trên Linux/macOS), đăng ký service chạy nền khi khởi động máy, cài plugin chính thức **Luna Studio** (`~/.gemini/config/plugins/arg-luna`) và đồng bộ sẵn vào Antigravity App, IDE, Hub và CLI.

> [!NOTE]
> Nếu cần kiểm tra nhanh sau khi cài: chạy `arg-luna doctor` để test kết nối từng model, chạy `arg-luna verify` để rà chuỗi đồng bộ lên Antigravity, hoặc mở **Luna Studio** tại `http://127.0.0.1:27128/studio`.

## Giao diện Luna Studio

> Giao diện web nhúng song ngữ (`EN | VI`, chuyển Sáng/Tối tức thì, nút tắt Studio ngay trên UI) chạy tại `http://127.0.0.1:27128/studio` hoặc mở trực tiếp làm sidecar plugin bên trong Antigravity.

| **Danh mục (`Catalog`) — Lọc, Bật/Tắt hàng loạt & Phân trang** | **Nguồn AI (`Providers`) — 19 Preset, Quét Local, Proxy & OAuth** |
| :---: | :---: |
| ![Luna Studio Catalog](docs/screenshots/studio-models.png) | ![Luna Studio Providers](docs/screenshots/studio-connect.png) |
| Lọc nhanh `Tất cả / Đang bật / Đang tắt / Miễn phí`, tắt hết / bật đúng model cần dùng cho catalog hàng trăm model như OpenRouter, phân trang 10 model/trang, hỗ trợ `Probe` & `Tool Test`. | Chia rõ 5 khu vực: Preset Cloud/Local, tự động quét Ollama/LM Studio/vLLM, Custom Proxy, đăng nhập ChatGPT Web OAuth PKCE & Multi-Account Pool. |

| **Giám sát (`Telemetry`) — KPI, Biểu đồ Request/Token & Breaker** | **Điều phối › Cầu nối Agent (`Agent Bridge`) — Antigravity, Claude Code, Codex, OpenCode** |
| :---: | :---: |
| ![Luna Studio Telemetry](docs/screenshots/studio-usage.png) | ![Luna Studio Agent Bridge](docs/screenshots/studio-integration.png) |
| 4 thẻ KPI, tỉ lệ cache hit, độ trễ P50/P95, biểu đồ 24h/14d chuyển đổi Request & Token, thanh cơ cấu token, Top model và xuất JSON/CSV. | Đồng bộ 4 điểm đối xứng cho Antigravity (bấm Gỡ là tháo sạch) kèm tích hợp độc lập có Preview/Apply/Remove cho **Claude Code**, **OpenAI Codex CLI** và **OpenCode**. |

## Tổng quan

**Arg-Luna là LLM gateway cục bộ viết độc lập (clean-room) kèm sidecar plugin chính thức cho Google Antigravity**, sử dụng **100% thư viện chuẩn Go 1.22+** (0 dependency bên thứ ba).

Gateway lắng nghe tại `127.0.0.1:27128` (tự ghép kênh HTTP và TLS/HTTP2 loopback trên cùng một cổng cho `CLOUD_CODE_URL` / `GOOGLE_GEMINI_BASE_URL` / `AICODE_ENDPOINT_URL`) để đưa API key, custom proxy và model chạy local vào Antigravity theo **Mixed Mode** song song cùng model native của Google:

- **Không bao giờ patch file của Antigravity** (`Antigravity.app`, `app.asar`, `language_server` được giữ nguyên 100%, không làm hỏng chữ ký số hay auto-update của ứng dụng).
- **Không đọc hay trích xuất token Google OAuth:** mọi request tới model Gemini/Claude native vẫn đi qua phiên đăng nhập Google bình thường của bạn, trong khi Arg-Luna bơm model custom vào danh sách `fetchAvailableModels` và `orchestrator-model-roles`.
- **Xử lý chuẩn tool-calling & Gemini:** nhận trọn payload Gemini từ Antigravity (`parametersJsonSchema`, `system_instruction`, `toolConfig`, `safetySettings`), tự chuẩn hóa kiểu JSON Schema (`OBJECT`/`STRING` -> chữ thường), sắp đúng thứ tự turn `functionResponse` trước text user để không mất kết quả tool, và gom các fragment `tool_calls` SSE thành 1 `functionCall` hoàn chỉnh kèm `thoughtSignature` + `finishReason: "STOP"`.
- **Plugin Sidecar chính thức (`Luna Studio`) + MCP:** giao diện 5 tab song ngữ (`EN | VI`), theme Sáng/Tối/Auto đồng bộ theo màu của Antigravity ngay trong mục Plugins hoặc tại `http://127.0.0.1:27128/studio`, kèm cầu nối `arg-luna mcp` read-only.

## Vì sao chọn Arg-Luna?

| | |
|---|---|
| **Thuần Go stdlib, không dependency** | File [`go.mod`](go.mod) không phụ thuộc package ngoài nào — build nhanh, nhị phân gọn, dễ kiểm toán mã nguồn. |
| **Cài đặt an toàn, kiểm SHA-256** | `get.ps1` / `get.sh` kiểm tra checksum fail-closed theo `SHA256SUMS.txt` và giữ nguyên cấu hình khi nâng cấp. |
| **Bền vững qua các bản update Antigravity** | Không chỉnh sửa `app.asar` hay `language_server`, chỉ dùng settings chuẩn, biến môi trường lúc runtime và sidecar plugin chính thức. |
| **Tài khoản Google giữ nguyên trạng** | Không bao giờ chạm tới hay xuất OAuth token Google; model custom chạy song song (Mixed Mode) hoặc tách riêng bằng **Gateway Mode** tùy chọn. |
| **Đa giao thức, Multi-Account Pool** | Gemini (`generateContent`, `streamGenerateContent`, `countTokens`), OpenAI Chat Completions, OpenAI Responses, Anthropic Messages, Kiro event stream — hỗ trợ xoay vòng tài khoản, tự cooldown khi gặp 429, fallback và circuit breaker. |
| **Mở khóa Orchestrator & `/swarm`** | Bật tùy chọn `unlockOrchestrator` để model custom xuất hiện ngay trong cấu hình Orchestrator, Executor và `/swarm`. [Cách bật](#mở-khóa-orchestrator-và-swarm) |
| **Kho lưu secret mã hóa cục bộ** | API key / token được mã hóa bằng Windows DPAPI hoặc AES-GCM (`tokens.dpapi.json`), bản export config tự động lọc sạch secret. |

## Mở khóa Orchestrator và `/swarm`

Mặc định, model custom chỉ hiện song song ở danh sách chọn model. Nếu muốn đưa model custom làm Orchestrator / Executor hoặc chạy trong `/swarm`, bật tính năng mở khóa (**mặc định đang tắt**) bằng một trong ba cách:

- **Luna Studio** → **More** → **Integration** → bật **Unlock Orchestrator mode** → bấm **Save modes** → **Apply integration**, rồi khởi động lại Antigravity.
- **CLI:**
  ```powershell
  arg-luna sync-antigravity --target=all --unlock-orchestrator --apply
  # hoặc khi chạy lệnh install:
  arg-luna install --unlock-orchestrator
  ```
- **File `config.json`:** đặt `"antigravity": { "unlockOrchestrator": true }`.

Bạn cũng có thể gán riêng slot `Orchestrator`, `Executor` và `Swarm` tại **Luna Studio → More → Routing**.

## Câu hỏi thường gặp

- **Làm sao gắn proxy hoặc nhà cung cấp API tùy chỉnh?** Mở **Luna Studio → Connect**, chọn từ **19 preset có sẵn** hoặc dùng khung **Custom Provider / Proxy** (nhập `Provider ID`, `API Format`, `Base URL`, dán thẳng key vào ô `API Key` để lưu mã hóa — để trống ô `API Key Env` nếu không dùng biến môi trường OS — và giữ bật **Auto-fetch `/models`**).
- **Có dùng được Ollama, LM Studio, vLLM, llama.cpp không?** Có: bấm **Detect local** trong **Luna Studio → Connect**, hoặc chạy `arg-luna detect-local --add --sync --json`.
- **Model không hiện trong Antigravity hoặc báo lỗi kết nối?** Chạy `arg-luna doctor` và `arg-luna verify`, đảm bảo gateway (`arg-luna serve`) đang bật, thực hiện Sync (`sync-antigravity --target=all --apply`), rồi **thoát hẳn Antigravity và mở lại** (trên Windows có thể chạy qua `%APPDATA%\arg-luna\launch-antigravity.cmd`, với CLI chạy `arg-luna agy`).
- **Vừa cập nhật code mới nhưng chạy vẫn ra lỗi cũ?** Kiểm tra xem tiến trình `arg-luna serve` cũ có còn đang giữ cổng `27128` không; tắt tiến trình cũ, build/chạy lại bản mới rồi mở lại Antigravity.
- **Antigravity báo `127.0.0.1:27128 ... actively refused it` khi khởi động lại:** Luôn chạy `install.ps1` / `get.ps1` / `arg-luna serve` từ một cửa sổ PowerShell mở riêng bên ngoài Windows (không chạy bên trong terminal của Antigravity) để gateway không bị tắt theo app. Nếu gateway lỡ bị tắt đột ngột mà biến môi trường vẫn còn, chỉ cần bật lại `arg-luna serve` hoặc chạy `arg-luna uninstall --apply` để dọn sạch `HKCU\Environment` ngay lập tức.

## Bắt đầu nhanh

### Yêu cầu trước khi cài

- Đã cài **Google Antigravity** (App, IDE hoặc CLI `agy`) và từng mở/đăng nhập một lần.
- Có **Go 1.22+** nếu tự build từ mã nguồn (`install.ps1` / `install.sh` / `go build`), hoặc PowerShell / `curl` nếu cài từ bản Release.
- Cổng **`27128`** trên `127.0.0.1` đang trống.

### 1. Cài đặt

Chạy ngay trong thư mục mã nguồn:

```powershell
# Windows: build %LOCALAPPDATA%\arg-luna\bin\arg-luna.exe, thêm PATH, tạo Startup chạy ẩn, cài plugin và đồng bộ Antigravity
.\install.ps1 -Sync
```

```sh
# Linux / macOS: build ~/.local/bin/arg-luna, cài user service, cài plugin và đồng bộ Antigravity
chmod +x ./install.sh
./install.sh --sync
```

<details>
<summary><strong>Build thủ công bằng Go, vị trí file cấu hình, lệnh điều khiển và service nền theo OS</strong></summary>

**Build trực tiếp với Go / Make:**

```powershell
go build -trimpath -ldflags '-s -w' -o .\arg-luna.exe .\cmd\arg-luna
.\arg-luna.exe install --sync
```

```sh
make build            # hoặc: go build -trimpath -ldflags '-s -w' -o ./arg-luna ./cmd/arg-luna
./arg-luna install --sync
```

**Đường dẫn kho cấu hình (đặt `ARG_LUNA_CONFIG` nếu muốn chỉ định file khác):**

| Hệ điều hành | File `config.json` mặc định |
|---|---|
| Windows | `%APPDATA%\arg-luna\config.json` |
| macOS | `~/Library/Application Support/arg-luna/config.json` |
| Linux | `~/.config/arg-luna/config.json` |

**Service chạy nền khi khởi động:**

| Hệ điều hành | File service | Cơ chế |
|---|---|---|
| Windows | `%APPDATA%\Microsoft\Windows\Start Menu\Programs\Startup\arg-luna.vbs` | Script ẩn `WScript.Shell` gọi `arg-luna serve` (`0, False`) |
| macOS | `~/Library/LaunchAgents/com.arg-luna.gateway.plist` | LaunchAgent cấp user |
| Linux | `~/.config/systemd/user/arg-luna.service` | Unit `systemd --user` |

**Các lệnh quản lý & kiểm tra nhanh:**

```text
arg-luna serve                 # Chạy gateway trực tiếp trên 127.0.0.1:27128 (Ctrl+C sẽ dọn biến HKCU env)
arg-luna status                # Xem đường dẫn config, cấu hình server và số provider dạng JSON
arg-luna doctor                # Kiểm tra cổng 27128, Cloud Code catalog, WinEnv, plugin & probe các model
arg-luna verify                # Kiểm tra chuỗi picker cho App, IDE, Hub, CLI và lệnh `agy models`
arg-luna update [--force]      # Kiểm tra bản phát hành mới trên GitHub Releases (có thể thêm --repo=owner/repo)
arg-luna uninstall --apply     # Gỡ bỏ sạch service, HKCU env, plugin và cấu hình sync (thêm --purge để xóa luôn config.json)
```

</details>

### 2. Kết nối model

Mở **Luna Studio** từ mục **Plugins** trong Antigravity hoặc trên trình duyệt tại **`http://127.0.0.1:27128/studio`**:

- **19 Preset có sẵn:** Vào **Nguồn AI (`Providers`)**, chọn preset (`OpenAI`, `Anthropic`, `OpenRouter`, `DeepSeek`, `Gemini`, `Groq`, `Mistral`, `xAI`, `MiniMax`, `Qwen`, `Kimi`, `Kiro`, `Together`, `Fireworks`, `Cerebras`, `SambaNova`, `SiliconFlow`, `Hugging Face`, `Workers AI`, `Ollama`, `LM Studio`, `vLLM`, `llama.cpp`, ...), nhập API key (lưu mã hóa) hoặc tên biến môi trường và bấm **Thêm provider**.
- **Model chạy trên máy:** Ở Khu vực 2 (**Tự động dò Model chạy Local**), bấm **Quét local** → **Thêm nhanh đã quét** / **Thêm & Đồng bộ tất cả**, hoặc chạy lệnh:
  ```powershell
  arg-luna detect-local --add --sync --json
  ```
- **Custom Provider / Proxy:** Ở Khu vực 3, điền `Provider ID`, `API Format`, `Base URL`, dán key vào `API Key` (hoặc nhập tên biến vào `API Key Env`) rồi lưu để tự động lấy danh sách model qua `/models`.
- **ChatGPT Web OAuth & Multi-Account Pool:** Ở Khu vực 4, đăng nhập ChatGPT Plus/Pro/Team bằng trình duyệt (OAuth PKCE) hoặc gộp nhiều tài khoản để tự xoay vòng.

### 3. Đồng bộ & Khởi động lại Antigravity (hoặc Agent khác)

- Bấm **Áp dụng tích hợp** trong **Luna Studio → Điều phối (`Orchestrate`) → Cầu nối Agent (`Agent Bridge`)** (hoặc chạy `arg-luna sync-antigravity --target=all --apply`). Khi bấm **Gỡ tích hợp**, tool tháo sạch cả 4 điểm (settings, Windows User Env, plugin + sidecar và tự khởi động cùng máy).
- Ngay trong mục **Cầu nối Agent**, anh cũng có thể xem trước (`Preview`), áp dụng (`Apply`) hoặc gỡ (`Remove`) độc lập cho **Claude Code** (`~/.claude/settings.json`), **OpenAI Codex CLI** (`~/.codex/config.toml`) và **OpenCode** (`~/.config/opencode/opencode.jsonc`).
- Đóng hoàn toàn ứng dụng Antigravity (App/IDE) và mở lại (hoặc chạy `%APPDATA%\arg-luna\launch-antigravity.cmd` trên Windows; dùng `arg-luna agy` cho bản CLI).
- Chọn model của bạn (hoặc `Luna <model>` / route `arg-luna/...`) trong danh sách model của Antigravity.

## An toàn tài khoản và điều khoản Antigravity

- **Chỉ dùng client chính thức:** không sửa hay patch `Antigravity.app`, `app.asar` hay `language_server`.
- **Không chạm tới token Google:** không đọc, lưu hay trích xuất Google OAuth token; traffic tới model Google gốc giữ nguyên đường đi chính chủ.
- **Chỉ lắng nghe trên loopback:** Gateway bind cố định tại `127.0.0.1:27128`. Trên Windows, khi `arg-luna serve` chạy, tiến trình mới ghi `CLOUD_CODE_URL`, `GOOGLE_GEMINI_BASE_URL`, `GEMINI_API_BASE_URL`, `AICODE_ENDPOINT_URL` và `GEMINI_API_KEY` (chỉ ghi nếu chưa có sẵn) vào `HKCU\Environment` kèm biến đánh dấu `ARG_LUNA_USER_ENV`, và sẽ tự động gỡ sạch khi tắt gateway (`ARG_LUNA_NO_USER_ENV=1` để tắt hoàn toàn cơ chế này).
- **Backup & gỡ sạch dễ dàng:** trước khi sửa bất kỳ file settings nào đều lưu bản sao dự phòng `*.arg-luna.bak`, từ chối symlink, ghi file atomic, và `arg-luna uninstall --apply` dọn sạch mọi cấu hình đã đồng bộ, plugin lẫn file Startup.
- **Khóa Admin tùy chọn:** Studio mặc định hoạt động ngay trên `127.0.0.1` không cần nhập token; nếu muốn siết chặt hơn có thể đặt `ARG_LUNA_ADMIN_TOKEN` hoặc `ARG_LUNA_REQUIRE_ADMIN_TOKEN=1` để bắt buộc Bearer token bên cạnh lớp kiểm tra CSRF Origin.

## Cách dùng

### Giao diện 5 tab của Luna Studio

| Tab | Chức năng |
|---|---|
| **Danh mục (`Catalog`)** | Tìm kiếm model/provider, lọc `Tất cả / Đang bật / Đang tắt / Miễn phí`, nút **Bật hết / Tắt hết** hàng loạt (rất tiện cho OpenRouter 450+ model), phân trang 10 model/trang, bật/tắt tức thì, chạy **Probe** & **Tool Test**, đặt model mặc định. |
| **Giám sát (`Telemetry`)** | 4 thẻ KPI kèm tỉ lệ `% ok`, biểu đồ SVG `24h`/`14d` chuyển đổi giữa **Request** và **Token**, thanh **Cơ cấu token** (`Đầu vào / Đầu ra / Đã cache`), **Top mô hình**, pill mã HTTP / Endpoint / Circuit breaker, hiệu năng từng provider, bảng request gần đây và **Export JSON / CSV**. |
| **Nguồn AI (`Providers`)** | Chia rõ 5 khu vực: **1. Preset Cloud & Local** (19 preset), **2. Tự động dò Model chạy Local** (Ollama/LM Studio/vLLM/llama.cpp), **3. Custom Provider / Proxy** tự fetch `/models`, **4. Tài khoản, ChatGPT Web OAuth & Multi-Account Pool**, **5. Nhà cung cấp đã kết nối**. |
| **Điều phối (`Orchestrate`)** | **Luồng thực thi (`Live Trace`)** lọc `Tất cả / Lỗi / Stream` dạng bảng chi tiết; **Tuyến & Vai trò (`Route & Slots`)** sơ đồ 4 bước, model mặc định/fallback, slot `Orchestrator / Executor / Swarm`, giới hạn Guardrails; **Cầu nối Agent (`Agent Bridge`)** đồng bộ 4 điểm đối xứng cho Antigravity và tích hợp độc lập cho **Claude Code**, **OpenAI Codex CLI**, **OpenCode**. |
| **Hệ thống (`System`)** | Xuất/nhập cấu hình đã ẩn secret (`JSON` hoặc `Base64`, `Merge` hoặc `Replace`), kiểm tra phiên bản mới, **Nạp lại Config**, **Trạng thái Plugin**, nút **Tắt Studio (`Shutdown`)**, ô nhập Admin token và xem log raw. |

Thanh tiêu đề hỗ trợ chuyển nhanh ngôn ngữ **`EN | VI`**, đổi sáng/tối **`Sáng ↔ Tối`** tức thì, **`Refresh`**, nút nguồn **`Tắt Studio`**, trạng thái gateway và nút **`Save & Apply`**.

### Endpoint HTTP của Gateway

- `POST /v1beta/models/<model>:generateContent`, `:streamGenerateContent` và `:countTokens` (`GET /v1beta/models` liệt kê model đã bật)
- `POST /v1/chat/completions` — OpenAI Chat Completions
- `POST /v1/responses` — OpenAI Responses API
- `POST /v1/messages` — Anthropic Messages API
- `GET /v1/models` & `GET /models` — Danh sách model đã cấu hình
- `POST /v1internal:*`, `POST /v1alpha:*`, `/aicode/*` — Mixed Mode pass-through & inject catalog/experiment cho Cloud Code / AICode (hỗ trợ cả HTTP và TLS loopback trên cổng `27128`)
- `GET /healthz`, `GET /readyz`, `GET /studio`

### Danh sách lệnh CLI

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

## Tài liệu chi tiết

- [Ma trận tương thích (Compatibility Matrix)](docs/COMPATIBILITY.md)
- [Kiến trúc hệ thống (Architecture)](docs/ARCHITECTURE.md)
- [Bảo mật (Security)](docs/SECURITY.md)
- [Mô hình mối đe dọa (Threat Model)](docs/THREAT-MODEL.md)
- [Nguồn gốc Clean-Room (Provenance)](docs/PROVENANCE.md)
- [Quy trình phát hành (Release Guide)](docs/RELEASE.md)
- [Các chặng phát triển (Milestones)](docs/MILESTONE.md)

## Giấy phép & Nguồn gốc

Phát hành theo [giấy phép MIT](LICENSE). Arg-Luna được phát triển độc lập, viết thuần thư viện chuẩn Go — xem [NOTICE](NOTICE) và [docs/PROVENANCE.md](docs/PROVENANCE.md).
