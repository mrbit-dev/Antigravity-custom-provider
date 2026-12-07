package protocol

import (
	"strings"
	"testing"
)

func TestReadSSE(t *testing.T) {
	var got []SSEFrame
	err := ReadSSE(strings.NewReader("event: message\nid: 7\ndata: {\"x\":1}\n\ndata: done\n\n"), 1024, func(f SSEFrame) error { got = append(got, f); return nil })
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got[0].Event != "message" || got[0].ID != "7" || string(got[1].Data) != "done" {
		t.Fatalf("unexpected frames: %#v", got)
	}
}
func TestReadSSELimit(t *testing.T) {
	err := ReadSSE(strings.NewReader("data: too-long\n\n"), 2, func(SSEFrame) error { return nil })
	if err == nil {
		t.Fatal("expected limit error")
	}
}
