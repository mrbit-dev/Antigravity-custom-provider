package provider

import (
	"arg-luna/internal/protocol"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestResponsesStreamMapsDeltasAndUsesResponsesBody(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/responses" {
			t.Errorf("path = %q, want /responses", r.URL.Path)
		}
		var body map[string]any
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("decode request: %v", err)
		} else if _, ok := body["input"]; !ok {
			t.Errorf("request is missing Responses input: %#v", body)
		}
		w.Header().Set("Content-Type", "text/event-stream")
		_, _ = io.WriteString(w, "event: response.created\ndata: {\"type\":\"response.created\",\"response\":{\"id\":\"resp_1\"}}\n\n")
		_, _ = io.WriteString(w, "event: response.reasoning_summary_text.delta\ndata: {\"type\":\"response.reasoning_summary_text.delta\",\"delta\":\"reason\"}\n\n")
		_, _ = io.WriteString(w, "event: response.output_text.delta\ndata: {\"type\":\"response.output_text.delta\",\"delta\":\"hello\"}\n\n")
		_, _ = io.WriteString(w, "event: response.function_call_arguments.delta\ndata: {\"type\":\"response.function_call_arguments.delta\",\"delta\":\"{\\\"x\\\":1}\",\"item_id\":\"call_1\",\"item\":{\"name\":\"lookup\"}}\n\n")
		_, _ = io.WriteString(w, "event: response.completed\ndata: {\"type\":\"response.completed\"}\n\n")
	}))
	defer server.Close()

	p := NewHTTP("p", server.URL, "key", "openai-responses", 10)
	st, err := p.Stream(context.Background(), protocol.ChatRequest{Model: "demo", Messages: []protocol.Message{{Role: "user", Content: []protocol.ContentPart{{Type: "text", Text: "hi"}}}}})
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()

	var got []protocol.StreamEvent
	for {
		ev, err := st.Recv()
		if err != nil {
			t.Fatalf("Recv: %v (events=%#v)", err, got)
		}
		got = append(got, ev)
		if ev.Kind == protocol.EventDone {
			break
		}
	}
	if len(got) != 5 || got[0].Kind != protocol.EventStart || got[0].ID != "resp_1" {
		t.Fatalf("events = %#v", got)
	}
	if got[1].Thinking != "reason" || got[2].Text != "hello" {
		t.Fatalf("thinking/text events = %#v %#v", got[1], got[2])
	}
	if got[3].ToolCall == nil || got[3].ToolCall.ID != "call_1" || got[3].ToolCall.Function.Name != "lookup" || got[3].ToolCall.Function.Arguments != "{\"x\":1}" {
		t.Fatalf("tool event = %#v", got[3])
	}
}

func TestStreamEOFWithoutTerminalEmitsError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		_, _ = io.WriteString(w, "data: {\"id\":\"chat_1\",\"choices\":[{\"index\":0,\"delta\":{\"content\":\"partial\"}}]}\n\n")
	}))
	defer server.Close()

	p := NewHTTP("p", server.URL, "key", "openai-compatible", 10)
	st, err := p.Stream(context.Background(), protocol.ChatRequest{Model: "demo"})
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	_, err = st.Recv()
	if err != nil {
		t.Fatal(err)
	}
	ev, err := st.Recv()
	if err != nil {
		t.Fatalf("terminal error Recv: %v", err)
	}
	if ev.Kind != protocol.EventError || ev.Error == nil || ev.Error.Code != "stream_incomplete" {
		t.Fatalf("event = %#v", ev)
	}
}

func TestStreamCloseCancelsProducer(t *testing.T) {
	closed := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		if f, ok := w.(http.Flusher); ok {
			_, _ = io.WriteString(w, "data: {\"choices\":[{\"delta\":{\"content\":\"x\"}}]}\n\n")
			f.Flush()
		}
		<-r.Context().Done()
		close(closed)
	}))
	defer server.Close()

	p := NewHTTP("p", server.URL, "key", "openai-compatible", 10)
	st, err := p.Stream(context.Background(), protocol.ChatRequest{Model: "demo"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := st.Recv(); err != nil {
		t.Fatal(err)
	}
	_ = st.Close()
	select {
	case <-closed:
	case <-time.After(2 * time.Second):
		t.Fatal("producer did not observe stream cancellation")
	}
}

func TestResponsesEventRejectsMalformedFrame(t *testing.T) {
	ev := responsesEvent(protocol.SSEFrame{Data: []byte(strings.Repeat("{", 4))})
	if ev.Kind != "" {
		t.Fatalf("malformed event = %#v", ev)
	}
}

func TestOpenAIStreamMultiEventAndFragmentedToolCalls(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		_, _ = io.WriteString(w, "data: {\"id\":\"cmpl-1\",\"choices\":[{\"index\":0,\"delta\":{\"reasoning\":\"thinking...\"}}]}\n\n")
		_, _ = io.WriteString(w, "data: {\"id\":\"cmpl-1\",\"choices\":[{\"index\":0,\"delta\":{\"tool_calls\":[{\"id\":\"call_abc\",\"type\":\"function\",\"function\":{\"name\":\"get_time\",\"arguments\":\"\"}}]}}]}\n\n")
		_, _ = io.WriteString(w, "data: {\"id\":\"cmpl-1\",\"choices\":[{\"index\":0,\"delta\":{\"tool_calls\":[{\"id\":\"\",\"type\":\"\",\"function\":{\"name\":\"\",\"arguments\":\"{\\\"tz\\\":\\\"\"}}]}}]}\n\n")
		_, _ = io.WriteString(w, "data: {\"id\":\"cmpl-1\",\"choices\":[{\"index\":0,\"delta\":{\"tool_calls\":[{\"id\":\"\",\"type\":\"\",\"function\":{\"name\":\"\",\"arguments\":\"UTC\\\"}\"}}]}}]}\n\n")
		_, _ = io.WriteString(w, "data: {\"id\":\"cmpl-1\",\"choices\":[{\"index\":0,\"delta\":{\"content\":\"ok\"},\"finish_reason\":\"stop\"}],\"usage\":{\"prompt_tokens\":3,\"completion_tokens\":4,\"total_tokens\":7}}\n\n")
		_, _ = io.WriteString(w, "data: [DONE]\n\n")
	}))
	defer server.Close()

	p := NewHTTP("p", server.URL, "key", "openai-compatible", 10)
	st, err := p.Stream(context.Background(), protocol.ChatRequest{Model: "demo"})
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()

	var got []protocol.StreamEvent
	for {
		ev, err := st.Recv()
		if err != nil {
			t.Fatalf("Recv error: %v (events=%#v)", err, got)
		}
		got = append(got, ev)
		if ev.Kind == protocol.EventDone {
			break
		}
	}
	if len(got) != 7 {
		t.Fatalf("expected 7 events (thinking, 3 tool deltas, text, usage, done), got %d: %#v", len(got), got)
	}
	if got[0].Kind != protocol.EventThinkingDelta || got[0].Thinking != "thinking..." {
		t.Fatalf("unexpected reasoning event: %#v", got[0])
	}
	if got[1].Kind != protocol.EventToolCallDelta || got[1].ToolCall.ID != "call_abc" || got[1].ToolCall.Function.Name != "get_time" {
		t.Fatalf("unexpected first tool delta: %#v", got[1])
	}
	if got[4].Kind != protocol.EventTextDelta || got[4].Text != "ok" {
		t.Fatalf("expected combined chunk text delta, got %#v", got[4])
	}
	if got[5].Kind != protocol.EventUsage || got[5].Usage == nil || got[5].Usage.TotalTokens != 7 {
		t.Fatalf("expected combined chunk usage, got %#v", got[5])
	}
	if got[6].Kind != protocol.EventDone || got[6].FinishReason != "stop" {
		t.Fatalf("expected done with stop reason, got %#v", got[6])
	}
}
