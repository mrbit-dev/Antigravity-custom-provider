package protocol

import "testing"

func TestEstimateGeminiTokens(t *testing.T) {
	out, err := EstimateGeminiTokens(GeminiRequest{Contents: []GeminiContent{{Parts: []GeminiPart{{Text: "hello world"}}}}})
	if err != nil || out.TotalTokens != 3 {
		t.Fatalf("out=%#v err=%v", out, err)
	}
}

func TestEstimateGeminiTokensRequiresContents(t *testing.T) {
	if _, err := EstimateGeminiTokens(GeminiRequest{}); err == nil {
		t.Fatal("empty request accepted")
	}
}
