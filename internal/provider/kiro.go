package provider

import (
	"arg-luna/internal/protocol"
	"context"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// KiroProvider is a deliberately explicit adapter for a configured Kiro-like
// event-stream endpoint. It does not discover or import desktop credentials.
type KiroProvider struct {
	id      string
	baseURL string
	apiKey  string
	client  *http.Client
	auth    *AuthHook
}

type kiroRequest struct {
	Model    string             `json:"model"`
	Messages []protocol.Message `json:"messages"`
	Tools    []protocol.Tool    `json:"tools,omitempty"`
	Stream   bool               `json:"stream"`
}

func NewKiro(id, baseURL, apiKey string, timeoutSec int) *KiroProvider {
	if timeoutSec <= 0 {
		timeoutSec = 120
	}
	transport := &http.Transport{TLSClientConfig: &tls.Config{MinVersion: tls.VersionTLS12}, Proxy: http.ProxyFromEnvironment, MaxIdleConns: 16, IdleConnTimeout: 90 * time.Second, ResponseHeaderTimeout: time.Duration(timeoutSec) * time.Second}
	return &KiroProvider{id: id, baseURL: strings.TrimRight(baseURL, "/"), apiKey: apiKey, client: &http.Client{Transport: transport, Timeout: time.Duration(timeoutSec) * time.Second, CheckRedirect: func(req *http.Request, via []*http.Request) error {
		return fmt.Errorf("upstream redirects are disabled")
	}}}
}

func (p *KiroProvider) ID() string       { return p.id }
func (p *KiroProvider) endpoint() string { return p.baseURL + "/generate" }

func (p *KiroProvider) Complete(ctx context.Context, req protocol.ChatRequest) (protocol.ChatResponse, error) {
	st, err := p.Stream(ctx, req)
	if err != nil {
		return protocol.ChatResponse{}, err
	}
	defer st.Close()
	out := protocol.ChatResponse{ID: "kiro-response", Model: req.Model}
	choice := protocol.Choice{Index: 0, Message: protocol.Message{Role: "assistant"}}
	for {
		ev, err := st.Recv()
		if err != nil {
			return protocol.ChatResponse{}, err
		}
		switch ev.Kind {
		case protocol.EventTextDelta:
			choice.Message.Content = append(choice.Message.Content, protocol.ContentPart{Type: "text", Text: ev.Text})
		case protocol.EventThinkingDelta:
			choice.Message.Content = append(choice.Message.Content, protocol.ContentPart{Type: "thinking", Text: ev.Thinking})
		case protocol.EventToolCallDelta:
			if ev.ToolCall != nil {
				choice.Message.ToolCalls = append(choice.Message.ToolCalls, *ev.ToolCall)
			}
		case protocol.EventUsage:
			if ev.Usage != nil {
				out.Usage = *ev.Usage
			}
		case protocol.EventDone:
			choice.FinishReason = ev.FinishReason
			out.Choices = []protocol.Choice{choice}
			return out, nil
		case protocol.EventError:
			if ev.Error != nil {
				return protocol.ChatResponse{}, ev.Error
			}
			return protocol.ChatResponse{}, fmt.Errorf("Kiro stream error")
		}
	}
}

func (p *KiroProvider) Stream(ctx context.Context, req protocol.ChatRequest) (Stream, error) {
	if err := validateKiroURL(p.baseURL); err != nil {
		return nil, err
	}
	raw, err := json.Marshal(kiroRequest{Model: req.Model, Messages: req.Messages, Tools: req.Tools, Stream: true})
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
	hreq.Header.Set("Accept", "application/vnd.amazon.eventstream")
	accountID, key := p.auth.resolveKey(streamCtx, p.id, p.apiKey)
	if key != "" {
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
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
		return nil, &protocol.ProviderError{Code: "kiro_http_error", Message: protocol.SanitizeErrorMessage(string(body)), StatusCode: resp.StatusCode, Retryable: resp.StatusCode == 408 || resp.StatusCode == 429 || resp.StatusCode >= 500}
	}
	es := &eventStream{ctx: streamCtx, cancel: cancel, events: make(chan protocol.StreamEvent, 16), done: make(chan struct{})}
	go func() {
		defer close(es.events)
		defer close(es.done)
		defer resp.Body.Close()
		terminal := false
		emit := func(ev protocol.StreamEvent) error {
			if ev.Kind == protocol.EventDone || ev.Kind == protocol.EventError {
				if terminal {
					return nil
				}
				terminal = true
			}
			select {
			case es.events <- ev:
				return nil
			case <-streamCtx.Done():
				return streamCtx.Err()
			}
		}
		err := protocol.ReadKiroEventStream(resp.Body, 4<<20, func(event protocol.KiroEvent) error {
			return emit(kiroStreamEvent(event))
		})
		if err != nil && streamCtx.Err() == nil {
			_ = emit(protocol.StreamEvent{Kind: protocol.EventError, Error: &protocol.ProviderError{Code: "kiro_stream_error", Message: protocol.SanitizeErrorMessage(err.Error())}})
		} else if err == nil && !terminal && streamCtx.Err() == nil {
			_ = emit(protocol.StreamEvent{Kind: protocol.EventError, Error: &protocol.ProviderError{Code: "kiro_stream_incomplete", Message: "Kiro stream ended before a terminal event"}})
		}
	}()
	return es, nil
}

func kiroStreamEvent(event protocol.KiroEvent) protocol.StreamEvent {
	switch event.Type {
	case "text", "output_text", "content_block_delta":
		return protocol.StreamEvent{Kind: protocol.EventTextDelta, Text: event.Text}
	case "thinking", "reasoning":
		return protocol.StreamEvent{Kind: protocol.EventThinkingDelta, Thinking: event.Thinking}
	case "tool_call", "function_call":
		return protocol.StreamEvent{Kind: protocol.EventToolCallDelta, ToolCall: event.ToolCall}
	case "usage":
		return protocol.StreamEvent{Kind: protocol.EventUsage, Usage: event.Usage}
	case "done", "complete", "message_stop":
		return protocol.StreamEvent{Kind: protocol.EventDone}
	case "error":
		return protocol.StreamEvent{Kind: protocol.EventError, Error: &protocol.ProviderError{Code: "kiro_provider_error", Message: protocol.SanitizeErrorMessage(event.Error)}}
	default:
		if event.Done {
			return protocol.StreamEvent{Kind: protocol.EventDone}
		}
		return protocol.StreamEvent{}
	}
}

func validateKiroURL(raw string) error {
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" || u.User != nil {
		return fmt.Errorf("invalid Kiro endpoint")
	}
	if u.Scheme == "https" {
		return nil
	}
	if u.Scheme == "http" {
		host := strings.ToLower(u.Hostname())
		if host == "localhost" || host == "127.0.0.1" || host == "::1" {
			return nil
		}
	}
	return fmt.Errorf("Kiro endpoint must use HTTPS")
}
