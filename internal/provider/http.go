package provider

import (
	"context"
	"crypto/tls"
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
func (p *HTTPProvider) Complete(ctx context.Context, req protocol.ChatRequest) (protocol.ChatResponse, error) {
	if req.Stream {
		return protocol.ChatResponse{}, &protocol.ProviderError{Code: "streaming_unsupported", Message: "streaming is not enabled in arg-luna MVP", StatusCode: http.StatusNotImplemented}
	}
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
	accountID, key := p.auth.resolveKey(ctx, p.id, p.apiKey)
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
