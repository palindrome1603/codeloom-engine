package augment

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"io"

	"codeloom-engine/provider"
)

// Stream implements provider.Stream for Augment
type Stream struct {
	reader  *bufio.Reader
	closer  io.Closer
	decoder *json.Decoder
}

// NewStream creates a new stream
func NewStream(body io.ReadCloser) *Stream {
	return &Stream{
		reader: bufio.NewReader(body),
		closer: body,
	}
}

// Next reads the next chunk from the stream
func (s *Stream) Next() (*provider.Chunk, error) {
	for {
		line, err := s.reader.ReadBytes('\n')
		if err != nil {
			if err == io.EOF {
				return nil, io.EOF
			}
			return nil, fmt.Errorf("error reading stream: %w", err)
		}

		line = bytes.TrimSpace(line)
		if len(line) == 0 {
			continue
		}

		// Skip "data: " prefix
		if !bytes.HasPrefix(line, []byte("data: ")) {
			continue
		}
		line = bytes.TrimPrefix(line, []byte("data: "))

		// Check for [DONE]
		if string(line) == "[DONE]" {
			return &provider.Chunk{Type: provider.ChunkTypeDone}, nil
		}

		// Parse JSON
		var response struct {
			Choices []struct {
				Delta struct {
					Content   string `json:"content"`
					ToolCalls []struct {
						ID       string `json:"id"`
						Type     string `json:"type"`
						Function struct {
							Name      string `json:"name"`
							Arguments string `json:"arguments"`
						} `json:"function"`
					} `json:"tool_calls"`
				} `json:"delta"`
				FinishReason string `json:"finish_reason"`
			} `json:"choices"`
		}

		if err := json.Unmarshal(line, &response); err != nil {
			continue
		}

		if len(response.Choices) == 0 {
			continue
		}

		delta := response.Choices[0].Delta

		// Handle tool calls
		if len(delta.ToolCalls) > 0 {
			tc := delta.ToolCalls[0]

			// Parse arguments from JSON string to map
			var args map[string]any
			if tc.Function.Arguments != "" {
				json.Unmarshal([]byte(tc.Function.Arguments), &args)
			}

			return &provider.Chunk{
				Type: provider.ChunkTypeToolCall,
				ToolCall: &provider.ToolCall{
					ID:        tc.ID,
					Name:      tc.Function.Name,
					Arguments: args,
				},
			}, nil
		}

		// Handle text content
		if delta.Content != "" {
			return &provider.Chunk{
				Type: provider.ChunkTypeText,
				Text: delta.Content,
			}, nil
		}

		// Handle finish
		if response.Choices[0].FinishReason != "" {
			return &provider.Chunk{Type: provider.ChunkTypeDone}, nil
		}
	}
}

// Close closes the stream
func (s *Stream) Close() error {
	return s.closer.Close()
}
