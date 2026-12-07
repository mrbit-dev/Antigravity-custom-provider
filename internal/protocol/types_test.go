package protocol

import (
	"strings"
	"testing"
)

func TestFromGemini(t *testing.T) {
	req, err := FromGemini("demo", GeminiRequest{Contents: []GeminiContent{{Role: "user", Parts: []GeminiPart{{Text: "hello"}}}}})
	if err != nil {
		t.Fatal(err)
	}
	if req.Model != "demo" || len(req.Messages) != 1 || req.Messages[0].Content[0].Text != "hello" {
		t.Fatalf("unexpected request: %#v", req)
	}
}

func TestDecodeStrictBodyRejectsTrailingJSON(t *testing.T) {
	var req OpenAIRequest
	if err := DecodeStrictBody(strings.NewReader(`{"model":"x","messages":[]} {}`), &req); err == nil {
		t.Fatal("expected trailing JSON error")
	}
}

func TestSanitizeErrorMessage(t *testing.T) {
	got := SanitizeErrorMessage("upstream sk-secret-value failed")
	if strings.Contains(got, "sk-secret-value") {
		t.Fatalf("secret leaked: %q", got)
	}
}
