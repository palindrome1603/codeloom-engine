package tool

import (
	"context"
	_ "embed"
	"fmt"
	"path/filepath"
	"strings"
)

//go:embed prompts/glob.txt
var globDescription string

// GlobTool implements file pattern matching
type GlobTool struct {
	BaseTool
}

// NewGlobTool creates a new glob tool
func NewGlobTool() Tool {
	return &GlobTool{
		BaseTool: BaseTool{
			id:          "glob",
			description: globDescription,
			parameters: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"pattern": map[string]any{
						"type":        "string",
						"description": "The glob pattern (e.g., **/*.go)",
					},
					"directory": map[string]any{
						"type":        "string",
						"description": "The directory to search in",
					},
				},
				"required": []string{"pattern"},
			},
			execute: executeGlob,
		},
	}
}

func executeGlob(ctx context.Context, args map[string]any, toolCtx *Context) (*Result, error) {
	pattern, ok := args["pattern"].(string)
	if !ok {
		return nil, fmt.Errorf("pattern is required")
	}

	directory := "."
	if dir, ok := args["directory"].(string); ok {
		directory = dir
	}

	// Make pattern absolute if needed
	fullPattern := pattern
	if !filepath.IsAbs(pattern) {
		fullPattern = filepath.Join(directory, pattern)
	}

	// Check permissions for directory
	if err := toolCtx.Ask("read", directory); err != nil {
		return nil, fmt.Errorf("permission denied: %w", err)
	}

	// Execute glob
	matches, err := filepath.Glob(fullPattern)
	if err != nil {
		return nil, fmt.Errorf("glob failed: %w", err)
	}

	// Limit results
	maxResults := 200
	truncated := len(matches) > maxResults
	if truncated {
		matches = matches[:maxResults]
	}

	if len(matches) == 0 {
		return &Result{
			Title:    "glob",
			Output:   fmt.Sprintf("No files found matching pattern '%s'", pattern),
			Metadata: map[string]any{"matches": 0},
		}, nil
	}

	// Format output
	var output strings.Builder
	output.WriteString(fmt.Sprintf("Found %d files matching pattern '%s':\n\n", len(matches), pattern))

	for _, match := range matches {
		output.WriteString(match)
		output.WriteString("\n")
	}

	if truncated {
		output.WriteString(fmt.Sprintf("\n(Showing first %d of many results. Refine your pattern for better results.)", maxResults))
	}

	return &Result{
		Title:  "glob",
		Output: output.String(),
		Metadata: map[string]any{
			"matches":   len(matches),
			"truncated": truncated,
			"preview":   strings.Join(matches[:min(20, len(matches))], "\n"),
		},
	}, nil
}
