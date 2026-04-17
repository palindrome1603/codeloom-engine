package ollama

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"strings"
	"time"

	"codeloom-engine/provider"
)

// stream implements provider.Stream for Ollama
type stream struct {
	reader         *bufio.Reader
	closer         io.Closer
	done           bool
	buffer         string // Accumulate content for tool call detection
	toolCallParsed bool   // Track if we've already parsed a tool call
}

// newStream creates a new Ollama stream
func newStream(body io.ReadCloser) *stream {
	return &stream{
		reader:         bufio.NewReader(body),
		closer:         body,
		done:           false,
		buffer:         "",
		toolCallParsed: false,
	}
}

// Next returns the next chunk
func (s *stream) Next() (*provider.Chunk, error) {
	if s.done {
		return nil, io.EOF
	}

	for {
		// Read line
		line, err := s.reader.ReadBytes('\n')
		if err != nil {
			if err == io.EOF {
				s.done = true
			}
			return nil, err
		}

		// Trim whitespace
		line = bytes.TrimSpace(line)

		// Skip empty lines
		if len(line) == 0 {
			continue
		}

		// Parse JSON
		var data map[string]any
		if err := json.Unmarshal(line, &data); err != nil {
			// Skip malformed lines
			continue
		}

		// Check if done
		if done, ok := data["done"].(bool); ok && done {
			s.done = true
			return &provider.Chunk{Type: provider.ChunkTypeDone}, nil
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

// parseChunk parses a single Ollama chunk
func (s *stream) parseChunk(data map[string]any) (*provider.Chunk, error) {
	// Get message
	message, ok := data["message"].(map[string]any)
	if !ok {
		return nil, fmt.Errorf("no message in response")
	}

	// Check for text content
	if content, ok := message["content"].(string); ok && content != "" {
		// Accumulate content in buffer
		s.buffer += content

		// Try to parse accumulated buffer as JSON tool call
		trimmed := strings.TrimSpace(s.buffer)

		// Strip markdown code blocks if present (e.g., ```json ... ```)
		if strings.HasPrefix(trimmed, "```") {
			// Find the first newline after the opening ```
			if firstNewline := strings.Index(trimmed, "\n"); firstNewline > 0 {
				trimmed = trimmed[firstNewline+1:]
			}
			// Remove trailing ```
			if strings.HasSuffix(trimmed, "```") {
				trimmed = strings.TrimSuffix(trimmed, "```")
			}
			trimmed = strings.TrimSpace(trimmed)
		}

		// Only try to parse if we haven't parsed a tool call yet
		if !s.toolCallParsed {
			// Check if buffer looks like it might contain a complete JSON object
			if strings.HasPrefix(trimmed, "{") {
				// Try to find the end of the JSON object
				braceCount := 0
				jsonEnd := -1

				for i, char := range trimmed {
					if char == '{' {
						braceCount++
					} else if char == '}' {
						braceCount--
						if braceCount == 0 {
							jsonEnd = i + 1
							break
						}
					}
				}

				// If we found a complete JSON object
				if jsonEnd > 0 {
					jsonStr := trimmed[:jsonEnd]
					var toolData map[string]any

					if err := json.Unmarshal([]byte(jsonStr), &toolData); err == nil {
						// Check for our tool format
						if toolName, ok := toolData["tool"].(string); ok {
							args := make(map[string]any)
							if arguments, ok := toolData["arguments"].(map[string]any); ok {
								args = arguments
							}

							fmt.Printf("[OLLAMA] ✅ Tool call detected: %s\n", toolName)

							s.toolCallParsed = true

							return &provider.Chunk{
								Type: provider.ChunkTypeToolCall,
								ToolCall: &provider.ToolCall{
									ID:        fmt.Sprintf("call_%d", time.Now().UnixNano()),
									Name:      toolName,
									Arguments: args,
								},
							}, nil
						}
					}
				}
			}
		}

		// If we already parsed a tool call, don't return the text
		// (it's just the JSON we already processed)
		if s.toolCallParsed {
			return nil, nil // Skip this chunk
		}

		// Return text chunk (streaming the content)
		return &provider.Chunk{
			Type: provider.ChunkTypeText,
			Text: content,
		}, nil
	}

	// Check for tool calls (standard format)
	if toolCalls, ok := message["tool_calls"].([]any); ok && len(toolCalls) > 0 {
		toolCall := toolCalls[0].(map[string]any)

		// Get function info
		function, ok := toolCall["function"].(map[string]any)
		if !ok {
			return nil, fmt.Errorf("no function in tool call")
		}

		// Parse arguments
		args := make(map[string]any)
		if argsData, ok := function["arguments"].(map[string]any); ok {
			args = argsData
		} else if argsStr, ok := function["arguments"].(string); ok && argsStr != "" {
			json.Unmarshal([]byte(argsStr), &args)
		}

		return &provider.Chunk{
			Type: provider.ChunkTypeToolCall,
			ToolCall: &provider.ToolCall{
				ID:        getString(toolCall, "id"),
				Name:      getString(function, "name"),
				Arguments: args,
			},
		}, nil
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
