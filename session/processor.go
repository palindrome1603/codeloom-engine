package session

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"strings"
	"time"

	"codeloom-engine/agent"
	"codeloom-engine/provider"
	"codeloom-engine/storage"
	"codeloom-engine/tool"
)

// Processor handles the advanced AI processing loop
type Processor struct {
	db               *storage.Database
	provider         provider.Provider // Store provider for model lookup
	llm              *LLM
	tools            tool.Registry
	agentSvc         agent.Service // ← ADD: Agent service for temperature
	statusTracker    *StatusTracker
	retryConfig      RetryConfig
	overflowHandler  *OverflowHandler
	compactionSvc    *CompactionService
	summarySvc       *SummaryService
	revertSvc        *RevertService
	doomLoopDetector *DoomLoopDetector
	verifier         *VerifierService
}

// NewProcessor creates a new processor
func NewProcessor(
	db *storage.Database,
	prov provider.Provider,
	tools tool.Registry,
	agentSvc agent.Service, // ← ADD: Accept agent service
	workDir string,
) *Processor {
	llm := NewLLM(prov)

	return &Processor{
		db:               db,
		provider:         prov, // Store provider
		llm:              llm,
		tools:            tools,
		agentSvc:         agentSvc, // ← ADD: Store agent service
		statusTracker:    NewStatusTracker(),
		retryConfig:      DefaultRetryConfig(),
		overflowHandler:  NewOverflowHandler(OverflowStrategyCompact),
		compactionSvc:    NewCompactionService(prov),
		summarySvc:       NewSummaryService(prov),
		revertSvc:        NewRevertService(db),
		doomLoopDetector: NewDoomLoopDetector(),
		verifier:         NewVerifierService(db, workDir),
	}
}

// Process executes the AI processing loop with all advanced features
func (p *Processor) Process(ctx context.Context, input ProcessInput) error {
	// Set status to processing
	p.statusTracker.SetStatus(input.SessionID, StatusProcessing)
	p.statusTracker.SetStep(input.SessionID, "Loading history")

	// Load session and messages
	messages, err := p.loadMessages(ctx, input.SessionID)
	if err != nil {
		p.statusTracker.SetError(input.SessionID, err)
		return fmt.Errorf("failed to load messages: %w", err)
	}

	// Check for context overflow
	tokens := EstimateSessionTokens(messages)
	usage := TokenUsage{Input: tokens, Total: tokens}

	// Get the actual model details for sophisticated overflow detection
	providerModel := p.getProviderModel(input.Model)

	// Add extra buffer for tools (~3K) and completion (2K) = 5K total
	// This prevents "context_length_exceeded" errors
	usage.Total += 5000
	log.Printf("[PROCESSOR] Token usage check: %d total (includes 5K buffer for tools+completion)", usage.Total)

	if p.overflowHandler.ShouldTrigger(providerModel, usage) {
		log.Printf("[PROCESSOR] ⚠️  Triggering compaction (usage=%d exceeds limit)", usage.Total)
		p.statusTracker.SetStep(input.SessionID, "Compacting context")

		// Compact messages
		result, err := p.compactionSvc.Compact(ctx, CompactionInput{
			SessionID: input.SessionID,
			Messages:  messages,
			KeepLast:  10, // Keep last 10 messages
		})
		if err != nil {
			return fmt.Errorf("compaction failed: %w", err)
		}

		messages = result.CompactedMessages
		log.Printf("[PROCESSOR] ✅ Compaction complete, kept last 10 messages")
	}

	// Process with retry logic and multi-turn loop
	return Retry(ctx, p.retryConfig, func() error {
		return p.processWithLoop(ctx, input)
	})
}

// processWithLoop implements multi-turn conversation loop
// This feeds tool results back to LLM until conversation completes
func (p *Processor) processWithLoop(ctx context.Context, input ProcessInput) error {
	// Check if user is requesting a specific agent directly
	userMessage := ""
	messages, err := p.loadMessages(ctx, input.SessionID)
	if err == nil && len(messages) > 0 {
		// Get the last user message
		for i := len(messages) - 1; i >= 0; i-- {
			if messages[i].Role == "user" && len(messages[i].Parts) > 0 {
				// Get text from first part
				for _, part := range messages[i].Parts {
					if part.Type == PartTypeText {
						if textContent, ok := part.Content.(TextContent); ok {
							userMessage = textContent.Text
							break
						}
					}
				}
				if userMessage != "" {
					break
				}
			}
		}
	}

	// Detect direct agent requests (e.g., "run deployer", "call deployer")
	lowerMsg := strings.ToLower(userMessage)

	if strings.Contains(lowerMsg, "run deployer") || strings.Contains(lowerMsg, "call deployer") || strings.Contains(lowerMsg, "deployer only") {
		log.Printf("🎯 Direct agent call detected: DEPLOYER - Will only call deployer agent")
	} else if strings.Contains(lowerMsg, "run generator") || strings.Contains(lowerMsg, "call generator") {
		log.Printf("🎯 Direct agent call detected: GENERATOR - Will only call generator agent")
	} else if strings.Contains(lowerMsg, "run architect") || strings.Contains(lowerMsg, "call architect") {
		log.Printf("🎯 Direct agent call detected: ARCHITECT - Will only call architect agent")
	}

	const maxIterations = 5 // Limit to 5 iterations to prevent excessive retries

	for iteration := 0; iteration < maxIterations; iteration++ {
		log.Printf("")
		log.Printf("╔═══════════════════════════════════════════════════════════════╗")
		log.Printf("║ ITERATION %d/%d                                                 ║", iteration+1, maxIterations)
		log.Printf("╚═══════════════════════════════════════════════════════════════╝")
		p.statusTracker.SetStep(input.SessionID, fmt.Sprintf("Turn %d/%d", iteration+1, maxIterations))

		// Reload messages (includes tool results from previous iteration)
		messages, err := p.loadMessages(ctx, input.SessionID)
		if err != nil {
			return fmt.Errorf("failed to load messages: %w", err)
		}

		// Convert messages to provider format
		providerMsgs := p.toProviderMessages(messages)

		// Get tool schemas
		toolSchemas := p.getToolSchemas()

		// Get agent configuration to extract temperature
		agentInfo, err := p.agentSvc.Get(ctx, input.AgentName)
		if err != nil {
			// Default if agent not found
			agentInfo = &agent.AgentInfo{Temperature: nil}
		}

		// TESTING: Always force tool usage for build agent
		toolChoice := "required" // Always force tool calls
		log.Printf("[PROCESSOR] Forcing tool_choice=required (iteration=%d, messages=%d)", iteration, len(messages))

		// Create stream input
		streamInput := StreamInput{
			SessionID:   input.SessionID,
			Model:       input.Model,
			AgentName:   input.AgentName,
			Messages:    providerMsgs,
			Tools:       toolSchemas,
			Temperature: agentInfo.Temperature, // ← FIX: Use agent's temperature!
			ToolChoice:  toolChoice,            // Force tool usage on first turn
		}

		// Process one turn
		toolCallsExecuted, agentName, err := p.processStream(ctx, input.SessionID, streamInput)
		if err != nil {
			return err
		}

		// Log which agent was called (if any)
		if agentName != "" {
			log.Printf("╔═══════════════════════════════════════════════════════════════╗")
			log.Printf("║ ✅ AGENT COMPLETED: %-43s ║", strings.ToUpper(agentName))
			log.Printf("╚═══════════════════════════════════════════════════════════════╝")
			p.statusTracker.SetStep(input.SessionID, fmt.Sprintf("Agent '%s' completed", agentName))
		}

		// Exit loop if no tool calls were made (conversation complete)
		if !toolCallsExecuted {
			log.Printf("")
			log.Printf("╔═══════════════════════════════════════════════════════════════╗")
			log.Printf("║ ✅ WORKFLOW COMPLETE - NO MORE TOOL CALLS                     ║")
			log.Printf("╚═══════════════════════════════════════════════════════════════╝")
			p.statusTracker.SetStep(input.SessionID, "Workflow complete")
			break
		}

		// Continue loop - tool results will be fed back to LLM
		log.Printf("→ Feeding tool results back to LLM for next iteration...")
		p.statusTracker.SetStep(input.SessionID, "Feeding tool results back to LLM")
	}

	p.statusTracker.SetStatus(input.SessionID, StatusIdle)
	return nil
}

// processStream handles the streaming response
// Returns (toolCallsExecuted, agentName, error)
// agentName is non-empty if an agent tool was called (e.g., "architect", "generator", "deployer")
func (p *Processor) processStream(ctx context.Context, sessionID SessionID, input StreamInput) (bool, string, error) {
	p.statusTracker.SetStep(sessionID, "Requesting AI")

	// Create stream
	stream, err := p.llm.Stream(ctx, input)
	if err != nil {
		return false, "", fmt.Errorf("failed to create stream: %w", err)
	}
	defer stream.Close()

	// Create AI message
	aiMessageID := MakeMessageID(fmt.Sprintf("message_%d", time.Now().UnixNano()))
	if err := p.db.InsertMessage(storage.MessageRow{
		ID:          string(aiMessageID),
		SessionID:   string(sessionID),
		Role:        string(RoleAssistant),
		TimeCreated: storage.Now(),
		TimeUpdated: storage.Now(),
	}); err != nil {
		return false, "", fmt.Errorf("failed to create AI message: %w", err)
	}

	p.statusTracker.SetStep(sessionID, "Processing response")

	// Process stream chunks
	var textBuffer string
	toolCallCount := 0
	calledAgentName := "" // Track which agent was called (architect, generator, deployer)

	for {
		chunk, err := stream.Next()
		if err != nil {
			if provider.IsEOF(err) {
				log.Printf("[PROCESSOR] Stream ended, toolCallCount=%d", toolCallCount)
				break
			}
			return false, "", fmt.Errorf("stream error: %w", err)
		}

		log.Printf("[PROCESSOR] Received chunk type: %s", chunk.Type)

		switch chunk.Type {
		case provider.ChunkTypeText:
			textBuffer += chunk.Text

		case provider.ChunkTypeToolCall:
			// Save accumulated text
			if textBuffer != "" {
				p.savePart(sessionID, aiMessageID, PartTypeText, TextContent{Text: textBuffer})
				textBuffer = ""
			}

			toolCallCount++
			p.statusTracker.SetStep(sessionID, fmt.Sprintf("Executing tool: %s", chunk.ToolCall.Name))

			// Check for doom loop
			if p.doomLoopDetector.IsDoomed(chunk.ToolCall) {
				return false, "", fmt.Errorf("doom loop detected: tool %s called repeatedly with same arguments", chunk.ToolCall.Name)
			}

			// Check if this is an agent tool call and track which agent
			if chunk.ToolCall.Name == "agent" {
				if agentName, ok := chunk.ToolCall.Arguments["agent"].(string); ok {
					log.Printf("╔═══════════════════════════════════════════════════════════════╗")
					log.Printf("║ CALLING AGENT: %-47s ║", strings.ToUpper(agentName))
					log.Printf("╚═══════════════════════════════════════════════════════════════╝")
					calledAgentName = agentName // Track it (architect, generator, or deployer)
				}
			}

			log.Printf("[PROCESSOR] Tool call received: %s (ID: %s)", chunk.ToolCall.Name, chunk.ToolCall.ID)

			// Save tool call part
			p.savePart(sessionID, aiMessageID, PartTypeToolCall, ToolCallContent{
				CallID:    chunk.ToolCall.ID,
				ToolName:  chunk.ToolCall.Name,
				Arguments: chunk.ToolCall.Arguments,
			})

			log.Printf("[PROCESSOR] Executing tool: %s", chunk.ToolCall.Name)
			// Execute tool
			result, err := p.executeTool(ctx, chunk.ToolCall, sessionID, aiMessageID)
			log.Printf("[PROCESSOR] Tool %s complete (error: %v, result length: %d)", chunk.ToolCall.Name, err, len(result))

			// Save tool result (will be fed back to LLM in next iteration)
			if err != nil {
				p.savePart(sessionID, aiMessageID, PartTypeToolResult, ToolResultContent{
					CallID:  chunk.ToolCall.ID,
					Content: fmt.Sprintf("Error: %v", err),
					IsError: true,
				})
			} else {
				p.savePart(sessionID, aiMessageID, PartTypeToolResult, ToolResultContent{
					CallID:  chunk.ToolCall.ID,
					Content: result,
					IsError: false,
				})

				// Run verification after edit operations (P0.3: Self-healing)
				if chunk.ToolCall.Name == "edit" {
					p.statusTracker.SetStep(sessionID, "Verifying code compilation")
					errors, verifyErr := p.verifier.VerifyGoCode(ctx)
					if verifyErr == nil && len(errors) > 0 {
						// Feed compilation errors back to LLM for self-healing
						if feedErr := p.verifier.FeedErrorsToLLM(ctx, sessionID, errors); feedErr != nil {
							// Log but don't fail - we'll continue anyway
							fmt.Printf("Warning: failed to feed errors to LLM: %v\n", feedErr)
						}
					}
				}
			}
		}
	}

	// Save final text
	if textBuffer != "" {
		p.savePart(sessionID, aiMessageID, PartTypeText, TextContent{Text: textBuffer})
	}

	// Return whether any tool calls were executed and which agent was called
	return toolCallCount > 0, calledAgentName, nil
}

// loadMessages loads messages for a session
func (p *Processor) loadMessages(ctx context.Context, sessionID SessionID) ([]Message, error) {
	messageRows, err := p.db.GetMessages(string(sessionID))
	if err != nil {
		return nil, err
	}

	messages := make([]Message, 0, len(messageRows))
	for _, msgRow := range messageRows {
		partRows, err := p.db.GetParts(msgRow.ID)
		if err != nil {
			return nil, err
		}

		parts := make([]Part, 0, len(partRows))
		for _, partRow := range partRows {
			part, err := p.parsePart(partRow)
			if err != nil {
				continue
			}
			parts = append(parts, *part)
		}

		messages = append(messages, Message{
			ID:        MessageID(msgRow.ID),
			SessionID: SessionID(msgRow.SessionID),
			Role:      MessageRole(msgRow.Role),
			Parts:     parts,
			Time: MessageTime{
				Created: msgRow.TimeCreated,
				Updated: msgRow.TimeUpdated,
			},
		})
	}

	return messages, nil
}

// parsePart parses a storage part row into a Part
func (p *Processor) parsePart(row storage.PartRow) (*Part, error) {
	part := &Part{
		ID:        PartID(row.ID),
		SessionID: SessionID(row.SessionID),
		MessageID: MessageID(row.MessageID),
		Type:      PartType(row.Type),
		Time: PartTime{
			Created: row.TimeCreated,
		},
	}

	// Parse content based on type
	switch PartType(row.Type) {
	case PartTypeText:
		var content TextContent
		if err := json.Unmarshal([]byte(row.Content), &content); err != nil {
			return nil, err
		}
		part.Content = content

	case PartTypeToolCall:
		var content ToolCallContent
		if err := json.Unmarshal([]byte(row.Content), &content); err != nil {
			return nil, err
		}
		part.Content = content

	case PartTypeToolResult:
		var content ToolResultContent
		if err := json.Unmarshal([]byte(row.Content), &content); err != nil {
			return nil, err
		}
		part.Content = content

	default:
		part.Content = row.Content
	}

	return part, nil
}

// toProviderMessages converts session messages to provider messages
// This now includes tool calls and tool results for proper multi-turn conversation
func (p *Processor) toProviderMessages(messages []Message) []provider.Message {
	provMsgs := make([]provider.Message, 0, len(messages))

	for _, msg := range messages {
		// Separate tool results for "tool" role messages
		var toolResults []ToolResultContent
		var regularParts []provider.MessagePart

		// First pass: collect all parts
		for _, part := range msg.Parts {
			switch part.Type {
			case PartTypeText:
				if content, ok := part.Content.(TextContent); ok {
					regularParts = append(regularParts, provider.MessagePart{
						Type: "text",
						Text: content.Text,
					})
				}

			case PartTypeToolCall:
				if content, ok := part.Content.(ToolCallContent); ok {
					// Tool calls become part of assistant message
					regularParts = append(regularParts, provider.MessagePart{
						Type: "tool_call",
						Tool: &provider.ToolCall{
							ID:        content.CallID,
							Name:      content.ToolName,
							Arguments: content.Arguments,
						},
					})
				}

			case PartTypeToolResult:
				if content, ok := part.Content.(ToolResultContent); ok {
					toolResults = append(toolResults, content)
				}
			}
		}

		// Add regular message if it has parts
		if len(regularParts) > 0 {
			provMsgs = append(provMsgs, provider.Message{
				Role:    string(msg.Role),
				Content: regularParts,
			})
		}

		// Add tool results as separate "tool" role messages
		for _, result := range toolResults {
			resultText := result.Content
			if str, ok := resultText.(string); ok {
				provMsgs = append(provMsgs, provider.Message{
					Role: "tool",
					Content: []provider.MessagePart{
						{
							Type: "text",
							Text: str,
							Tool: &provider.ToolCall{
								ID: result.CallID,
							},
						},
					},
				})
			}
		}
	}

	return provMsgs
}

// getToolSchemas gets tool schemas for the AI
func (p *Processor) getToolSchemas() []provider.ToolSchema {
	tools := p.tools.List()
	schemas := make([]provider.ToolSchema, 0, len(tools))

	for _, toolID := range tools {
		t, err := p.tools.Get(toolID)
		if err != nil {
			continue
		}

		schemas = append(schemas, provider.ToolSchema{
			Name:        t.ID(),
			Description: t.Description(),
			Parameters:  t.Parameters(),
		})
	}

	return schemas
}

// executeTool executes a tool call
func (p *Processor) executeTool(ctx context.Context, call *provider.ToolCall, sessionID SessionID, messageID MessageID) (string, error) {
	t, err := p.tools.Get(call.Name)
	if err != nil {
		return "", fmt.Errorf("tool not found: %s", call.Name)
	}

	toolCtx := tool.NewContext(string(sessionID), string(messageID), call.ID)
	toolCtx.Ask = func(permission, pattern string) error {
		// TODO: Implement permission checking
		return nil
	}

	result, err := t.Execute(ctx, call.Arguments, toolCtx)
	if err != nil {
		return "", err
	}

	return result.Output, nil
}

// getProviderModel looks up the provider.Model for a given model ID
func (p *Processor) getProviderModel(modelID string) provider.Model {
	models := p.provider.Models()
	for _, m := range models {
		if m.ID == modelID {
			return m
		}
	}

	// Fallback: create a model with legacy limits
	contextSize := GetModelLimit(modelID)
	return provider.Model{
		ID:            modelID,
		Name:          modelID,
		Provider:      "unknown",
		ContextSize:   contextSize,
		InputLimit:    nil,
		MaxTokens:     4096,
		SupportsTools: true,
	}
}

// savePart saves a part to the database
func (p *Processor) savePart(sessionID SessionID, messageID MessageID, partType PartType, content any) error {
	partID := MakePartID(fmt.Sprintf("part_%d", time.Now().UnixNano()))

	contentJSON, err := json.Marshal(content)
	if err != nil {
		return fmt.Errorf("failed to marshal content: %w", err)
	}

	return p.db.InsertPart(storage.PartRow{
		ID:          string(partID),
		SessionID:   string(sessionID),
		MessageID:   string(messageID),
		Type:        string(partType),
		Content:     string(contentJSON),
		TimeCreated: storage.Now(),
	})
}
