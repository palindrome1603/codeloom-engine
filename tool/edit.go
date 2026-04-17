package tool

import (
	"context"
	_ "embed"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

//go:embed prompts/edit.txt
var editDescription string

// EditTool implements file editing
type EditTool struct {
	BaseTool
}

// NewEditTool creates a new edit tool
func NewEditTool() Tool {
	return &EditTool{
		BaseTool: BaseTool{
			id:          "edit",
			description: editDescription,
			parameters: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"filePath": map[string]any{
						"type":        "string",
						"description": "The absolute path to the file to edit",
					},
					"oldText": map[string]any{
						"type":        "string",
						"description": "The exact text to find and replace",
					},
					"newText": map[string]any{
						"type":        "string",
						"description": "The new text to replace with",
					},
				},
				"required": []string{"filePath", "oldText", "newText"},
			},
			execute: executeEdit,
		},
	}
}

func executeEdit(ctx context.Context, args map[string]any, toolCtx *Context) (*Result, error) {
	filePath, ok := args["filePath"].(string)
	if !ok {
		return nil, fmt.Errorf("filePath is required")
	}

	oldText, ok := args["oldText"].(string)
	if !ok {
		return nil, fmt.Errorf("oldText is required")
	}

	newText, ok := args["newText"].(string)
	if !ok {
		return nil, fmt.Errorf("newText is required")
	}

	// Make absolute path
	if !filepath.IsAbs(filePath) {
		var err error
		filePath, err = filepath.Abs(filePath)
		if err != nil {
			return nil, fmt.Errorf("failed to resolve path: %w", err)
		}
	}

	// Check permissions
	if err := toolCtx.Ask("edit", filePath); err != nil {
		return nil, fmt.Errorf("permission denied: %w", err)
	}

	// Read current content
	content, err := os.ReadFile(filePath)
	if err != nil {
		return nil, fmt.Errorf("failed to read file: %w", err)
	}

	currentContent := string(content)

	// Use cascading replacement strategies (like OpenCode TypeScript)
	newContent, strategyUsed, err := smartReplace(currentContent, oldText, newText)
	if err != nil {
		return nil, fmt.Errorf("failed to replace text: %w\n\nThe oldText may not match the current file content. Please read the file again to get current contents.", err)
	}

	// Write back
	if err := os.WriteFile(filePath, []byte(newContent), 0644); err != nil {
		return nil, fmt.Errorf("failed to write file: %w", err)
	}

	// Add strategy used to output
	strategyNote := ""
	if strategyUsed != "exact" {
		strategyNote = fmt.Sprintf(" (matched using %s strategy)", strategyUsed)
	}

	// Generate diff
	diff := generateDiff(oldText, newText)

	output := fmt.Sprintf("Successfully edited %s%s\n\nChanges:\n%s", filepath.Base(filePath), strategyNote, diff)

	return &Result{
		Title:  fmt.Sprintf("Edited %s", filepath.Base(filePath)),
		Output: output,
		Metadata: map[string]any{
			"filePath": filePath,
			"diff":     diff,
			"strategy": strategyUsed,
		},
	}, nil
}

// smartReplace implements cascading replacement strategies (ported from OpenCode TypeScript)
// Returns: (newContent, strategyName, error)
func smartReplace(content, oldText, newText string) (string, string, error) {
	// Strategy 1: Exact match
	if idx := strings.Index(content, oldText); idx != -1 {
		return content[:idx] + newText + content[idx+len(oldText):], "exact", nil
	}

	// Strategy 2: Whitespace normalized match
	// Normalize multiple spaces/tabs to single space
	normalizedOld := normalizeWhitespace(oldText)
	lines := strings.Split(content, "\n")
	for i, line := range lines {
		if normalizeWhitespace(line) == normalizedOld {
			lines[i] = newText
			return strings.Join(lines, "\n"), "whitespace-normalized", nil
		}
	}

	// Strategy 3: Line-trimmed match
	// Matches lines with leading/trailing whitespace differences
	trimmedOld := strings.TrimSpace(oldText)
	for i, line := range lines {
		if strings.TrimSpace(line) == trimmedOld {
			// Preserve original indentation
			indent := detectIndent(line)
			lines[i] = indent + newText
			return strings.Join(lines, "\n"), "line-trimmed", nil
		}
	}

	// Strategy 4: Indentation-flexible match
	// Matches multi-line blocks with different indentation
	oldLines := strings.Split(oldText, "\n")
	if len(oldLines) > 1 {
		// Try to find the block with any indentation
		for i := 0; i <= len(lines)-len(oldLines); i++ {
			if matchesWithFlexibleIndent(lines[i:i+len(oldLines)], oldLines) {
				// Replace the block
				indent := detectIndent(lines[i])
				newLines := strings.Split(newText, "\n")
				for j := range newLines {
					if j == 0 {
						newLines[j] = indent + newLines[j]
					} else {
						newLines[j] = indent + newLines[j]
					}
				}
				result := append(lines[:i], newLines...)
				result = append(result, lines[i+len(oldLines):]...)
				return strings.Join(result, "\n"), "indentation-flexible", nil
			}
		}
	}

	return "", "", fmt.Errorf("could not find oldText in file using any strategy (tried 4 strategies)")
}

// normalizeWhitespace replaces all whitespace sequences with a single space
func normalizeWhitespace(s string) string {
	return strings.Join(strings.Fields(s), " ")
}

// detectIndent returns the leading whitespace of a line
func detectIndent(line string) string {
	for i, ch := range line {
		if ch != ' ' && ch != '\t' {
			return line[:i]
		}
	}
	return line // Entire line is whitespace
}

// matchesWithFlexibleIndent checks if two line blocks match ignoring indentation
func matchesWithFlexibleIndent(contentLines, patternLines []string) bool {
	if len(contentLines) != len(patternLines) {
		return false
	}

	for i := range contentLines {
		contentTrimmed := strings.TrimLeft(contentLines[i], " \t")
		patternTrimmed := strings.TrimLeft(patternLines[i], " \t")
		if contentTrimmed != patternTrimmed {
			return false
		}
	}

	return true
}

func generateDiff(oldText, newText string) string {
	var diff strings.Builder

	oldLines := strings.Split(oldText, "\n")
	newLines := strings.Split(newText, "\n")

	diff.WriteString("- Removed:\n")
	for _, line := range oldLines {
		diff.WriteString(fmt.Sprintf("  - %s\n", line))
	}

	diff.WriteString("\n+ Added:\n")
	for _, line := range newLines {
		diff.WriteString(fmt.Sprintf("  + %s\n", line))
	}

	return diff.String()
}
