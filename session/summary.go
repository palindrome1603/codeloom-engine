package session

import (
	"context"

	"codeloom-engine/provider"
)

// SummaryService generates session summaries
type SummaryService struct {
	provider provider.Provider
}

// NewSummaryService creates a new summary service
func NewSummaryService(prov provider.Provider) *SummaryService {
	return &SummaryService{provider: prov}
}

// GenerateSummary creates a summary for a session
func (ss *SummaryService) GenerateSummary(ctx context.Context, sessionID SessionID, messages []Message) (*SessionSummary, error) {
	if len(messages) == 0 {
		return &SessionSummary{
			Additions: 0,
			Deletions: 0,
			Files:     0,
			Diffs:     []FileDiff{},
		}, nil
	}

	// Count file changes from tool results
	summary := &SessionSummary{
		Diffs: make([]FileDiff, 0),
	}

	fileChanges := make(map[string]*FileDiff)

	for _, msg := range messages {
		if msg.Role != RoleAssistant {
			continue
		}

		for _, part := range msg.Parts {
			if part.Type != PartTypeToolResult {
				continue
			}

			// Check if this was an edit tool result
			if content, ok := part.Content.(ToolResultContent); ok {
				if content.IsError {
					continue
				}

				// Try to extract file path from content
				// This is simplified - would need more sophisticated parsing
				if str, ok := content.Content.(string); ok {
					if contains(str, "edited") || contains(str, "Successfully") {
						// Extract file path (simplified)
						path := extractFilePath(str)
						if path != "" {
							if _, exists := fileChanges[path]; !exists {
								fileChanges[path] = &FileDiff{
									Path:      path,
									Additions: 1, // Simplified counting
									Deletions: 0,
								}
							}
						}
					}
				}
			}
		}
	}

	// Aggregate changes
	for _, diff := range fileChanges {
		summary.Additions += diff.Additions
		summary.Deletions += diff.Deletions
		summary.Diffs = append(summary.Diffs, *diff)
	}
	summary.Files = len(fileChanges)

	return summary, nil
}

// GenerateTitle generates a short title for a session
func (ss *SummaryService) GenerateTitle(ctx context.Context, messages []Message) (string, error) {
	if len(messages) == 0 {
		return "New Session", nil
	}

	// Get first few messages
	limit := 3
	if len(messages) < limit {
		limit = len(messages)
	}

	// Build context from first messages
	conversationText := ""
	for i := 0; i < limit; i++ {
		msg := messages[i]
		for _, part := range msg.Parts {
			if part.Type == PartTypeText {
				if content, ok := part.Content.(TextContent); ok {
					conversationText += content.Text + "\n"
				}
			}
		}
	}

	// Request title from AI
	req := &provider.CompletionRequest{
		Model: "gpt-5.4",
		Messages: []provider.Message{
			{
				Role: "system",
				Content: []provider.MessagePart{
					{
						Type: "text",
						Text: "Generate a very short title (max 50 characters) for this conversation. Just return the title, nothing else.",
					},
				},
			},
			{
				Role: "user",
				Content: []provider.MessagePart{
					{
						Type: "text",
						Text: conversationText,
					},
				},
			},
		},
		MaxTokens: intPtr(20),
	}

	stream, err := ss.provider.CreateCompletion(ctx, req)
	if err != nil {
		return "Untitled Session", nil // Fallback
	}
	defer stream.Close()

	title := ""
	for {
		chunk, err := stream.Next()
		if err != nil {
			break
		}
		if chunk.Type == provider.ChunkTypeText {
			title += chunk.Text
		}
	}

	if title == "" {
		title = "Untitled Session"
	}

	// Truncate if too long
	if len(title) > 50 {
		title = title[:47] + "..."
	}

	return title, nil
}

// extractFilePath extracts file path from tool result text (simplified)
func extractFilePath(text string) string {
	// This is a simplified implementation
	// In production, would use regex or proper parsing
	return ""
}

// intPtr returns a pointer to an int
func intPtr(i int) *int {
	return &i
}
