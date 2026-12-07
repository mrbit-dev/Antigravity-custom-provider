package protocol

import "strings"

func SanitizeErrorMessage(s string) string {
	s = strings.TrimSpace(s)
	if len(s) > 400 {
		s = s[:400] + "..."
	}
	for _, k := range []string{"sk-", "Bearer ", "api_key", "authorization"} {
		if i := strings.Index(strings.ToLower(s), strings.ToLower(k)); i >= 0 {
			s = s[:i] + "[redacted]"
		}
	}
	return s
}
