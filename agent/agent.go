package agent

import (
	"context"
	_ "embed"
	"fmt"
	"sort"

	"codeloom-engine/permission"
)

//go:embed prompts/build.txt
var promptBuild string

//go:embed prompts/explore.txt
var promptExplore string

//go:embed prompts/compaction.txt
var promptCompaction string

//go:embed prompts/title.txt
var promptTitle string

//go:embed prompts/summary.txt
var promptSummary string

//go:embed prompts/architect.txt
var promptArchitect string

//go:embed prompts/generator.txt
var promptGenerator string

//go:embed prompts/deployer.txt
var promptDeployer string

// AgentMode defines how an agent can be used
type AgentMode string

const (
	ModePrimary  AgentMode = "primary"  // User-facing agents
	ModeSubagent AgentMode = "subagent" // Called by other agents
	ModeAll      AgentMode = "all"      // Both primary and subagent
)

// ModelConfig specifies which AI model to use
type ModelConfig struct {
	ID       string
	Provider string
}

// AgentInfo represents an agent's complete configuration
type AgentInfo struct {
	Name        string
	Description string
	Mode        AgentMode
	Native      bool // Built-in vs user-defined
	Hidden      bool // Hide from UI
	TopP        *float64
	Temperature *float64
	Color       string
	Permission  permission.Ruleset
	Model       *ModelConfig
	Variant     string
	Prompt      string
	Options     map[string]any
	Steps       *int // Max reasoning steps
}

// Service defines the agent service interface
type Service interface {
	// Get retrieves an agent configuration by name
	Get(ctx context.Context, name string) (*AgentInfo, error)

	// List returns all available agents
	List(ctx context.Context) ([]*AgentInfo, error)

	// DefaultAgent returns the name of the default agent
	DefaultAgent(ctx context.Context) (string, error)

	// Generate creates a new agent config from a description using AI
	Generate(ctx context.Context, req GenerateRequest) (*GenerateResponse, error)
}

// Registry is an alias for Service for backward compatibility
type Registry = Service

// Agent is an alias for AgentInfo for convenience
type Agent = AgentInfo

// GenerateRequest is the input for generating a new agent
type GenerateRequest struct {
	Description string
	Model       *ModelConfig
}

// GenerateResponse contains the generated agent configuration
type GenerateResponse struct {
	Identifier   string
	WhenToUse    string
	SystemPrompt string
}

// service implements the Service interface
type service struct {
	agents       map[string]*AgentInfo
	defaultAgent string
	// Dependencies would be injected here:
	// config     config.Service
	// provider   provider.Service
	// auth       auth.Service
	// skill      skill.Service
}

// NewService creates a new agent service
func NewService() Service {
	s := &service{
		agents:       make(map[string]*AgentInfo),
		defaultAgent: "build",
	}
	s.loadBuiltinAgents()
	return s
}

// loadBuiltinAgents initializes the built-in agents
func (s *service) loadBuiltinAgents() {
	// Default permissions - base security rules
	defaults := permission.Ruleset{
		{Permission: "*", Pattern: "*", Action: permission.ActionAllow},
		{Permission: "doom_loop", Pattern: "*", Action: permission.ActionAsk},
		{Permission: "external_directory", Pattern: "*", Action: permission.ActionAsk},
		{Permission: "question", Pattern: "*", Action: permission.ActionDeny},
		{Permission: "plan_enter", Pattern: "*", Action: permission.ActionDeny},
		{Permission: "plan_exit", Pattern: "*", Action: permission.ActionDeny},
		{Permission: "read", Pattern: "*", Action: permission.ActionAllow},
		{Permission: "read", Pattern: "*.env", Action: permission.ActionAsk},
		{Permission: "read", Pattern: "*.env.*", Action: permission.ActionAsk},
		{Permission: "read", Pattern: "*.env.example", Action: permission.ActionAllow},
	}

	// User permissions would be loaded from config here
	// For now, we use empty user permissions
	user := permission.Ruleset{}

	// Build agent - default primary agent
	s.agents["build"] = &AgentInfo{
		Name:        "build",
		Description: "Orchestration agent that calls architect, generator, and deployer subagents.",
		Mode:        ModePrimary,
		Native:      true,
		Prompt:      promptBuild,
		Permission: permission.Merge(
			defaults,
			permission.Ruleset{
				// TESTING: Build agent only has agent tool (to force calling architect)
				{Permission: "agent", Pattern: "*", Action: permission.ActionAllow}, // Can call subagents
				// Deny everything else to force tool usage
				{Permission: "read", Pattern: "*", Action: permission.ActionDeny},
				{Permission: "write", Pattern: "*", Action: permission.ActionDeny},
				{Permission: "edit", Pattern: "*", Action: permission.ActionDeny},
				{Permission: "bash", Pattern: "*", Action: permission.ActionDeny},
				{Permission: "grep", Pattern: "*", Action: permission.ActionDeny},
				{Permission: "glob", Pattern: "*", Action: permission.ActionDeny},
			},
			user,
		),
		Options: make(map[string]any),
	}

	// Plan agent - planning mode, no edits
	s.agents["plan"] = &AgentInfo{
		Name:        "plan",
		Description: "Plan mode. Disallows all edit tools.",
		Mode:        ModePrimary,
		Native:      true,
		Permission: permission.Merge(
			defaults,
			permission.Ruleset{
				{Permission: "question", Pattern: "*", Action: permission.ActionAllow},
				{Permission: "plan_exit", Pattern: "*", Action: permission.ActionAllow},
				{Permission: "edit", Pattern: "*", Action: permission.ActionDeny},
				{Permission: "edit", Pattern: ".opencode/plans/*.md", Action: permission.ActionAllow},
			},
			user,
		),
		Options: make(map[string]any),
	}

	// General agent - subagent for research and multi-step tasks
	s.agents["general"] = &AgentInfo{
		Name:        "general",
		Description: "General-purpose agent for researching complex questions and executing multi-step tasks. Use this agent to execute multiple units of work in parallel.",
		Mode:        ModeSubagent,
		Native:      true,
		Permission: permission.Merge(
			defaults,
			permission.Ruleset{
				{Permission: "todowrite", Pattern: "*", Action: permission.ActionDeny},
			},
			user,
		),
		Options: make(map[string]any),
	}

	// Explore agent - fast codebase exploration
	s.agents["explore"] = &AgentInfo{
		Name:        "explore",
		Description: "Fast agent specialized for exploring codebases. Use this when you need to quickly find files by patterns (eg. \"src/components/**/*.tsx\"), search code for keywords (eg. \"API endpoints\"), or answer questions about the codebase (eg. \"how do API endpoints work?\"). When calling this agent, specify the desired thoroughness level: \"quick\" for basic searches, \"medium\" for moderate exploration, or \"very thorough\" for comprehensive analysis across multiple locations and naming conventions.",
		Mode:        ModeSubagent,
		Native:      true,
		Prompt:      promptExplore,
		Permission: permission.Merge(
			defaults,
			permission.Ruleset{
				{Permission: "*", Pattern: "*", Action: permission.ActionDeny},
				{Permission: "grep", Pattern: "*", Action: permission.ActionAllow},
				{Permission: "glob", Pattern: "*", Action: permission.ActionAllow},
				{Permission: "list", Pattern: "*", Action: permission.ActionAllow},
				{Permission: "bash", Pattern: "*", Action: permission.ActionAllow},
				{Permission: "webfetch", Pattern: "*", Action: permission.ActionAllow},
				{Permission: "websearch", Pattern: "*", Action: permission.ActionAllow},
				{Permission: "codesearch", Pattern: "*", Action: permission.ActionAllow},
				{Permission: "read", Pattern: "*", Action: permission.ActionAllow},
			},
			user,
		),
		Options: make(map[string]any),
	}

	// Compaction agent - internal context compression
	s.agents["compaction"] = &AgentInfo{
		Name:   "compaction",
		Mode:   ModePrimary,
		Native: true,
		Hidden: true,
		Prompt: promptCompaction,
		Permission: permission.Merge(
			defaults,
			permission.Ruleset{
				{Permission: "*", Pattern: "*", Action: permission.ActionDeny},
			},
			user,
		),
		Options: make(map[string]any),
	}

	// Title agent - generate session titles
	temp05 := 0.5
	s.agents["title"] = &AgentInfo{
		Name:        "title",
		Mode:        ModePrimary,
		Native:      true,
		Hidden:      true,
		Temperature: &temp05,
		Prompt:      promptTitle,
		Permission: permission.Merge(
			defaults,
			permission.Ruleset{
				{Permission: "*", Pattern: "*", Action: permission.ActionDeny},
			},
			user,
		),
		Options: make(map[string]any),
	}

	// Summary agent - generate session summaries
	s.agents["summary"] = &AgentInfo{
		Name:   "summary",
		Mode:   ModePrimary,
		Native: true,
		Hidden: true,
		Prompt: promptSummary,
		Permission: permission.Merge(
			defaults,
			permission.Ruleset{
				{Permission: "*", Pattern: "*", Action: permission.ActionDeny},
			},
			user,
		),
		Options: make(map[string]any),
	}

	// Architect agent - application architecture and design
	temp03 := 0.3 // More focused and deterministic for architecture
	s.agents["architect"] = &AgentInfo{
		Name:        "architect",
		Description: "Application architecture and planning specialist. Designs complete system architecture, chooses tech stack, and creates detailed implementation plans before code generation.",
		Mode:        ModeSubagent,
		Native:      true,
		Temperature: &temp03,
		Prompt:      promptArchitect,
		Permission: permission.Merge(
			defaults,
			permission.Ruleset{
				{Permission: "write", Pattern: "ARCHITECTURE.md", Action: permission.ActionAllow}, // Can write architecture file
				{Permission: "write", Pattern: "*", Action: permission.ActionDeny},                // Cannot write other files
				{Permission: "bash", Pattern: "*", Action: permission.ActionDeny},                 // Cannot run commands
				{Permission: "read", Pattern: "*", Action: permission.ActionAllow},                // Can read to understand existing code
				{Permission: "glob", Pattern: "*", Action: permission.ActionAllow},                // Can search files
				{Permission: "grep", Pattern: "*", Action: permission.ActionAllow},                // Can search content
			},
			user,
		),
		Options: make(map[string]any),
	}

	// Generator agent - specialized code generation
	temp02 := 0.2 // Very focused for consistent code generation
	s.agents["generator"] = &AgentInfo{
		Name:        "generator",
		Description: "Expert code generator. Creates complete, production-ready code files in parallel based on architecture plans. Generates all files in a single pass.",
		Mode:        ModeSubagent,
		Native:      true,
		Temperature: &temp02,
		Prompt:      promptGenerator,
		Permission: permission.Merge(
			defaults,
			permission.Ruleset{
				{Permission: "write", Pattern: "*", Action: permission.ActionAllow},              // Primary function: write files
				{Permission: "read", Pattern: "ARCHITECTURE.md", Action: permission.ActionAllow}, // Must read architecture file
				{Permission: "read", Pattern: "*", Action: permission.ActionDeny},                // Cannot read other files
				{Permission: "bash", Pattern: "*", Action: permission.ActionDeny},                // Cannot run commands
				{Permission: "glob", Pattern: "*", Action: permission.ActionDeny},                // Cannot search
				{Permission: "grep", Pattern: "*", Action: permission.ActionDeny},                // Cannot search
			},
			user,
		),
		Options: make(map[string]any),
	}

	// Deployer agent - application deployment and runtime
	s.agents["deployer"] = &AgentInfo{
		Name:        "deployer",
		Description: "DevOps specialist for application deployment. Installs dependencies, initializes databases, starts servers with background processes, and verifies the application is running.",
		Mode:        ModeSubagent,
		Native:      true,
		Prompt:      promptDeployer,
		Permission: permission.Merge(
			defaults,
			permission.Ruleset{
				{Permission: "bash", Pattern: "*", Action: permission.ActionAllow}, // Primary function: run commands
				{Permission: "read", Pattern: "*", Action: permission.ActionAllow}, // Can read to detect project type
				{Permission: "write", Pattern: "*", Action: permission.ActionDeny}, // Cannot write files
				{Permission: "glob", Pattern: "*", Action: permission.ActionAllow}, // Can search for config files
				{Permission: "grep", Pattern: "*", Action: permission.ActionAllow}, // Can search for ports/config
			},
			user,
		),
		Options: make(map[string]any),
	}
}

// Get retrieves an agent by name
func (s *service) Get(ctx context.Context, name string) (*AgentInfo, error) {
	agent, ok := s.agents[name]
	if !ok {
		return nil, fmt.Errorf("agent %q not found", name)
	}
	return agent, nil
}

// List returns all agents sorted by default agent first, then alphabetically
func (s *service) List(ctx context.Context) ([]*AgentInfo, error) {
	agents := make([]*AgentInfo, 0, len(s.agents))
	for _, agent := range s.agents {
		agents = append(agents, agent)
	}

	// Sort: default agent first, then alphabetically
	sort.Slice(agents, func(i, j int) bool {
		// Default agent comes first
		if agents[i].Name == s.defaultAgent {
			return true
		}
		if agents[j].Name == s.defaultAgent {
			return false
		}
		// Otherwise sort alphabetically
		return agents[i].Name < agents[j].Name
	})

	return agents, nil
}

// DefaultAgent returns the default agent name
func (s *service) DefaultAgent(ctx context.Context) (string, error) {
	agent, ok := s.agents[s.defaultAgent]
	if !ok {
		return "", fmt.Errorf("default agent %q not found", s.defaultAgent)
	}

	// Validate default agent is not a subagent or hidden
	if agent.Mode == ModeSubagent {
		return "", fmt.Errorf("default agent %q is a subagent", s.defaultAgent)
	}
	if agent.Hidden {
		return "", fmt.Errorf("default agent %q is hidden", s.defaultAgent)
	}

	return s.defaultAgent, nil
}

// Generate creates a new agent using AI
func (s *service) Generate(ctx context.Context, req GenerateRequest) (*GenerateResponse, error) {
	// TODO: Call LLM to generate agent config based on description
	// This would involve:
	// 1. Getting list of existing agents to avoid conflicts
	// 2. Building a prompt with the user's description
	// 3. Calling the AI model to generate identifier, whenToUse, and systemPrompt
	// 4. Returning the generated configuration
	return nil, fmt.Errorf("not implemented")
}
