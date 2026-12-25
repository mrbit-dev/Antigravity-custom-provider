package provider

import (
	"context"
	"crypto/tls"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"arg-luna/internal/protocol"
)

type HTTPProvider struct {
	id, baseURL, apiKey, api string
	client                   *http.Client
	auth                     *AuthHook
}

func NewHTTP(id, baseURL, apiKey, api string, timeoutSec int) *HTTPProvider {
	if timeoutSec <= 0 {
		timeoutSec = 120
	}
	transport := &http.Transport{TLSClientConfig: &tls.Config{MinVersion: tls.VersionTLS12}, Proxy: http.ProxyFromEnvironment, MaxIdleConns: 32, IdleConnTimeout: 90 * time.Second, ResponseHeaderTimeout: time.Duration(timeoutSec) * time.Second}
	return &HTTPProvider{id: id, baseURL: strings.TrimRight(baseURL, "/"), apiKey: apiKey, api: api, client: &http.Client{Transport: transport, Timeout: time.Duration(timeoutSec) * time.Second, CheckRedirect: func(req *http.Request, via []*http.Request) error {
		return fmt.Errorf("upstream redirects are disabled")
	}}}
}
func (p *HTTPProvider) ID() string { return p.id }
func (p *HTTPProvider) endpoint() string {
	switch p.api {
	case "anthropic":
		return p.baseURL + "/messages"
	case "openai-responses":
		return p.baseURL + "/responses"
	default:
		return p.baseURL + "/chat/completions"
	}
}
func isChatGPTCodexBase(baseURL string) bool {
	return strings.Contains(strings.ToLower(baseURL), "chatgpt.com/backend-api")
}

func extractChatGPTAccountID(jwt string) string {
	parts := strings.Split(strings.TrimSpace(jwt), ".")
	if len(parts) < 2 {
		return ""
	}
	payload, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		payload, err = base64.URLEncoding.DecodeString(parts[1])
		if err != nil {
			return ""
		}
	}
	var claims map[string]any
	if json.Unmarshal(payload, &claims) != nil {
		return ""
	}
	if authMap, ok := claims["https://api.openai.com/auth"].(map[string]any); ok {
		if id, ok := authMap["chatgpt_account_id"].(string); ok {
			return strings.TrimSpace(id)
		}
	}
	return ""
}

func (p *HTTPProvider) buildRequestBody(req protocol.ChatRequest) ([]byte, error) {
	var body any
	switch p.api {
	case "anthropic":
		body = protocol.ToAnthropicRequest(req)
	case "openai-responses":
		if isChatGPTCodexBase(p.baseURL) {
			body = protocol.ToCodexResponsesRequest(req)
		} else {
			body = protocol.ToResponsesRequest(req)
		}
	default:
		body = protocol.ToOpenAIRequest(req)
	}
	return json.Marshal(body)
}

func (p *HTTPProvider) setAuthHeaders(ctx context.Context, hreq *http.Request) string {
	accountID, key := p.auth.resolveKey(ctx, p.id, p.apiKey)
	if p.api == "anthropic" {
		if key != "" {
			hreq.Header.Set("x-api-key", key)
		}
		hreq.Header.Set("anthropic-version", "2023-06-01")
	} else if key != "" {
		hreq.Header.Set("Authorization", "Bearer "+key)
		if isChatGPTCodexBase(p.baseURL) {
			if acctID := extractChatGPTAccountID(key); acctID != "" {
				hreq.Header.Set("ChatGPT-Account-Id", acctID)
			}
		}
	}
	return accountID
}

func (p *HTTPProvider) completeFromStream(ctx context.Context, req protocol.ChatRequest) (protocol.ChatResponse, error) {
	st, err := p.Stream(ctx, req)
	if err != nil {
		return protocol.ChatResponse{}, err
	}
	defer st.Close()

	var textBuf, thinkBuf strings.Builder
	var usage protocol.Usage
	var finishReason, respID string
	var toolCalls []protocol.ToolCall
	toolIdx := map[string]int{}

	for {
		ev, err := st.Recv()
		if err != nil {
			if err == io.EOF {
				break
			}
			return protocol.ChatResponse{}, err
		}
		if ev.ID != "" && respID == "" {
			respID = ev.ID
		}
		switch ev.Kind {
		case protocol.EventTextDelta:
			textBuf.WriteString(ev.Text)
		case protocol.EventThinkingDelta:
			thinkBuf.WriteString(ev.Thinking)
		case protocol.EventToolCallDelta:
			if ev.ToolCall != nil {
				key := ev.ToolCall.ID
				if key == "" {
					key = ev.ToolCall.Function.Name
				}
				idx, ok := toolIdx[key]
				if !ok {
					idx = len(toolCalls)
					toolIdx[key] = idx
					toolCalls = append(toolCalls, protocol.ToolCall{ID: ev.ToolCall.ID, Type: "function"})
					toolCalls[idx].Function.Name = ev.ToolCall.Function.Name
				}
				toolCalls[idx].Function.Arguments += ev.ToolCall.Function.Arguments
			}
		case protocol.EventUsage:
			if ev.Usage != nil {
				usage = *ev.Usage
			}
		case protocol.EventDone:
			finishReason = ev.FinishReason
			goto assembled
		case protocol.EventError:
			if ev.Error != nil {
				return protocol.ChatResponse{}, ev.Error
			}
			return protocol.ChatResponse{}, fmt.Errorf("upstream stream error")
		}
	}
assembled:
	var parts []protocol.ContentPart
	if thinkBuf.Len() > 0 {
		parts = append(parts, protocol.ContentPart{Type: "thinking", Text: thinkBuf.String()})
	}
	if textBuf.Len() > 0 {
		parts = append(parts, protocol.ContentPart{Type: "text", Text: textBuf.String()})
	}
	if finishReason == "" {
		if len(toolCalls) > 0 {
			finishReason = "tool_calls"
		} else {
			finishReason = "stop"
		}
	}
	return protocol.ChatResponse{
		ID:    respID,
		Model: req.Model,
		Choices: []protocol.Choice{{
			Index:        0,
			FinishReason: finishReason,
			Message:      protocol.Message{Role: "assistant", Content: parts, ToolCalls: toolCalls},
		}},
		Usage: usage,
	}, nil
}

func (p *HTTPProvider) Complete(ctx context.Context, req protocol.ChatRequest) (protocol.ChatResponse, error) {
	if req.Stream {
		return protocol.ChatResponse{}, &protocol.ProviderError{Code: "streaming_unsupported", Message: "streaming is not enabled in arg-luna MVP", StatusCode: http.StatusNotImplemented}
	}
	if p.api == "openai-responses" && isChatGPTCodexBase(p.baseURL) {
		return p.completeFromStream(ctx, req)
	}
	raw, err := p.buildRequestBody(req)
	if err != nil {
		return protocol.ChatResponse{}, err
	}
	u, err := url.Parse(p.endpoint())
	if err != nil {
		return protocol.ChatResponse{}, err
	}
	hreq, err := http.NewRequestWithContext(ctx, http.MethodPost, u.String(), strings.NewReader(string(raw)))
	if err != nil {
		return protocol.ChatResponse{}, err
	}
	hreq.Header.Set("Content-Type", "application/json")
	hreq.Header.Set("Accept", "application/json")
	accountID := p.setAuthHeaders(ctx, hreq)
	resp, err := p.client.Do(hreq)
	if err != nil {
		return protocol.ChatResponse{}, err
	}
	defer resp.Body.Close()
	p.auth.observeResponse(accountID, resp)
	data, err := io.ReadAll(io.LimitReader(resp.Body, 16<<20))
	if err != nil {
		return protocol.ChatResponse{}, err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return protocol.ChatResponse{}, &protocol.ProviderError{Code: "upstream_http_error", Message: protocol.SanitizeErrorMessage(string(data)), StatusCode: resp.StatusCode, Retryable: resp.StatusCode == 408 || resp.StatusCode == 429 || resp.StatusCode >= 500}
	}
	if p.api == "anthropic" {
		var ar protocol.AnthropicResponse
		if err := json.Unmarshal(data, &ar); err != nil {
			return protocol.ChatResponse{}, fmt.Errorf("invalid Anthropic response: %w", err)
		}
		return protocol.FromAnthropic(ar)
	}
	if p.api == "openai-responses" {
		var rr protocol.ResponsesResponse
		if err := json.Unmarshal(data, &rr); err != nil {
			return protocol.ChatResponse{}, fmt.Errorf("invalid Responses API response: %w", err)
		}
		return protocol.FromResponses(rr)
	}
	var r protocol.ChatResponse
	if err := json.Unmarshal(data, &r); err != nil {
		return protocol.ChatResponse{}, fmt.Errorf("invalid OpenAI response: %w", err)
	}
	if r.Model == "" {
		r.Model = req.Model
	}
	return r, nil
}
