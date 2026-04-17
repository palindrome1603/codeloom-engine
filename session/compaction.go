package session

import (
	"context"
	"fmt"

	"codeloom-engine/provider"
)

// CompactionService handles context window compaction
type CompactionService struct {
	provider provider.Provider
}

// NewCompactionService creates a new compaction service
func NewCompactionService(prov provider.Provider) *CompactionService {
	return &CompactionService{provider: prov}
}

// CompactionInput contains parameters for compaction
type CompactionInput struct {
	SessionID SessionID
	Messages  []Message
	KeepLast  int // Number of recent messages to keep as-is
}

// CompactionResult contains the result of compaction
type CompactionResult struct {
	CompactedMessages []Message
	Summary           string
	TokensSaved       int
}

// Compact compresses old messages in a conversation
func (cs *CompactionService) Compact(ctx context.Context, input CompactionInput) (*CompactionResult, error) {
	if len(input.Messages) <= input.KeepLast {
		// Nothing to compact
		return &CompactionResult{
			CompactedMessages: input.Messages,
			Summary:           "",
			TokensSaved:       0,
		}, nil
	}

	// Split messages into old (to compact) and recent (to keep)
	splitPoint := len(input.Messages) - input.KeepLast
	oldMessages := input.Messages[:splitPoint]
	recentMessages := input.Messages[splitPoint:]

	// Generate summary of old messages
	summary, err := cs.summarizeMessages(ctx, oldMessages)
	if err != nil {
		return nil, fmt.Errorf("failed to summarize messages: %w", err)
	}

	// Calculate tokens saved
	oldTokens := EstimateSessionTokens(oldMessages)
	summaryTokens := EstimateTokens(summary)
	tokensSaved := oldTokens - summaryTokens

	// Create summary message
	summaryMessage := Message{
		ID:        MakeMessageID(fmt.Sprintf("summary_%d", len(oldMessages))),
		SessionID: input.SessionID,
		Role:      RoleSystem,
		Parts: []Part{
			{
				ID:   MakePartID("summary_part"),
				Type: PartTypeText,
				Content: TextContent{
					Text: fmt.Sprintf("[Conversation Summary]\n%s\n[End of Summary]", summary),
				},
			},
		},
	}

	// Return compacted messages: summary + recent messages
	compactedMessages := append([]Message{summaryMessage}, recentMessages...)

	return &CompactionResult{
		CompactedMessages: compactedMessages,
		Summary:           summary,
		TokensSaved:       tokensSaved,
	}, nil
}

// summarizeMessages uses AI to summarize a list of messages
func (cs *CompactionService) summarizeMessages(ctx context.Context, messages []Message) (string, error) {
	// Build conversation text
	conversationText := ""
	for _, msg := range messages {
		conversationText += fmt.Sprintf("%s: ", msg.Role)
		for _, part := range msg.Parts {
			if part.Type == PartTypeText {
				if content, ok := part.Content.(TextContent); ok {
					conversationText += content.Text + "\n"
				}
			}
		}
		conversationText += "\n"
	}

	// Create summarization request
	// Use the first available model from the provider (should be o1)
	models := cs.provider.Models()
	modelID := "gpt-4o-mini" // Fallback for summarization (cheaper)
	if len(models) > 0 {
		// Use a cheaper model for summarization if available
		for _, m := range models {
			if m.ID == "gpt-4o-mini" || m.ID == "gpt-3.5-turbo" {
				modelID = m.ID
				break
			}
		}
	}

	req := &provider.CompletionRequest{
		Model: modelID,
		Messages: []provider.Message{
			{
				Role: "system",
				Content: []provider.MessagePart{
					{
						Type: "text",
						Text: "You are a conversation summarizer. Summarize the following conversation concisely, preserving key information, decisions, and context.",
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
	}

	// Get summary from AI
	stream, err := cs.provider.CreateCompletion(ctx, req)
	if err != nil {
		return "", err
	}
	defer stream.Close()

	// Collect summary text
	summary := ""
	for {
		chunk, err := stream.Next()
		if err != nil {
			if provider.IsEOF(err) {
				break
			}
			return "", err
		}

		if chunk.Type == provider.ChunkTypeText {
			summary += chunk.Text
		}
	}

	return summary, nil
}
