package tool

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

const webfetchDescription = `Fetch and read content from a URL.

This tool fetches content from web pages and converts it to readable text.

Parameters:
- url: The URL to fetch

Returns the page content as text.`

type WebFetchTool struct {
	BaseTool
}

func NewWebFetchTool() Tool {
	return &WebFetchTool{
		BaseTool: BaseTool{
			id:          "webfetch",
			description: webfetchDescription,
			parameters: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"url": map[string]any{
						"type":        "string",
						"description": "The URL to fetch",
					},
				},
				"required": []string{"url"},
			},
		},
	}
}

func (t *WebFetchTool) Execute(ctx context.Context, args map[string]any, toolCtx *Context) (*Result, error) {
	urlStr := args["url"].(string)

	client := &http.Client{
		Timeout: 30 * time.Second,
	}

	req, err := http.NewRequestWithContext(ctx, "GET", urlStr, nil)
	if err != nil {
		return nil, fmt.Errorf("invalid URL: %w", err)
	}

	req.Header.Set("User-Agent", "Mozilla/5.0 (compatible; OpenCode/1.0)")

	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch URL: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("HTTP error: %d %s", resp.StatusCode, resp.Status)
	}

	body, err := io.ReadAll(io.LimitReader(resp.Body, 1024*1024)) // 1MB limit
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	// Basic HTML tag stripping
	content := stripHTMLTags(string(body))

	// Limit output size
	const maxOutput = 50000
	if len(content) > maxOutput {
		content = content[:maxOutput] + "\n\n... (content truncated)"
	}

	return &Result{
		Title:  fmt.Sprintf("Fetched: %s", urlStr),
		Output: content,
		Metadata: map[string]any{
			"url":          urlStr,
			"status":       resp.StatusCode,
			"content_type": resp.Header.Get("Content-Type"),
			"size":         len(body),
		},
	}, nil
}

func stripHTMLTags(html string) string {
	// Very basic HTML stripping - in production use proper HTML parser
	result := strings.Builder{}
	inTag := false

	for _, char := range html {
		if char == '<' {
			inTag = true
			continue
		}
		if char == '>' {
			inTag = false
			continue
		}
		if !inTag {
			result.WriteRune(char)
		}
	}

	// Clean up whitespace
	text := result.String()
	text = strings.ReplaceAll(text, "\n\n\n", "\n\n")
	text = strings.TrimSpace(text)

	return text
}
