package tool

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"
)

const codesearchDescription = `Search code examples and documentation from GitHub and other sources.

This tool searches for code examples, API documentation, and usage patterns.

Parameters:
- query: The search query
- language: Programming language to filter (optional)
- max_results: Maximum results to return (default: 5)

Returns code examples and documentation.`

type CodeSearchTool struct {
	BaseTool
}

type CodeResult struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	URL         string `json:"url"`
	Language    string `json:"language"`
	Stars       int    `json:"stars"`
}

func NewCodeSearchTool() Tool {
	return &CodeSearchTool{
		BaseTool: BaseTool{
			id:          "codesearch",
			description: codesearchDescription,
			parameters: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"query": map[string]any{
						"type":        "string",
						"description": "Search query for code/docs",
					},
					"language": map[string]any{
						"type":        "string",
						"description": "Programming language filter",
					},
					"max_results": map[string]any{
						"type":        "integer",
						"description": "Maximum results (default: 5)",
						"default":     5,
					},
				},
				"required": []string{"query"},
			},
		},
	}
}

func (t *CodeSearchTool) Execute(ctx context.Context, args map[string]any, toolCtx *Context) (*Result, error) {
	query := args["query"].(string)
	language := ""
	if lang, ok := args["language"].(string); ok {
		language = lang
	}
	maxResults := 5
	if mr, ok := args["max_results"].(float64); ok {
		maxResults = int(mr)
	}

	// Use GitHub search API
	results, err := t.searchGitHub(ctx, query, language, maxResults)
	if err != nil {
		return nil, fmt.Errorf("search failed: %w", err)
	}

	output := fmt.Sprintf("Found %d code example(s) for: %s\n\n", len(results), query)
	for i, result := range results {
		output += fmt.Sprintf("%d. %s\n", i+1, result.Name)
		if result.Description != "" {
			output += fmt.Sprintf("   %s\n", result.Description)
		}
		output += fmt.Sprintf("   Language: %s | Stars: %d\n", result.Language, result.Stars)
		output += fmt.Sprintf("   URL: %s\n\n", result.URL)
	}

	return &Result{
		Title:  "Code search results",
		Output: output,
		Metadata: map[string]any{
			"query":   query,
			"results": results,
			"count":   len(results),
		},
	}, nil
}

func (t *CodeSearchTool) searchGitHub(ctx context.Context, query, language string, maxResults int) ([]CodeResult, error) {
	// Build search query
	searchQuery := query
	if language != "" {
		searchQuery += " language:" + language
	}

	searchURL := fmt.Sprintf("https://api.github.com/search/repositories?q=%s&sort=stars&order=desc&per_page=%d",
		url.QueryEscape(searchQuery), maxResults)

	client := &http.Client{Timeout: 10 * time.Second}
	req, err := http.NewRequestWithContext(ctx, "GET", searchURL, nil)
	if err != nil {
		return nil, err
	}

	req.Header.Set("Accept", "application/vnd.github.v3+json")
	req.Header.Set("User-Agent", "OpenCode/1.0")

	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	var data struct {
		Items []struct {
			Name        string `json:"name"`
			FullName    string `json:"full_name"`
			Description string `json:"description"`
			HTMLURL     string `json:"html_url"`
			Language    string `json:"language"`
			Stars       int    `json:"stargazers_count"`
		} `json:"items"`
	}

	if err := json.Unmarshal(body, &data); err != nil {
		return nil, err
	}

	var results []CodeResult
	for _, item := range data.Items {
		results = append(results, CodeResult{
			Name:        item.FullName,
			Description: item.Description,
			URL:         item.HTMLURL,
			Language:    item.Language,
			Stars:       item.Stars,
		})
	}

	return results, nil
}
