package session

import (
	"testing"

	"codeloom-engine/provider"
)

func TestIsOverflow_GPT4(t *testing.T) {
	// GPT-4: 8K context, 4K output
	model := provider.Model{
		ID:          "gpt-5.4-mini",
		ContextSize: 8192,
		MaxTokens:   4096,
	}

	config := CompactionConfig{
		Auto:     true,
		Reserved: nil, // Use default
	}

	tests := []struct {
		name     string
		usage    TokenUsage
		expected bool
	}{
		{
			name: "Under limit - should not overflow",
			usage: TokenUsage{
				Input: 3000,
				Total: 3000,
			},
			expected: false,
		},
		{
			name: "At limit - should overflow",
			usage: TokenUsage{
				Input: 4096,
				Total: 4096,
			},
			expected: true,
		},
		{
			name: "Over limit - should overflow",
			usage: TokenUsage{
				Input: 5000,
				Total: 5000,
			},
			expected: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := IsOverflow(config, tt.usage, model)
			if result != tt.expected {
				t.Errorf("IsOverflow() = %v, want %v", result, tt.expected)
			}
		})
	}
}

func TestIsOverflow_WithCacheTokens(t *testing.T) {
	model := provider.Model{
		ID:          "claude-3-opus",
		ContextSize: 200000,
		MaxTokens:   4096,
	}

	config := CompactionConfig{
		Auto:     true,
		Reserved: nil,
	}

	// Cache tokens should be included in total
	usage := TokenUsage{
		Input:  100000,
		Output: 2000,
		Cache: CacheTokens{
			Read:  50000,
			Write: 30000,
		},
		Total: 0, // Will be calculated
	}

	// Total = 100000 + 2000 + 50000 + 30000 = 182000
	// Usable = 200000 - min(20000, 4096) = 195904
	// 182000 < 195904, so should NOT overflow
	result := IsOverflow(config, usage, model)
	if result {
		t.Errorf("IsOverflow() = true, want false (cache tokens should be counted)")
	}
}

func TestIsOverflow_DisabledConfig(t *testing.T) {
	model := provider.Model{
		ID:          "gpt-5.4-mini",
		ContextSize: 8192,
		MaxTokens:   4096,
	}

	config := CompactionConfig{
		Auto:     false, // Disabled
		Reserved: nil,
	}

	usage := TokenUsage{
		Input: 10000, // Way over limit
		Total: 10000,
	}

	// Should NOT overflow when disabled
	result := IsOverflow(config, usage, model)
	if result {
		t.Errorf("IsOverflow() = true, want false (auto-compaction disabled)")
	}
}

func TestIsOverflow_CustomReserved(t *testing.T) {
	model := provider.Model{
		ID:          "gpt-5.4-mini",
		ContextSize: 8192,
		MaxTokens:   4096,
	}

	reserved := 2000
	config := CompactionConfig{
		Auto:     true,
		Reserved: &reserved,
	}

	usage := TokenUsage{
		Input: 6000,
		Total: 6000,
	}

	// Usable = 8192 - 2000 = 6192
	// 6000 < 6192, should NOT overflow
	result := IsOverflow(config, usage, model)
	if result {
		t.Errorf("IsOverflow() = true, want false (custom reserved space)")
	}

	// Now test at the edge
	usage.Input = 6192
	usage.Total = 6192
	result = IsOverflow(config, usage, model)
	if !result {
		t.Errorf("IsOverflow() = false, want true (at usable limit)")
	}
}

func TestIsOverflow_SeparateInputLimit(t *testing.T) {
	inputLimit := 100000
	model := provider.Model{
		ID:          "special-model",
		ContextSize: 200000,
		InputLimit:  &inputLimit,
		MaxTokens:   8000,
	}

	config := CompactionConfig{Auto: true, Reserved: nil}

	usage := TokenUsage{Input: 85000, Total: 85000}
	
	// Usable = 100000 - min(20000, 8000) = 92000
	// 85000 < 92000, should NOT overflow
	result := IsOverflow(config, usage, model)
	if result {
		t.Errorf("IsOverflow() = true, want false")
	}
}
