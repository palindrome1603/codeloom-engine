package openai

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"

	"codeloom-engine/provider"
)

const (
	defaultBaseURL = "https://api.openai.com/v1"
)

// Provider implements the OpenAI provider
type Provider struct {
	apiKey  string
	baseURL string
	client  *http.Client
}

// New creates a new OpenAI provider
func New(apiKey string) *Provider {
	return &Provider{
		apiKey:  apiKey,
		baseURL: defaultBaseURL,
		client:  &http.Client{},
	}
}

// ID returns the provider ID
func (p *Provider) ID() string {
	return "openai"
}

// Name returns the provider name
func (p *Provider) Name() string {
	return "OpenAI"
}

// Models returns available models
func (p *Provider) Models() []provider.Model {
	return []provider.Model{
		// GPT-4o series - Fast and capable (BEST for tool calling)
		{
			ID:            "gpt-4o",
			Name:          "GPT-4o (Best for Code Generation)",
			Provider:      "openai",
			ContextSize:   128000,
			MaxTokens:     16384,
			SupportsTools: true,
		},
		{
			ID:            "gpt-4o-2024-11-20",
			Name:          "GPT-4o (Latest Snapshot)",
			Provider:      "openai",
			ContextSize:   128000,
			MaxTokens:     16384,
			SupportsTools: true,
		},
		// O1 series - Advanced reasoning (NOTE: Different API, use with caution)
		{
			ID:            "o1",
			Name:          "O1 (Advanced Reasoning - Limited API)",
			Provider:      "openai",
			ContextSize:   200000,
			MaxTokens:     100000,
			SupportsTools: false, // O1 has limited tool support
		},
		{
			ID:            "o1-preview",
			Name:          "O1 Preview",
			Provider:      "openai",
			ContextSize:   128000,
			MaxTokens:     32768,
			SupportsTools: false,
		},
		{
			ID:            "o1-mini",
			Name:          "O1 Mini",
			Provider:      "openai",
			ContextSize:   128000,
			MaxTokens:     65536,
			SupportsTools: false,
		},
		{
			ID:            "gpt-4o-mini",
			Name:          "GPT-4o Mini",
			Provider:      "openai",
			ContextSize:   128000,
			MaxTokens:     16384,
			SupportsTools: true,
		},
		// GPT-4 series - Classic models
		{
			ID:            "gpt-4-turbo",
			Name:          "GPT-4 Turbo",
			Provider:      "openai",
			ContextSize:   128000,
			MaxTokens:     4096,
			SupportsTools: true,
		},
		{
			ID:            "gpt-4",
			Name:          "GPT-4",
			Provider:      "openai",
			ContextSize:   8192,
			MaxTokens:     4096,
			SupportsTools: true,
		},
		{
			ID:            "gpt-3.5-turbo",
			Name:          "GPT-3.5 Turbo",
			Provider:      "openai",
			ContextSize:   16385,
			MaxTokens:     4096,
			SupportsTools: true,
		},
	}
}

// CreateCompletion sends a completion request
func (p *Provider) CreateCompletion(ctx context.Context, req *provider.CompletionRequest) (provider.Stream, error) {
	// Format request for OpenAI API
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
		return nil, fmt.Errorf("API error (status %d): %s", resp.StatusCode, string(body))
	}

	// Return stream
	return newStream(resp.Body), nil
}

// formatRequest converts our request to OpenAI's format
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

	// Build request body
	reqBody := map[string]any{
		"model":    req.Model,
		"messages": messages,
		"stream":   true, // Always stream
	}

	if req.Temperature != nil {
		reqBody["temperature"] = *req.Temperature
	}

	if req.MaxTokens != nil {
		reqBody["max_tokens"] = *req.MaxTokens
	}

	if req.TopP != nil {
		reqBody["top_p"] = *req.TopP
	}

	// Add tools if provided
	if len(req.Tools) > 0 {
		tools := make([]map[string]any, len(req.Tools))
		toolNames := []string{}
		for i, tool := range req.Tools {
			toolNames = append(toolNames, tool.Name)
			tools[i] = map[string]any{
				"type": "function",
				"function": map[string]any{
					"name":        tool.Name,
					"description": tool.Description,
					"parameters":  tool.Parameters,
				},
			}
		}
		reqBody["tools"] = tools
		log.Printf("[OPENAI] Tools being sent to API: %v", toolNames)

		// Set tool_choice if specified
		log.Printf("[OPENAI] DEBUG: req.ToolChoice='%s' (length=%d)", req.ToolChoice, len(req.ToolChoice))
		if req.ToolChoice != "" {
			reqBody["tool_choice"] = req.ToolChoice
			log.Printf("[OPENAI] Setting tool_choice=%s with %d tools available", req.ToolChoice, len(tools))
		} else {
			// Default to "auto" when tools are provided
			reqBody["tool_choice"] = "required"
			log.Printf("[OPENAI] Setting tool_choice=auto (default) with %d tools available (req.ToolChoice was empty!)", len(tools))
		}
	} else {
		log.Printf("[OPENAI] No tools provided - tool_choice not set")
	}

	return json.Marshal(reqBody)
}
