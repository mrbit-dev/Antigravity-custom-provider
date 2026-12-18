package protocol

import (
	"encoding/json"
	"fmt"
)

type OpenAIRequest struct {
	Model               string          `json:"model"`
	Messages            []Message       `json:"messages"`
	MaxTokens           int             `json:"max_tokens,omitempty"`
	MaxCompletionTokens int             `json:"max_completion_tokens,omitempty"`
	Temperature         *float64        `json:"temperature,omitempty"`
	TopP                *float64        `json:"top_p,omitempty"`
	Stop                []string        `json:"stop,omitempty"`
	Stream              bool            `json:"stream,omitempty"`
	Tools               []Tool          `json:"tools,omitempty"`
	ToolChoice          json.RawMessage `json:"tool_choice,omitempty"`
	ResponseFormat      json.RawMessage `json:"response_format,omitempty"`
	ReasoningEffort     string          `json:"reasoning_effort,omitempty"`
	Metadata            map[string]any  `json:"metadata,omitempty"`
}

func FromOpenAI(in OpenAIRequest) (ChatRequest, error) {
	maxTokens := in.MaxTokens
	if maxTokens == 0 && in.MaxCompletionTokens > 0 {
		maxTokens = in.MaxCompletionTokens
	}
	r := ChatRequest{Model: in.Model, Messages: in.Messages, MaxTokens: maxTokens, Temperature: in.Temperature, TopP: in.TopP, Stop: in.Stop, Stream: in.Stream, Tools: in.Tools, ToolChoice: in.ToolChoice, ResponseFormat: in.ResponseFormat, ReasoningEffort: in.ReasoningEffort, Metadata: in.Metadata}
	if err := validateChatRequest(r); err != nil {
		return r, err
	}
	return r, nil
}
func DecodeOpenAI(b []byte) (OpenAIRequest, error) {
	var v OpenAIRequest
	if err := json.Unmarshal(b, &v); err != nil {
		return v, fmt.Errorf("invalid OpenAI JSON: %w", err)
	}
	return v, nil
}
