package protocol

import (
	"encoding/json"
	"fmt"
	"strings"
)

type GeminiRequest struct {
	Contents               []GeminiContent         `json:"contents"`
	SystemInstruction      *GeminiContent          `json:"systemInstruction,omitempty"`
	SystemInstructionSnake *GeminiContent          `json:"system_instruction,omitempty"`
	GenerationConfig       *GeminiGenerationConfig `json:"generationConfig,omitempty"`
	Tools                  []GeminiTool            `json:"tools,omitempty"`
	ToolConfig             *GeminiToolConfig       `json:"toolConfig,omitempty"`
}
type GeminiToolConfig struct {
	FunctionCallingConfig *GeminiFunctionCallingConfig `json:"functionCallingConfig,omitempty"`
}
type GeminiFunctionCallingConfig struct {
	Mode                 string   `json:"mode,omitempty"`
	AllowedFunctionNames []string `json:"allowedFunctionNames,omitempty"`
}
type GeminiContent struct {
	Role  string       `json:"role,omitempty"`
	Parts []GeminiPart `json:"parts"`
}
type GeminiPart struct {
	Text             string            `json:"text,omitempty"`
	Thought          bool              `json:"thought,omitempty"`
	ThoughtSignature string            `json:"thoughtSignature,omitempty"`
	InlineData       *GeminiInlineData `json:"inlineData,omitempty"`
	FileData         *GeminiFileData   `json:"fileData,omitempty"`
	FunctionCall     map[string]any    `json:"functionCall,omitempty"`
	FunctionResponse map[string]any    `json:"functionResponse,omitempty"`
}
type GeminiInlineData struct {
	MimeType string `json:"mimeType"`
	Data     string `json:"data"`
}
type GeminiFileData struct {
	MimeType string `json:"mimeType,omitempty"`
	FileURI  string `json:"fileUri"`
}
type GeminiThinkingConfig struct {
	IncludeThoughts bool   `json:"includeThoughts,omitempty"`
	ThinkingBudget  int    `json:"thinkingBudget,omitempty"`
	ThinkingLevel   string `json:"thinkingLevel,omitempty"`
}
type GeminiGenerationConfig struct {
	MaxOutputTokens int                   `json:"maxOutputTokens,omitempty"`
	Temperature     *float64              `json:"temperature,omitempty"`
	TopP            *float64              `json:"topP,omitempty"`
	StopSequences   []string              `json:"stopSequences,omitempty"`
	ThinkingConfig  *GeminiThinkingConfig `json:"thinkingConfig,omitempty"`
}
type GeminiTool struct {
	FunctionDeclarations []GeminiFunctionDeclaration `json:"functionDeclarations,omitempty"`
}
type GeminiFunctionDeclaration struct {
	Name                 string         `json:"name"`
	Description          string         `json:"description,omitempty"`
	Parameters           map[string]any `json:"parameters,omitempty"`
	ParametersJsonSchema map[string]any `json:"parametersJsonSchema,omitempty"`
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
	PromptTokenCount        int `json:"promptTokenCount,omitempty"`
	CandidatesTokenCount    int `json:"candidatesTokenCount,omitempty"`
	TotalTokenCount         int `json:"totalTokenCount,omitempty"`
	CachedContentTokenCount int `json:"cachedContentTokenCount,omitempty"`
	ThoughtsTokenCount      int `json:"thoughtsTokenCount,omitempty"`
}

type GeminiCountTokensResponse struct {
	TotalTokens int `json:"totalTokens"`
}

func effectiveSystemInstruction(in GeminiRequest) *GeminiContent {
	if in.SystemInstruction != nil {
		return in.SystemInstruction
	}
	return in.SystemInstructionSnake
}

// EstimateGeminiTokens provides a bounded local estimate for countTokens when
// no provider tokenizer is available. It is intentionally deterministic and
// never sends request content upstream.
func EstimateGeminiTokens(in GeminiRequest) (GeminiCountTokensResponse, error) {
	sys := effectiveSystemInstruction(in)
	if len(in.Contents) == 0 && sys == nil {
		return GeminiCountTokensResponse{}, fmt.Errorf("contents is required")
	}
	total := 0
	countContent := func(content GeminiContent) {
		for _, part := range content.Parts {
			total += estimateGeminiText(part.Text)
			if part.InlineData != nil {
				total += estimateGeminiText(part.InlineData.Data)
			}
			if part.FileData != nil {
				total += estimateGeminiText(part.FileData.FileURI)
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
	if sys != nil {
		countContent(*sys)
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

func mediaTypeFromMime(mime string) string {
	lower := strings.ToLower(strings.TrimSpace(mime))
	switch {
	case lower == "" || strings.HasPrefix(lower, "image/"):
		return "image"
	case strings.HasPrefix(lower, "audio/"):
		return "audio"
	case strings.HasPrefix(lower, "video/"):
		return "video"
	default:
		return "document"
	}
}

func FromGemini(model string, in GeminiRequest) (ChatRequest, error) {
	sys := effectiveSystemInstruction(in)
	if len(in.Contents) == 0 && sys == nil {
		return ChatRequest{}, fmt.Errorf("contents is required")
	}
	r := ChatRequest{Model: model}
	if sys != nil {
		r.Messages = append(r.Messages, geminiPartsToMessages("system", *sys)...)
	}
	for _, c := range in.Contents {
		role := c.Role
		if role == "model" {
			role = "assistant"
		}
		if role == "" {
			role = "user"
		}
		r.Messages = append(r.Messages, geminiPartsToMessages(role, c)...)
	}
	if in.GenerationConfig != nil {
		r.MaxTokens = in.GenerationConfig.MaxOutputTokens
		r.Temperature = in.GenerationConfig.Temperature
		r.TopP = in.GenerationConfig.TopP
		r.Stop = append([]string(nil), in.GenerationConfig.StopSequences...)
		if tc := in.GenerationConfig.ThinkingConfig; tc != nil {
			if tc.ThinkingLevel != "" {
				r.ReasoningEffort = ClampReasoningEffort("gemini", tc.ThinkingLevel)
			} else if tc.ThinkingBudget > 0 {
				switch {
				case tc.ThinkingBudget <= 2048:
					r.ReasoningEffort = "low"
				case tc.ThinkingBudget <= 8192:
					r.ReasoningEffort = "medium"
				default:
					r.ReasoningEffort = "high"
				}
			}
		}
	}
	for _, t := range in.Tools {
		for _, f := range t.FunctionDeclarations {
			rawSchema := f.ParametersJsonSchema
			if rawSchema == nil {
				rawSchema = f.Parameters
			}
			r.Tools = append(r.Tools, Tool{
				Type: "function",
				Function: FunctionSchema{
					Name:        f.Name,
					Description: f.Description,
					Parameters:  normalizeGeminiToolSchema(rawSchema),
				},
			})
		}
	}
	if len(r.Tools) > 0 {
		if tc := mapGeminiToolChoice(in.ToolConfig); len(tc) > 0 {
			r.ToolChoice = tc
		}
	}
	return r, validateChatRequest(r)
}

func mapGeminiToolChoice(tc *GeminiToolConfig) json.RawMessage {
	if tc == nil || tc.FunctionCallingConfig == nil {
		return nil
	}
	fc := tc.FunctionCallingConfig
	switch strings.ToUpper(strings.TrimSpace(fc.Mode)) {
	case "AUTO":
		b, _ := json.Marshal("auto")
		return b
	case "NONE":
		b, _ := json.Marshal("none")
		return b
	case "ANY":
		if len(fc.AllowedFunctionNames) == 1 && strings.TrimSpace(fc.AllowedFunctionNames[0]) != "" {
			b, _ := json.Marshal(map[string]any{
				"type":     "function",
				"function": map[string]any{"name": fc.AllowedFunctionNames[0]},
			})
			return b
		}
		b, _ := json.Marshal("required")
		return b
	default:
		return nil
	}
}

func normalizeGeminiToolSchema(schema map[string]any) map[string]any {
	if len(schema) == 0 {
		return map[string]any{"type": "object", "properties": map[string]any{}}
	}
	out := normalizeSchemaMap(schema)
	if t, _ := out["type"].(string); t == "object" {
		if props, ok := out["properties"].(map[string]any); !ok || props == nil {
			out["properties"] = map[string]any{}
		}
	}
	return out
}

func normalizeSchemaMap(in map[string]any) map[string]any {
	out := make(map[string]any, len(in))
	for k, v := range in {
		switch k {
		case "type":
			if s, ok := v.(string); ok {
				upper := strings.ToUpper(strings.TrimSpace(s))
				switch upper {
				case "", "TYPE_UNSPECIFIED":
					// omit unspecified schema types
				case "OBJECT", "STRING", "INTEGER", "NUMBER", "BOOLEAN", "ARRAY", "NULL":
					out[k] = strings.ToLower(upper)
				default:
					out[k] = s
				}
			} else {
				out[k] = cloneJSONValue(v)
			}
		case "properties", "$defs", "definitions":
			if m, ok := v.(map[string]any); ok {
				norm := make(map[string]any, len(m))
				for pk, pv := range m {
					norm[pk] = normalizeSchemaValue(pv)
				}
				out[k] = norm
			} else {
				out[k] = cloneJSONValue(v)
			}
		case "items", "additionalProperties":
			out[k] = normalizeSchemaValue(v)
		case "anyOf", "oneOf", "allOf":
			if arr, ok := v.([]any); ok {
				norm := make([]any, len(arr))
				for i, item := range arr {
					norm[i] = normalizeSchemaValue(item)
				}
				out[k] = norm
			} else {
				out[k] = cloneJSONValue(v)
			}
		default:
			out[k] = cloneJSONValue(v)
		}
	}
	return out
}

func normalizeSchemaValue(v any) any {
	switch tv := v.(type) {
	case map[string]any:
		return normalizeSchemaMap(tv)
	case []any:
		out := make([]any, len(tv))
		for i, item := range tv {
			out[i] = normalizeSchemaValue(item)
		}
		return out
	default:
		return cloneJSONValue(v)
	}
}

func cloneJSONValue(v any) any {
	switch tv := v.(type) {
	case map[string]any:
		out := make(map[string]any, len(tv))
		for k, item := range tv {
			out[k] = cloneJSONValue(item)
		}
		return out
	case []any:
		out := make([]any, len(tv))
		for i, item := range tv {
			out[i] = cloneJSONValue(item)
		}
		return out
	default:
		return v
	}
}

func geminiPartsToMessages(role string, c GeminiContent) []Message {
	base := Message{Role: role}
	var toolMsgs []Message
	for _, p := range c.Parts {
		if p.Text != "" {
			if p.Thought {
				base.Content = append(base.Content, ContentPart{Type: "thinking", Text: p.Text, ThoughtSignature: p.ThoughtSignature})
			} else {
				base.Content = append(base.Content, ContentPart{Type: "text", Text: p.Text, ThoughtSignature: p.ThoughtSignature})
			}
		}
		if p.InlineData != nil {
			base.Content = append(base.Content, ContentPart{
				Type:     mediaTypeFromMime(p.InlineData.MimeType),
				MimeType: p.InlineData.MimeType,
				Data:     p.InlineData.Data,
			})
		}
		if p.FileData != nil {
			base.Content = append(base.Content, ContentPart{
				Type:     mediaTypeFromMime(p.FileData.MimeType),
				MimeType: p.FileData.MimeType,
				FileURI:  p.FileData.FileURI,
			})
		}
		if p.FunctionCall != nil {
			name, _ := p.FunctionCall["name"].(string)
			id, _ := p.FunctionCall["id"].(string)
			args := []byte("{}")
			if rawArgs, ok := p.FunctionCall["args"]; ok && rawArgs != nil {
				if encoded, err := json.Marshal(rawArgs); err == nil && len(encoded) > 0 && string(encoded) != "null" {
					args = encoded
				}
			}
			call := ToolCall{ID: id, Type: "function"}
			call.Function.Name = name
			call.Function.Arguments = normalizeJSONArgs(string(args))
			base.ToolCalls = append(base.ToolCalls, call)
		}
		if p.FunctionResponse != nil {
			name, _ := p.FunctionResponse["name"].(string)
			id, _ := p.FunctionResponse["id"].(string)
			respVal, hasResp := p.FunctionResponse["response"]
			partsText := extractFunctionResponsePartsText(p.FunctionResponse["parts"])
			var payload any
			switch {
			case hasResp && respVal != nil && partsText != "":
				payload = map[string]any{"response": respVal, "parts": partsText}
			case hasResp && respVal != nil:
				payload = respVal
			case partsText != "":
				payload = map[string]any{"output": partsText}
			default:
				payload = p.FunctionResponse
			}
			b, _ := json.Marshal(payload)
			toolMsgs = append(toolMsgs, Message{
				Role:       "tool",
				ToolCallID: id,
				Name:       name,
				Content:    []ContentPart{{Type: "text", Text: string(b)}},
			})
		}
	}
	// Emit functionResponse tool messages before user text in the same Gemini turn
	// so RepairMessages pairs them with pending assistant tool calls before flushing.
	var out []Message
	out = append(out, toolMsgs...)
	if len(base.Content) > 0 || len(base.ToolCalls) > 0 {
		out = append(out, base)
	}
	return out
}

func extractFunctionResponsePartsText(raw any) string {
	arr, ok := raw.([]any)
	if !ok || len(arr) == 0 {
		return ""
	}
	var lines []string
	for _, item := range arr {
		m, ok := item.(map[string]any)
		if !ok {
			continue
		}
		if txt, ok := m["text"].(string); ok && strings.TrimSpace(txt) != "" {
			lines = append(lines, txt)
			continue
		}
		if inline, ok := m["inlineData"].(map[string]any); ok {
			mime, _ := inline["mimeType"].(string)
			if mime == "" {
				mime = "application/octet-stream"
			}
			lines = append(lines, "[inlineData:"+mime+"]")
			continue
		}
		if fd, ok := m["fileData"].(map[string]any); ok {
			uri, _ := fd["fileUri"].(string)
			mime, _ := fd["mimeType"].(string)
			if uri != "" || mime != "" {
				lines = append(lines, "[fileData:"+mime+" "+uri+"]")
			}
		}
	}
	return strings.Join(lines, "\n")
}

func ToGeminiResponse(r ChatResponse) GeminiResponse {
	out := GeminiResponse{}
	for _, c := range r.Choices {
		gc := GeminiCandidate{Index: c.Index, FinishReason: ToGeminiFinishReason(c.FinishReason), Content: GeminiContent{Role: "model"}}
		for _, p := range c.Message.Content {
			switch p.Type {
			case "thinking":
				gc.Content.Parts = append(gc.Content.Parts, GeminiPart{Text: p.Text, Thought: true, ThoughtSignature: NormalizeGeminiThoughtSignature(p.ThoughtSignature, false)})
			case "text":
				gc.Content.Parts = append(gc.Content.Parts, GeminiPart{Text: p.Text, ThoughtSignature: NormalizeGeminiThoughtSignature(p.ThoughtSignature, false)})
			}
		}
		sentToolSig := false
		for _, call := range c.Message.ToolCalls {
			var args map[string]any
			if err := json.Unmarshal([]byte(call.Function.Arguments), &args); err != nil || args == nil {
				args = map[string]any{}
			}
			fc := map[string]any{"name": call.Function.Name, "args": args}
			if call.ID != "" {
				fc["id"] = call.ID
			}
			gp := GeminiPart{FunctionCall: fc}
			if !sentToolSig {
				gp.ThoughtSignature = PlaceholderThoughtSignature
				sentToolSig = true
			}
			gc.Content.Parts = append(gc.Content.Parts, gp)
		}
		out.Candidates = append(out.Candidates, gc)
	}
	out.UsageMetadata = &GeminiUsageMetadata{
		PromptTokenCount:        r.Usage.InputTokens,
		CandidatesTokenCount:    r.Usage.OutputTokens,
		TotalTokenCount:         r.Usage.TotalTokens,
		CachedContentTokenCount: r.Usage.CachedTokens,
		ThoughtsTokenCount:      r.Usage.ReasoningTokens,
	}
	return out
}
func DecodeGemini(b []byte) (GeminiRequest, error) {
	var v GeminiRequest
	if err := json.Unmarshal(b, &v); err != nil {
		return v, fmt.Errorf("invalid Gemini JSON: %w", err)
	}
	return v, nil
}
