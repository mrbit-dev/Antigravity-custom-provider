package antigravity

import (
	"strings"
	"testing"
)

func TestBuildDesktopHookIsSecretFree(t *testing.T) {
	hook, err := BuildDesktopHook("127.0.0.1", 24180)
	if err != nil {
		t.Fatal(err)
	}
	if hook.Platform == "" || hook.Path == "" || !strings.Contains(hook.Content, "GOOGLE_GEMINI_BASE_URL") || strings.Contains(hook.Content, "API_KEY") {
		t.Fatalf("hook=%#v", hook)
	}
}
