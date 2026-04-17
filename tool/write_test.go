package tool

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

func TestWriteTool(t *testing.T) {
	tmpDir, err := os.MkdirTemp("", "write-test-*")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(tmpDir)

	tool := NewWriteTool()
	ctx := context.Background()
	toolCtx := &Context{}

	t.Run("Create new file", func(t *testing.T) {
		filePath := filepath.Join(tmpDir, "test.txt")
		args := map[string]any{
			"path":    filePath,
			"content": "Hello, World!",
		}

		result, err := tool.Execute(ctx, args, toolCtx)
		if err != nil {
			t.Fatalf("Execute failed: %v", err)
		}

		if result == nil {
			t.Fatal("Expected result")
		}

		// Verify file was created
		content, err := os.ReadFile(filePath)
		if err != nil {
			t.Fatalf("Failed to read file: %v", err)
		}

		if string(content) != "Hello, World!" {
			t.Errorf("Expected 'Hello, World!', got '%s'", string(content))
		}
	})

	t.Run("Create file in subdirectory", func(t *testing.T) {
		filePath := filepath.Join(tmpDir, "sub", "dir", "test.txt")
		args := map[string]any{
			"path":    filePath,
			"content": "Nested file",
		}

		result, err := tool.Execute(ctx, args, toolCtx)
		if err != nil {
			t.Fatalf("Execute failed: %v", err)
		}

		if result == nil {
			t.Fatal("Expected result")
		}

		// Verify file was created
		content, err := os.ReadFile(filePath)
		if err != nil {
			t.Fatalf("Failed to read file: %v", err)
		}

		if string(content) != "Nested file" {
			t.Errorf("Expected 'Nested file', got '%s'", string(content))
		}
	})

	t.Run("Prevent overwrite without flag", func(t *testing.T) {
		filePath := filepath.Join(tmpDir, "existing.txt")
		
		// Create file first
		err := os.WriteFile(filePath, []byte("Original"), 0644)
		if err != nil {
			t.Fatal(err)
		}

		args := map[string]any{
			"path":    filePath,
			"content": "New content",
		}

		_, err = tool.Execute(ctx, args, toolCtx)
		if err == nil {
			t.Error("Expected error when trying to overwrite existing file")
		}

		// Verify original content unchanged
		content, _ := os.ReadFile(filePath)
		if string(content) != "Original" {
			t.Error("File should not have been modified")
		}
	})

	t.Run("Allow overwrite with flag", func(t *testing.T) {
		filePath := filepath.Join(tmpDir, "overwrite.txt")
		
		// Create file first
		err := os.WriteFile(filePath, []byte("Original"), 0644)
		if err != nil {
			t.Fatal(err)
		}

		args := map[string]any{
			"path":      filePath,
			"content":   "New content",
			"overwrite": true,
		}

		result, err := tool.Execute(ctx, args, toolCtx)
		if err != nil {
			t.Fatalf("Execute failed: %v", err)
		}

		if result == nil {
			t.Fatal("Expected result")
		}

		// Verify new content
		content, _ := os.ReadFile(filePath)
		if string(content) != "New content" {
			t.Errorf("Expected 'New content', got '%s'", string(content))
		}
	})
}
