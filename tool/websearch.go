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

const websearchDescription = `Search the web for information using search API.

This tool searches the internet and returns relevant results. Use it to:
- Find current information and documentation
- Research best practices and examples
- Look up API documentation
- Get up-to-date information

Parameters:
- query: The search query string
- max_results: Maximum number of results to return (default: 5)

Returns formatted search results with titles, URLs, and snippets.`

type WebSearchTool struct {
	BaseTool
	apiKey string
}

type SearchResult struct {
	Title   string `json:"title"`
	URL     string `json:"url"`
	Snippet string `json:"snippet"`
}

func NewWebSearchTool() Tool {
	return &WebSearchTool{
		BaseTool: BaseTool{
			id:          "websearch",
			description: websearchDescription,
			parameters: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"query": map[string]any{
						"type":        "string",
						"description": "The search query",
					},
					"max_results": map[string]any{
						"type":        "integer",
						"description": "Maximum number of results (default: 5)",
						"default":     5,
					},
				},
				"required": []string{"query"},
			},
		},
	}
}

func (t *WebSearchTool) Execute(ctx context.Context, args map[string]any, toolCtx *Context) (*Result, error) {
	query := args["query"].(string)
	maxResults := 5
	if mr, ok := args["max_results"].(float64); ok {
		maxResults = int(mr)
	}

	// Use DuckDuckGo HTML search (no API key needed)
	results, err := t.duckDuckGoSearch(ctx, query, maxResults)
	if err != nil {
		return nil, fmt.Errorf("search failed: %w", err)
	}

	// Format results
	output := fmt.Sprintf("Found %d results for: %s\n\n", len(results), query)
	for i, result := range results {
		output += fmt.Sprintf("%d. %s\n", i+1, result.Title)
		output += fmt.Sprintf("   URL: %s\n", result.URL)
		if result.Snippet != "" {
			output += fmt.Sprintf("   %s\n", result.Snippet)
		}
		output += "\n"
	}

	return &Result{
		Title:  "Web search results",
		Output: output,
		Metadata: map[string]any{
			"query":   query,
			"results": results,
			"count":   len(results),
		},
	}, nil
}

func (t *WebSearchTool) duckDuckGoSearch(ctx context.Context, query string, maxResults int) ([]SearchResult, error) {
	// DuckDuckGo instant answer API
	searchURL := fmt.Sprintf("https://api.duckduckgo.com/?q=%s&format=json&no_html=1&skip_disambig=1",
		url.QueryEscape(query))

	client := &http.Client{Timeout: 10 * time.Second}
	req, err := http.NewRequestWithContext(ctx, "GET", searchURL, nil)
	if err != nil {
		return nil, err
	}

	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	var data map[string]any
	if err := json.Unmarshal(body, &data); err != nil {
		return nil, err
	}

	var results []SearchResult

	// Extract abstract if available
	if abstract, ok := data["Abstract"].(string); ok && abstract != "" {
		if abstractURL, ok := data["AbstractURL"].(string); ok {
			results = append(results, SearchResult{
				Title:   data["Heading"].(string),
				URL:     abstractURL,
				Snippet: abstract,
			})
		}
	}

	// Extract related topics
	if relatedTopics, ok := data["RelatedTopics"].([]any); ok {
		for _, topic := range relatedTopics {
			if len(results) >= maxResults {
				break
			}
			if topicMap, ok := topic.(map[string]any); ok {
				if text, ok := topicMap["Text"].(string); ok {
					if firstURL, ok := topicMap["FirstURL"].(string); ok {
						results = append(results, SearchResult{
							Title:   text,
							URL:     firstURL,
							Snippet: text,
						})
					}
				}
			}
		}
	}

	return results, nil
}
