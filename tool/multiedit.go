package tool

import (
	"context"
	"fmt"
	"os"
	"strings"
)

const multieditDescription = `Perform multiple edit operations on a single file in sequence.

This tool applies multiple find-and-replace operations to a file atomically.
All edits are applied in order, and the file is only modified if all edits succeed.

Parameters:
- path: Path to the file to edit
- edits: Array of edit operations, each with:
  - old_text: Text to find and replace
  - new_text: Text to replace with
  - all: Replace all occurrences (default: false)

Returns a summary of all edits applied.`

type MultiEditTool struct {
	BaseTool
}

type EditOperation struct {
	OldText string
	NewText string
	All     bool
}

func NewMultiEditTool() Tool {
	return &MultiEditTool{
		BaseTool: BaseTool{
			id:          "multiedit",
			description: multieditDescription,
			parameters: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"path": map[string]any{
						"type":        "string",
						"description": "Path to the file to edit",
					},
					"edits": map[string]any{
						"type": "array",
						"items": map[string]any{
							"type": "object",
							"properties": map[string]any{
								"old_text": map[string]any{
									"type":        "string",
									"description": "Text to find and replace",
								},
								"new_text": map[string]any{
									"type":        "string",
									"description": "Text to replace with",
								},
								"all": map[string]any{
									"type":        "boolean",
									"description": "Replace all occurrences",
									"default":     false,
								},
							},
							"required": []string{"old_text", "new_text"},
						},
					},
				},
				"required": []string{"path", "edits"},
			},
		},
	}
}

func (t *MultiEditTool) Execute(ctx context.Context, args map[string]any, toolCtx *Context) (*Result, error) {
	path := args["path"].(string)
	editsRaw := args["edits"].([]any)

	// Parse edit operations
	var edits []EditOperation
	for _, editRaw := range editsRaw {
		editMap := editRaw.(map[string]any)
		edit := EditOperation{
			OldText: editMap["old_text"].(string),
			NewText: editMap["new_text"].(string),
		}
		if all, ok := editMap["all"].(bool); ok {
			edit.All = all
		}
		edits = append(edits, edit)
	}

	// Read file
	content, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read file: %w", err)
	}

	originalContent := string(content)
	modifiedContent := originalContent

	// Apply edits in sequence
	var changes []string
	for i, edit := range edits {
		if edit.All {
			count := strings.Count(modifiedContent, edit.OldText)
			if count == 0 {
				return nil, fmt.Errorf("edit %d: text not found: %s", i+1, edit.OldText)
			}
			modifiedContent = strings.ReplaceAll(modifiedContent, edit.OldText, edit.NewText)
			changes = append(changes, fmt.Sprintf("Edit %d: Replaced %d occurrence(s)", i+1, count))
		} else {
			if !strings.Contains(modifiedContent, edit.OldText) {
				return nil, fmt.Errorf("edit %d: text not found: %s", i+1, edit.OldText)
			}
			modifiedContent = strings.Replace(modifiedContent, edit.OldText, edit.NewText, 1)
			changes = append(changes, fmt.Sprintf("Edit %d: Replaced 1 occurrence", i+1))
		}
	}

	// Write file
	if err := os.WriteFile(path, []byte(modifiedContent), 0644); err != nil {
		return nil, fmt.Errorf("failed to write file: %w", err)
	}

	output := fmt.Sprintf("Applied %d edit(s) to %s:\n", len(edits), path)
	for _, change := range changes {
		output += fmt.Sprintf("  - %s\n", change)
	}

	return &Result{
		Title:  "Multi-edit completed",
		Output: output,
		Metadata: map[string]any{
			"path":       path,
			"edit_count": len(edits),
			"changes":    changes,
		},
	}, nil
}
