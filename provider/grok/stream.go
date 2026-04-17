package grok

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"strings"

	"codeloom-engine/provider"
)

// stream implements provider.Stream for Grok (same as OpenAI)
type stream struct {
	reader *bufio.Reader
	closer io.Closer
	done   bool

	// Tool call accumulation (Grok streams like OpenAI)
	activeToolCall *provider.ToolCall
	argsBuffer     string
}

// newStream creates a new Grok stream
func newStream(body io.ReadCloser) *stream {
	return &stream{
		reader: bufio.NewReader(body),
		closer: body,
		done:   false,
	}
}

// Next returns the next chunk
func (s *stream) Next() (*provider.Chunk, error) {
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

// parseChunk parses a single SSE chunk (Grok format = OpenAI format)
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

	// Check for tool calls (Grok streams incrementally like OpenAI)
	if toolCalls, ok := delta["tool_calls"].([]any); ok && len(toolCalls) > 0 {
		toolCall := toolCalls[0].(map[string]any)

		// Initialize active tool call if needed
		if s.activeToolCall == nil {
			s.activeToolCall = &provider.ToolCall{}
			s.argsBuffer = ""
		}

		// Accumulate ID
		if id := getString(toolCall, "id"); id != "" {
			s.activeToolCall.ID = id
		}

		// Get function info
		if function, ok := toolCall["function"].(map[string]any); ok {
			// Accumulate name
			if name := getString(function, "name"); name != "" {
				s.activeToolCall.Name = name
			}

			// Accumulate arguments (streamed incrementally)
			if argsChunk, ok := function["arguments"].(string); ok {
				s.argsBuffer += argsChunk
			}
		}

		// Don't return yet - keep accumulating
		return nil, nil
	}

	// Check for finish_reason - this means tool call is complete
	if finishReason, ok := choice["finish_reason"].(string); ok && finishReason == "tool_calls" {
		if s.activeToolCall != nil {
			// Parse accumulated arguments
			args := make(map[string]any)
			if s.argsBuffer != "" {
				if err := json.Unmarshal([]byte(s.argsBuffer), &args); err != nil {
					fmt.Printf("Error parsing tool args: %v\n", err)
				}
			}
			s.activeToolCall.Arguments = args

			// Return complete tool call
			completedCall := s.activeToolCall
			s.activeToolCall = nil
			s.argsBuffer = ""

			return &provider.Chunk{
				Type:     provider.ChunkTypeToolCall,
				ToolCall: completedCall,
			}, nil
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
