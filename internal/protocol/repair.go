package protocol

import (
	"encoding/json"
	"fmt"
	"strings"
)

type pendingCall struct {
	id   string
	name string
}

// RepairMessages normalizes tool calls and tool results across turns:
// - synthesizes missing tool_call IDs and repairs malformed/empty JSON arguments to "{}"
// - drops orphaned tool messages without a preceding open tool call
// - inserts synthetic error tool results if a non-tool message follows unanswered tool calls
func RepairMessages(msgs []Message) []Message {
	if len(msgs) == 0 {
		return nil
	}
	out := make([]Message, 0, len(msgs))
	var pending []pendingCall

	flushPending := func() {
		for _, p := range pending {
			out = append(out, Message{
				Role:       "tool",
				ToolCallID: p.id,
				Name:       p.name,
				Content:    []ContentPart{{Type: "text", Text: `{"error":"tool call interrupted or missing result"}`}},
			})
		}
		pending = nil
	}

	for msgIdx, orig := range msgs {
		m := cloneMessage(orig)
		if m.Role == "tool" {
			if len(pending) == 0 {
				// Orphaned tool result without an open assistant tool call.
				continue
			}
			idx := -1
			if m.ToolCallID == "" {
				if m.Name != "" {
					for i, p := range pending {
						if p.name == m.Name {
							idx = i
							break
						}
					}
				}
				if idx < 0 {
					idx = 0
				}
				m.ToolCallID = pending[idx].id
				if m.Name == "" {
					m.Name = pending[idx].name
				}
			} else {
				for i, p := range pending {
					if p.id == m.ToolCallID {
						idx = i
						break
					}
				}
				if idx < 0 && m.Name != "" {
					for i, p := range pending {
						if p.name == m.Name {
							idx = i
							m.ToolCallID = p.id
							break
						}
					}
				}
			}
			if idx < 0 {
				// Unmatched tool_call_id; drop orphan to avoid upstream HTTP 400.
				continue
			}
			pending = append(pending[:idx], pending[idx+1:]...)
			if len(m.Content) == 0 {
				m.Content = []ContentPart{{Type: "text", Text: "{}"}}
			}
			out = append(out, m)
			continue
		}

		if len(pending) > 0 {
			flushPending()
		}

		if len(m.ToolCalls) > 0 {
			for callIdx := range m.ToolCalls {
				call := &m.ToolCalls[callIdx]
				if call.Type == "" {
					call.Type = "function"
				}
				if strings.TrimSpace(call.ID) == "" {
					call.ID = fmt.Sprintf("call_luna_%d_%d", msgIdx, callIdx)
				}
				call.Function.Arguments = normalizeJSONArgs(call.Function.Arguments)
				pending = append(pending, pendingCall{id: call.ID, name: call.Function.Name})
			}
		}
		out = append(out, m)
	}
	return out
}

func cloneMessage(m Message) Message {
	out := m
	if len(m.Content) > 0 {
		out.Content = append([]ContentPart(nil), m.Content...)
	}
	if len(m.ToolCalls) > 0 {
		out.ToolCalls = append([]ToolCall(nil), m.ToolCalls...)
	}
	return out
}

func normalizeJSONArgs(raw string) string {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" || !json.Valid([]byte(trimmed)) {
		return "{}"
	}
	return trimmed
}

// ClampReasoningEffort normalizes extended effort levels ("max", "ultra", "minimal")
// to the nearest value supported by the target provider API.
func ClampReasoningEffort(api, effort string) string {
	e := strings.ToLower(strings.TrimSpace(effort))
	if e == "" {
		return ""
	}
	switch strings.ToLower(strings.TrimSpace(api)) {
	case "openai", "openai-compatible", "openai-responses":
		switch e {
		case "minimal", "low":
			return "low"
		case "medium":
			return "medium"
		case "high", "max", "ultra":
			return "high"
		}
	case "anthropic", "anthropic-messages":
		switch e {
		case "minimal", "low":
			return "low"
		case "medium":
			return "medium"
		case "high", "max", "ultra":
			return "high"
		}
	case "gemini":
		switch e {
		case "minimal":
			return "low"
		case "low", "medium", "high":
			return e
		case "max", "ultra":
			return "high"
		}
	}
	return e
}
