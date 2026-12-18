---
name: arg-luna-gateway
description: Inspect local Arg-Luna gateway status, routes, and stats safely.
---

# Arg-Luna Gateway Skill

1. Check gateway health at `GET http://127.0.0.1:24180/healthz` or MCP `arg_luna_status`.
2. List configured routes via `arg_luna_routes` (or `byom_routes`).
3. Discover local runtimes with `arg-luna detect-local --add --sync`.
