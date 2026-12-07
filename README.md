# arg-luna

`arg-luna` is an independent, local-first LLM gateway for routing Google Antigravity-compatible Gemini requests to external or local model providers. It includes tested protocol streaming, guarded Cloud Code/catalog proxying, dry-run-first Antigravity sync, generic OAuth/OIDC foundations, Kiro event streaming, read-only MCP/plugin surfaces, service descriptors, and deterministic release manifests. Provider-specific identity integrations, native Cloud Code gRPC parity, full Studio, OS service registration, and signed release distribution remain explicitly partial; see the compatibility matrix.

## Current scope

- Loopback HTTP gateway at `127.0.0.1:24180`.
- Gemini `generateContent`, local compatibility `countTokens`, and `streamGenerateContent`.
- OpenAI Chat Completions, Anthropic Messages, OpenAI Responses, and configured Kiro event-stream adapters.
- Thinking/reasoning delta preservation across supported streaming adapters.
- Cloud Code opt-in HTTPS proxy/catalog merge, JSONC-safe Antigravity sync, PKCE/OIDC verification foundations, service lifecycle descriptors, plugin/MCP bounds, and release manifests.
- Model aliases, bounded retries, fallback routing, and a circuit breaker.
- Strict request-size limits, URL validation, secret redaction, request IDs, graceful shutdown, and no prompt logging by default.
- JSON status and doctor commands.
- Read-only MCP JSON-RPC over stdio (`arg-luna mcp`).
- Explicit dry-run Antigravity model sync (`arg-luna sync-antigravity`; mutation requires `--apply`).
- Authenticated admin/control routes when `ARG_LUNA_ADMIN_TOKEN` is configured.

## Quick start

```powershell
go run ./cmd/arg-luna serve
```

The default config path is under the operating system user config directory. Set `ARG_LUNA_CONFIG` to use an explicit file. When no config exists, arg-luna uses secure defaults; add providers and models to the JSON file before sending traffic.

```powershell
$env:OPENROUTER_API_KEY = '...'
arg-luna doctor --json
```

Example config shape:

```json
{
  "schemaVersion": 1,
  "server": { "host": "127.0.0.1", "port": 24180 },
  "providers": [
    {
      "id": "local-openai",
      "api": "openai",
      "baseUrl": "http://127.0.0.1:11434/v1",
      "apiKeyEnv": "",
      "models": [{ "id": "llama3.2", "alias": "luna-local" }]
    }
  ],
  "routing": { "defaultModel": "luna-local", "fallbackEnabled": true }
}
```

## Security defaults

- The listener binds to loopback unless explicitly changed in a future authenticated mode.
- Remote upstreams must use HTTPS. Plain HTTP is allowed only for loopback/private development endpoints.
- API keys are read from environment variables and are never written to the config file.
- Prompt bodies are not logged or persisted.
- Provider errors are sanitized before they are returned to clients or recorded in telemetry.

## Development

```powershell
go test ./...
go test -race ./...
go vet ./...
```

Read [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md) and [docs/SECURITY.md](docs/SECURITY.md) before adding Antigravity integration or authentication.

## License

MIT. See [LICENSE](LICENSE). The initial implementation is original and does not copy upstream source code; see [NOTICE](NOTICE).
