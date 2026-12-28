package buildinfo

// Version is the semantic version reported by CLI, server overview, and MCP.
// It may be overridden at link time via -ldflags "-X arg-luna/internal/buildinfo.Version=...".
var Version = "0.1.11"
