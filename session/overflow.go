package session

import (
	"codeloom-engine/provider"
	"fmt"
)

// TokenUsage tracks token counts
type TokenUsage struct {
	Input  int
	Output int
	Total  int
	Cache  CacheTokens
}

// CacheTokens tracks cache-related token counts
type CacheTokens struct {
	Read  int
	Write int
}

// Constants for overflow detection
const (
	// CompactionBuffer is the default reserved space for model output (20K tokens)
	CompactionBuffer = 20000
	// OutputTokenMax is the default maximum output tokens
	OutputTokenMax = 32000
)

// CompactionConfig configures automatic compaction behavior
type CompactionConfig struct {
	// Auto enables/disables automatic compaction (default: true)
	Auto bool
	// Reserved specifies how many tokens to reserve for output (default: CompactionBuffer)
	Reserved *int
}

// ModelLimits defines context window limits for different models (deprecated, use Model struct)
var ModelLimits = map[string]int{
	// OpenAI O1 series (latest reasoning models)
	"o1":         200000,
	"o1-preview": 128000,
	"o1-mini":    128000,
	// OpenAI GPT-4o series
	"gpt-4o":      128000,
	"gpt-4o-mini": 128000,
	// OpenAI GPT-4 series
	"gpt-4-turbo":   128000,
	"gpt-4":         8192,
	"gpt-3.5-turbo": 16385,
	// Anthropic Claude
	"claude-3-opus":     200000,
	"claude-3-sonnet":   200000,
	"claude-3-5-sonnet": 200000,
	"claude-3-haiku":    200000,
	// Google Gemini
	"gemini-pro":     32768,
	"gemini-1.5-pro": 1048576,
}

// GetModelLimit returns the context window size for a model
func GetModelLimit(model string) int {
	if limit, ok := ModelLimits[model]; ok {
		return limit
	}
	return 8192 // Default fallback
}

// IsOverflow checks if token usage exceeds safe threshold (sophisticated version)
// Based on TypeScript implementation in packages/opencode/src/session/overflow.ts
func IsOverflow(cfg CompactionConfig, usage TokenUsage, model provider.Model) bool {
	// If auto-compaction is disabled, never overflow
	if !cfg.Auto {
		return false
	}

	// If context is unlimited (0), never overflow
	if model.ContextSize == 0 {
		return false
	}

	// Calculate total token count (including cache tokens)
	count := usage.Total
	if count == 0 {
		count = usage.Input + usage.Output + usage.Cache.Read + usage.Cache.Write
	}

	// Calculate reserved buffer for output
	reserved := CompactionBuffer
	if cfg.Reserved != nil {
		reserved = *cfg.Reserved
	}
	maxOutput := maxOutputTokens(model)
	if reserved > maxOutput {
		reserved = maxOutput
	}

	// Calculate usable context
	var usable int
	if model.InputLimit != nil {
		// Model has separate input limit
		usable = *model.InputLimit - reserved
	} else {
		// Use context size minus reserved space
		usable = model.ContextSize - reserved
	}

	// Check if we've reached usable limit
	return count >= usable
}

// NeedsCompaction is an alias for IsOverflow for backward compatibility
// Deprecated: Use IsOverflow with proper config instead
func NeedsCompaction(model string, usage TokenUsage) bool {
	// Use legacy logic for backward compatibility
	limit := GetModelLimit(model)
	threshold := float64(limit) * 0.85 // 85% threshold
	return float64(usage.Total) > threshold
}

// maxOutputTokens returns the effective maximum output tokens for a model
func maxOutputTokens(model provider.Model) int {
	if model.MaxTokens < OutputTokenMax {
		return model.MaxTokens
	}
	return OutputTokenMax
}

// EstimateTokens provides a rough estimate of tokens in text
// Rule of thumb: 1 token ≈ 4 characters for English
func EstimateTokens(text string) int {
	return len(text) / 4
}

// EstimateMessageTokens estimates tokens for a message
func EstimateMessageTokens(msg Message) int {
	tokens := 0

	for _, part := range msg.Parts {
		switch part.Type {
		case PartTypeText:
			if content, ok := part.Content.(TextContent); ok {
				tokens += EstimateTokens(content.Text)
			}
		case PartTypeToolCall:
			// Tool calls have overhead
			tokens += 50
		case PartTypeToolResult:
			if content, ok := part.Content.(ToolResultContent); ok {
				if str, ok := content.Content.(string); ok {
					tokens += EstimateTokens(str)
				}
			}
		}
	}

	// Add overhead for message structure
	tokens += 10

	return tokens
}

// EstimateSessionTokens estimates total tokens for a session
func EstimateSessionTokens(messages []Message) int {
	total := 0
	for _, msg := range messages {
		total += EstimateMessageTokens(msg)
	}
	return total
}

// OverflowStrategy determines what to do when context overflows
type OverflowStrategy string

const (
	OverflowStrategyCompact   OverflowStrategy = "compact"   // Compress old messages
	OverflowStrategySummarize OverflowStrategy = "summarize" // Summarize conversation
	OverflowStrategyTruncate  OverflowStrategy = "truncate"  // Remove old messages
	OverflowStrategyError     OverflowStrategy = "error"     // Fail with error
)

// HandleOverflow manages context overflow
type OverflowHandler struct {
	Strategy OverflowStrategy
	Config   CompactionConfig
}

// NewOverflowHandler creates a new overflow handler with default config
func NewOverflowHandler(strategy OverflowStrategy) *OverflowHandler {
	return &OverflowHandler{
		Strategy: strategy,
		Config: CompactionConfig{
			Auto:     true,
			Reserved: nil, // Use default CompactionBuffer
		},
	}
}

// NewOverflowHandlerWithConfig creates a new overflow handler with custom config
func NewOverflowHandlerWithConfig(strategy OverflowStrategy, cfg CompactionConfig) *OverflowHandler {
	return &OverflowHandler{
		Strategy: strategy,
		Config:   cfg,
	}
}

// Handle processes an overflow situation
func (h *OverflowHandler) Handle(sessionID SessionID, model string, usage TokenUsage) error {
	switch h.Strategy {
	case OverflowStrategyCompact:
		// TODO: Implement compaction
		return fmt.Errorf("compaction not yet implemented")

	case OverflowStrategySummarize:
		// TODO: Implement summarization
		return fmt.Errorf("summarization not yet implemented")

	case OverflowStrategyTruncate:
		// TODO: Implement truncation
		return fmt.Errorf("truncation not yet implemented")

	case OverflowStrategyError:
		return fmt.Errorf("context window overflow: %d tokens exceeds model limit", usage.Total)

	default:
		return fmt.Errorf("unknown overflow strategy: %s", h.Strategy)
	}
}

// ShouldTrigger checks if overflow handling should be triggered using sophisticated logic
func (h *OverflowHandler) ShouldTrigger(model provider.Model, usage TokenUsage) bool {
	return IsOverflow(h.Config, usage, model)
}

// ShouldTriggerLegacy checks overflow using the old string-based model ID (deprecated)
// Deprecated: Use ShouldTrigger with provider.Model instead
func (h *OverflowHandler) ShouldTriggerLegacy(modelID string, usage TokenUsage) bool {
	return NeedsCompaction(modelID, usage)
}
