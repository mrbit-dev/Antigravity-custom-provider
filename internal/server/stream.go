package server

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"time"

	"arg-luna/internal/protocol"
)

// streamWriter owns the buffered SSE writer. Flushing both layers is required:
// http.Flusher only flushes bytes already handed to net/http, not bufio.Writer.
type streamWriter struct {
	w       *bufio.Writer
	flusher http.Flusher
}

func (s streamWriter) writeJSON(v any) error {
	b, err := json.Marshal(v)
	if err != nil {
		return err
	}
	if _, err = fmt.Fprintf(s.w, "data: %s\n\n", b); err != nil {
		return err
	}
	return s.flush()
}

func (s streamWriter) writeEvent(event string, v any) error {
	b, err := json.Marshal(v)
	if err != nil {
		return err
	}
	if _, err = fmt.Fprintf(s.w, "event: %s\ndata: %s\n\n", event, b); err != nil {
		return err
	}
	return s.flush()
}

func (s streamWriter) writeRaw(data string) error {
	if _, err := fmt.Fprintf(s.w, "data: %s\n\n", data); err != nil {
		return err
	}
	return s.flush()
}

func (s streamWriter) flush() error {
	if err := s.w.Flush(); err != nil {
		return err
	}
	if s.flusher != nil {
		s.flusher.Flush()
	}
	return nil
}

func streamEnded(ctx context.Context, err error) bool {
	return err == nil || errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) || ctx.Err() != nil
}

func streamError(err error) map[string]any {
	if err == nil {
		err = fmt.Errorf("provider stream ended before a terminal event")
	}
	return map[string]any{"error": map[string]string{"message": protocol.SanitizeErrorMessage(err.Error())}}
}

func (s *Server) streamOpenAI(w http.ResponseWriter, r *http.Request, req protocol.ChatRequest) {
	_, rt := s.current()
	start := time.Now()
	model := rt.ResolveModel(req.Model)
	provID := rt.ProviderFor(model)
	status := http.StatusOK
	var usage protocol.Usage
	var streamErr error
	defer func() {
		s.recordTelemetry(w, "openai", true, model, provID, status, start, usage, streamErr)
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
	w.Header().Set("Connection", "keep-alive")
	sw := streamWriter{w: bufio.NewWriter(w)}
	if flusher, ok := w.(http.Flusher); ok {
		sw.flusher = flusher
	}
	write := func(v any) bool { return sw.writeJSON(v) == nil }
	if !write(map[string]any{"id": "luna-stream", "object": "chat.completion.chunk", "choices": []any{map[string]any{"index": 0, "delta": map[string]string{"role": "assistant"}}}}) {
		return
	}
	finished := false
	finish := func(reason string) bool {
		if finished {
			return true
		}
		finished = true
		if reason == "" {
			reason = "stop"
		}
		if !write(map[string]any{"id": "luna-stream", "object": "chat.completion.chunk", "choices": []any{map[string]any{"index": 0, "delta": map[string]string{}, "finish_reason": reason}}}) {
			return false
		}
		return sw.writeRaw("[DONE]") == nil
	}
	for {
		ev, recvErr := st.Recv()
		if recvErr != nil {
			if !finished && !streamEnded(r.Context(), recvErr) {
				status = errorStatus(recvErr)
				streamErr = recvErr
				_ = write(streamError(recvErr))
			}
			return
		}
		switch ev.Kind {
		case protocol.EventTextDelta:
			if !write(map[string]any{"id": ev.ID, "object": "chat.completion.chunk", "choices": []any{map[string]any{"index": ev.Index, "delta": map[string]string{"content": ev.Text}}}}) {
				return
			}
		case protocol.EventThinkingDelta:
			if !write(map[string]any{"id": ev.ID, "object": "chat.completion.chunk", "choices": []any{map[string]any{"index": ev.Index, "delta": map[string]string{"reasoning_content": ev.Thinking}}}}) {
				return
			}
		case protocol.EventToolCallDelta:
			if ev.ToolCall != nil && !write(map[string]any{"id": ev.ID, "object": "chat.completion.chunk", "choices": []any{map[string]any{"index": ev.Index, "delta": map[string]any{"tool_calls": []protocol.ToolCall{*ev.ToolCall}}}}}) {
				return
			}
		case protocol.EventUsage:
			if ev.Usage != nil {
				usage = *ev.Usage
				if !write(map[string]any{"id": ev.ID, "object": "chat.completion.chunk", "choices": []any{}, "usage": ev.Usage}) {
					return
				}
			}
		case protocol.EventDone:
			if !finish(ev.FinishReason) {
				return
			}
			return
		case protocol.EventError:
			if !finished {
				finished = true
				status = errorStatus(ev.Error)
				streamErr = ev.Error
				_ = write(streamError(ev.Error))
			}
			return
		}
	}
}

func (s *Server) streamAnthropic(w http.ResponseWriter, r *http.Request, req protocol.ChatRequest) {
	_, rt := s.current()
	start := time.Now()
	model := rt.ResolveModel(req.Model)
	provID := rt.ProviderFor(model)
	status := http.StatusOK
	var usage protocol.Usage
	var streamErr error
	defer func() {
		s.recordTelemetry(w, "anthropic", true, model, provID, status, start, usage, streamErr)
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
	if !write("message_start", map[string]any{"type": "message_start", "message": map[string]any{"id": "luna-stream", "type": "message", "role": "assistant", "content": []any{}, "model": req.Model}}) {
		return
	}
	startedText, startedThinking := false, false
	finished := false
	finish := func(reason string) bool {
		if finished {
			return true
		}
		finished = true
		if startedThinking && !write("content_block_stop", map[string]any{"type": "content_block_stop", "index": 1}) {
			return false
		}
		if startedText && !write("content_block_stop", map[string]any{"type": "content_block_stop", "index": 0}) {
			return false
		}
		if !write("message_delta", map[string]any{"type": "message_delta", "delta": map[string]string{"stop_reason": reason}}) {
			return false
		}
		return write("message_stop", map[string]any{"type": "message_stop"})
	}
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
			if !startedThinking {
				if !write("content_block_start", map[string]any{"type": "content_block_start", "index": 1, "content_block": map[string]any{"type": "thinking", "thinking": ""}}) {
					return
				}
				startedThinking = true
			}
			if !write("content_block_delta", map[string]any{"type": "content_block_delta", "index": 1, "delta": map[string]string{"type": "thinking_delta", "thinking": ev.Thinking}}) {
				return
			}
		case protocol.EventTextDelta:
			if !startedText {
				if !write("content_block_start", map[string]any{"type": "content_block_start", "index": 0, "content_block": map[string]any{"type": "text", "text": ""}}) {
					return
				}
				startedText = true
			}
			if !write("content_block_delta", map[string]any{"type": "content_block_delta", "index": 0, "delta": map[string]string{"type": "text_delta", "text": ev.Text}}) {
				return
			}
		case protocol.EventUsage:
			if ev.Usage != nil {
				usage = *ev.Usage
			}
		case protocol.EventDone:
			if !finish(ev.FinishReason) {
				return
			}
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
