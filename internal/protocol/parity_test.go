package protocol

import (
	"encoding/json"
	"strings"
	"testing"
	"time"
)

func TestRepairMessagesFixesOrphansMissingResultsAndInvalidArgs(t *testing.T) {
	msgs := []Message{
		{Role: "tool", ToolCallID: "orphan_1", Content: []ContentPart{{Type: "text", Text: "drop-me"}}},
		{Role: "assistant", ToolCalls: []ToolCall{{ID: "", Type: "", Function: struct {
			Name      string `json:"name"`
			Arguments string `json:"arguments"`
		}{Name: "lookup", Arguments: "{bad"}}}},
		{Role: "user", Content: []ContentPart{{Type: "text", Text: "continue"}}},
	}
	repaired := RepairMessages(msgs)
	if len(repaired) != 3 {
		t.Fatalf("expected 3 messages (assistant + synthetic tool + user), got %d: %#v", len(repaired), repaired)
	}
	if repaired[0].ToolCalls[0].ID == "" || repaired[0].ToolCalls[0].Function.Arguments != "{}" {
		t.Fatalf("expected synthesized id and valid json args, got %#v", repaired[0].ToolCalls[0])
	}
	if repaired[1].Role != "tool" || repaired[1].ToolCallID != repaired[0].ToolCalls[0].ID {
		t.Fatalf("expected synthetic tool result matching id, got %#v", repaired[1])
	}
}

func TestClampReasoningEffort(t *testing.T) {
	if got := ClampReasoningEffort("openai", "ultra"); got != "high" {
		t.Fatalf("expected high, got %q", got)
	}
	if got := ClampReasoningEffort("openai-responses", "minimal"); got != "low" {
		t.Fatalf("expected low, got %q", got)
	}
	if got := ClampReasoningEffort("anthropic", "max"); got != "high" {
		t.Fatalf("expected high, got %q", got)
	}
}

func TestReplayCacheBoundedAndTTL(t *testing.T) {
	now := time.Unix(1000, 0)
	c := NewReplayCache(2, 10*time.Second)
	c.clock = func() time.Time { return now }

	c.Put("k1", ReplayEntry{ThoughtSignature: "sig1"})
	c.Put("k2", ReplayEntry{ThoughtSignature: "sig2"})
	c.Put("k3", ReplayEntry{ThoughtSignature: "sig3"})

	if _, ok := c.Get("k1"); ok {
		t.Fatal("expected oldest entry k1 evicted")
	}
	if got, ok := c.Get("k3"); !ok || got.ThoughtSignature != "sig3" {
		t.Fatalf("expected k3 present, got %+v ok=%v", got, ok)
	}
	now = now.Add(20 * time.Second)
	if _, ok := c.Get("k3"); ok {
		t.Fatal("expected k3 expired after TTL")
	}
}

func TestGeminiFunctionResponseMultimodalAndThinking(t *testing.T) {
	req, err := FromGemini("gemini-2.5-pro", GeminiRequest{
		GenerationConfig: &GeminiGenerationConfig{
			ThinkingConfig: &GeminiThinkingConfig{IncludeThoughts: true, ThinkingLevel: "ultra"},
		},
		Contents: []GeminiContent{
			{Role: "user", Parts: []GeminiPart{
				{Text: "check"},
				{InlineData: &GeminiInlineData{MimeType: "image/png", Data: "AAAA"}},
				{InlineData: &GeminiInlineData{MimeType: "application/pdf", Data: "BBBB"}},
			}},
			{Role: "model", Parts: []GeminiPart{
				{Text: "pondering", Thought: true, ThoughtSignature: "sig-xyz"},
				{FunctionCall: map[string]any{"id": "c1", "name": "ping", "args": map[string]any{"q": "hi"}}},
			}},
			{Role: "user", Parts: []GeminiPart{
				{FunctionResponse: map[string]any{"id": "c1", "name": "ping", "response": map[string]any{"ok": true}}},
			}},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if req.ReasoningEffort != "high" {
		t.Fatalf("expected high effort, got %q", req.ReasoningEffort)
	}
	if req.Messages[0].Content[1].Type != "image" || req.Messages[0].Content[2].Type != "document" {
		t.Fatalf("unexpected media types: %#v", req.Messages[0].Content)
	}
	if req.Messages[2].Role != "tool" || req.Messages[2].ToolCallID != "c1" {
		t.Fatalf("expected role tool for FunctionResponse, got %#v", req.Messages[2])
	}

	gResp := ToGeminiResponse(ChatResponse{
		Choices: []Choice{{Message: Message{Role: "assistant", Content: []ContentPart{
			{Type: "thinking", Text: "thought", ThoughtSignature: "c2lnLTE="},
			{Type: "text", Text: "answer", ThoughtSignature: "not-valid-base64"},
		}}}},
		Usage: Usage{InputTokens: 5, OutputTokens: 6, TotalTokens: 11, CachedTokens: 2, ReasoningTokens: 3},
	})
	if !gResp.Candidates[0].Content.Parts[0].Thought || gResp.Candidates[0].Content.Parts[0].ThoughtSignature != "c2lnLTE=" {
		t.Fatalf("unexpected gemini thought part: %#v", gResp.Candidates[0].Content.Parts[0])
	}
	if gResp.Candidates[0].Content.Parts[1].ThoughtSignature != "" {
		t.Fatalf("expected non-base64 thought signature stripped, got %q", gResp.Candidates[0].Content.Parts[1].ThoughtSignature)
	}
	if gResp.Candidates[0].FinishReason != "STOP" {
		t.Fatalf("expected STOP finishReason, got %q", gResp.Candidates[0].FinishReason)
	}
	if gResp.UsageMetadata.CachedContentTokenCount != 2 || gResp.UsageMetadata.ThoughtsTokenCount != 3 {
		t.Fatalf("unexpected usage metadata: %#v", gResp.UsageMetadata)
	}

	// Verify OpenAI multimodal image serialization & Anthropic tool_result mapping.
	oai := ToOpenAIRequest(req)
	rawOAI, _ := json.Marshal(oai)
	if !strings.Contains(string(rawOAI), "data:image/png;base64,AAAA") {
		t.Fatalf("expected data URL in OpenAI request: %s", rawOAI)
	}
	anth := ToAnthropicRequest(req)
	if len(anth.Messages) < 3 || anth.Messages[2].Role != "user" || anth.Messages[2].Content[0].Type != "tool_result" {
		t.Fatalf("unexpected Anthropic tool_result translation: %#v", anth.Messages)
	}
}

func TestResponsesReasoningRefusalAndCitations(t *testing.T) {
	cr, err := FromResponses(ResponsesResponse{
		ID:    "resp_1",
		Model: "gpt-4.1",
		Output: []ResponsesItem{
			{Type: "reasoning", Summary: []ResponsesContent{{Type: "summary_text", Text: "step 1"}}},
			{Type: "message", Role: "assistant", Content: []ResponsesContent{
				{Type: "output_text", Text: "done", Annotations: []any{map[string]any{"type": "url_citation", "title": "Docs", "url": "https://example.test"}}},
				{Type: "refusal", Refusal: "partial refusal"},
			}},
		},
		Usage: ResponsesUsage{
			InputTokens:         10,
			OutputTokens:        20,
			TotalTokens:         30,
			InputTokensDetails:  ResponsesUsageDetails{CachedTokens: 4},
			OutputTokensDetails: ResponsesUsageDetails{ReasoningTokens: 7},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if cr.Choices[0].Refusal != "partial refusal" || len(cr.Choices[0].Citations) != 1 || cr.Usage.CachedTokens != 4 || cr.Usage.ReasoningTokens != 7 {
		t.Fatalf("unexpected parsed responses: %#v", cr)
	}
	rr := ToResponsesResponse(cr)
	if len(rr.Output) < 2 || rr.Output[0].Type != "reasoning" {
		t.Fatalf("expected reasoning item in output: %#v", rr.Output)
	}
}

func TestDecodeRequestBodyAllowsExtensionFieldsAndRejectsTrailing(t *testing.T) {
	payload := `{"system_instruction":{"parts":[{"text":"sys"}]},"contents":[{"role":"user","parts":[{"text":"hi"}]}],"tools":[{"functionDeclarations":[{"name":"read_file","parametersJsonSchema":{"type":"object","properties":{"path":{"type":"string"}},"required":["path"]}}]}],"toolConfig":{"functionCallingConfig":{"mode":"AUTO"}},"safetySettings":[{"category":"HARM_CATEGORY_HATE_SPEECH"}],"unknownFutureFlag":true}`
	var req GeminiRequest
	if err := DecodeRequestBody(strings.NewReader(payload), &req); err != nil {
		t.Fatalf("expected DecodeRequestBody to accept extension fields, got %v", err)
	}
	if req.SystemInstructionSnake == nil || len(req.Tools) != 1 || req.Tools[0].FunctionDeclarations[0].ParametersJsonSchema == nil {
		t.Fatalf("unexpected decoded request: %#v", req)
	}
	if err := DecodeRequestBody(strings.NewReader(`{"contents":[{"parts":[{"text":"hi"}]}]} {}`), &req); err == nil {
		t.Fatal("expected trailing JSON object error")
	}
}

func TestGeminiParametersJsonSchemaToolConfigAndTurnOrdering(t *testing.T) {
	in := GeminiRequest{
		SystemInstructionSnake: &GeminiContent{Parts: []GeminiPart{{Text: "be helpful"}}},
		Contents: []GeminiContent{
			{Role: "user", Parts: []GeminiPart{}}, // empty turn must be skipped
			{Role: "user", Parts: []GeminiPart{{Text: "find file"}}},
			{Role: "model", Parts: []GeminiPart{{FunctionCall: map[string]any{"name": "glob", "args": map[string]any{"pattern": "*.go"}}}}},
			{Role: "user", Parts: []GeminiPart{
				{FunctionResponse: map[string]any{"name": "glob", "response": map[string]any{"files": []string{"main.go"}}}},
				{Text: "now summarize it"},
			}},
		},
		Tools: []GeminiTool{{
			FunctionDeclarations: []GeminiFunctionDeclaration{
				{
					Name:        "legacy_upper",
					Description: "uses uppercase types",
					Parameters: map[string]any{
						"type": "OBJECT",
						"properties": map[string]any{
							"items": map[string]any{
								"type":  "ARRAY",
								"items": map[string]any{"type": "STRING"},
							},
							"count": map[string]any{"type": "INTEGER"},
							"flag":  map[string]any{"type": "BOOLEAN"},
						},
					},
				},
				{
					Name: "glob",
					ParametersJsonSchema: map[string]any{
						"type": "object",
						"properties": map[string]any{
							"pattern": map[string]any{"type": "string"},
						},
						"required": []any{"pattern"},
					},
				},
			},
		}},
		ToolConfig: &GeminiToolConfig{
			FunctionCallingConfig: &GeminiFunctionCallingConfig{
				Mode:                 "ANY",
				AllowedFunctionNames: []string{"glob"},
			},
		},
	}

	req, err := FromGemini("sona-hermes-model", in)
	if err != nil {
		t.Fatalf("FromGemini: %v", err)
	}
	if len(req.Tools) != 2 {
		t.Fatalf("expected 2 tools, got %d", len(req.Tools))
	}
	p0 := req.Tools[0].Function.Parameters
	if p0["type"] != "object" {
		t.Fatalf("expected lowercased object type, got %#v", p0["type"])
	}
	props0 := p0["properties"].(map[string]any)
	if props0["items"].(map[string]any)["type"] != "array" || props0["count"].(map[string]any)["type"] != "integer" || props0["flag"].(map[string]any)["type"] != "boolean" {
		t.Fatalf("expected lowercased nested types, got %#v", props0)
	}
	p1 := req.Tools[1].Function.Parameters
	if p1["type"] != "object" || p1["properties"].(map[string]any)["pattern"] == nil {
		t.Fatalf("expected parametersJsonSchema preserved, got %#v", p1)
	}
	if !strings.Contains(string(req.ToolChoice), `"glob"`) {
		t.Fatalf("expected targeted tool_choice, got %s", req.ToolChoice)
	}

	// Verify multi-turn ordering: tool response MUST arrive right after assistant tool call before user follow-up text.
	if len(req.Messages) != 5 {
		t.Fatalf("expected 5 messages (sys, user, assistant, tool, user), got %d: %#v", len(req.Messages), req.Messages)
	}
	if req.Messages[3].Role != "tool" || req.Messages[4].Role != "user" {
		t.Fatalf("expected tool before user follow-up, got roles %q then %q", req.Messages[3].Role, req.Messages[4].Role)
	}

	repaired := RepairMessages(req.Messages)
	if len(repaired) != 5 || repaired[3].Role != "tool" || !strings.Contains(repaired[3].Content[0].Text, "main.go") {
		t.Fatalf("expected real tool response preserved after repair, got %#v", repaired)
	}

	// ToGeminiResponse must emit {} args (not null) and a valid thoughtSignature on the first FunctionCall.
	gResp := ToGeminiResponse(ChatResponse{
		Choices: []Choice{{
			FinishReason: "tool_calls",
			Message: Message{
				Role: "assistant",
				ToolCalls: []ToolCall{{ID: "c1", Type: "function", Function: struct {
					Name      string `json:"name"`
					Arguments string `json:"arguments"`
				}{Name: "glob", Arguments: ""}}},
			},
		}},
	})
	part := gResp.Candidates[0].Content.Parts[0]
	if part.ThoughtSignature != PlaceholderThoughtSignature {
		t.Fatalf("expected placeholder thoughtSignature, got %q", part.ThoughtSignature)
	}
	if m, ok := part.FunctionCall["args"].(map[string]any); !ok || m == nil {
		t.Fatalf("expected empty non-nil args map, got %#v", part.FunctionCall["args"])
	}
}

func TestRepairMessagesMatchesParallelToolsWithoutIDsByName(t *testing.T) {
	msgs := []Message{
		{Role: "assistant", ToolCalls: []ToolCall{
			{Function: struct {
				Name      string `json:"name"`
				Arguments string `json:"arguments"`
			}{Name: "first_tool", Arguments: "{}"}},
			{Function: struct {
				Name      string `json:"name"`
				Arguments string `json:"arguments"`
			}{Name: "second_tool", Arguments: "{}"}},
		}},
		{Role: "tool", Name: "second_tool", Content: []ContentPart{{Type: "text", Text: "two"}}},
		{Role: "tool", Name: "first_tool", Content: []ContentPart{{Type: "text", Text: "one"}}},
	}
	repaired := RepairMessages(msgs)
	if len(repaired) != 3 {
		t.Fatalf("expected 3 messages, got %d: %#v", len(repaired), repaired)
	}
	if repaired[1].ToolCallID != repaired[0].ToolCalls[1].ID || repaired[2].ToolCallID != repaired[0].ToolCalls[0].ID {
		t.Fatalf("expected name-based ID pairing, got calls=%#v results=%#v", repaired[0].ToolCalls, repaired[1:])
	}
}

func TestToCodexResponsesRequest(t *testing.T) {
	req := ChatRequest{
		Model:           "gpt-5.4",
		MaxTokens:       2048,
		ReasoningEffort: "high",
		Messages: []Message{
			{Role: "system", Content: []ContentPart{{Type: "text", Text: "Be concise."}}},
			{Role: "user", Content: []ContentPart{{Type: "text", Text: "hi"}}},
		},
	}
	codex := ToCodexResponsesRequest(req)
	if codex.Store == nil || *codex.Store != false || !codex.Stream {
		t.Fatalf("expected store=false and stream=true, got store=%v stream=%v", codex.Store, codex.Stream)
	}
	if codex.Instructions != "Be concise." || codex.MaxOutputTokens != 0 || codex.Temperature != nil {
		t.Fatalf("unexpected codex fields: %+v", codex)
	}
	raw, _ := json.Marshal(codex)
	if !strings.Contains(string(raw), `"input_text"`) || strings.Contains(string(raw), `"max_output_tokens"`) {
		t.Fatalf("unexpected codex json: %s", raw)
	}
}
