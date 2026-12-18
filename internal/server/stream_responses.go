package server

import (
	"bufio"
	"net/http"
	"time"

	"arg-luna/internal/protocol"
)

// streamResponses emits the public Responses API event names while consuming
// the provider-neutral stream. Unknown provider-neutral events are ignored.
func (s *Server) streamResponses(w http.ResponseWriter, r *http.Request, req protocol.ChatRequest) {
	_, rt := s.current()
	start := time.Now()
	model := rt.ResolveModel(req.Model)
	provID := rt.ProviderFor(model)
	status := http.StatusOK
	var usage protocol.Usage
	var streamErr error
	defer func() {
		s.recordTelemetry(w, "responses", true, model, provID, status, start, usage, streamErr)
	}()

	st, err := rt.Stream(r.Context(), req)
	if err != nil {
		status = errorStatus(err)
		streamErr = err
		s.writeError(w, err)
		return
	}
	defer st.Close()
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	sw := streamWriter{w: bufio.NewWriter(w)}
	if flusher, ok := w.(http.Flusher); ok {
		sw.flusher = flusher
	}
	write := func(event string, data any) bool { return sw.writeEvent(event, data) == nil }
	if !write("response.created", map[string]any{"type": "response.created", "response": map[string]any{"id": "luna-stream", "object": "response", "model": req.Model, "status": "in_progress"}}) {
		return
	}
	finished := false
	for {
		ev, recvErr := st.Recv()
		if recvErr != nil {
			if !finished && !streamEnded(r.Context(), recvErr) {
				status = errorStatus(recvErr)
				streamErr = recvErr
				_ = write("error", streamError(recvErr))
			}
			return
		}
		switch ev.Kind {
		case protocol.EventThinkingDelta:
			if !write("response.reasoning_summary_text.delta", map[string]any{"type": "response.reasoning_summary_text.delta", "delta": ev.Thinking}) {
				return
			}
		case protocol.EventTextDelta:
			if !write("response.output_text.delta", map[string]any{"type": "response.output_text.delta", "delta": ev.Text}) {
				return
			}
		case protocol.EventToolCallDelta:
			if ev.ToolCall != nil && !write("response.function_call_arguments.delta", map[string]any{"type": "response.function_call_arguments.delta", "delta": ev.ToolCall.Function.Arguments, "item": map[string]any{"type": "function_call", "call_id": ev.ToolCall.ID, "name": ev.ToolCall.Function.Name}}) {
				return
			}
		case protocol.EventUsage:
			if ev.Usage != nil {
				usage = *ev.Usage
			}
		case protocol.EventStart:
			continue
		case protocol.EventDone:
			if finished {
				return
			}
			finished = true
			_ = write("response.completed", map[string]any{"type": "response.completed", "response": map[string]any{"id": "luna-stream", "object": "response", "model": req.Model, "status": "completed"}})
			return
		case protocol.EventError:
			if !finished {
				finished = true
				status = errorStatus(ev.Error)
				streamErr = ev.Error
				_ = write("error", streamError(ev.Error))
			}
			return
		}
	}
}
