package tool

import (
	"bufio"
	"context"
	_ "embed"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

//go:embed prompts/read.txt
var readDescription string

const (
	defaultReadLimit  = 2000
	maxLineLength     = 2000
	maxBytes          = 50 * 1024 // 50KB
)

// ReadTool implements file/directory reading
type ReadTool struct {
	BaseTool
}

// NewReadTool creates a new read tool
func NewReadTool() Tool {
	return &ReadTool{
		BaseTool: BaseTool{
			id:          "read",
			description: readDescription,
			parameters: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"filePath": map[string]any{
						"type":        "string",
						"description": "The absolute path to the file or directory to read",
					},
					"offset": map[string]any{
						"type":        "number",
						"description": "The line number to start reading from (1-indexed)",
					},
					"limit": map[string]any{
						"type":        "number",
						"description": "The maximum number of lines to read (defaults to 2000)",
					},
				},
				"required": []string{"filePath"},
			},
			execute: executeRead,
		},
	}
}

func executeRead(ctx context.Context, args map[string]any, toolCtx *Context) (*Result, error) {
	// Parse arguments
	filePath, ok := args["filePath"].(string)
	if !ok {
		return nil, fmt.Errorf("filePath is required and must be a string")
	}

	offset := 1
	if offsetVal, ok := args["offset"].(float64); ok {
		offset = int(offsetVal)
	}
	if offset < 1 {
		return nil, fmt.Errorf("offset must be greater than or equal to 1")
	}

	limit := defaultReadLimit
	if limitVal, ok := args["limit"].(float64); ok {
		limit = int(limitVal)
	}

	// Make absolute path
	if !filepath.IsAbs(filePath) {
		// TODO: Resolve relative to instance directory
		var err error
		filePath, err = filepath.Abs(filePath)
		if err != nil {
			return nil, fmt.Errorf("failed to resolve path: %w", err)
		}
	}

	// Check permissions
	if err := toolCtx.Ask("read", filePath); err != nil {
		return nil, fmt.Errorf("permission denied: %w", err)
	}

	// Get file info
	info, err := os.Stat(filePath)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, fmt.Errorf("file not found: %s", filePath)
		}
		return nil, fmt.Errorf("failed to stat file: %w", err)
	}

	title := filepath.Base(filePath)

	// Handle directory
	if info.IsDir() {
		return readDirectory(filePath, offset, limit, title)
	}

	// Handle file
	return readFile(filePath, offset, limit, title)
}

func readDirectory(dirPath string, offset, limit int, title string) (*Result, error) {
	entries, err := os.ReadDir(dirPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read directory: %w", err)
	}

	names := make([]string, 0, len(entries))
	for _, entry := range entries {
		name := entry.Name()
		if entry.IsDir() {
			name += "/"
		}
		names = append(names, name)
	}

	// Pagination
	start := offset - 1
	end := start + limit
	if end > len(names) {
		end = len(names)
	}

	sliced := names[start:end]
	truncated := end < len(names)

	output := fmt.Sprintf("<path>%s</path>\n<type>directory</type>\n<entries>\n%s\n",
		dirPath, strings.Join(sliced, "\n"))

	if truncated {
		output += fmt.Sprintf("\n(Showing %d of %d entries. Use 'offset' parameter to read beyond entry %d)",
			len(sliced), len(names), end)
	} else {
		output += fmt.Sprintf("\n(%d entries)", len(names))
	}
	output += "\n</entries>"

	return &Result{
		Title:  title,
		Output: output,
		Metadata: map[string]any{
			"truncated": truncated,
			"preview":   strings.Join(sliced[:min(20, len(sliced))], "\n"),
		},
	}, nil
}

func readFile(filePath string, offset, limit int, title string) (*Result, error) {
	file, err := os.Open(filePath)
	if err != nil {
		return nil, fmt.Errorf("failed to open file: %w", err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	var lines []string
	lineNum := 0
	bytes := 0

	start := offset - 1

	for scanner.Scan() {
		lineNum++

		// Skip lines before offset
		if lineNum <= start {
			continue
		}

		// Stop if we've read enough lines
		if len(lines) >= limit {
			break
		}

		line := scanner.Text()

		// Truncate long lines
		if len(line) > maxLineLength {
			line = line[:maxLineLength] + "... (line truncated)"
		}

		// Check byte limit
		lineBytes := len(line) + 1 // +1 for newline
		if bytes+lineBytes > maxBytes {
			break
		}

		lines = append(lines, fmt.Sprintf("%d: %s", lineNum, line))
		bytes += lineBytes
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("error reading file: %w", err)
	}

	content := strings.Join(lines, "\n")
	preview := strings.Join(lines[:min(20, len(lines))], "\n")
	truncated := lineNum-start > len(lines)

	output := fmt.Sprintf("<path>%s</path>\n<type>file</type>\n<content>\n%s\n", filePath, content)

	if truncated {
		output += fmt.Sprintf("\n(Showing lines %d-%d. Use offset=%d to continue.)", offset, offset+len(lines)-1, offset+len(lines))
	} else {
		output += fmt.Sprintf("\n(End of file - total %d lines)", lineNum)
	}
	output += "\n</content>"

	return &Result{
		Title:  title,
		Output: output,
		Metadata: map[string]any{
			"truncated": truncated,
			"preview":   preview,
		},
	}, nil
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
