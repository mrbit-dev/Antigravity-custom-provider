package mcp

import (
	"arg-luna/internal/buildinfo"
	"arg-luna/internal/config"
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"strings"
)

type Request struct {
	JSONRPC string         `json:"jsonrpc"`
	ID      any            `json:"id"`
	Method  string         `json:"method"`
	Params  map[string]any `json:"params,omitempty"`
}
type Response struct {
	JSONRPC string `json:"jsonrpc"`
	ID      any    `json:"id,omitempty"`
	Result  any    `json:"result,omitempty"`
	Error   *Error `json:"error,omitempty"`
}
type Error struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

const maxLineBytes = 2 << 20

func Serve(in io.Reader, out io.Writer, cfg config.Config) error {
	sc := bufio.NewScanner(in)
	sc.Buffer(make([]byte, 4096), maxLineBytes)
	enc := json.NewEncoder(out)
	for sc.Scan() {
		var req Request
		if err := json.Unmarshal(sc.Bytes(), &req); err != nil {
			if err := enc.Encode(Response{JSONRPC: "2.0", Error: &Error{Code: -32700, Message: "parse error"}}); err != nil {
				return err
			}
			continue
		}
		resp := HandleRequest(req, cfg)
		if req.ID != nil && resp.JSONRPC != "" {
			if err := enc.Encode(resp); err != nil {
				return err
			}
		}
	}
	if err := sc.Err(); err != nil {
		return fmt.Errorf("MCP input: %w", err)
	}
	return nil
}

func HandleRequest(req Request, cfg config.Config) Response {
	r := Response{JSONRPC: "2.0", ID: req.ID}
	if req.JSONRPC != "2.0" {
		r.Error = &Error{Code: -32600, Message: "invalid Request"}
		return r
	}
	switch req.Method {
	case "initialize":
		r.Result = map[string]any{"protocolVersion": "2024-11-05", "capabilities": map[string]any{"tools": map[string]any{}}, "serverInfo": map[string]string{"name": "arg-luna", "version": buildinfo.Version}}
	case "notifications/initialized":
		r.Result = map[string]any{}
	case "ping":
		r.Result = map[string]any{}
	case "tools/list":
		r.Result = map[string]any{"tools": []any{
			map[string]any{"name": "arg_luna_status", "description": "Read-only gateway status", "inputSchema": map[string]any{"type": "object"}},
			map[string]any{"name": "arg_luna_stats", "description": "Read-only gateway statistics", "inputSchema": map[string]any{"type": "object"}},
			map[string]any{"name": "arg_luna_routes", "description": "Read-only configured model routes", "inputSchema": map[string]any{"type": "object"}},
			map[string]any{"name": "byom_status", "description": "Compatibility alias for arg_luna_status", "inputSchema": map[string]any{"type": "object"}},
			map[string]any{"name": "byom_stats", "description": "Compatibility alias for arg_luna_stats", "inputSchema": map[string]any{"type": "object"}},
			map[string]any{"name": "byom_routes", "description": "Compatibility alias for arg_luna_routes", "inputSchema": map[string]any{"type": "object"}},
		}}
	case "tools/call":
		r.Result = callTool(req.Params, cfg)
	default:
		r.Error = &Error{Code: -32601, Message: "method not found"}
	}
	return r
}

func enabledProviders(c config.Config) int {
	n := 0
	for _, p := range c.Providers {
		if p.Enabled {
			n++
		}
	}
	return n
}

func callTool(p map[string]any, c config.Config) map[string]any {
	name, _ := p["name"].(string)
	var text string
	switch name {
	case "arg_luna_status", "byom_status":
		text = fmt.Sprintf("service=arg-luna providers=%d host=%s port=%d", len(c.Providers), c.Server.Host, c.Server.Port)
	case "arg_luna_stats", "byom_stats":
		text = fmt.Sprintf("providers=%d enabled=%d", len(c.Providers), enabledProviders(c))
	case "arg_luna_routes", "byom_routes":
		var routes []string
		for _, pc := range c.Providers {
			if !pc.Enabled {
				continue
			}
			for _, m := range pc.Models {
				if m.Enabled {
					routes = append(routes, pc.ID+"/"+m.ID)
				}
			}
		}
		text = strings.Join(routes, "\n")
	default:
		return map[string]any{"isError": true, "content": []any{map[string]string{"type": "text", "text": "unknown tool"}}}
	}
	if len(text) > maxLineBytes {
		text = text[:maxLineBytes]
	}
	return map[string]any{"content": []any{map[string]string{"type": "text", "text": text}}}
}
