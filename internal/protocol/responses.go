package protocol

import (
	"encoding/json"
	"fmt"
)

type ResponsesRequest struct {
	Model           string          `json:"model"`
	Input           json.RawMessage `json:"input"`
	Instructions    string          `json:"instructions,omitempty"`
	MaxOutputTokens int             `json:"max_output_tokens,omitempty"`
	Temperature     *float64        `json:"temperature,omitempty"`
	Stream          bool            `json:"stream,omitempty"`
	Tools           []any           `json:"tools,omitempty"`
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
	ID        string             `json:"id,omitempty"`
	CallID    string             `json:"call_id,omitempty"`
	Name      string             `json:"name,omitempty"`
	Arguments string             `json:"arguments,omitempty"`
}

type ResponsesContent struct {
	Type        string `json:"type"`
	Text        string `json:"text,omitempty"`
	Annotations []any  `json:"annotations,omitempty"`
}
type ResponsesUsage struct {
	InputTokens  int `json:"input_tokens"`
	OutputTokens int `json:"output_tokens"`
	TotalTokens  int `json:"total_tokens"`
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
	r := ChatResponse{ID: data.ID, Model: data.Model, Usage: Usage{InputTokens: data.Usage.InputTokens, OutputTokens: data.Usage.OutputTokens, TotalTokens: data.Usage.TotalTokens}}
	for _, item := range data.Output {
		switch item.Type {
		case "message":
			choice := Choice{Index: len(r.Choices), Message: Message{Role: item.Role}}
			if choice.Message.Role == "" {
				choice.Message.Role = "assistant"
			}
			for _, c := range item.Content {
				if c.Type == "output_text" || c.Type == "text" {
					choice.Message.Content = append(choice.Message.Content, ContentPart{Type: "text", Text: c.Text})
				}
			}
			if len(choice.Message.Content) > 0 {
				r.Choices = append(r.Choices, choice)
			}
		case "function_call":
			choice := Choice{Index: len(r.Choices), Message: Message{Role: "assistant"}}
			call := ToolCall{ID: item.CallID, Type: "function"}
			call.Function.Name = item.Name
			call.Function.Arguments = item.Arguments
			choice.Message.ToolCalls = []ToolCall{call}
			r.Choices = append(r.Choices, choice)
		}
	}
	if len(r.Choices) == 0 {
		return r, fmt.Errorf("Responses API returned no output choices")
	}
	return r, nil
}

func FromResponsesRequest(in ResponsesRequest) (ChatRequest, error) {
	r := ChatRequest{Model: in.Model, MaxTokens: in.MaxOutputTokens, Temperature: in.Temperature, Stream: in.Stream}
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
	out := ResponsesResponse{ID: r.ID, Object: "response", Model: r.Model, Usage: ResponsesUsage{InputTokens: r.Usage.InputTokens, OutputTokens: r.Usage.OutputTokens, TotalTokens: r.Usage.TotalTokens}}
	for _, choice := range r.Choices {
		item := ResponsesItem{Type: "message", Role: choice.Message.Role, Status: "completed"}
		for _, p := range choice.Message.Content {
			if p.Type == "text" {
				item.Content = append(item.Content, ResponsesContent{Type: "output_text", Text: p.Text})
			}
		}
		out.Output = append(out.Output, item)
		for _, call := range choice.Message.ToolCalls {
			out.Output = append(out.Output, ResponsesItem{Type: "function_call", CallID: call.ID, Name: call.Function.Name, Arguments: call.Function.Arguments, Status: "completed"})
		}
	}
	return out
}

func ToResponsesRequest(r ChatRequest) ResponsesRequest {
	input, _ := json.Marshal(r.Messages)
	out := ResponsesRequest{Model: r.Model, Input: input, MaxOutputTokens: r.MaxTokens, Temperature: r.Temperature, Stream: r.Stream}
	if len(r.Tools) > 0 {
		out.Tools = make([]any, len(r.Tools))
		for i, t := range r.Tools {
			out.Tools[i] = map[string]any{"type": "function", "name": t.Function.Name, "description": t.Function.Description, "parameters": t.Function.Parameters}
		}
	}
	return out
}
