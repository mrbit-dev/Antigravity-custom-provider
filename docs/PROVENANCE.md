# Provenance and compatibility ledger

## Project boundary

`arg-luna` is an independent implementation. The initial code was written in this repository and does not copy upstream source files, tests, plugin assets, branding, screenshots, or credential stores.

## Protocol & architecture ledger

- Implementation stack: 100% pure Go 1.22+ standard library with zero external module dependencies (`go.mod`).
- Target interfaces: Public Antigravity sidecar SDK (`sidecar_sdk`), Gemini v1beta REST/SSE schemas, OpenAI Chat Completions & Responses APIs, Anthropic Messages API, and explicit provider adapters.
- Design boundary: Clean-room original implementation written independently; no third-party source files, branding, screenshots, or credential stores are copied.

## Reuse policy

If a future contribution imports code or assets, record the exact upstream URL/commit, file hash, author/copyright, license, dependency notices, and reviewer approval here and in `NOTICE`. Kiro material identified as ported from another project requires a separate provenance and license review before any implementation is reused. Google/Antigravity/Gemini, OpenAI/ChatGPT, Anthropic/Claude, and Kiro names are compatibility references only; this project is not endorsed by those organizations.

## Release artifacts

Every release must include a dependency/license inventory, SBOM, checksums, and provenance manifest. Mutable `latest` installers and remote script execution are not trusted build inputs.

## Provider terms

Provider APIs and OAuth/account features are subject to their own terms, privacy rules, quotas, and authorization requirements. Feature parity does not grant permission to scrape credentials, bypass quotas, impersonate first-party clients, or export provider tokens.

Last reviewed: 2026-12-05.
- [ ] Pin audited upstream commit before selective reuse.
- [ ] Review third-party/plugin/Kiro provenance.
- [ ] Generate SBOM and license scan.
- [ ] Obtain provider/API/Antigravity legal review before enabling credential or settings integrations.
