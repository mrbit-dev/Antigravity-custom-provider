package provider

import (
	"arg-luna/internal/protocol"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"
)

type openAIChunk struct {
	ID      string `json:"id"`
	Choices []struct {
		Index int `json:"index"`
		Delta struct {
			Role             string              `json:"role"`
			Content          string              `json:"content"`
			ReasoningContent string              `json:"reasoning_content,omitempty"`
			Reasoning        string              `json:"reasoning,omitempty"`
			ToolCalls        []protocol.ToolCall `json:"tool_calls"`
		} `json:"delta"`
		FinishReason string `json:"finish_reason"`
	} `json:"choices"`
	Usage *protocol.Usage `json:"usage,omitempty"`
}
type anthropicStreamEvent struct {
	Type  string `json:"type"`
	Index int    `json:"index,omitempty"`
	Delta struct {
		Type        string `json:"type"`
		Text        string `json:"text,omitempty"`
		Thinking    string `json:"thinking,omitempty"`
		StopReason  string `json:"stop_reason,omitempty"`
		PartialJSON string `json:"partial_json,omitempty"`
	} `json:"delta,omitempty"`
	ContentBlock struct {
		Type string `json:"type"`
		ID   string `json:"id,omitempty"`
		Name string `json:"name,omitempty"`
	} `json:"content_block,omitempty"`
	Message *protocol.AnthropicResponse `json:"message,omitempty"`
	Usage   *protocol.AnthropicUsage    `json:"usage,omitempty"`
}

func (p *HTTPProvider) Stream(ctx context.Context, req protocol.ChatRequest) (Stream, error) {
	req.Stream = true
	var body any
	switch p.api {
	case "anthropic":
		body = protocol.ToAnthropicRequest(req)
	case "openai-responses":
		body = protocol.ToResponsesRequest(req)
	default:
		body = protocol.ToOpenAIRequest(req)
	}
	raw, err := json.Marshal(body)
	if err != nil {
		return nil, err
	}
	streamCtx, cancel := context.WithCancel(ctx)
	hreq, err := http.NewRequestWithContext(streamCtx, http.MethodPost, p.endpoint(), strings.NewReader(string(raw)))
	if err != nil {
		cancel()
		return nil, err
	}
	hreq.Header.Set("Content-Type", "application/json")
	hreq.Header.Set("Accept", "text/event-stream")
	accountID, key := p.auth.resolveKey(streamCtx, p.id, p.apiKey)
	if p.api == "anthropic" {
		if key != "" {
			hreq.Header.Set("x-api-key", key)
		}
		hreq.Header.Set("anthropic-version", "2023-06-01")
	} else if key != "" {
		hreq.Header.Set("Authorization", "Bearer "+key)
	}
	resp, err := p.client.Do(hreq)
	if err != nil {
		cancel()
		return nil, err
	}
	p.auth.observeResponse(accountID, resp)
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		defer cancel()
		defer resp.Body.Close()
		b, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
		return nil, &protocol.ProviderError{Code: "upstream_http_error", Message: protocol.SanitizeErrorMessage(string(b)), StatusCode: resp.StatusCode, Retryable: resp.StatusCode == 408 || resp.StatusCode == 429 || resp.StatusCode >= 500}
	}
	es := &eventStream{ctx: streamCtx, cancel: cancel, events: make(chan protocol.StreamEvent, 16), done: make(chan struct{})}
	go func() {
		defer close(es.events)
		defer close(es.done)
		defer resp.Body.Close()
		terminal := false
		emit := func(event protocol.StreamEvent) error {
			if event.Kind == protocol.EventDone || event.Kind == protocol.EventError {
				if terminal {
					return nil
				}
				terminal = true
			}
			select {
			case es.events <- event:
				return nil
			case <-streamCtx.Done():
				return streamCtx.Err()
			}
		}
		err := protocol.ReadSSE(resp.Body, 16<<20, func(frame protocol.SSEFrame) error {
			if string(frame.Data) == "[DONE]" {
				return emit(protocol.StreamEvent{Kind: protocol.EventDone})
			}
			var events []protocol.StreamEvent
			switch p.api {
			case "anthropic":
				if ev := anthropicEvent(frame); ev.Kind != "" {
					events = []protocol.StreamEvent{ev}
				}
			case "openai-responses":
				if ev := responsesEvent(frame); ev.Kind != "" {
					events = []protocol.StreamEvent{ev}
				}
			default:
				events = openAIEvents(frame)
			}
			for _, ev := range events {
				if ev.Kind != "" {
					if err := emit(ev); err != nil {
						return err
					}
				}
			}
			return nil
		})
		if err != nil && streamCtx.Err() == nil {
			_ = emit(protocol.StreamEvent{Kind: protocol.EventError, Error: &protocol.ProviderError{Code: "stream_error", Message: protocol.SanitizeErrorMessage(err.Error())}})
		} else if err == nil && !terminal && streamCtx.Err() == nil {
			_ = emit(protocol.StreamEvent{Kind: protocol.EventError, Error: &protocol.ProviderError{Code: "stream_incomplete", Message: "provider stream ended before a terminal event"}})
		}
	}()
	return es, nil
}
func openAIEvents(frame protocol.SSEFrame) []protocol.StreamEvent {
	var c openAIChunk
	if json.Unmarshal(frame.Data, &c) != nil {
		return nil
	}
	if len(c.Choices) == 0 {
		if c.Usage != nil {
			return []protocol.StreamEvent{{Kind: protocol.EventUsage, Usage: c.Usage}}
		}
		return nil
	}
	ch := c.Choices[0]
	var out []protocol.StreamEvent
	thinking := ch.Delta.ReasoningContent
	if thinking == "" {
		thinking = ch.Delta.Reasoning
	}
	if thinking != "" {
		out = append(out, protocol.StreamEvent{Kind: protocol.EventThinkingDelta, ID: c.ID, Index: ch.Index, Thinking: thinking})
	}
	if ch.Delta.Content != "" {
		out = append(out, protocol.StreamEvent{Kind: protocol.EventTextDelta, ID: c.ID, Index: ch.Index, Text: ch.Delta.Content})
	}
	for i := range ch.Delta.ToolCalls {
		tc := ch.Delta.ToolCalls[i]
		out = append(out, protocol.StreamEvent{Kind: protocol.EventToolCallDelta, ID: c.ID, Index: ch.Index, ToolCall: &tc})
	}
	if c.Usage != nil {
		out = append(out, protocol.StreamEvent{Kind: protocol.EventUsage, Usage: c.Usage})
	}
	if ch.FinishReason != "" {
		out = append(out, protocol.StreamEvent{Kind: protocol.EventDone, ID: c.ID, Index: ch.Index, FinishReason: ch.FinishReason})
	}
	return out
}
func anthropicEvent(frame protocol.SSEFrame) protocol.StreamEvent {
	var e anthropicStreamEvent
	if json.Unmarshal(frame.Data, &e) != nil {
		return protocol.StreamEvent{}
	}
	switch e.Type {
	case "message_start":
		return protocol.StreamEvent{Kind: protocol.EventStart}
	case "content_block_delta":
		if e.Delta.Type == "thinking_delta" {
			thinking := e.Delta.Thinking
			if thinking == "" {
				thinking = e.Delta.Text
			}
			if thinking != "" {
				return protocol.StreamEvent{Kind: protocol.EventThinkingDelta, Index: e.Index, Thinking: thinking}
			}
		}
		if e.Delta.Text != "" {
			return protocol.StreamEvent{Kind: protocol.EventTextDelta, Index: e.Index, Text: e.Delta.Text}
		}
	case "message_delta":
		if e.Delta.StopReason != "" {
			return protocol.StreamEvent{Kind: protocol.EventDone, FinishReason: e.Delta.StopReason}
		}
	case "message_stop":
		return protocol.StreamEvent{Kind: protocol.EventDone}
	case "error":
		return protocol.StreamEvent{Kind: protocol.EventError, Error: &protocol.ProviderError{Code: "upstream_stream_error", Message: "provider stream error"}}
	}
	return protocol.StreamEvent{}
}
