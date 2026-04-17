package lsp

import (
	"context"
	"encoding/json"
	"fmt"
)

// Location represents a location in a file
type Location struct {
	URI   string `json:"uri"`
	Range Range  `json:"range"`
}

// Range represents a range in a document
type Range struct {
	Start Position `json:"start"`
	End   Position `json:"end"`
}

// Position represents a position in a document
type Position struct {
	Line      int `json:"line"`
	Character int `json:"character"`
}

// TextDocumentIdentifier identifies a text document
type TextDocumentIdentifier struct {
	URI string `json:"uri"`
}

// TextDocumentPositionParams represents params for position-based operations
type TextDocumentPositionParams struct {
	TextDocument TextDocumentIdentifier `json:"textDocument"`
	Position     Position               `json:"position"`
}

// GoToDefinition requests go-to-definition
func (c *Client) GoToDefinition(ctx context.Context, file string, line, char int) ([]Location, error) {
	params := TextDocumentPositionParams{
		TextDocument: TextDocumentIdentifier{URI: "file://" + file},
		Position:     Position{Line: line - 1, Character: char - 1}, // LSP uses 0-based
	}

	result, err := c.Call(ctx, "textDocument/definition", params)
	if err != nil {
		return nil, err
	}

	var locations []Location
	if err := json.Unmarshal(result, &locations); err != nil {
		// Try single location
		var loc Location
		if err := json.Unmarshal(result, &loc); err != nil {
			return nil, err
		}
		locations = []Location{loc}
	}

	return locations, nil
}

// FindReferences requests find references
func (c *Client) FindReferences(ctx context.Context, file string, line, char int) ([]Location, error) {
	params := map[string]any{
		"textDocument": TextDocumentIdentifier{URI: "file://" + file},
		"position":     Position{Line: line - 1, Character: char - 1},
		"context": map[string]any{
			"includeDeclaration": true,
		},
	}

	result, err := c.Call(ctx, "textDocument/references", params)
	if err != nil {
		return nil, err
	}

	var locations []Location
	if err := json.Unmarshal(result, &locations); err != nil {
		return nil, err
	}

	return locations, nil
}

// Hover represents hover information
type Hover struct {
	Contents any   `json:"contents"`
	Range    Range `json:"range,omitempty"`
}

// GetHover requests hover information
func (c *Client) GetHover(ctx context.Context, file string, line, char int) (*Hover, error) {
	params := TextDocumentPositionParams{
		TextDocument: TextDocumentIdentifier{URI: "file://" + file},
		Position:     Position{Line: line - 1, Character: char - 1},
	}

	result, err := c.Call(ctx, "textDocument/hover", params)
	if err != nil {
		return nil, err
	}

	var hover Hover
	if err := json.Unmarshal(result, &hover); err != nil {
		return nil, err
	}

	return &hover, nil
}

// DocumentSymbol represents a symbol in a document
type DocumentSymbol struct {
	Name           string           `json:"name"`
	Detail         string           `json:"detail,omitempty"`
	Kind           int              `json:"kind"`
	Range          Range            `json:"range"`
	SelectionRange Range            `json:"selectionRange"`
	Children       []DocumentSymbol `json:"children,omitempty"`
}

// GetDocumentSymbols requests document symbols
func (c *Client) GetDocumentSymbols(ctx context.Context, file string) ([]DocumentSymbol, error) {
	params := map[string]any{
		"textDocument": TextDocumentIdentifier{URI: "file://" + file},
	}

	result, err := c.Call(ctx, "textDocument/documentSymbol", params)
	if err != nil {
		return nil, err
	}

	var symbols []DocumentSymbol
	if err := json.Unmarshal(result, &symbols); err != nil {
		return nil, err
	}

	return symbols, nil
}

// WorkspaceSymbol represents a workspace symbol
type WorkspaceSymbol struct {
	Name     string   `json:"name"`
	Kind     int      `json:"kind"`
	Location Location `json:"location"`
}

// SearchWorkspaceSymbols searches for symbols in workspace
func (c *Client) SearchWorkspaceSymbols(ctx context.Context, query string) ([]WorkspaceSymbol, error) {
	params := map[string]any{
		"query": query,
	}

	result, err := c.Call(ctx, "workspace/symbol", params)
	if err != nil {
		return nil, err
	}

	var symbols []WorkspaceSymbol
	if err := json.Unmarshal(result, &symbols); err != nil {
		return nil, err
	}

	return symbols, nil
}

// DidOpenTextDocument notifies LSP that a document was opened
func (c *Client) DidOpenTextDocument(file string, languageID string, content string) error {
	params := map[string]any{
		"textDocument": map[string]any{
			"uri":        "file://" + file,
			"languageId": languageID,
			"version":    1,
			"text":       content,
		},
	}

	notification := map[string]any{
		"jsonrpc": "2.0",
		"method":  "textDocument/didOpen",
		"params":  params,
	}

	data, _ := json.Marshal(notification)
	msg := fmt.Sprintf("Content-Length: %d\r\n\r\n%s", len(data), data)
	_, err := c.stdin.Write([]byte(msg))
	return err
}
