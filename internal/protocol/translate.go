package protocol

import (
	"bytes"
	"encoding/json"
	"fmt"
)

func validateChatRequest(r ChatRequest) error {
	if r.Model == "" {
		return fmt.Errorf("model is required")
	}
	if len(r.Messages) == 0 {
		return fmt.Errorf("messages are required")
	}
	for i, m := range r.Messages {
		if m.Role == "" {
			return fmt.Errorf("messages[%d].role is required", i)
		}
		if len(m.Content) == 0 && len(m.ToolCalls) == 0 {
			return fmt.Errorf("messages[%d].content is required", i)
		}
	}
	return nil
}

func DecodeStrict(data []byte, dst any) error {
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		return err
	}
	var extra any
	if err := dec.Decode(&extra); err != nil && err.Error() == "EOF" {
		return nil
	} else if err != nil {
		return fmt.Errorf("multiple JSON values: %w", err)
	}
	return fmt.Errorf("multiple JSON values")
}

func ToOpenAIRequest(r ChatRequest) map[string]any {
	body := map[string]any{
		"model":    r.Model,
		"messages": r.Messages,
		"stream":   r.Stream,
	}
	if r.MaxTokens > 0 {
		body["max_tokens"] = r.MaxTokens
	}
	if r.Temperature != nil {
		body["temperature"] = r.Temperature
	}
	if r.TopP != nil {
		body["top_p"] = r.TopP
	}
	if len(r.Stop) > 0 {
		body["stop"] = r.Stop
	}
	if len(r.Tools) > 0 {
		body["tools"] = r.Tools
	}
	if len(r.ToolChoice) > 0 {
		body["tool_choice"] = json.RawMessage(r.ToolChoice)
	}
	if len(r.ResponseFormat) > 0 {
		body["response_format"] = json.RawMessage(r.ResponseFormat)
	}
	if r.ReasoningEffort != "" {
		body["reasoning_effort"] = r.ReasoningEffort
	}
	return body
}

func ToAnthropicRequest(r ChatRequest) AnthropicRequest {
	out := AnthropicRequest{Model: r.Model, MaxTokens: max(1, r.MaxTokens), Temperature: r.Temperature, TopP: r.TopP, Stream: r.Stream, Metadata: r.Metadata}
	var system []AnthropicContent
	for _, m := range r.Messages {
		if m.Role == "system" {
			for _, p := range m.Content {
				if p.Type == "text" {
					system = append(system, AnthropicContent{Type: "text", Text: p.Text})
				}
			}
			continue
		}
		am := AnthropicMessage{Role: m.Role}
		for _, p := range m.Content {
			switch p.Type {
			case "text":
				am.Content = append(am.Content, AnthropicContent{Type: "text", Text: p.Text})
			case "image":
				am.Content = append(am.Content, AnthropicContent{Type: "image", Source: p.Source})
			}
		}
		for _, call := range m.ToolCalls {
			var input map[string]any
			_ = json.Unmarshal([]byte(call.Function.Arguments), &input)
			am.Content = append(am.Content, AnthropicContent{Type: "tool_use", ID: call.ID, Name: call.Function.Name, Input: input})
		}
		if m.ToolCallID != "" {
			am.Content = append(am.Content, AnthropicContent{Type: "tool_result", ToolUseID: m.ToolCallID})
		}
		out.Messages = append(out.Messages, am)
	}
	if len(system) > 0 {
		out.System, _ = json.Marshal(system)
	}
	for _, tool := range r.Tools {
		out.Tools = append(out.Tools, AnthropicTool{Name: tool.Function.Name, Description: tool.Function.Description, InputSchema: tool.Function.Parameters})
	}
	return out
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}
