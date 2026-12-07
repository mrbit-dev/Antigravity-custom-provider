package protocol

import "encoding/json"

type StreamEventKind string

const (
	EventStart         StreamEventKind = "start"
	EventTextDelta     StreamEventKind = "text_delta"
	EventThinkingDelta StreamEventKind = "thinking_delta"
	EventToolCallDelta StreamEventKind = "tool_call_delta"
	EventUsage         StreamEventKind = "usage"
	EventDone          StreamEventKind = "done"
	EventError         StreamEventKind = "error"
)

type StreamEvent struct {
	Kind          StreamEventKind `json:"kind"`
	ID            string          `json:"id,omitempty"`
	Index         int             `json:"index,omitempty"`
	Text          string          `json:"text,omitempty"`
	Thinking      string          `json:"thinking,omitempty"`
	ToolCall      *ToolCall       `json:"tool_call,omitempty"`
	ToolCallDelta string          `json:"tool_call_delta,omitempty"`
	Usage         *Usage          `json:"usage,omitempty"`
	FinishReason  string          `json:"finish_reason,omitempty"`
	Error         *ProviderError  `json:"error,omitempty"`
}

func (e StreamEvent) JSON() []byte { b, _ := json.Marshal(e); return b }
