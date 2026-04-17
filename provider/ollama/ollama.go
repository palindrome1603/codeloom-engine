package ollama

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
	defaultBaseURL = "http://localhost:11434"
)

// Provider implements the Ollama provider
type Provider struct {
	baseURL string
	model   string
	client  *http.Client
}

// New creates a new Ollama provider
func New(model string) *Provider {
	if model == "" {
		model = "llama3.1" // Default model
	}
	return &Provider{
		baseURL: defaultBaseURL,
		model:   model,
		client:  &http.Client{},
	}
}

// NewWithURL creates a new Ollama provider with custom URL
func NewWithURL(baseURL, model string) *Provider {
	if model == "" {
		model = "llama3.1"
	}
	return &Provider{
		baseURL: baseURL,
		model:   model,
		client:  &http.Client{},
	}
}

// ID returns the provider ID
func (p *Provider) ID() string {
	return "ollama"
}

// Name returns the provider name
func (p *Provider) Name() string {
	return "Ollama"
}

// Models returns available models
func (p *Provider) Models() []provider.Model {
	return []provider.Model{
		{
			ID:            p.model,
			Name:          p.model,
			Provider:      "ollama",
			ContextSize:   4096,
			MaxTokens:     2048,
			SupportsTools: true,
		},
	}
}

// CreateCompletion sends a completion request
func (p *Provider) CreateCompletion(ctx context.Context, req *provider.CompletionRequest) (provider.Stream, error) {
	// Format request for Ollama API
	body, err := p.formatRequest(req)
	if err != nil {
		return nil, fmt.Errorf("failed to format request: %w", err)
	}

	// Create HTTP request
	httpReq, err := http.NewRequestWithContext(ctx, "POST", p.baseURL+"/api/chat", bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	httpReq.Header.Set("Content-Type", "application/json")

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

// formatRequest converts our request to Ollama's format
func (p *Provider) formatRequest(req *provider.CompletionRequest) ([]byte, error) {
	// Convert messages
	messages := make([]map[string]any, 0, len(req.Messages))

	for _, msg := range req.Messages {
		content := ""
		if len(msg.Content) > 0 {
			content = msg.Content[0].Text
		}

		messages = append(messages, map[string]any{
			"role":    msg.Role,
			"content": content,
		})
	}

	// Build request body
	reqBody := map[string]any{
		"model":    p.model,
		"messages": messages,
		"stream":   true, // Always stream
	}

	// Add options
	options := make(map[string]any)

	if req.Temperature != nil {
		options["temperature"] = *req.Temperature
	}

	if req.MaxTokens != nil {
		options["num_predict"] = *req.MaxTokens
	}

	if req.TopP != nil {
		options["top_p"] = *req.TopP
	}

	if len(options) > 0 {
		reqBody["options"] = options
	}

	// Add tools as text instructions since most Ollama models don't support native tool calling
	// Instead, we'll teach the AI to respond with JSON that we can parse
	if len(req.Tools) > 0 {
		toolsText := "\n\nYou have access to the following tools:\n\n"
		for _, tool := range req.Tools {
			toolsText += fmt.Sprintf("Tool: %s\n", tool.Name)
			toolsText += fmt.Sprintf("Description: %s\n", tool.Description)

			// Extract parameter information
			if props, ok := tool.Parameters["properties"].(map[string]any); ok {
				toolsText += "Parameters:\n"
				for paramName, paramDef := range props {
					if def, ok := paramDef.(map[string]any); ok {
						desc := ""
						if d, ok := def["description"].(string); ok {
							desc = d
						}
						toolsText += fmt.Sprintf("  - %s: %s\n", paramName, desc)
					}
				}
			}
			toolsText += "\n"
		}

		toolsText += `To use a tool, respond ONLY with a JSON object in this exact format:
{"tool":"tool_name","arguments":{"param1":"value1","param2":"value2"}}

IMPORTANT INSTRUCTIONS:
1. Use tools to gather information (read files, search, run commands)
2. After you receive a tool result, ANSWER THE USER'S QUESTION using that information
3. Do NOT call the same tool repeatedly - once you have the information, respond with your analysis
4. If you need multiple tools, use them, but then give a final answer

When calling a tool: respond with ONLY the JSON, no other text.
When giving a final answer: respond with natural text, NO JSON.
`

		// Add tool instructions to system message or create one
		foundSystem := false
		for i := range messages {
			if messages[i]["role"] == "system" {
				if content, ok := messages[i]["content"].(string); ok {
					messages[i]["content"] = content + toolsText
					foundSystem = true
					break
				}
			}
		}

		if !foundSystem {
			systemMsg := map[string]any{
				"role":    "system",
				"content": "You are a helpful coding assistant." + toolsText,
			}
			messages = append([]map[string]any{systemMsg}, messages...)
			reqBody["messages"] = messages
		}
	}

	return json.Marshal(reqBody)
}
