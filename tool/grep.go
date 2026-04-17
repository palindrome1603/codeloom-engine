package tool

import (
	"bufio"
	"context"
	_ "embed"
	"fmt"
	"os"
	"regexp"
	"strings"
)

//go:embed prompts/grep.txt
var grepDescription string

// GrepTool implements file content searching
type GrepTool struct {
	BaseTool
}

// NewGrepTool creates a new grep tool
func NewGrepTool() Tool {
	return &GrepTool{
		BaseTool: BaseTool{
			id:          "grep",
			description: grepDescription,
			parameters: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"pattern": map[string]any{
						"type":        "string",
						"description": "The search pattern (regex)",
					},
					"path": map[string]any{
						"type":        "string",
						"description": "The file or directory to search in",
					},
				},
				"required": []string{"pattern", "path"},
			},
			execute: executeGrep,
		},
	}
}

func executeGrep(ctx context.Context, args map[string]any, toolCtx *Context) (*Result, error) {
	pattern, ok := args["pattern"].(string)
	if !ok {
		return nil, fmt.Errorf("pattern is required")
	}

	path, ok := args["path"].(string)
	if !ok {
		return nil, fmt.Errorf("path is required")
	}

	// Check permissions
	if err := toolCtx.Ask("read", path); err != nil {
		return nil, fmt.Errorf("permission denied: %w", err)
	}

	// Get context lines (default 2)
	contextLines := 2
	if ctx, ok := args["context"].(float64); ok {
		contextLines = int(ctx)
	}

	// Execute grep
	matches, err := grepSearch(path, pattern, contextLines)
	if err != nil {
		return nil, fmt.Errorf("grep failed: %w", err)
	}

	if len(matches) == 0 {
		return &Result{
			Title:    "grep",
			Output:   fmt.Sprintf("No matches found for pattern '%s' in %s", pattern, path),
			Metadata: map[string]any{"matches": 0},
		}, nil
	}

	// Format output
	var output strings.Builder
	output.WriteString(fmt.Sprintf("Found %d matches for pattern '%s' in %s:\n\n", len(matches), pattern, path))

	for i, match := range matches {
		if i > 0 {
			output.WriteString("\n--\n\n")
		}
		output.WriteString(match)
	}

	return &Result{
		Title:    "grep",
		Output:   output.String(),
		Metadata: map[string]any{"matches": len(matches), "truncated": len(matches) > 100},
	}, nil
}

func grepSearch(path, pattern string, contextLines int) ([]string, error) {
	// Compile regex
	re, err := regexp.Compile(pattern)
	if err != nil {
		return nil, fmt.Errorf("invalid regex pattern: %w", err)
	}

	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("failed to open file: %w", err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	var lines []string
	lineNum := 0

	// Read all lines first
	for scanner.Scan() {
		lines = append(lines, scanner.Text())
		lineNum++
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("error reading file: %w", err)
	}

	// Find matches
	var matches []string
	matchedLines := make(map[int]bool)

	for i, line := range lines {
		if re.MatchString(line) {
			matchedLines[i] = true
		}
	}

	// Build context blocks
	for matchLine := range matchedLines {
		var block strings.Builder

		// Calculate context range
		start := matchLine - contextLines
		if start < 0 {
			start = 0
		}
		end := matchLine + contextLines
		if end >= len(lines) {
			end = len(lines) - 1
		}

		// Build block with line numbers
		for i := start; i <= end; i++ {
			prefix := "  "
			if i == matchLine {
				prefix = "→ " // Highlight match line
			}
			block.WriteString(fmt.Sprintf("%s%d: %s\n", prefix, i+1, lines[i]))
		}

		matches = append(matches, block.String())

		// Limit to 100 matches
		if len(matches) >= 100 {
			break
		}
	}

	return matches, nil
}
