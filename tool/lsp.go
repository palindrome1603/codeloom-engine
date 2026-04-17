package tool

import (
	"context"
)

const lspDescription = `Perform LSP (Language Server Protocol) operations for code intelligence.

This tool provides IDE-like features through LSP:
- Go to definition
- Find references
- Hover documentation
- Document symbols
- Workspace symbol search

Parameters:
- operation: The LSP operation to perform
- file: Path to the file (required for most operations)
- line: Line number (1-based, required for position operations)
- character: Character position (1-based, required for position operations)
- query: Search query (for workspace symbol search)

Operations:
- goToDefinition: Find where a symbol is defined
- findReferences: Find all references to a symbol
- hover: Get hover information at a position
- documentSymbol: List all symbols in a document
- workspaceSymbol: Search for symbols in workspace

Returns the LSP operation results.`

type LSPTool struct {
	BaseTool
	rootDir string
}

func NewLSPTool(rootDir string) Tool {
	return &LSPTool{
		BaseTool: BaseTool{
			id:          "lsp",
			description: lspDescription,
			parameters: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"operation": map[string]any{
						"type":        "string",
						"description": "LSP operation to perform",
						"enum":        []string{"goToDefinition", "findReferences", "hover", "documentSymbol", "workspaceSymbol"},
					},
					"file": map[string]any{
						"type":        "string",
						"description": "File path",
					},
					"line": map[string]any{
						"type":        "integer",
						"description": "Line number (1-based)",
					},
					"character": map[string]any{
						"type":        "integer",
						"description": "Character position (1-based)",
					},
					"query": map[string]any{
						"type":        "string",
						"description": "Search query for workspaceSymbol",
					},
				},
				"required": []string{"operation"},
			},
		},
		rootDir: rootDir,
	}
}

func (t *LSPTool) Execute(ctx context.Context, args map[string]any, toolCtx *Context) (*Result, error) {
	// LSP tool is a placeholder for now - requires LSP server installation
	return &Result{
		Title:  "LSP not available",
		Output: "LSP integration requires language servers to be installed. This will be implemented in Phase 6.",
		Metadata: map[string]any{
			"status": "placeholder",
		},
	}, nil
}

// LSP methods will be implemented when LSP package is integrated
