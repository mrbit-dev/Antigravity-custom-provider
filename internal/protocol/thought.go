package protocol

import (
	"encoding/base64"
	"strings"
)

// PlaceholderThoughtSignature is the standard-base64 encoded placeholder
// recognized by Gemini/Cloud Code validators when a thought signature from a
// non-Gemini model cannot be verified natively.
const PlaceholderThoughtSignature = "c2tpcF90aG91Z2h0X3NpZ25hdHVyZV92YWxpZGF0b3I="

var syntheticThoughtPrefixes = []string{
	"agy-openai-reasoning-v1:",
	"agy-anthropic-sig-v1:",
	"agy-raw-sig-v1:",
	"arg-luna-sig-v1:",
}

// IsSyntheticThoughtSignature reports whether sig is a base64-encoded synthetic
// replay marker emitted by legacy gateways.
func IsSyntheticThoughtSignature(sig string) bool {
	s := strings.TrimSpace(sig)
	if s == "" {
		return false
	}
	decoded, err := base64.StdEncoding.DecodeString(s)
	if err != nil {
		decoded, err = base64.RawStdEncoding.DecodeString(s)
		if err != nil {
			return false
		}
	}
	text := string(decoded)
	for _, prefix := range syntheticThoughtPrefixes {
		if strings.HasPrefix(text, prefix) {
			return true
		}
	}
	return false
}

// NormalizeGeminiThoughtSignature ensures every thoughtSignature emitted on
// the Gemini wire is valid standard base64 and never leaks synthetic replay blobs.
func NormalizeGeminiThoughtSignature(sig string, forFunctionCall bool) string {
	s := strings.TrimSpace(sig)
	if s == "" {
		return ""
	}
	if IsSyntheticThoughtSignature(s) {
		if forFunctionCall {
			return PlaceholderThoughtSignature
		}
		return ""
	}
	if _, err := base64.StdEncoding.DecodeString(s); err != nil {
		if forFunctionCall {
			return PlaceholderThoughtSignature
		}
		return ""
	}
	return s
}

// ToGeminiFinishReason maps provider finish reasons to Gemini GenerateContent enum values.
func ToGeminiFinishReason(reason string) string {
	switch strings.ToLower(strings.TrimSpace(reason)) {
	case "", "stop", "end_turn", "tool_calls", "tool_use", "function_call":
		return "STOP"
	case "length", "max_tokens":
		return "MAX_TOKENS"
	case "content_filter", "safety", "refusal":
		return "SAFETY"
	case "recitation":
		return "RECITATION"
	case "other":
		return "OTHER"
	default:
		return "STOP"
	}
}
