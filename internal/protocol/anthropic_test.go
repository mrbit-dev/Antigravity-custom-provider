package protocol

import "testing"

func TestAnthropicRequestRoundTrip(t *testing.T) {
	in := AnthropicRequest{Model: "demo", MaxTokens: 100, Messages: []AnthropicMessage{{Role: "user", Content: []AnthropicContent{{Type: "text", Text: "hello"}}}}}
	r, err := FromAnthropicRequest(in)
	if err != nil {
		t.Fatal(err)
	}
	if r.Model != "demo" || r.Messages[0].Content[0].Text != "hello" {
		t.Fatalf("unexpected canonical request: %#v", r)
	}
}

func TestAnthropicToolUseResponse(t *testing.T) {
	r, err := FromAnthropic(AnthropicResponse{ID: "m1", Model: "demo", Content: []AnthropicContent{{Type: "tool_use", ID: "call1", Name: "lookup", Input: map[string]any{"q": "x"}}}})
	if err != nil {
		t.Fatal(err)
	}
	if len(r.Choices) != 1 || len(r.Choices[0].Message.ToolCalls) != 1 {
		t.Fatalf("tool call was lost: %#v", r)
	}
	if r.Choices[0].Message.ToolCalls[0].Function.Name != "lookup" {
		t.Fatalf("unexpected tool: %#v", r.Choices[0].Message.ToolCalls[0])
	}
}
