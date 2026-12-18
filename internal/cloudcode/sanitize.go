package cloudcode

import (
	"bytes"
	"compress/gzip"
	"encoding/json"
	"fmt"
	"io"
	"strings"

	"arg-luna/internal/protocol"
)

const defaultDecompressLimit int64 = 32 << 20

// DecompressIfGzip gunzips body when contentEncoding is gzip, enforcing limit
// so upstream compressed payloads cannot expand unbounded in memory.
func DecompressIfGzip(body []byte, contentEncoding string, limit int64) ([]byte, bool, error) {
	if !strings.EqualFold(strings.TrimSpace(contentEncoding), "gzip") || len(body) == 0 {
		return body, false, nil
	}
	if limit <= 0 {
		limit = defaultDecompressLimit
	}
	gz, err := gzip.NewReader(bytes.NewReader(body))
	if err != nil {
		return nil, true, fmt.Errorf("invalid gzip Cloud Code body: %w", err)
	}
	defer gz.Close()
	out, err := io.ReadAll(io.LimitReader(gz, limit+1))
	if err != nil {
		return nil, true, fmt.Errorf("read gzip Cloud Code body: %w", err)
	}
	if int64(len(out)) > limit {
		return nil, true, fmt.Errorf("Cloud Code response exceeds %d bytes", limit)
	}
	return out, true, nil
}

// SanitizeRequestBody neutralizes legacy synthetic thoughtSignature markers in
// native Cloud Code generation requests while leaving genuine native signatures
// and unchanged bodies byte-for-byte intact (fail-open on decode/gzip errors).
func SanitizeRequestBody(body []byte, contentEncoding string) (out []byte, strippedEncoding bool, modified bool) {
	isGzip := strings.EqualFold(strings.TrimSpace(contentEncoding), "gzip")
	if len(body) == 0 {
		return body, false, false
	}
	if !isGzip && !bytes.Contains(body, []byte("thoughtSignature")) && !bytes.Contains(body, []byte("thought_signature")) {
		return body, false, false
	}
	plain := body
	if isGzip {
		decoded, _, err := DecompressIfGzip(body, contentEncoding, defaultDecompressLimit)
		if err != nil {
			return body, false, false
		}
		plain = decoded
		if !bytes.Contains(plain, []byte("thoughtSignature")) && !bytes.Contains(plain, []byte("thought_signature")) {
			return body, false, false
		}
	}

	var doc any
	if err := json.Unmarshal(plain, &doc); err != nil {
		return body, false, false
	}
	if !sanitizeThoughtNode(doc) {
		return body, false, false
	}
	reencoded, err := json.Marshal(doc)
	if err != nil {
		return body, false, false
	}
	return reencoded, isGzip, true
}

func sanitizeThoughtNode(node any) bool {
	changed := false
	switch v := node.(type) {
	case map[string]any:
		_, hasFC := v["functionCall"]
		_, hasFCSnake := v["function_call"]
		isCallPart := hasFC || hasFCSnake
		for _, key := range []string{"thoughtSignature", "thought_signature"} {
			if raw, ok := v[key].(string); ok && protocol.IsSyntheticThoughtSignature(raw) {
				if isCallPart {
					v[key] = protocol.PlaceholderThoughtSignature
				} else {
					delete(v, key)
				}
				changed = true
			}
		}
		for _, child := range v {
			if sanitizeThoughtNode(child) {
				changed = true
			}
		}
	case []any:
		for _, child := range v {
			if sanitizeThoughtNode(child) {
				changed = true
			}
		}
	}
	return changed
}
