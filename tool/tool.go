package tool

import (
	"context"
	_ "embed"
)

// Tool represents an action the AI can perform
type Tool interface {
	// ID returns the unique tool identifier
	ID() string

	// Description returns what the tool does (shown to AI)
	Description() string

	// Parameters returns the JSON schema for tool parameters
	Parameters() map[string]any

	// Execute runs the tool with given arguments
	Execute(ctx context.Context, args map[string]any, toolCtx *Context) (*Result, error)
}

// Context provides execution context for tools
type Context struct {
	SessionID string
	MessageID string
	Agent     string
	CallID    string
	Extra     map[string]any

	// Ask requests permission to perform an action
	Ask func(permission, pattern string) error

	// SetMetadata sets metadata for the tool execution
	SetMetadata func(title string, metadata map[string]any)
}

// NewContext creates a new tool execution context
func NewContext(sessionID, messageID, callID string) *Context {
	return &Context{
		SessionID: sessionID,
		MessageID: messageID,
		CallID:    callID,
		Extra:     make(map[string]any),
	}
}

// Result is the output of a tool execution
type Result struct {
	Title       string
	Output      string
	Metadata    map[string]any
	Attachments []Attachment
}

// Attachment represents a file attachment (image, PDF, etc.)
type Attachment struct {
	Type     string // "file", "image"
	MimeType string
	URL      string
	Data     []byte
}

// Registry manages available tools
type Registry interface {
	// Register adds a tool to the registry
	Register(tool Tool) error

	// Get retrieves a tool by ID
	Get(id string) (Tool, error)

	// List returns all registered tool IDs
	List() []string

	// Tools returns tools available for an agent
	Tools(agentName string) ([]Tool, error)
}

// registry implements Registry
type registry struct {
	tools map[string]Tool
}

// NewRegistry creates a new tool registry
func NewRegistry() Registry {
	r := &registry{
		tools: make(map[string]Tool),
	}

	// Register built-in tools
	r.registerBuiltins()

	return r
}

// Register adds a tool
func (r *registry) Register(tool Tool) error {
	r.tools[tool.ID()] = tool
	return nil
}

// Get retrieves a tool by ID
func (r *registry) Get(id string) (Tool, error) {
	tool, ok := r.tools[id]
	if !ok {
		return nil, &ToolNotFoundError{ID: id}
	}
	return tool, nil
}

// List returns all tool IDs
func (r *registry) List() []string {
	ids := make([]string, 0, len(r.tools))
	for id := range r.tools {
		ids = append(ids, id)
	}
	return ids
}

// Tools returns tools for an agent
func (r *registry) Tools(agentName string) ([]Tool, error) {
	// TODO: Filter based on agent permissions
	tools := make([]Tool, 0, len(r.tools))
	for _, tool := range r.tools {
		tools = append(tools, tool)
	}
	return tools, nil
}

// registerBuiltins registers built-in tools
func (r *registry) registerBuiltins() {
	r.Register(NewReadTool())
	r.Register(NewGrepTool())
	r.Register(NewGlobTool())
	r.Register(NewEditTool())
	r.Register(NewBashTool())
	r.Register(NewWriteTool())
	r.Register(NewPatchTool())
	r.Register(NewMultiEditTool())
	r.Register(NewWebSearchTool())
	r.Register(NewWebFetchTool())
	r.Register(NewCodeSearchTool())
	r.Register(NewTaskTool())
	r.Register(NewLSPTool("."))
	r.Register(NewSkillTool("./skills"))
	r.Register(NewTodoTool())
	r.Register(NewAgentTool())
}

// ToolNotFoundError is returned when a tool is not found
type ToolNotFoundError struct {
	ID string
}

func (e *ToolNotFoundError) Error() string {
	return "tool not found: " + e.ID
}

// BaseTool provides common tool functionality
type BaseTool struct {
	id          string
	description string
	parameters  map[string]any
	execute     func(ctx context.Context, args map[string]any, toolCtx *Context) (*Result, error)
}

// ID returns the tool ID
func (t *BaseTool) ID() string {
	return t.id
}

// Description returns the tool description
func (t *BaseTool) Description() string {
	return t.description
}

// Parameters returns the parameter schema
func (t *BaseTool) Parameters() map[string]any {
	return t.parameters
}

// Execute runs the tool
func (t *BaseTool) Execute(ctx context.Context, args map[string]any, toolCtx *Context) (*Result, error) {
	return t.execute(ctx, args, toolCtx)
}
