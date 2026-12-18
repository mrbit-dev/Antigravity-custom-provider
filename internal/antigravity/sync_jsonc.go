package antigravity

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strings"
)

func hasJSONCComments(raw []byte) bool {
	inString, escaped := false, false
	for i := 0; i < len(raw); i++ {
		c := raw[i]
		if inString {
			if escaped {
				escaped = false
			} else if c == '\\' {
				escaped = true
			} else if c == '"' {
				inString = false
			}
			continue
		}
		if c == '"' {
			inString = true
			continue
		}
		if c == '/' && i+1 < len(raw) && (raw[i+1] == '/' || raw[i+1] == '*') {
			return true
		}
	}
	return false
}

func renderSettings(raw []byte, root map[string]any, models any) ([]byte, error) {
	if !hasJSONCComments(raw) {
		out, err := json.MarshalIndent(root, "", "  ")
		if err != nil {
			return nil, err
		}
		return append(out, '\n'), nil
	}
	start, end, openChar, err := locateJSONCValue(raw, "customModels")
	if err != nil {
		return nil, err
	}
	if models == nil {
		if openChar == '{' {
			models = map[string]any{}
		} else {
			models = []any{}
		}
	}
	encoded, err := json.MarshalIndent(models, "", "  ")
	if err != nil {
		return nil, err
	}
	return append(append(append([]byte{}, raw[:start]...), encoded...), raw[end:]...), nil
}

func locateJSONCValue(raw []byte, key string) (int, int, byte, error) {
	needle := []byte(`"` + key + `"`)
	for offset := 0; ; {
		i := bytes.Index(raw[offset:], needle)
		if i < 0 {
			return 0, 0, 0, fmt.Errorf("cannot safely preserve JSONC: key %q not found", key)
		}
		i += offset
		colon := i + len(needle)
		for colon < len(raw) && strings.ContainsRune(" \t\r\n", rune(raw[colon])) {
			colon++
		}
		if colon >= len(raw) || raw[colon] != ':' {
			offset = i + len(needle)
			continue
		}
		value := colon + 1
		for value < len(raw) && strings.ContainsRune(" \t\r\n", rune(raw[value])) {
			value++
		}
		if value >= len(raw) || (raw[value] != '[' && raw[value] != '{') {
			offset = i + len(needle)
			continue
		}
		openChar := raw[value]
		closeChar := byte(']')
		if openChar == '{' {
			closeChar = '}'
		}
		end, err := balancedJSONRange(raw, value, openChar, closeChar)
		if err != nil {
			return 0, 0, 0, err
		}
		return value, end, openChar, nil
	}
}

func balancedJSONRange(raw []byte, start int, open, close byte) (int, error) {
	depth := 0
	inString, escaped, lineComment, blockComment := false, false, false, false
	for i := start; i < len(raw); i++ {
		c := raw[i]
		if lineComment {
			if c == '\n' {
				lineComment = false
			}
			continue
		}
		if blockComment {
			if c == '*' && i+1 < len(raw) && raw[i+1] == '/' {
				blockComment = false
				i++
			}
			continue
		}
		if inString {
			if escaped {
				escaped = false
			} else if c == '\\' {
				escaped = true
			} else if c == '"' {
				inString = false
			}
			continue
		}
		if c == '"' {
			inString = true
			continue
		}
		if c == '/' && i+1 < len(raw) && raw[i+1] == '/' {
			lineComment = true
			i++
			continue
		}
		if c == '/' && i+1 < len(raw) && raw[i+1] == '*' {
			blockComment = true
			i++
			continue
		}
		if c == open {
			depth++
		}
		if c == close {
			depth--
			if depth == 0 {
				return i + 1, nil
			}
		}
	}
	return 0, fmt.Errorf("unterminated JSONC array")
}
