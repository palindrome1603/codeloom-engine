package session

import (
	"context"
	"fmt"
	"log"

	"codeloom-engine/provider"
)

// LLM provides an abstraction layer for AI model interactions
type LLM struct {
	provider provider.Provider
}

// NewLLM creates a new LLM adapter
func NewLLM(prov provider.Provider) *LLM {
	return &LLM{provider: prov}
}

// StreamInput contains parameters for an LLM stream request
type StreamInput struct {
	SessionID   SessionID
	Model       string
	AgentName   string
	System      []string // System prompts
	Messages    []provider.Message
	Tools       []provider.ToolSchema
	Temperature *float64
	MaxTokens   *int
	TopP        *float64
	ToolChoice  string // "auto", "required", "none"
}

// Stream creates a streaming completion request
func (l *LLM) Stream(ctx context.Context, input StreamInput) (provider.Stream, error) {
	// Build system prompt
	systemPrompt := ""
	if len(input.System) > 0 {
		systemPrompt = joinStrings(input.System, "\n\n")
	}

	// Prepend system message if we have one
	messages := input.Messages
	if systemPrompt != "" {
		messages = append([]provider.Message{
			{
				Role: "system",
				Content: []provider.MessagePart{
					{Type: "text", Text: systemPrompt},
				},
			},
		}, messages...)
	}

	// Create completion request
	req := &provider.CompletionRequest{
		Model:       input.Model,
		Messages:    messages,
		Tools:       input.Tools,
		Temperature: input.Temperature,
		MaxTokens:   input.MaxTokens,
		TopP:        input.TopP,
		ToolChoice:  input.ToolChoice, // Pass through tool choice
	}

	log.Printf("[LLM] Creating completion with ToolChoice='%s', Tools=%d", input.ToolChoice, len(input.Tools))

	// Stream from provider
	stream, err := l.provider.CreateCompletion(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("failed to create completion: %w", err)
	}

	return stream, nil
}

// GetDefaultModel returns the default model for the provider
func (l *LLM) GetDefaultModel() string {
	models := l.provider.Models()
	if len(models) > 0 {
		return models[0].ID
	}
	return "gpt-5.4" // Fallback
}

// joinStrings joins strings with separator
func joinStrings(strs []string, sep string) string {
	if len(strs) == 0 {
		return ""
	}
	result := strs[0]
	for i := 1; i < len(strs); i++ {
		result += sep + strs[i]
	}
	return result
}
