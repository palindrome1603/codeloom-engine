package tool

import (
	"context"
	"fmt"
)

const agentDescription = `Call a specialized subagent to handle specific tasks.

Available subagents:
- architect: Design application architecture, choose tech stack, plan file structure
- generator: Generate complete production-ready code files in parallel
- deployer: Install dependencies, initialize databases, start servers
- explore: Search and navigate codebases quickly
- general: Handle multi-step tasks or parallel operations

Parameters:
- agent: Name of the subagent to call (required)
- prompt: The task/question to send to the subagent (required)

Returns the subagent's response.

Example:
{
  "agent": "architect",
  "prompt": "Design a TODO app with Go backend and React frontend"
}
`

type AgentTool struct {
	BaseTool
	callAgent func(ctx context.Context, agentName string, prompt string, sessionID string) (string, error)
}

func NewAgentTool() *AgentTool {
	return &AgentTool{
		BaseTool: BaseTool{
			id:          "agent",
			description: agentDescription,
		},
	}
}

func (t *AgentTool) ID() string {
	return "agent"
}

func (t *AgentTool) Description() string {
	return agentDescription
}

func (t *AgentTool) Parameters() map[string]any {
	return map[string]any{
		"type": "object",
		"properties": map[string]any{
			"agent": map[string]any{
				"type": "string",
				"description": "Name of the subagent to call",
				"enum": []string{
					"architect",
					"generator",
					"deployer",
					"explore",
					"general",
				},
			},
			"prompt": map[string]any{
				"type":        "string",
				"description": "The task or question to send to the subagent",
			},
		},
		"required": []string{"agent", "prompt"},
	}
}

func (t *AgentTool) Execute(ctx context.Context, args map[string]any, toolCtx *Context) (*Result, error) {
	// Extract arguments
	agentName, ok := args["agent"].(string)
	if !ok {
		return nil, fmt.Errorf("agent name is required")
	}

	prompt, ok := args["prompt"].(string)
	if !ok {
		return nil, fmt.Errorf("prompt is required")
	}

	// Validate agent name
	validAgents := map[string]bool{
		"architect": true,
		"generator": true,
		"deployer":  true,
		"explore":   true,
		"general":   true,
	}
	if !validAgents[agentName] {
		return nil, fmt.Errorf("invalid agent: %s", agentName)
	}

	// Check if callback is set
	if t.callAgent == nil {
		return nil, fmt.Errorf("agent calling not configured - contact administrator")
	}

	// Call the subagent
	response, err := t.callAgent(ctx, agentName, prompt, toolCtx.SessionID)
	if err != nil {
		return nil, fmt.Errorf("subagent %s failed: %w", agentName, err)
	}

	return &Result{
		Title:  fmt.Sprintf("agent: %s", agentName),
		Output: response,
		Metadata: map[string]any{
			"agent":  agentName,
			"prompt": prompt,
		},
	}, nil
}

// SetAgentCaller injects the agent calling function
func (t *AgentTool) SetAgentCaller(fn func(ctx context.Context, agentName string, prompt string, sessionID string) (string, error)) {
	t.callAgent = fn
}
