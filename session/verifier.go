package session

import (
	"bytes"
	"context"
	"fmt"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"codeloom-engine/storage"
)

// CompileError represents a single compilation error
type CompileError struct {
	File    string
	Line    int
	Column  int
	Message string
}

// VerifierService handles code verification and error detection
type VerifierService struct {
	db      *storage.Database
	workDir string
}

// NewVerifierService creates a new verifier service
func NewVerifierService(db *storage.Database, workDir string) *VerifierService {
	return &VerifierService{
		db:      db,
		workDir: workDir,
	}
}

// VerifyGoCode runs `go build` and returns compilation errors
func (v *VerifierService) VerifyGoCode(ctx context.Context) ([]CompileError, error) {
	cmd := exec.CommandContext(ctx, "go", "build", "./...")
	cmd.Dir = v.workDir

	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	cmd.Stdout = &stderr // Capture both stdout and stderr

	err := cmd.Run()
	if err == nil {
		return nil, nil // No errors - compilation successful!
	}

	// Parse stderr for error lines
	errors := v.parseGoBuildErrors(stderr.String())
	return errors, nil
}

// parseGoBuildErrors parses Go compiler output into structured errors
func (v *VerifierService) parseGoBuildErrors(output string) []CompileError {
	errors := []CompileError{}

	// Go compiler format: "file.go:42:5: error message"
	// Also handles: "./path/file.go:42:5: error message"
	errorRegex := regexp.MustCompile(`^(.+\.go):(\d+):(\d+):\s*(.+)$`)

	lines := strings.Split(output, "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}

		matches := errorRegex.FindStringSubmatch(line)
		if len(matches) == 5 {
			lineNum, _ := strconv.Atoi(matches[2])
			colNum, _ := strconv.Atoi(matches[3])

			errors = append(errors, CompileError{
				File:    filepath.Base(matches[1]), // Use basename for cleaner output
				Line:    lineNum,
				Column:  colNum,
				Message: strings.TrimSpace(matches[4]),
			})
		}
	}

	return errors
}

// FeedErrorsToLLM creates a user message with compile errors for self-healing
func (v *VerifierService) FeedErrorsToLLM(
	ctx context.Context,
	sessionID SessionID,
	errors []CompileError,
) error {
	if len(errors) == 0 {
		return nil
	}

	// Format errors as XML diagnostics (like OpenCode's LSP feedback)
	var buf strings.Builder
	buf.WriteString("<diagnostics>\n")
	buf.WriteString(fmt.Sprintf("Compilation failed with %d error(s):\n\n", len(errors)))

	for i, err := range errors {
		buf.WriteString(fmt.Sprintf("%d. %s:%d:%d: %s\n",
			i+1, err.File, err.Line, err.Column, err.Message))
	}

	buf.WriteString("\n</diagnostics>\n\n")
	buf.WriteString("Please fix the compilation errors above. ")
	buf.WriteString("Read the affected files to see the current state, then edit them to fix the issues.")

	// Insert as user message
	messageID := MakeMessageID(fmt.Sprintf("verifier_error_%d", time.Now().UnixNano()))

	if err := v.db.InsertMessage(storage.MessageRow{
		ID:          string(messageID),
		SessionID:   string(sessionID),
		Role:        string(RoleUser),
		TimeCreated: storage.Now(),
		TimeUpdated: storage.Now(),
	}); err != nil {
		return fmt.Errorf("failed to insert error message: %w", err)
	}

	// Add text part with error details
	partID := MakePartID(fmt.Sprintf("part_%d", time.Now().UnixNano()))
	contentJSON := fmt.Sprintf(`{"Text":"%s"}`, escapeJSON(buf.String()))

	return v.db.InsertPart(storage.PartRow{
		ID:          string(partID),
		SessionID:   string(sessionID),
		MessageID:   string(messageID),
		Type:        string(PartTypeText),
		Content:     contentJSON,
		TimeCreated: storage.Now(),
	})
}

// escapeJSON escapes special characters for JSON string
func escapeJSON(s string) string {
	s = strings.ReplaceAll(s, "\\", "\\\\")
	s = strings.ReplaceAll(s, "\"", "\\\"")
	s = strings.ReplaceAll(s, "\n", "\\n")
	s = strings.ReplaceAll(s, "\r", "\\r")
	s = strings.ReplaceAll(s, "\t", "\\t")
	return s
}
