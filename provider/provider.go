package provider

import (
	"context"
	"io"
)

// Provider defines an AI provider (OpenAI, Anthropic, etc.)
type Provider interface {
	// ID returns the provider identifier
	ID() string

	// Name returns the human-readable provider name
	Name() string

	// Models returns available models for this provider
	Models() []Model

	// CreateCompletion sends a request and returns a streaming response
	CreateCompletion(ctx context.Context, req *CompletionRequest) (Stream, error)
}

// Model represents an AI model
type Model struct {
	ID            string
	Name          string
	Provider      string
	ContextSize   int  // Total context window size
	InputLimit    *int // Optional separate input limit (if different from context)
	MaxTokens     int  // Maximum output tokens
	SupportsTools bool
}

// CompletionRequest is the request to create a completion
type CompletionRequest struct {
	Model       string
	Messages    []Message
	Tools       []ToolSchema
	Temperature *float64
	MaxTokens   *int
	TopP        *float64
	ToolChoice  string // "auto", "required", "none" - forces model to use tools
}

// Message represents a message in the conversation
type Message struct {
	Role    string
	Content []MessagePart
}

// MessagePart represents part of a message
type MessagePart struct {
	Type string // "text", "tool_call", "tool_result"
	Text string
	Tool *ToolCall
}

// ToolCall represents a tool call request from the AI
type ToolCall struct {
	ID        string
	Name      string
	Arguments map[string]any
}

// ToolSchema defines a tool's schema for the AI
type ToolSchema struct {
	Name        string
	Description string
	Parameters  map[string]any
}

// Stream represents a streaming completion response
type Stream interface {
	// Next returns the next chunk or io.EOF when done
	Next() (*Chunk, error)

	// Close closes the stream
	Close() error
}

// Chunk represents a piece of streamed content
type Chunk struct {
	Type     ChunkType
	Text     string
	ToolCall *ToolCall
}

// ChunkType defines the type of chunk
type ChunkType string

const (
	ChunkTypeText     ChunkType = "text"
	ChunkTypeToolCall ChunkType = "tool_call"
	ChunkTypeThinking ChunkType = "thinking"
	ChunkTypeDone     ChunkType = "done"
)

// Registry manages available providers
type Registry interface {
	// Register adds a provider
	Register(provider Provider) error

	// Get retrieves a provider by ID
	Get(id string) (Provider, error)

	// List returns all provider IDs
	List() []string
}

// registry implements Registry
type registry struct {
	providers map[string]Provider
}

// NewRegistry creates a new provider registry
func NewRegistry() Registry {
	return &registry{
		providers: make(map[string]Provider),
	}
}

// Register adds a provider
func (r *registry) Register(provider Provider) error {
	r.providers[provider.ID()] = provider
	return nil
}

// Get retrieves a provider
func (r *registry) Get(id string) (Provider, error) {
	provider, ok := r.providers[id]
	if !ok {
		return nil, &ProviderNotFoundError{ID: id}
	}
	return provider, nil
}

// List returns all provider IDs
func (r *registry) List() []string {
	ids := make([]string, 0, len(r.providers))
	for id := range r.providers {
		ids = append(ids, id)
	}
	return ids
}

// ProviderNotFoundError is returned when a provider is not found
type ProviderNotFoundError struct {
	ID string
}

func (e *ProviderNotFoundError) Error() string {
	return "provider not found: " + e.ID
}

// Helper to check if stream is done
func IsEOF(err error) bool {
	return err == io.EOF
}
