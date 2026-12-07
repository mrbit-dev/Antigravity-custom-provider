package provider

import (
	"arg-luna/internal/protocol"
	"context"
	"encoding/binary"
	"encoding/json"
	"hash/crc32"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

func kiroTestFrame(t *testing.T, value protocol.KiroEvent) []byte {
	t.Helper()
	payload, err := json.Marshal(value)
	if err != nil {
		t.Fatal(err)
	}
	total := 16 + len(payload)
	frame := make([]byte, total)
	binary.BigEndian.PutUint32(frame[0:4], uint32(total))
	binary.BigEndian.PutUint32(frame[4:8], 0)
	binary.BigEndian.PutUint32(frame[8:12], crc32.ChecksumIEEE(frame[:8]))
	copy(frame[12:], payload)
	binary.BigEndian.PutUint32(frame[total-4:], crc32.ChecksumIEEE(frame[:total-4]))
	return frame
}

func TestKiroStreamAdapter(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/generate" || r.Header.Get("Authorization") != "Bearer secret" {
			t.Errorf("request path=%q auth=%q", r.URL.Path, r.Header.Get("Authorization"))
		}
		w.Header().Set("Content-Type", "application/vnd.amazon.eventstream")
		_, _ = w.Write(kiroTestFrame(t, protocol.KiroEvent{Type: "text", Text: "hello"}))
		_, _ = w.Write(kiroTestFrame(t, protocol.KiroEvent{Type: "thinking", Thinking: "reason"}))
		call := protocol.ToolCall{ID: "call_1", Type: "function"}
		call.Function.Name = "lookup"
		call.Function.Arguments = `{"x":1}`
		_, _ = w.Write(kiroTestFrame(t, protocol.KiroEvent{Type: "tool_call", ToolCall: &call}))
		_, _ = w.Write(kiroTestFrame(t, protocol.KiroEvent{Type: "usage", Usage: &protocol.Usage{InputTokens: 1, OutputTokens: 2, TotalTokens: 3}}))
		_, _ = w.Write(kiroTestFrame(t, protocol.KiroEvent{Type: "done", Done: true}))
	}))
	defer server.Close()

	p := NewKiro("kiro", server.URL, "secret", 10)
	st, err := p.Stream(context.Background(), protocol.ChatRequest{Model: "demo"})
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	var got []protocol.StreamEvent
	for {
		ev, err := st.Recv()
		if err != nil {
			t.Fatalf("Recv: %v events=%#v", err, got)
		}
		got = append(got, ev)
		if ev.Kind == protocol.EventDone {
			break
		}
	}
	if len(got) != 5 || got[0].Text != "hello" || got[1].Thinking != "reason" || got[2].ToolCall == nil || got[3].Usage == nil {
		t.Fatalf("events = %#v", got)
	}
}

func TestKiroRejectsRemoteHTTP(t *testing.T) {
	p := NewKiro("kiro", "http://example.test", "", 10)
	if _, err := p.Stream(context.Background(), protocol.ChatRequest{}); err == nil {
		t.Fatal("remote HTTP unexpectedly accepted")
	}
}

func TestKiroIncompleteStreamEmitsError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/vnd.amazon.eventstream")
		_, _ = io.WriteString(w, "bad")
	}))
	defer server.Close()
	p := NewKiro("kiro", server.URL, "", 10)
	st, err := p.Stream(context.Background(), protocol.ChatRequest{})
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	ev, err := st.Recv()
	if err != nil {
		t.Fatal(err)
	}
	if ev.Kind != protocol.EventError || ev.Error == nil || ev.Error.Code != "kiro_stream_error" {
		t.Fatalf("event = %#v", ev)
	}
}
