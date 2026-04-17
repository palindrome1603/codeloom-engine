package augment

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"codeloom-engine/provider"
)

const (
	defaultBaseURL = "https://e7.api.augmentcode.com"
)

// Provider implements the Augment provider
type Provider struct {
	apiKey  string
	baseURL string
	client  *http.Client
}

// New creates a new Augment provider
func New(apiKey string) *Provider {
	return &Provider{
		apiKey:  apiKey,
		baseURL: defaultBaseURL,
		client:  &http.Client{},
	}
}

// ID returns the provider ID
func (p *Provider) ID() string {
	return "augment"
}

// Name returns the provider name
func (p *Provider) Name() string {
	return "Augment"
}

// Models returns available models
func (p *Provider) Models() []provider.Model {
	return []provider.Model{
		{
			ID:            "claude-3-5-sonnet-20241022",
			Name:          "Claude 3.5 Sonnet (Augment)",
			Provider:      "augment",
			ContextSize:   200000,
			MaxTokens:     8000,
			SupportsTools: true,
		},
	}
}

// CreateCompletion sends a completion request
func (p *Provider) CreateCompletion(ctx context.Context, req *provider.CompletionRequest) (provider.Stream, error) {
	// Format request for Augment API (OpenAI-compatible)
	body, err := p.formatRequest(req)
	if err != nil {
		return nil, fmt.Errorf("failed to format request: %w", err)
	}

	// Create HTTP request
	httpReq, err := http.NewRequestWithContext(ctx, "POST", p.baseURL+"/v1/chat/completions", bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("X-API-Key", p.apiKey) // Augment uses X-API-Key instead of Bearer

	// Send request
	resp, err := p.client.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("failed to send request: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		return nil, fmt.Errorf("API error (status %d): %s", resp.StatusCode, string(body))
	}

	return NewStream(resp.Body), nil
}

// formatRequest formats the request for Augment API
func (p *Provider) formatRequest(req *provider.CompletionRequest) ([]byte, error) {
	reqBody := map[string]interface{}{
		"model":    req.Model,
		"messages": req.Messages,
		"stream":   true,
	}

	if req.Temperature != nil {
		reqBody["temperature"] = *req.Temperature
	}

	if req.MaxTokens != nil {
		reqBody["max_tokens"] = *req.MaxTokens
	}

	if len(req.Tools) > 0 {
		reqBody["tools"] = req.Tools
	}

	return json.Marshal(reqBody)
}
