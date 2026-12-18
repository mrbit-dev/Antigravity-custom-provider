package protocol

import (
	"encoding/json"
	"fmt"
	"strings"
)

type AnthropicRequest struct {
	Model       string             `json:"model"`
	Messages    []AnthropicMessage `json:"messages"`
	System      json.RawMessage    `json:"system,omitempty"`
	MaxTokens   int                `json:"max_tokens"`
	Temperature *float64           `json:"temperature,omitempty"`
	TopP        *float64           `json:"top_p,omitempty"`
	Stream      bool               `json:"stream,omitempty"`
	Tools       []AnthropicTool    `json:"tools,omitempty"`
	Metadata    map[string]any     `json:"metadata,omitempty"`
}

type AnthropicMessage struct {
	Role    string             `json:"role"`
	Content []AnthropicContent `json:"content"`
}

// UnmarshalJSON accepts Anthropic's shorthand string content and block arrays.
func (m *AnthropicMessage) UnmarshalJSON(data []byte) error {
	var raw struct {
		Role    string          `json:"role"`
		Content json.RawMessage `json:"content"`
	}
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	m.Role = raw.Role
	if len(raw.Content) == 0 || string(raw.Content) == "null" {
		return nil
	}
	if raw.Content[0] == '"' {
		var text string
		if err := json.Unmarshal(raw.Content, &text); err != nil {
			return err
		}
		m.Content = []AnthropicContent{{Type: "text", Text: text}}
		return nil
	}
	return json.Unmarshal(raw.Content, &m.Content)
}

type AnthropicTool struct {
	Name        string         `json:"name"`
	Description string         `json:"description,omitempty"`
	InputSchema map[string]any `json:"input_schema"`
}

type AnthropicContent struct {
	Type         string         `json:"type"`
	Text         string         `json:"text,omitempty"`
	Thinking     string         `json:"thinking,omitempty"`
	Signature    string         `json:"signature,omitempty"`
	ID           string         `json:"id,omitempty"`
	Name         string         `json:"name,omitempty"`
	Input        map[string]any `json:"input,omitempty"`
	ToolUseID    string         `json:"tool_use_id,omitempty"`
	Content      any            `json:"content,omitempty"`
	Source       map[string]any `json:"source,omitempty"`
	CacheControl map[string]any `json:"cache_control,omitempty"`
}

type AnthropicResponse struct {
	ID         string             `json:"id"`
	Type       string             `json:"type"`
	Role       string             `json:"role"`
	Content    []AnthropicContent `json:"content"`
	Model      string             `json:"model"`
	StopReason string             `json:"stop_reason,omitempty"`
	Usage      AnthropicUsage     `json:"usage,omitempty"`
}

type AnthropicUsage struct {
	InputTokens              int `json:"input_tokens"`
	OutputTokens             int `json:"output_tokens"`
	CacheCreationInputTokens int `json:"cache_creation_input_tokens,omitempty"`
	CacheReadInputTokens     int `json:"cache_read_input_tokens,omitempty"`
}

func FromAnthropicRequest(in AnthropicRequest) (ChatRequest, error) {
	r := ChatRequest{Model: in.Model, MaxTokens: in.MaxTokens, Temperature: in.Temperature, TopP: in.TopP, Stream: in.Stream, Metadata: in.Metadata}
	for _, tool := range in.Tools {
		r.Tools = append(r.Tools, Tool{Type: "function", Function: FunctionSchema{Name: tool.Name, Description: tool.Description, Parameters: tool.InputSchema}})
	}
	if len(in.System) > 0 {
		var blocks []AnthropicContent
		if in.System[0] == '"' {
			var text string
			if err := json.Unmarshal(in.System, &text); err != nil {
				return r, err
			}
			blocks = []AnthropicContent{{Type: "text", Text: text}}
		} else if err := json.Unmarshal(in.System, &blocks); err != nil {
			return r, fmt.Errorf("invalid system content: %w", err)
		}
		r.Messages = append(r.Messages, anthropicBlocksToMessages("system", blocks)...)
	}
	for _, m := range in.Messages {
		r.Messages = append(r.Messages, anthropicBlocksToMessages(m.Role, m.Content)...)
	}
	return r, validateChatRequest(r)
}

func extractAnthropicToolResultText(content any) string {
	switch v := content.(type) {
	case string:
		return v
	case []any:
		var parts []string
		for _, item := range v {
			if obj, ok := item.(map[string]any); ok {
				if txt, ok := obj["text"].(string); ok && txt != "" {
					parts = append(parts, txt)
					continue
				}
			}
			if raw, err := json.Marshal(item); err == nil {
				parts = append(parts, string(raw))
			}
		}
		return strings.Join(parts, "\n")
	case nil:
		return "{}"
	default:
		raw, err := json.Marshal(v)
		if err != nil {
			return "{}"
		}
		return string(raw)
	}
}

func anthropicBlocksToMessages(role string, blocks []AnthropicContent) []Message {
	m := Message{Role: role}
	var toolMsgs []Message
	for _, b := range blocks {
		switch b.Type {
		case "text":
			m.Content = append(m.Content, ContentPart{Type: "text", Text: b.Text, CacheControl: b.CacheControl})
		case "thinking":
			text := b.Thinking
			if text == "" {
				text = b.Text
			}
			m.Content = append(m.Content, ContentPart{Type: "thinking", Text: text, ThoughtSignature: b.Signature, CacheControl: b.CacheControl})
		case "image", "document":
			mimeType, _ := b.Source["media_type"].(string)
			data, _ := b.Source["data"].(string)
			m.Content = append(m.Content, ContentPart{Type: b.Type, MimeType: mimeType, Data: data, Source: b.Source, CacheControl: b.CacheControl})
		case "tool_use":
			call := ToolCall{ID: b.ID, Type: "function"}
			call.Function.Name, _ = b.Input["name"].(string)
			if call.Function.Name == "" {
				call.Function.Name = b.Name
			}
			args, _ := json.Marshal(b.Input)
			call.Function.Arguments = normalizeJSONArgs(string(args))
			m.ToolCalls = append(m.ToolCalls, call)
		case "tool_result":
			toolMsgs = append(toolMsgs, Message{
				Role:       "tool",
				ToolCallID: b.ToolUseID,
				Content:    []ContentPart{{Type: "text", Text: extractAnthropicToolResultText(b.Content), CacheControl: b.CacheControl}},
			})
		}
	}
	var out []Message
	if len(m.Content) > 0 || len(m.ToolCalls) > 0 {
		out = append(out, m)
	}
	out = append(out, toolMsgs...)
	if len(out) == 0 {
		out = append(out, m)
	}
	return out
}

func FromAnthropic(data AnthropicResponse) (ChatResponse, error) {
	r := ChatResponse{
		ID:    data.ID,
		Model: data.Model,
		Usage: Usage{
			InputTokens:         data.Usage.InputTokens,
			OutputTokens:        data.Usage.OutputTokens,
			CachedTokens:        data.Usage.CacheReadInputTokens,
			CacheCreationTokens: data.Usage.CacheCreationInputTokens,
		},
	}
	choice := Choice{Index: 0, Message: Message{Role: "assistant"}, FinishReason: data.StopReason}
	for _, c := range data.Content {
		switch c.Type {
		case "text":
			choice.Message.Content = append(choice.Message.Content, ContentPart{Type: "text", Text: c.Text})
		case "tool_use":
			args, _ := json.Marshal(c.Input)
			call := ToolCall{ID: c.ID, Type: "function"}
			call.Function.Name = c.Name
			call.Function.Arguments = string(args)
			choice.Message.ToolCalls = append(choice.Message.ToolCalls, call)
		case "thinking":
			text := c.Thinking
			if text == "" {
				text = c.Text
			}
			choice.Message.Content = append(choice.Message.Content, ContentPart{Type: "thinking", Text: text, ThoughtSignature: c.Signature})
		}
	}
	if len(choice.Message.Content) == 0 && len(choice.Message.ToolCalls) == 0 {
		return r, fmt.Errorf("provider returned no usable content")
	}
	r.Choices = append(r.Choices, choice)
	r.Usage.TotalTokens = r.Usage.InputTokens + r.Usage.OutputTokens
	return r, nil
}

func ToAnthropicResponse(r ChatResponse) AnthropicResponse {
	out := AnthropicResponse{
		ID:    r.ID,
		Type:  "message",
		Role:  "assistant",
		Model: r.Model,
		Usage: AnthropicUsage{
			InputTokens:              r.Usage.InputTokens,
			OutputTokens:             r.Usage.OutputTokens,
			CacheCreationInputTokens: r.Usage.CacheCreationTokens,
			CacheReadInputTokens:     r.Usage.CachedTokens,
		},
	}
	if len(r.Choices) > 0 {
		out.StopReason = r.Choices[0].FinishReason
	}
	for _, choice := range r.Choices {
		for _, p := range choice.Message.Content {
			switch p.Type {
			case "thinking":
				out.Content = append(out.Content, AnthropicContent{Type: "thinking", Thinking: p.Text, Signature: p.ThoughtSignature})
			case "text":
				out.Content = append(out.Content, AnthropicContent{Type: "text", Text: p.Text})
			}
		}
		for _, call := range choice.Message.ToolCalls {
			var input map[string]any
			_ = json.Unmarshal([]byte(call.Function.Arguments), &input)
			out.Content = append(out.Content, AnthropicContent{Type: "tool_use", ID: call.ID, Name: call.Function.Name, Input: input})
		}
	}
	return out
}
