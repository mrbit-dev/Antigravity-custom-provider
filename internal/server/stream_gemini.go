package server

import (
	"bufio"
	"encoding/json"
	"fmt"
	"net/http"

	"arg-luna/internal/protocol"
)

func (s *Server) streamGemini(w http.ResponseWriter, r *http.Request, req protocol.ChatRequest) {
	st, err := s.router.Stream(r.Context(), req)
	if err != nil {
		s.writeError(w, err)
		return
	}
	defer st.Close()
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	flusher, _ := w.(http.Flusher)
	bw := bufio.NewWriter(w)
	write := func(v any) bool {
		b, err := json.Marshal(v)
		if err != nil {
			return false
		}
		if _, err = fmt.Fprintf(bw, "data: %s\n\n", b); err != nil {
			return false
		}
		_ = bw.Flush()
		if flusher != nil {
			flusher.Flush()
		}
		return true
	}
	for {
		ev, err := st.Recv()
		if err != nil {
			return
		}
		switch ev.Kind {
		case protocol.EventTextDelta:
			resp := protocol.GeminiResponse{Candidates: []protocol.GeminiCandidate{{Index: ev.Index, Content: protocol.GeminiContent{Role: "model", Parts: []protocol.GeminiPart{{Text: ev.Text}}}}}}
			if !write(resp) {
				return
			}
		case protocol.EventToolCallDelta:
			if ev.ToolCall == nil {
				continue
			}
			var args any
			_ = json.Unmarshal([]byte(ev.ToolCall.Function.Arguments), &args)
			part := protocol.GeminiPart{FunctionCall: map[string]any{"name": ev.ToolCall.Function.Name, "args": args}}
			resp := protocol.GeminiResponse{Candidates: []protocol.GeminiCandidate{{Index: ev.Index, Content: protocol.GeminiContent{Role: "model", Parts: []protocol.GeminiPart{part}}}}}
			if !write(resp) {
				return
			}
		case protocol.EventDone, protocol.EventError:
			return
		}
	}
}
