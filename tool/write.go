package tool

import (
	"context"
	"fmt"
	"log"
	"os"
	"path/filepath"
)

const writeDescription = `Create a new file with the specified content.

This tool creates a new file at the given path with the specified content. If parent directories don't exist, they will be created.

Parameters:
- path: Absolute or relative path to the file to create
- content: The content to write to the file
- overwrite: Whether to overwrite if file exists (default: false)

Returns the path of the created file.`

type WriteTool struct {
	BaseTool
}

func NewWriteTool() Tool {
	return &WriteTool{
		BaseTool: BaseTool{
			id:          "write",
			description: writeDescription,
			parameters: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"filePath": map[string]any{
						"type":        "string",
						"description": "The absolute path to the file to write (must be absolute, not relative)",
					},
					"content": map[string]any{
						"type":        "string",
						"description": "The content to write to the file",
					},
				},
				"required": []string{"filePath", "content"},
			},
		},
	}
}

func (t *WriteTool) Execute(ctx context.Context, args map[string]any, toolCtx *Context) (*Result, error) {
	params := args

	// Extract filePath with nil check (TypeScript uses "filePath" not "path")
	filePath, ok := params["filePath"].(string)
	if !ok || filePath == "" {
		// Fallback to "path" for backwards compatibility
		filePath, ok = params["path"].(string)
		if !ok || filePath == "" {
			return nil, fmt.Errorf("filePath is required and must be a non-empty string")
		}
	}

	// Extract content with nil check
	content, ok := params["content"].(string)
	if !ok {
		return nil, fmt.Errorf("content is required and must be a string")
	}

	// Make absolute path
	if !filepath.IsAbs(filePath) {
		wd, err := os.Getwd()
		if err != nil {
			return nil, fmt.Errorf("failed to get working directory: %w", err)
		}
		filePath = filepath.Join(wd, filePath)
	}

	// Create parent directories
	dir := filepath.Dir(filePath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create directory %s: %w", dir, err)
	}

	// Write file
	log.Printf("[WRITE TOOL DEBUG] About to write to: %s", filePath)
	log.Printf("[WRITE TOOL DEBUG] Content length: %d bytes", len(content))
	log.Printf("[WRITE TOOL DEBUG] Directory exists: %s", dir)
	log.Printf("[WRITE TOOL DEBUG] Arguments received: filePath=%s, content_len=%d", filePath, len(content))

	if err := os.WriteFile(filePath, []byte(content), 0644); err != nil {
		log.Printf("[WRITE TOOL ERROR] Failed to write: %v", err)
		return nil, fmt.Errorf("failed to write file: %w", err)
	}

	// Verify file was written
	if _, err := os.Stat(filePath); err != nil {
		log.Printf("[WRITE TOOL ERROR] File doesn't exist after write: %v", err)
		return nil, fmt.Errorf("file verification failed: %w", err)
	}

	fileInfo, _ := os.Stat(filePath)
	log.Printf("[WRITE TOOL SUCCESS] File written and verified: %s (size: %d bytes)", filePath, fileInfo.Size())

	return &Result{
		Title:  "File created",
		Output: fmt.Sprintf("Created file: %s (%d bytes)", filePath, len(content)),
		Metadata: map[string]interface{}{
			"filePath": filePath,
			"size":     len(content),
		},
	}, nil
}
