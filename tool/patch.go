package tool

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

const patchDescription = `Apply a unified diff patch to files.

This tool applies git-style unified diff patches to files. It supports:
- Adding new files
- Modifying existing files
- Deleting files
- Multiple file changes in one patch

The patch must be in unified diff format with proper headers and hunks.`

type PatchTool struct {
	BaseTool
}

type Hunk struct {
	OriginalStart int
	OriginalCount int
	ModifiedStart int
	ModifiedCount int
	Lines         []string
}

type FilePatch struct {
	OriginalFile string
	ModifiedFile string
	Hunks        []Hunk
	IsNew        bool
	IsDeleted    bool
}

func NewPatchTool() Tool {
	return &PatchTool{
		BaseTool: BaseTool{
			id:          "patch",
			description: patchDescription,
			parameters: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"patch": map[string]any{
						"type":        "string",
						"description": "The unified diff patch to apply",
					},
				},
				"required": []string{"patch"},
			},
		},
	}
}

func (t *PatchTool) Execute(ctx context.Context, args map[string]any, toolCtx *Context) (*Result, error) {
	params := args
	patchText := params["patch"].(string)

	patches, err := parsePatch(patchText)
	if err != nil {
		return nil, fmt.Errorf("failed to parse patch: %w", err)
	}

	var applied []string
	for _, patch := range patches {
		if err := applyFilePatch(patch); err != nil {
			return nil, fmt.Errorf("failed to apply patch to %s: %w", patch.ModifiedFile, err)
		}
		applied = append(applied, patch.ModifiedFile)
	}

	return &Result{
		Title:  "Patch applied",
		Output: fmt.Sprintf("Applied patch to %d file(s): %s", len(applied), strings.Join(applied, ", ")),
		Metadata: map[string]interface{}{
			"files": applied,
		},
	}, nil
}

func parsePatch(patchText string) ([]FilePatch, error) {
	var patches []FilePatch
	var current *FilePatch
	var currentHunk *Hunk

	scanner := bufio.NewScanner(strings.NewReader(patchText))
	for scanner.Scan() {
		line := scanner.Text()

		if strings.HasPrefix(line, "--- ") {
			if current != nil {
				patches = append(patches, *current)
			}
			current = &FilePatch{}
			current.OriginalFile = strings.TrimPrefix(line, "--- ")
			if current.OriginalFile == "/dev/null" {
				current.IsNew = true
			}
		} else if strings.HasPrefix(line, "+++ ") {
			if current == nil {
				return nil, fmt.Errorf("found +++ without matching ---")
			}
			current.ModifiedFile = strings.TrimPrefix(line, "+++ ")
			if current.ModifiedFile == "/dev/null" {
				current.IsDeleted = true
			}
		} else if strings.HasPrefix(line, "@@") {
			// Parse hunk header: @@ -1,3 +1,4 @@
			parts := strings.Split(line, "@@")
			if len(parts) < 2 {
				return nil, fmt.Errorf("invalid hunk header: %s", line)
			}

			ranges := strings.Fields(parts[1])
			if len(ranges) < 2 {
				return nil, fmt.Errorf("invalid hunk ranges: %s", line)
			}

			currentHunk = &Hunk{}
			if err := parseHunkRange(ranges[0], &currentHunk.OriginalStart, &currentHunk.OriginalCount); err != nil {
				return nil, err
			}
			if err := parseHunkRange(ranges[1], &currentHunk.ModifiedStart, &currentHunk.ModifiedCount); err != nil {
				return nil, err
			}
		} else if currentHunk != nil {
			currentHunk.Lines = append(currentHunk.Lines, line)
			if strings.HasPrefix(line, "+") || strings.HasPrefix(line, "-") || strings.HasPrefix(line, " ") {
				continue
			}
			// Hunk ended
			if current != nil {
				current.Hunks = append(current.Hunks, *currentHunk)
			}
			currentHunk = nil
		}
	}

	if currentHunk != nil && current != nil {
		current.Hunks = append(current.Hunks, *currentHunk)
	}
	if current != nil {
		patches = append(patches, *current)
	}

	return patches, scanner.Err()
}

func parseHunkRange(rangeStr string, start, count *int) error {
	rangeStr = strings.TrimPrefix(rangeStr, "-")
	rangeStr = strings.TrimPrefix(rangeStr, "+")

	parts := strings.Split(rangeStr, ",")
	var err error
	*start, err = strconv.Atoi(parts[0])
	if err != nil {
		return fmt.Errorf("invalid range start: %s", parts[0])
	}

	if len(parts) > 1 {
		*count, err = strconv.Atoi(parts[1])
		if err != nil {
			return fmt.Errorf("invalid range count: %s", parts[1])
		}
	} else {
		*count = 1
	}

	return nil
}

func applyFilePatch(patch FilePatch) error {
	if patch.IsNew {
		return createNewFile(patch)
	}
	if patch.IsDeleted {
		return os.Remove(patch.OriginalFile)
	}
	return modifyFile(patch)
}

func createNewFile(patch FilePatch) error {
	var content []string
	for _, hunk := range patch.Hunks {
		for _, line := range hunk.Lines {
			if strings.HasPrefix(line, "+") {
				content = append(content, line[1:])
			}
		}
	}

	dir := filepath.Dir(patch.ModifiedFile)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}

	return os.WriteFile(patch.ModifiedFile, []byte(strings.Join(content, "\n")), 0644)
}

func modifyFile(patch FilePatch) error {
	content, err := os.ReadFile(patch.OriginalFile)
	if err != nil {
		return err
	}

	lines := strings.Split(string(content), "\n")

	for _, hunk := range patch.Hunks {
		lines, err = applyHunk(lines, hunk)
		if err != nil {
			return err
		}
	}

	return os.WriteFile(patch.ModifiedFile, []byte(strings.Join(lines, "\n")), 0644)
}

func applyHunk(lines []string, hunk Hunk) ([]string, error) {
	result := make([]string, 0, len(lines)+hunk.ModifiedCount)
	lineIdx := 0

	for lineIdx < hunk.OriginalStart-1 && lineIdx < len(lines) {
		result = append(result, lines[lineIdx])
		lineIdx++
	}

	for _, patchLine := range hunk.Lines {
		if strings.HasPrefix(patchLine, "+") {
			result = append(result, patchLine[1:])
		} else if strings.HasPrefix(patchLine, "-") {
			lineIdx++
		} else if strings.HasPrefix(patchLine, " ") {
			if lineIdx < len(lines) {
				result = append(result, lines[lineIdx])
			}
			lineIdx++
		}
	}

	for lineIdx < len(lines) {
		result = append(result, lines[lineIdx])
		lineIdx++
	}

	return result, nil
}
