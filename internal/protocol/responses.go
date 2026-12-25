package protocol

import (
	"encoding/json"
	"fmt"
	"strings"
)

type ResponsesReasoning struct {
	Effort string `json:"effort,omitempty"`
}

type ResponsesRequest struct {
	Model           string              `json:"model"`
	Input           json.RawMessage     `json:"input"`
	Instructions    string              `json:"instructions,omitempty"`
	MaxOutputTokens int                 `json:"max_output_tokens,omitempty"`
	Temperature     *float64            `json:"temperature,omitempty"`
	Store           *bool               `json:"store,omitempty"`
	Reasoning       *ResponsesReasoning `json:"reasoning,omitempty"`
	Stream          bool                `json:"stream,omitempty"`
	Tools           []any               `json:"tools,omitempty"`
}

type ResponsesResponse struct {
	ID     string             `json:"id"`
	Object string             `json:"object"`
	Model  string             `json:"model"`
	Output []ResponsesItem    `json:"output"`
	Usage  ResponsesUsage     `json:"usage,omitempty"`
	Error  *ResponsesAPIError `json:"error,omitempty"`
}

type ResponsesItem struct {
	Type      string             `json:"type"`
	Role      string             `json:"role,omitempty"`
	Status    string             `json:"status,omitempty"`
	Content   []ResponsesContent `json:"content,omitempty"`
	Summary   []ResponsesContent `json:"summary,omitempty"`
	ID        string             `json:"id,omitempty"`
	CallID    string             `json:"call_id,omitempty"`
	Name      string             `json:"name,omitempty"`
	Arguments string             `json:"arguments,omitempty"`
}

type ResponsesContent struct {
	Type        string `json:"type"`
	Text        string `json:"text,omitempty"`
	Refusal     string `json:"refusal,omitempty"`
	Annotations []any  `json:"annotations,omitempty"`
}
type ResponsesUsageDetails struct {
	CachedTokens    int `json:"cached_tokens,omitempty"`
	ReasoningTokens int `json:"reasoning_tokens,omitempty"`
}
type ResponsesUsage struct {
	InputTokens         int                   `json:"input_tokens"`
	OutputTokens        int                   `json:"output_tokens"`
	TotalTokens         int                   `json:"total_tokens"`
	InputTokensDetails  ResponsesUsageDetails `json:"input_tokens_details,omitempty"`
	OutputTokensDetails ResponsesUsageDetails `json:"output_tokens_details,omitempty"`
}
type ResponsesAPIError struct {
	Type    string `json:"type"`
	Code    string `json:"code,omitempty"`
	Message string `json:"message"`
}

func FromResponses(data ResponsesResponse) (ChatResponse, error) {
	if data.Error != nil {
		return ChatResponse{}, &ProviderError{Code: data.Error.Code, Message: data.Error.Message}
	}
	r := ChatResponse{
		ID:    data.ID,
		Model: data.Model,
		Usage: Usage{
			InputTokens:     data.Usage.InputTokens,
			OutputTokens:    data.Usage.OutputTokens,
			TotalTokens:     data.Usage.TotalTokens,
			CachedTokens:    data.Usage.InputTokensDetails.CachedTokens,
			ReasoningTokens: data.Usage.OutputTokensDetails.ReasoningTokens,
		},
	}
	var pendingThinking []ContentPart
	for _, item := range data.Output {
		switch item.Type {
		case "reasoning":
			for _, s := range item.Summary {
				if s.Text != "" {
					pendingThinking = append(pendingThinking, ContentPart{Type: "thinking", Text: s.Text})
				}
			}
			for _, c := range item.Content {
				if c.Text != "" {
					pendingThinking = append(pendingThinking, ContentPart{Type: "thinking", Text: c.Text})
				}
			}
		case "message":
			choice := Choice{Index: len(r.Choices), Message: Message{Role: item.Role}}
			if choice.Message.Role == "" {
				choice.Message.Role = "assistant"
			}
			if len(pendingThinking) > 0 {
				choice.Message.Content = append(choice.Message.Content, pendingThinking...)
				pendingThinking = nil
			}
			for _, c := range item.Content {
				switch c.Type {
				case "output_text", "text":
					choice.Message.Content = append(choice.Message.Content, ContentPart{Type: "text", Text: c.Text})
					for _, rawAnn := range c.Annotations {
						if ann, ok := rawAnn.(map[string]any); ok {
							title, _ := ann["title"].(string)
							u, _ := ann["url"].(string)
							txt, _ := ann["text"].(string)
							if u != "" || title != "" {
								choice.Citations = append(choice.Citations, Citation{Title: title, URL: u, Text: txt})
							}
						}
					}
				case "refusal":
					if c.Refusal != "" {
						choice.Refusal = c.Refusal
					} else if c.Text != "" {
						choice.Refusal = c.Text
					}
				}
			}
			if len(choice.Message.Content) > 0 || choice.Refusal != "" {
				r.Choices = append(r.Choices, choice)
			}
		case "function_call":
			choice := Choice{Index: len(r.Choices), Message: Message{Role: "assistant"}}
			if len(pendingThinking) > 0 {
				choice.Message.Content = append(choice.Message.Content, pendingThinking...)
				pendingThinking = nil
			}
			call := ToolCall{ID: item.CallID, Type: "function"}
			call.Function.Name = item.Name
			call.Function.Arguments = item.Arguments
			choice.Message.ToolCalls = []ToolCall{call}
			r.Choices = append(r.Choices, choice)
		}
	}
	if len(r.Choices) == 0 && len(pendingThinking) > 0 {
		r.Choices = append(r.Choices, Choice{Index: 0, Message: Message{Role: "assistant", Content: pendingThinking}})
	}
	if len(r.Choices) == 0 {
		return r, fmt.Errorf("Responses API returned no output choices")
	}
	return r, nil
}

func FromResponsesRequest(in ResponsesRequest) (ChatRequest, error) {
	r := ChatRequest{Model: in.Model, MaxTokens: in.MaxOutputTokens, Temperature: in.Temperature, Stream: in.Stream}
	if in.Reasoning != nil && in.Reasoning.Effort != "" {
		r.ReasoningEffort = ClampReasoningEffort("openai-responses", in.Reasoning.Effort)
	}
	if in.Instructions != "" {
		r.Messages = append(r.Messages, Message{Role: "system", Content: []ContentPart{{Type: "text", Text: in.Instructions}}})
	}
	if len(in.Input) > 0 {
		var messages []Message
		if err := json.Unmarshal(in.Input, &messages); err != nil {
			var text string
			if err2 := json.Unmarshal(in.Input, &text); err2 != nil {
				return r, fmt.Errorf("invalid Responses input: %w", err)
			}
			messages = []Message{{Role: "user", Content: []ContentPart{{Type: "text", Text: text}}}}
		}
		r.Messages = append(r.Messages, messages...)
	}
	for _, raw := range in.Tools {
		if obj, ok := raw.(map[string]any); ok {
			name, _ := obj["name"].(string)
			desc, _ := obj["description"].(string)
			params, _ := obj["parameters"].(map[string]any)
			r.Tools = append(r.Tools, Tool{Type: "function", Function: FunctionSchema{Name: name, Description: desc, Parameters: params}})
		}
	}
	return r, validateChatRequest(r)
}

func ToResponsesResponse(r ChatResponse) ResponsesResponse {
	out := ResponsesResponse{
		ID:     r.ID,
		Object: "response",
		Model:  r.Model,
		Usage: ResponsesUsage{
			InputTokens:         r.Usage.InputTokens,
			OutputTokens:        r.Usage.OutputTokens,
			TotalTokens:         r.Usage.TotalTokens,
			InputTokensDetails:  ResponsesUsageDetails{CachedTokens: r.Usage.CachedTokens},
			OutputTokensDetails: ResponsesUsageDetails{ReasoningTokens: r.Usage.ReasoningTokens},
		},
	}
	for _, choice := range r.Choices {
		var reasoningSummary []ResponsesContent
		item := ResponsesItem{Type: "message", Role: choice.Message.Role, Status: "completed"}
		for _, p := range choice.Message.Content {
			switch p.Type {
			case "thinking":
				if p.Text != "" {
					reasoningSummary = append(reasoningSummary, ResponsesContent{Type: "summary_text", Text: p.Text})
				}
			case "text":
				rc := ResponsesContent{Type: "output_text", Text: p.Text}
				for _, cit := range choice.Citations {
					rc.Annotations = append(rc.Annotations, map[string]any{"type": "url_citation", "title": cit.Title, "url": cit.URL, "text": cit.Text})
				}
				item.Content = append(item.Content, rc)
			}
		}
		if len(reasoningSummary) > 0 {
			out.Output = append(out.Output, ResponsesItem{Type: "reasoning", Status: "completed", Summary: reasoningSummary})
		}
		if strings.TrimSpace(choice.Refusal) != "" {
			item.Content = append(item.Content, ResponsesContent{Type: "refusal", Refusal: choice.Refusal})
		}
		if len(item.Content) > 0 {
			out.Output = append(out.Output, item)
		}
		for _, call := range choice.Message.ToolCalls {
			out.Output = append(out.Output, ResponsesItem{Type: "function_call", CallID: call.ID, Name: call.Function.Name, Arguments: call.Function.Arguments, Status: "completed"})
		}
	}
	return out
}

func ToResponsesRequest(r ChatRequest) ResponsesRequest {
	input, _ := json.Marshal(RepairMessages(r.Messages))
	out := ResponsesRequest{Model: r.Model, Input: input, MaxOutputTokens: r.MaxTokens, Temperature: r.Temperature, Stream: r.Stream}
	if eff := ClampReasoningEffort("openai-responses", r.ReasoningEffort); eff != "" {
		out.Reasoning = &ResponsesReasoning{Effort: eff}
	}
	if len(r.Tools) > 0 {
		out.Tools = make([]any, len(r.Tools))
		for i, t := range r.Tools {
			out.Tools[i] = map[string]any{"type": "function", "name": t.Function.Name, "description": t.Function.Description, "parameters": t.Function.Parameters}
		}
	}
	return out
}

// ToCodexResponsesRequest formats a ChatRequest for the ChatGPT Codex backend
// (chatgpt.com/backend-api/codex/responses), which requires store=false,
// non-empty instructions, stream=true, and structured input items.
func ToCodexResponsesRequest(r ChatRequest) ResponsesRequest {
	repaired := RepairMessages(r.Messages)
	var sysParts []string
	var items []any

	for _, m := range repaired {
		if m.Role == "system" {
			for _, p := range m.Content {
				if p.Type == "text" && strings.TrimSpace(p.Text) != "" {
					sysParts = append(sysParts, p.Text)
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
			items = append(items, map[string]any{
				"type":    "function_call_output",
				"call_id": m.ToolCallID,
				"output":  strings.Join(texts, "\n"),
			})
			continue
		}
		if m.Role == "assistant" {
			var textParts []map[string]any
			for _, p := range m.Content {
				if p.Type == "text" && p.Text != "" {
					textParts = append(textParts, map[string]any{"type": "output_text", "text": p.Text})
				}
			}
			if len(textParts) > 0 {
				items = append(items, map[string]any{
					"type":    "message",
					"role":    "assistant",
					"content": textParts,
				})
			}
			for _, call := range m.ToolCalls {
				items = append(items, map[string]any{
					"type":      "function_call",
					"call_id":   call.ID,
					"name":      call.Function.Name,
					"arguments": call.Function.Arguments,
				})
			}
			continue
		}
		var userContent []map[string]any
		for _, p := range m.Content {
			switch p.Type {
			case "text":
				if p.Text != "" {
					userContent = append(userContent, map[string]any{"type": "input_text", "text": p.Text})
				}
			case "image":
				if dataURL := contentDataURL(p); dataURL != "" {
					userContent = append(userContent, map[string]any{"type": "input_image", "image_url": dataURL})
				}
			}
		}
		if len(userContent) > 0 {
			items = append(items, map[string]any{
				"type":    "message",
				"role":    "user",
				"content": userContent,
			})
		}
	}
	if len(items) == 0 {
		items = []any{}
	}
	input, _ := json.Marshal(items)
	instructions := strings.Join(sysParts, "\n")
	if strings.TrimSpace(instructions) == "" {
		instructions = "You are a helpful coding assistant."
	}
	storeFalse := false
	out := ResponsesRequest{
		Model:        r.Model,
		Input:        input,
		Instructions: instructions,
		Store:        &storeFalse,
		Stream:       true,
	}
	if eff := ClampReasoningEffort("openai-responses", r.ReasoningEffort); eff != "" {
		out.Reasoning = &ResponsesReasoning{Effort: eff}
	}
	if len(r.Tools) > 0 {
		out.Tools = make([]any, len(r.Tools))
		for i, t := range r.Tools {
			out.Tools[i] = map[string]any{"type": "function", "name": t.Function.Name, "description": t.Function.Description, "parameters": t.Function.Parameters}
		}
	}
	return out
}
