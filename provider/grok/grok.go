package grok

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
	defaultBaseURL = "https://api.x.ai/v1"
	defaultModel   = "grok-beta"
)

// Provider implements provider.Provider for xAI Grok
type Provider struct {
	apiKey  string
	baseURL string
	client  *http.Client
}

// New creates a new Grok provider
func New(apiKey string) *Provider {
	return &Provider{
		apiKey:  apiKey,
		baseURL: defaultBaseURL,
		client:  &http.Client{},
	}
}

// ID returns the provider ID
func (p *Provider) ID() string {
	return "grok"
}

// Name returns the provider name
func (p *Provider) Name() string {
	return "Grok (xAI)"
}

// Models returns available models
func (p *Provider) Models() []provider.Model {
	return []provider.Model{
		{
			ID:            "grok-beta",
			Name:          "Grok Beta",
			Provider:      "grok",
			ContextSize:   131072, // 128K context
			MaxTokens:     4096,
			SupportsTools: true,
		},
	}
}

// CreateCompletion sends a completion request
func (p *Provider) CreateCompletion(ctx context.Context, req *provider.CompletionRequest) (provider.Stream, error) {
	// Format request for Grok API (OpenAI-compatible)
	body, err := p.formatRequest(req)
	if err != nil {
		return nil, fmt.Errorf("failed to format request: %w", err)
	}

	// Create HTTP request
	httpReq, err := http.NewRequestWithContext(ctx, "POST", p.baseURL+"/chat/completions", bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Authorization", "Bearer "+p.apiKey)

	// Send request
	resp, err := p.client.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("failed to send request: %w", err)
	}

	// Check status
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		return nil, fmt.Errorf("Grok API error (status %d): %s", resp.StatusCode, string(body))
	}

	// Return stream
	return newStream(resp.Body), nil
}

// formatRequest converts our request to Grok's format (OpenAI-compatible)
func (p *Provider) formatRequest(req *provider.CompletionRequest) ([]byte, error) {
	// Convert messages
	messages := make([]map[string]any, len(req.Messages))
	for i, msg := range req.Messages {
		content := ""
		if len(msg.Content) > 0 {
			content = msg.Content[0].Text
		}

		messages[i] = map[string]any{
			"role":    msg.Role,
			"content": content,
		}
	}

	// Build body
	body := map[string]any{
		"model":    defaultModel,
		"messages": messages,
		"stream":   true,
	}

	// Add tools if present
	if len(req.Tools) > 0 {
		tools := make([]map[string]any, len(req.Tools))
		for i, tool := range req.Tools {
			tools[i] = map[string]any{
				"type": "function",
				"function": map[string]any{
					"name":        tool.Name,
					"description": tool.Description,
					"parameters":  tool.Parameters,
				},
			}
		}
		body["tools"] = tools
		body["tool_choice"] = "auto"
	}

	// Add optional parameters
	if req.Temperature != nil {
		body["temperature"] = *req.Temperature
	}
	if req.MaxTokens != nil {
		body["max_tokens"] = *req.MaxTokens
	}
	if req.TopP != nil {
		body["top_p"] = *req.TopP
	}

	return json.Marshal(body)
}
