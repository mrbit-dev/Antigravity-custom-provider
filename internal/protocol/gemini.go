package protocol

import (
	"encoding/json"
	"fmt"
)

type GeminiRequest struct {
	Contents          []GeminiContent         `json:"contents"`
	SystemInstruction *GeminiContent          `json:"systemInstruction,omitempty"`
	GenerationConfig  *GeminiGenerationConfig `json:"generationConfig,omitempty"`
	Tools             []GeminiTool            `json:"tools,omitempty"`
}
type GeminiContent struct {
	Role  string       `json:"role,omitempty"`
	Parts []GeminiPart `json:"parts"`
}
type GeminiPart struct {
	Text             string            `json:"text,omitempty"`
	InlineData       *GeminiInlineData `json:"inlineData,omitempty"`
	FunctionCall     map[string]any    `json:"functionCall,omitempty"`
	FunctionResponse map[string]any    `json:"functionResponse,omitempty"`
}
type GeminiInlineData struct {
	MimeType string `json:"mimeType"`
	Data     string `json:"data"`
}
type GeminiGenerationConfig struct {
	MaxOutputTokens int      `json:"maxOutputTokens,omitempty"`
	Temperature     *float64 `json:"temperature,omitempty"`
}
type GeminiTool struct {
	FunctionDeclarations []GeminiFunctionDeclaration `json:"functionDeclarations,omitempty"`
}
type GeminiFunctionDeclaration struct {
	Name        string         `json:"name"`
	Description string         `json:"description,omitempty"`
	Parameters  map[string]any `json:"parameters,omitempty"`
}
type GeminiResponse struct {
	Candidates    []GeminiCandidate    `json:"candidates"`
	UsageMetadata *GeminiUsageMetadata `json:"usageMetadata,omitempty"`
}
type GeminiCandidate struct {
	Content      GeminiContent `json:"content"`
	FinishReason string        `json:"finishReason,omitempty"`
	Index        int           `json:"index"`
}
type GeminiUsageMetadata struct {
	PromptTokenCount     int `json:"promptTokenCount,omitempty"`
	CandidatesTokenCount int `json:"candidatesTokenCount,omitempty"`
	TotalTokenCount      int `json:"totalTokenCount,omitempty"`
}

type GeminiCountTokensResponse struct {
	TotalTokens int `json:"totalTokens"`
}

// EstimateGeminiTokens provides a bounded local estimate for countTokens when
// no provider tokenizer is available. It is intentionally deterministic and
// never sends request content upstream.
func EstimateGeminiTokens(in GeminiRequest) (GeminiCountTokensResponse, error) {
	if len(in.Contents) == 0 && in.SystemInstruction == nil {
		return GeminiCountTokensResponse{}, fmt.Errorf("contents is required")
	}
	total := 0
	countContent := func(content GeminiContent) {
		for _, part := range content.Parts {
			total += estimateGeminiText(part.Text)
			if part.InlineData != nil {
				total += estimateGeminiText(part.InlineData.Data)
			}
			if part.FunctionCall != nil {
				if raw, err := json.Marshal(part.FunctionCall); err == nil {
					total += estimateGeminiText(string(raw))
				}
			}
			if part.FunctionResponse != nil {
				if raw, err := json.Marshal(part.FunctionResponse); err == nil {
					total += estimateGeminiText(string(raw))
				}
			}
		}
	}
	if in.SystemInstruction != nil {
		countContent(*in.SystemInstruction)
	}
	for _, content := range in.Contents {
		countContent(content)
	}
	for _, tool := range in.Tools {
		if raw, err := json.Marshal(tool); err == nil {
			total += estimateGeminiText(string(raw))
		}
	}
	if total == 0 {
		total = 1
	}
	return GeminiCountTokensResponse{TotalTokens: total}, nil
}

func estimateGeminiText(value string) int {
	if value == "" {
		return 0
	}
	runes := len([]rune(value))
	return (runes + 3) / 4
}

func FromGemini(model string, in GeminiRequest) (ChatRequest, error) {
	if len(in.Contents) == 0 && in.SystemInstruction == nil {
		return ChatRequest{}, fmt.Errorf("contents is required")
	}
	r := ChatRequest{Model: model}
	if in.SystemInstruction != nil {
		r.Messages = append(r.Messages, geminiMessage("system", *in.SystemInstruction))
	}
	for _, c := range in.Contents {
		role := c.Role
		if role == "model" {
			role = "assistant"
		}
		if role == "" {
			role = "user"
		}
		r.Messages = append(r.Messages, geminiMessage(role, c))
	}
	if in.GenerationConfig != nil {
		r.MaxTokens = in.GenerationConfig.MaxOutputTokens
		r.Temperature = in.GenerationConfig.Temperature
	}
	for _, t := range in.Tools {
		for _, f := range t.FunctionDeclarations {
			r.Tools = append(r.Tools, Tool{Type: "function", Function: FunctionSchema{Name: f.Name, Description: f.Description, Parameters: f.Parameters}})
		}
	}
	return r, validateChatRequest(r)
}
func geminiMessage(role string, c GeminiContent) Message {
	m := Message{Role: role}
	for _, p := range c.Parts {
		if p.Text != "" {
			m.Content = append(m.Content, ContentPart{Type: "text", Text: p.Text})
		}
		if p.InlineData != nil {
			m.Content = append(m.Content, ContentPart{Type: "image", MimeType: p.InlineData.MimeType, Data: p.InlineData.Data})
		}
		if p.FunctionCall != nil {
			name, _ := p.FunctionCall["name"].(string)
			args, _ := json.Marshal(p.FunctionCall["args"])
			call := ToolCall{ID: name, Type: "function"}
			call.Function.Name = name
			call.Function.Arguments = string(args)
			m.ToolCalls = append(m.ToolCalls, call)
		}
		if p.FunctionResponse != nil {
			b, _ := json.Marshal(p.FunctionResponse)
			m.Content = append(m.Content, ContentPart{Type: "text", Text: string(b)})
		}
	}
	return m
}
func ToGeminiResponse(r ChatResponse) GeminiResponse {
	out := GeminiResponse{}
	for _, c := range r.Choices {
		gc := GeminiCandidate{Index: c.Index, FinishReason: c.FinishReason, Content: GeminiContent{Role: "model"}}
		for _, p := range c.Message.Content {
			if p.Type == "text" {
				gc.Content.Parts = append(gc.Content.Parts, GeminiPart{Text: p.Text})
			}
		}
		for _, call := range c.Message.ToolCalls {
			var args any
			_ = json.Unmarshal([]byte(call.Function.Arguments), &args)
			gc.Content.Parts = append(gc.Content.Parts, GeminiPart{FunctionCall: map[string]any{"name": call.Function.Name, "args": args}})
		}
		out.Candidates = append(out.Candidates, gc)
	}
	out.UsageMetadata = &GeminiUsageMetadata{PromptTokenCount: r.Usage.InputTokens, CandidatesTokenCount: r.Usage.OutputTokens, TotalTokenCount: r.Usage.TotalTokens}
	return out
}
func DecodeGemini(b []byte) (GeminiRequest, error) {
	var v GeminiRequest
	if err := json.Unmarshal(b, &v); err != nil {
		return v, fmt.Errorf("invalid Gemini JSON: %w", err)
	}
	return v, nil
}
