package openai

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"strings"

	"codeloom-engine/provider"
)

// stream implements provider.Stream for OpenAI
type stream struct {
	reader *bufio.Reader
	closer io.Closer
	done   bool

	// Tool call accumulation - support multiple parallel tool calls
	activeToolCalls  map[int]*toolCallState
	pendingToolCalls []*provider.ToolCall
}

// toolCallState tracks the accumulation state for a single tool call
type toolCallState struct {
	call       *provider.ToolCall
	argsBuffer string
}

// newStream creates a new OpenAI stream
func newStream(body io.ReadCloser) *stream {
	return &stream{
		reader:           bufio.NewReader(body),
		closer:           body,
		done:             false,
		activeToolCalls:  make(map[int]*toolCallState),
		pendingToolCalls: make([]*provider.ToolCall, 0),
	}
}

// Next returns the next chunk
func (s *stream) Next() (*provider.Chunk, error) {
	// Return pending tool calls first (from parallel tool calling)
	if len(s.pendingToolCalls) > 0 {
		completedCall := s.pendingToolCalls[0]
		s.pendingToolCalls = s.pendingToolCalls[1:]

		return &provider.Chunk{
			Type:     provider.ChunkTypeToolCall,
			ToolCall: completedCall,
		}, nil
	}

	if s.done {
		return nil, io.EOF
	}

	for {
		// Read line
		line, err := s.reader.ReadString('\n')
		if err != nil {
			if err == io.EOF {
				s.done = true
			}
			return nil, err
		}

		// Trim whitespace
		line = strings.TrimSpace(line)

		// Skip empty lines
		if line == "" {
			continue
		}

		// Skip "data: " prefix
		if !strings.HasPrefix(line, "data: ") {
			continue
		}
		line = strings.TrimPrefix(line, "data: ")

		// Check for [DONE] marker
		if line == "[DONE]" {
			s.done = true
			return &provider.Chunk{Type: provider.ChunkTypeDone}, nil
		}

		// Parse JSON
		var data map[string]any
		if err := json.Unmarshal([]byte(line), &data); err != nil {
			// Skip malformed lines
			continue
		}

		// Parse chunk
		chunk, err := s.parseChunk(data)
		if err != nil {
			continue // Skip errors, keep streaming
		}

		if chunk != nil {
			return chunk, nil
		}
	}
}

// Close closes the stream
func (s *stream) Close() error {
	return s.closer.Close()
}

// parseChunk parses a single SSE chunk
func (s *stream) parseChunk(data map[string]any) (*provider.Chunk, error) {
	// Get choices array
	choices, ok := data["choices"].([]any)
	if !ok || len(choices) == 0 {
		return nil, fmt.Errorf("no choices in response")
	}

	choice := choices[0].(map[string]any)

	// Get delta
	delta, ok := choice["delta"].(map[string]any)
	if !ok {
		return nil, fmt.Errorf("no delta in choice")
	}

	// Check for text content
	if content, ok := delta["content"].(string); ok && content != "" {
		return &provider.Chunk{
			Type: provider.ChunkTypeText,
			Text: content,
		}, nil
	}

	// Check for tool calls (OpenAI streams them incrementally and can send multiple in parallel)
	if toolCalls, ok := delta["tool_calls"].([]any); ok && len(toolCalls) > 0 {
		// Process ALL tool calls in the delta (OpenAI supports parallel tool calling)
		for _, tc := range toolCalls {
			toolCall := tc.(map[string]any)

			// Get the index to track which tool call this is
			index := 0
			if idx, ok := toolCall["index"].(float64); ok {
				index = int(idx)
			}

			// Initialize state for this tool call if needed
			if s.activeToolCalls[index] == nil {
				s.activeToolCalls[index] = &toolCallState{
					call:       &provider.ToolCall{},
					argsBuffer: "",
				}
			}
			state := s.activeToolCalls[index]

			// Accumulate ID
			if id := getString(toolCall, "id"); id != "" {
				state.call.ID = id
			}

			// Get function info
			if function, ok := toolCall["function"].(map[string]any); ok {
				// Accumulate name
				if name := getString(function, "name"); name != "" {
					state.call.Name = name
				}

				// Accumulate arguments (streamed incrementally)
				if argsChunk, ok := function["arguments"].(string); ok {
					state.argsBuffer += argsChunk
				}
			}
		}

		// Don't return yet - keep accumulating
		return nil, nil
	}

	// Check for finish_reason - this means ALL tool calls are complete
	if finishReason, ok := choice["finish_reason"].(string); ok && finishReason == "tool_calls" {
		if len(s.activeToolCalls) > 0 {
			// Parse arguments for all accumulated tool calls
			for _, state := range s.activeToolCalls {
				args := make(map[string]any)
				if state.argsBuffer != "" {
					// Try to parse the JSON args
					if err := json.Unmarshal([]byte(state.argsBuffer), &args); err != nil {
						fmt.Printf("⚠️  Error parsing tool args for %s: %v\n", state.call.Name, err)
						fmt.Printf("   Args buffer (first 200 chars): %s\n", state.argsBuffer[:min(200, len(state.argsBuffer))])
						fmt.Printf("❌ Skipping malformed tool call\n")
						continue
					}
				}
				state.call.Arguments = args
				s.pendingToolCalls = append(s.pendingToolCalls, state.call)
			}

			// Clear active tool calls
			s.activeToolCalls = make(map[int]*toolCallState)

			// Don't return yet - will be returned in next Next() call
			return nil, nil
		}
	}

	// No useful content
	return nil, nil
}

// getString safely gets a string from a map
func getString(m map[string]any, key string) string {
	if val, ok := m[key].(string); ok {
		return val
	}
	return ""
}
