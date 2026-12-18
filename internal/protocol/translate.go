package protocol

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strings"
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
	repaired := RepairMessages(r.Messages)
	msgs := make([]map[string]any, 0, len(repaired))
	for _, m := range repaired {
		msgs = append(msgs, toOpenAIMessage(m))
	}
	body := map[string]any{
		"model":    r.Model,
		"messages": msgs,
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
	if eff := ClampReasoningEffort("openai", r.ReasoningEffort); eff != "" {
		body["reasoning_effort"] = eff
	}
	return body
}

func toOpenAIMessage(m Message) map[string]any {
	out := map[string]any{"role": m.Role}
	if m.Name != "" {
		out["name"] = m.Name
	}
	if m.ToolCallID != "" {
		out["tool_call_id"] = m.ToolCallID
	}
	if len(m.ToolCalls) > 0 {
		out["tool_calls"] = m.ToolCalls
	}
	var parts []any
	var textOnly []string
	hasMedia := false
	for _, p := range m.Content {
		switch p.Type {
		case "text":
			parts = append(parts, map[string]any{"type": "text", "text": p.Text})
			textOnly = append(textOnly, p.Text)
		case "image":
			if dataURL := contentDataURL(p); dataURL != "" {
				hasMedia = true
				parts = append(parts, map[string]any{"type": "image_url", "image_url": map[string]string{"url": dataURL}})
			}
		case "audio", "video", "document":
			if p.FileURI != "" {
				hasMedia = true
				parts = append(parts, map[string]any{"type": "text", "text": "[media:" + p.MimeType + " " + p.FileURI + "]"})
			} else if p.Data != "" {
				hasMedia = true
				parts = append(parts, map[string]any{"type": "input_file", "mime_type": p.MimeType, "data": p.Data})
			}
		}
	}
	if hasMedia {
		out["content"] = parts
	} else if len(textOnly) == 1 {
		out["content"] = textOnly[0]
	} else if len(parts) > 0 {
		out["content"] = parts
	} else if len(m.ToolCalls) == 0 {
		out["content"] = ""
	}
	return out
}

func contentDataURL(p ContentPart) string {
	if p.FileURI != "" {
		return p.FileURI
	}
	data := p.Data
	mimeType := p.MimeType
	if data == "" && p.Source != nil {
		data, _ = p.Source["data"].(string)
		if mimeType == "" {
			mimeType, _ = p.Source["media_type"].(string)
		}
	}
	if data == "" {
		return ""
	}
	if strings.HasPrefix(data, "data:") {
		return data
	}
	if mimeType == "" {
		mimeType = "image/png"
	}
	return "data:" + mimeType + ";base64," + data
}

func ToAnthropicRequest(r ChatRequest) AnthropicRequest {
	out := AnthropicRequest{Model: r.Model, MaxTokens: max(1, r.MaxTokens), Temperature: r.Temperature, TopP: r.TopP, Stream: r.Stream, Metadata: r.Metadata}
	var system []AnthropicContent
	repaired := RepairMessages(r.Messages)
	for _, m := range repaired {
		if m.Role == "system" {
			for _, p := range m.Content {
				if p.Type == "text" {
					system = append(system, AnthropicContent{Type: "text", Text: p.Text, CacheControl: p.CacheControl})
				}
			}
			continue
		}
		if m.Role == "tool" {
			var texts []string
			for _, p := range m.Content {
				if p.Text != "" {
					texts = append(texts, p.Text)
				}
			}
			block := AnthropicContent{
				Type:      "tool_result",
				ToolUseID: m.ToolCallID,
				Content:   strings.Join(texts, "\n"),
			}
			if n := len(out.Messages); n > 0 && out.Messages[n-1].Role == "user" && len(out.Messages[n-1].Content) > 0 && out.Messages[n-1].Content[0].Type == "tool_result" {
				out.Messages[n-1].Content = append(out.Messages[n-1].Content, block)
			} else {
				out.Messages = append(out.Messages, AnthropicMessage{Role: "user", Content: []AnthropicContent{block}})
			}
			continue
		}
		am := AnthropicMessage{Role: m.Role}
		for _, p := range m.Content {
			switch p.Type {
			case "text":
				am.Content = append(am.Content, AnthropicContent{Type: "text", Text: p.Text, CacheControl: p.CacheControl})
			case "thinking":
				am.Content = append(am.Content, AnthropicContent{Type: "thinking", Thinking: p.Text, Signature: p.ThoughtSignature, CacheControl: p.CacheControl})
			case "image", "document":
				src := p.Source
				if src == nil && p.Data != "" {
					mimeType := p.MimeType
					if mimeType == "" {
						mimeType = "image/png"
					}
					src = map[string]any{"type": "base64", "media_type": mimeType, "data": p.Data}
				}
				if src != nil {
					am.Content = append(am.Content, AnthropicContent{Type: p.Type, Source: src, CacheControl: p.CacheControl})
				}
			}
		}
		for _, call := range m.ToolCalls {
			var input map[string]any
			_ = json.Unmarshal([]byte(call.Function.Arguments), &input)
			am.Content = append(am.Content, AnthropicContent{Type: "tool_use", ID: call.ID, Name: call.Function.Name, Input: input})
		}
		if len(am.Content) > 0 {
			out.Messages = append(out.Messages, am)
		}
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
