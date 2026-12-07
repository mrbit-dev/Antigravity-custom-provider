package provider

import (
	"encoding/json"

	"arg-luna/internal/protocol"
)

type responseStreamEvent struct {
	Type  string `json:"type"`
	Delta string `json:"delta,omitempty"`
	Text  string `json:"text,omitempty"`
	Item  struct {
		Type      string `json:"type"`
		ID        string `json:"id,omitempty"`
		CallID    string `json:"call_id,omitempty"`
		Name      string `json:"name,omitempty"`
		Arguments string `json:"arguments,omitempty"`
	} `json:"item,omitempty"`
	ItemID   string `json:"item_id,omitempty"`
	Response struct {
		ID    string          `json:"id,omitempty"`
		Usage *protocol.Usage `json:"usage,omitempty"`
	} `json:"response,omitempty"`
	Error *struct {
		Message string `json:"message"`
	} `json:"error,omitempty"`
}

func responsesEvent(f protocol.SSEFrame) protocol.StreamEvent {
	var e responseStreamEvent
	if json.Unmarshal(f.Data, &e) != nil {
		return protocol.StreamEvent{}
	}
	switch e.Type {
	case "response.created":
		return protocol.StreamEvent{Kind: protocol.EventStart, ID: e.Response.ID}
	case "response.output_text.delta":
		d := e.Delta
		if d == "" {
			d = e.Text
		}
		return protocol.StreamEvent{Kind: protocol.EventTextDelta, Text: d}
	case "response.reasoning_summary_text.delta", "response.reasoning_summary.delta":
		d := e.Delta
		if d == "" {
			d = e.Text
		}
		return protocol.StreamEvent{Kind: protocol.EventThinkingDelta, Thinking: d}
	case "response.function_call_arguments.delta":
		id := e.Item.CallID
		if id == "" {
			id = e.ItemID
		}
		call := &protocol.ToolCall{ID: id, Type: "function"}
		call.Function.Name = e.Item.Name
		call.Function.Arguments = e.Delta
		return protocol.StreamEvent{Kind: protocol.EventToolCallDelta, ToolCall: call}
	case "response.completed":
		return protocol.StreamEvent{Kind: protocol.EventDone}
	case "error", "response.failed":
		msg := "Responses API stream error"
		if e.Error != nil && e.Error.Message != "" {
			msg = e.Error.Message
		}
		return protocol.StreamEvent{Kind: protocol.EventError, Error: &protocol.ProviderError{Code: "responses_stream_error", Message: msg}}
	}
	return protocol.StreamEvent{}
}
