# Release and installer policy

- Release artifacts are built from a pinned commit with a pinned Go toolchain.
- `arg-luna release-manifest --dir=dist --version=...` writes a deterministic JSON manifest and SHA-256 list; manifest/checksum files are excluded from their own artifact set.
- `arg-luna release-verify --dir=dist --manifest=dist/manifest.json` verifies artifact hashes and rejects missing, tampered or traversal paths.
- `arg-luna release-metadata --dir=dist --version=...` emits deterministic provenance metadata and SPDX-like SBOM metadata. These are descriptive metadata, not cryptographic signatures.
- CI runs formatting, unit tests, vet, race tests and all six cross-build targets.
- Each public artifact must have SHA-256 checksums and, before distribution, a signed manifest and SBOM.
- Cross-build targets are provided for Windows/Linux/macOS amd64 and arm64.
- Remote installers must download a pinned version and fail closed when checksum/signature verification is missing or mismatched. No remote installer is currently enabled.
- Local `install.ps1` and `install.sh` build from checked-out source. They do not download code, elevate privileges, edit shell startup files, install services, or mutate Antigravity settings automatically.
- Antigravity synchronization is dry-run by default; actual mutation requires explicit `sync-antigravity --apply`.
- Service descriptors and lifecycle files are dry-run by default. Install uses ownership checks, atomic writes, backup and verification. `service-install --apply` and `service-uninstall --apply` explicitly invoke platform registration commands; without `--apply`, no OS mutation occurs.
- Signed artifacts, SBOM generation, CI provenance, remote pinned download installers and trusted signing-key distribution remain release-gated work.
