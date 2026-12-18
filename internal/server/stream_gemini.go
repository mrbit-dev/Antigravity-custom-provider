package server

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"sort"
	"strings"
	"time"

	"arg-luna/internal/protocol"
)

type geminiStreamToolCall struct {
	slot int
	id   string
	name string
	args strings.Builder
}

type geminiToolAccumulator struct {
	calls   []*geminiStreamToolCall
	sentSig bool
}

func (a *geminiToolAccumulator) appendDelta(call *protocol.ToolCall) {
	if call == nil {
		return
	}
	var target *geminiStreamToolCall
	if call.Index != nil {
		slot := *call.Index
		for _, existing := range a.calls {
			if existing.slot == slot {
				target = existing
				break
			}
		}
		if target == nil {
			target = &geminiStreamToolCall{slot: slot}
			a.calls = append(a.calls, target)
		}
	} else {
		id := strings.TrimSpace(call.ID)
		name := strings.TrimSpace(call.Function.Name)
		var last *geminiStreamToolCall
		if len(a.calls) > 0 {
			last = a.calls[len(a.calls)-1]
		}
		startNew := last == nil ||
			(id != "" && ((last.id != "" && last.id != id) || (last.name != "" && name != ""))) ||
			(id == "" && name != "" && last.name != "" && last.name != name)
		if startNew {
			target = &geminiStreamToolCall{slot: len(a.calls)}
			a.calls = append(a.calls, target)
		} else {
			target = last
		}
	}
	if call.ID != "" && target.id == "" {
		target.id = call.ID
	}
	if call.Function.Name != "" && target.name == "" {
		target.name = call.Function.Name
	}
	if call.Function.Arguments != "" {
		target.args.WriteString(call.Function.Arguments)
	}
}

func (a *geminiToolAccumulator) drainParts() []protocol.GeminiPart {
	if len(a.calls) == 0 {
		return nil
	}
	sort.SliceStable(a.calls, func(i, j int) bool {
		return a.calls[i].slot < a.calls[j].slot
	})
	var parts []protocol.GeminiPart
	for _, tc := range a.calls {
		if strings.TrimSpace(tc.name) == "" {
			continue
		}
		var args map[string]any
		if raw := strings.TrimSpace(tc.args.String()); raw != "" {
			_ = json.Unmarshal([]byte(raw), &args)
		}
		if args == nil {
			args = map[string]any{}
		}
		fc := map[string]any{"name": tc.name, "args": args}
		if tc.id != "" {
			fc["id"] = tc.id
		}
		part := protocol.GeminiPart{FunctionCall: fc}
		if !a.sentSig {
			part.ThoughtSignature = protocol.PlaceholderThoughtSignature
			a.sentSig = true
		}
		parts = append(parts, part)
	}
	a.calls = nil
	return parts
}

func (s *Server) streamGemini(w http.ResponseWriter, r *http.Request, req protocol.ChatRequest) {
	_, rt := s.current()
	start := time.Now()
	model := rt.ResolveModel(req.Model)
	provID := rt.ProviderFor(model)
	status := http.StatusOK
	var usage protocol.Usage
	var streamErr error
	defer func() {
		s.recordTelemetry(w, "gemini", true, model, provID, status, start, usage, streamErr)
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
	finished := false
	var toolAcc geminiToolAccumulator
	flushToolCalls := func() bool {
		parts := toolAcc.drainParts()
		if len(parts) == 0 {
			return true
		}
		return write(protocol.GeminiResponse{Candidates: []protocol.GeminiCandidate{{
			Index:   0,
			Content: protocol.GeminiContent{Role: "model", Parts: parts},
		}}})
	}
	for {
		ev, err := st.Recv()
		if err != nil {
			if err != io.EOF && !finished && !streamEnded(r.Context(), err) {
				status = errorStatus(err)
				streamErr = err
			}
			return
		}
		switch ev.Kind {
		case protocol.EventThinkingDelta:
			resp := protocol.GeminiResponse{Candidates: []protocol.GeminiCandidate{{Index: ev.Index, Content: protocol.GeminiContent{Role: "model", Parts: []protocol.GeminiPart{{Text: ev.Thinking, Thought: true}}}}}}
			if !write(resp) {
				return
			}
		case protocol.EventTextDelta:
			if !flushToolCalls() {
				return
			}
			resp := protocol.GeminiResponse{Candidates: []protocol.GeminiCandidate{{Index: ev.Index, Content: protocol.GeminiContent{Role: "model", Parts: []protocol.GeminiPart{{Text: ev.Text}}}}}}
			if !write(resp) {
				return
			}
		case protocol.EventToolCallDelta:
			toolAcc.appendDelta(ev.ToolCall)
		case protocol.EventUsage:
			if ev.Usage != nil {
				usage = *ev.Usage
				resp := protocol.GeminiResponse{
					UsageMetadata: &protocol.GeminiUsageMetadata{
						PromptTokenCount:        ev.Usage.InputTokens,
						CandidatesTokenCount:    ev.Usage.OutputTokens,
						TotalTokenCount:         ev.Usage.TotalTokens,
						CachedContentTokenCount: ev.Usage.CachedTokens,
						ThoughtsTokenCount:      ev.Usage.ReasoningTokens,
					},
				}
				if !write(resp) {
					return
				}
			}
		case protocol.EventDone:
			finished = true
			if !flushToolCalls() {
				return
			}
			resp := protocol.GeminiResponse{
				Candidates: []protocol.GeminiCandidate{{
					Index:        0,
					FinishReason: protocol.ToGeminiFinishReason(ev.FinishReason),
					Content:      protocol.GeminiContent{Role: "model", Parts: []protocol.GeminiPart{}},
				}},
			}
			_ = write(resp)
			return
		case protocol.EventError:
			finished = true
			status = errorStatus(ev.Error)
			streamErr = ev.Error
			return
		}
	}
}
