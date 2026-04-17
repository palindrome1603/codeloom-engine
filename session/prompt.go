package session

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log"
	"strings"

	"codeloom-engine/agent"
	"codeloom-engine/provider"
	"codeloom-engine/storage"
	"codeloom-engine/tool"
)

// PromptService handles system prompt construction and message processing
type PromptService struct {
	db            *storage.Database
	provider      provider.Provider
	tools         tool.Registry
	agents        agent.Registry
	processor     *Processor
	compaction    *CompactionService
	summary       *SummaryService
	statusTracker *StatusTracker
}

// NewPromptService creates a new prompt service
func NewPromptService(
	db *storage.Database,
	prov provider.Provider,
	tools tool.Registry,
	agents agent.Service, // Changed from Registry to Service
	workDir string,
) *PromptService {
	return &PromptService{
		db:            db,
		provider:      prov,
		tools:         tools,
		agents:        agents,
		processor:     NewProcessor(db, prov, tools, agents, workDir), // ← FIX: Pass agents
		compaction:    NewCompactionService(prov),
		summary:       NewSummaryService(prov),
		statusTracker: NewStatusTracker(),
	}
}

// PromptInput contains parameters for prompting
type PromptInput struct {
	SessionID SessionID
	MessageID *MessageID
	Agent     string
	Model     *ModelRef
	Parts     []PartInput
	Tools     map[string]bool
	Format    *FormatSpec
	System    *string
	Variant   *string
	NoReply   bool
}

// ModelRef references a specific model
type ModelRef struct {
	ProviderID string
	ModelID    string
}

// PartInput represents user message parts
type PartInput struct {
	Type string // "text", "file", "agent", "subtask"
	Text string
	// File-specific fields
	Filename string
	URL      string
	Mime     string
	// Subtask-specific fields
	Agent       string
	Prompt      string
	Description string
	Command     bool
	Model       *ModelRef
}

// FormatSpec specifies output format
type FormatSpec struct {
	Type   string                 // "text" or "json_schema"
	Schema map[string]interface{} // For json_schema type
}

// CallSubagent calls a subagent and returns its response
func (ps *PromptService) CallSubagent(ctx context.Context, agentName string, prompt string, sessionID SessionID) (string, error) {
	log.Printf("[SUBAGENT] Calling %s with prompt: %s", agentName, prompt)

	// Create a prompt input for the subagent
	input := PromptInput{
		SessionID: sessionID,
		Agent:     agentName,
		Parts: []PartInput{
			{
				Type: "text",
				Text: prompt,
			},
		},
	}

	// Call the subagent
	msg, err := ps.Prompt(ctx, input)
	if err != nil {
		return "", fmt.Errorf("subagent %s failed: %w", agentName, err)
	}

	// Extract text response from the message
	var response strings.Builder
	for _, part := range msg.Parts {
		if part.Type == PartTypeText {
			if textContent, ok := part.Content.(TextContent); ok {
				response.WriteString(textContent.Text)
			}
		}
	}

	result := response.String()
	log.Printf("[SUBAGENT] %s returned %d chars", agentName, len(result))

	return result, nil
}

// Prompt processes a user message and starts the AI loop
func (ps *PromptService) Prompt(ctx context.Context, input PromptInput) (*Message, error) {
	// 1. Get agent
	agentName := input.Agent
	if agentName == "" {
		agentName = "build" // Default agent
	}

	ag, err := ps.agents.Get(ctx, agentName)
	if err != nil {
		return nil, fmt.Errorf("agent not found: %s", agentName)
	}

	// 2. Determine model
	model := input.Model
	if model == nil && ag.Model != nil {
		model = &ModelRef{
			ProviderID: ag.Model.Provider,
			ModelID:    ag.Model.ID,
		}
	}
	if model == nil {
		// Use default model
		models := ps.provider.Models()
		if len(models) > 0 {
			model = &ModelRef{
				ProviderID: models[0].Provider,
				ModelID:    models[0].ID,
			}
		}
	}

	// 3. Create user message
	userMsg, err := ps.createUserMessage(ctx, input, ag, model)
	if err != nil {
		return nil, fmt.Errorf("failed to create user message: %w", err)
	}

	// 4. Handle subtasks if any
	subtasks := ps.extractSubtasks(input.Parts)
	if len(subtasks) > 0 {
		for _, subtask := range subtasks {
			if err := ps.handleSubtask(ctx, subtask, input.SessionID, userMsg.ID); err != nil {
				return nil, fmt.Errorf("subtask failed: %w", err)
			}
		}
	}

	// 5. If noReply, just return the user message
	if input.NoReply {
		return userMsg, nil
	}

	// 6. Start the processing loop
	return ps.runLoop(ctx, input.SessionID, agentName, model)
}

// createUserMessage creates and saves a user message
func (ps *PromptService) createUserMessage(ctx context.Context, input PromptInput, ag *agent.Agent, model *ModelRef) (*Message, error) {
	messageID := input.MessageID
	if messageID == nil {
		id := MakeMessageID("message_" + generateID())
		messageID = &id
	}

	// Save message
	msgRow := storage.MessageRow{
		ID:          string(*messageID),
		SessionID:   string(input.SessionID),
		Role:        string(RoleUser),
		TimeCreated: storage.Now(),
		TimeUpdated: storage.Now(),
	}
	if err := ps.db.InsertMessage(msgRow); err != nil {
		return nil, err
	}

	// Save parts
	parts := make([]Part, 0, len(input.Parts))
	for _, partInput := range input.Parts {
		part, err := ps.createPart(ctx, *messageID, input.SessionID, partInput)
		if err != nil {
			return nil, err
		}
		parts = append(parts, *part)
	}

	return &Message{
		ID:        *messageID,
		SessionID: input.SessionID,
		Role:      RoleUser,
		Parts:     parts,
	}, nil
}

// createPart creates a message part from input
func (ps *PromptService) createPart(ctx context.Context, messageID MessageID, sessionID SessionID, input PartInput) (*Part, error) {
	partID := MakePartID("part_" + generateID())

	var content interface{}
	var partType PartType

	switch input.Type {
	case "text":
		partType = PartTypeText
		content = TextContent{Text: input.Text}

	case "file":
		// Handle file attachments
		return ps.handleFileAttachment(ctx, partID, messageID, sessionID, input)

	case "agent":
		// Agent part (not implemented yet)
		partType = PartTypeText
		content = TextContent{Text: "[Agent part not implemented]"}

	case "subtask":
		// Subtask part (handled separately)
		partType = PartTypeText
		content = TextContent{Text: "[Subtask: " + input.Description + "]"}

	default:
		return nil, fmt.Errorf("unknown part type: %s", input.Type)
	}

	contentJSON, err := json.Marshal(content)
	if err != nil {
		return nil, err
	}

	partRow := storage.PartRow{
		ID:          string(partID),
		SessionID:   string(sessionID),
		MessageID:   string(messageID),
		Type:        string(partType),
		Content:     string(contentJSON),
		TimeCreated: storage.Now(),
	}

	if err := ps.db.InsertPart(partRow); err != nil {
		return nil, err
	}

	return &Part{
		ID:        partID,
		SessionID: sessionID,
		MessageID: messageID,
		Type:      partType,
		Content:   content,
	}, nil
}

// handleFileAttachment processes file attachments
func (ps *PromptService) handleFileAttachment(ctx context.Context, partID PartID, messageID MessageID, sessionID SessionID, input PartInput) (*Part, error) {
	// For now, just store as text saying we have a file
	// Full implementation would read the file and process it
	content := TextContent{
		Text: fmt.Sprintf("[File attachment: %s]", input.Filename),
	}

	contentJSON, err := json.Marshal(content)
	if err != nil {
		return nil, err
	}

	partRow := storage.PartRow{
		ID:          string(partID),
		SessionID:   string(sessionID),
		MessageID:   string(messageID),
		Type:        string(PartTypeText),
		Content:     string(contentJSON),
		TimeCreated: storage.Now(),
	}

	if err := ps.db.InsertPart(partRow); err != nil {
		return nil, err
	}

	return &Part{
		ID:        partID,
		SessionID: sessionID,
		MessageID: messageID,
		Type:      PartTypeText,
		Content:   content,
	}, nil
}

// extractSubtasks extracts subtask parts from input
func (ps *PromptService) extractSubtasks(parts []PartInput) []PartInput {
	subtasks := make([]PartInput, 0)
	for _, part := range parts {
		if part.Type == "subtask" {
			subtasks = append(subtasks, part)
		}
	}
	return subtasks
}

// handleSubtask processes a subtask (parallel agent execution)
func (ps *PromptService) handleSubtask(ctx context.Context, subtask PartInput, sessionID SessionID, parentMessageID MessageID) error {
	// Get subtask agent
	_, err := ps.agents.Get(ctx, subtask.Agent)
	if err != nil {
		return fmt.Errorf("subtask agent not found: %s", subtask.Agent)
	}

	// Create assistant message for this subtask
	assistantMsgID := MakeMessageID("message_" + generateID())
	msgRow := storage.MessageRow{
		ID:          string(assistantMsgID),
		SessionID:   string(sessionID),
		Role:        string(RoleAssistant),
		TimeCreated: storage.Now(),
		TimeUpdated: storage.Now(),
	}
	if err := ps.db.InsertMessage(msgRow); err != nil {
		return err
	}

	// Create tool call part for task execution
	toolPartID := MakePartID("part_" + generateID())
	toolContent := ToolCallContent{
		CallID:   generateID(),
		ToolName: "task",
		Arguments: map[string]interface{}{
			"prompt":        subtask.Prompt,
			"description":   subtask.Description,
			"subagent_type": subtask.Agent,
			"command":       subtask.Command,
		},
	}

	contentJSON, err := json.Marshal(toolContent)
	if err != nil {
		return err
	}

	partRow := storage.PartRow{
		ID:          string(toolPartID),
		SessionID:   string(sessionID),
		MessageID:   string(assistantMsgID),
		Type:        string(PartTypeToolCall),
		Content:     string(contentJSON),
		TimeCreated: storage.Now(),
	}

	if err := ps.db.InsertPart(partRow); err != nil {
		return err
	}

	// TODO: Actually execute the subtask
	// For now, just mark it as completed

	return nil
}

// runLoop is THE CORE PROCESSING LOOP - the heart of OpenCode
// This is where the magic happens!
func (ps *PromptService) runLoop(ctx context.Context, sessionID SessionID, agentName string, model *ModelRef) (*Message, error) {
	ps.statusTracker.SetStatus(sessionID, StatusProcessing)
	ps.statusTracker.SetStep(sessionID, "Starting AI loop")

	maxIterations := 50 // Prevent infinite loops
	iteration := 0

	for iteration < maxIterations {
		iteration++
		ps.statusTracker.SetStep(sessionID, fmt.Sprintf("Iteration %d", iteration))

		// 1. Load all messages from database
		messages, err := ps.loadMessages(ctx, sessionID)
		if err != nil {
			return nil, fmt.Errorf("failed to load messages: %w", err)
		}

		// 2. Check for context overflow and compact if needed
		tokens := EstimateSessionTokens(messages)
		usage := TokenUsage{Input: tokens, Total: tokens}

		// Get the actual model details for sophisticated overflow detection
		providerModel := ps.getProviderModel(model.ModelID)
		compactConfig := CompactionConfig{Auto: true, Reserved: nil}

		if IsOverflow(compactConfig, usage, providerModel) {
			ps.statusTracker.SetStep(sessionID, "Compacting context")
			result, err := ps.compaction.Compact(ctx, CompactionInput{
				SessionID: sessionID,
				Messages:  messages,
				KeepLast:  10,
			})
			if err != nil {
				return nil, fmt.Errorf("compaction failed: %w", err)
			}
			messages = result.CompactedMessages
		}

		// 3. Insert reminders (e.g., plan mode instructions)
		messages = ps.insertReminders(ctx, agentName, messages)

		// 4. Build system prompt
		systemPrompt, err := ps.buildSystemPrompt(ctx, sessionID, agentName, model)
		if err != nil {
			return nil, fmt.Errorf("failed to build system prompt: %w", err)
		}

		// 5. Convert messages to provider format
		providerMsgs := ps.toProviderMessages(messages)

		// 6. Get tool schemas
		toolSchemas := ps.getToolSchemas(ctx, agentName)

		// 7. Create stream request
		// Augment: 200K context, 8K max_tokens - plenty of room!
		// GPT-4: 8K context - use 2K to leave room for prompt
		maxTokens := 2000 // Conservative for gpt-4, plenty for larger models
		streamInput := StreamInput{
			SessionID: sessionID,
			Model:     model.ModelID,
			AgentName: agentName,
			System:    []string{systemPrompt},
			Messages:  providerMsgs,
			Tools:     toolSchemas,
			MaxTokens: &maxTokens,
		}

		ps.statusTracker.SetStep(sessionID, "Streaming from AI")

		// 8. Stream from AI
		llm := NewLLM(ps.provider)
		stream, err := llm.Stream(ctx, streamInput)
		if err != nil {
			return nil, fmt.Errorf("failed to create stream: %w", err)
		}

		// 9. Create assistant message
		assistantMsgID := MakeMessageID("message_" + generateID())
		msgRow := storage.MessageRow{
			ID:          string(assistantMsgID),
			SessionID:   string(sessionID),
			Role:        string(RoleAssistant),
			TimeCreated: storage.Now(),
			TimeUpdated: storage.Now(),
		}
		if err := ps.db.InsertMessage(msgRow); err != nil {
			stream.Close()
			return nil, fmt.Errorf("failed to create assistant message: %w", err)
		}

		// 10. Process stream chunks
		textBuffer := ""
		hasToolCalls := false
		finishReason := ""

		for {
			chunk, err := stream.Next()
			if err != nil {
				if provider.IsEOF(err) {
					break
				}
				stream.Close()
				return nil, fmt.Errorf("stream error: %w", err)
			}

			fmt.Printf("[STREAM] Chunk type: %s\n", chunk.Type)

			switch chunk.Type {
			case provider.ChunkTypeText:
				fmt.Printf("[STREAM] Text chunk: %q\n", chunk.Text)
				textBuffer += chunk.Text

			case provider.ChunkTypeToolCall:
				log.Printf("[RUNLOOP] ToolCall chunk received: %s (ID: %s)", chunk.ToolCall.Name, chunk.ToolCall.ID)

				// Save accumulated text first
				if textBuffer != "" {
					ps.savePart(sessionID, assistantMsgID, PartTypeText, TextContent{Text: textBuffer})
					textBuffer = ""
				}

				hasToolCalls = true
				ps.statusTracker.SetStep(sessionID, fmt.Sprintf("Executing tool: %s", chunk.ToolCall.Name))

				// Save the tool call itself
				ps.savePart(sessionID, assistantMsgID, PartTypeToolCall, ToolCallContent{
					CallID:    chunk.ToolCall.ID,
					ToolName:  chunk.ToolCall.Name,
					Arguments: chunk.ToolCall.Arguments,
				})

				log.Printf("[RUNLOOP] Calling executeTool for: %s", chunk.ToolCall.Name)
				// Execute the tool
				result, err := ps.executeTool(ctx, chunk.ToolCall, sessionID, assistantMsgID)
				log.Printf("[RUNLOOP] executeTool returned for %s (error: %v, result len: %d)", chunk.ToolCall.Name, err, len(result))
				if err != nil {
					// Save error result
					ps.savePart(sessionID, assistantMsgID, PartTypeToolResult, ToolResultContent{
						CallID:  chunk.ToolCall.ID,
						Content: fmt.Sprintf("Error: %v", err),
						IsError: true,
					})
				} else {
					// Save success result
					ps.savePart(sessionID, assistantMsgID, PartTypeToolResult, ToolResultContent{
						CallID:  chunk.ToolCall.ID,
						Content: result,
						IsError: false,
					})
				}

			case provider.ChunkTypeDone:
				finishReason = "stop"
			}
		}

		stream.Close()

		// Save final text if any
		if textBuffer != "" {
			ps.savePart(sessionID, assistantMsgID, PartTypeText, TextContent{Text: textBuffer})
		}

		// 11. Decide if we should continue the loop
		if hasToolCalls {
			// Tool calls mean we need to continue the loop
			// The AI will see the tool results and respond
			ps.statusTracker.SetStep(sessionID, "Processing tool results")
			continue
		}

		// If we have any text content, we're done
		if textBuffer != "" || finishReason == "stop" {
			// AI is done, exit the loop
			ps.statusTracker.SetStatus(sessionID, StatusIdle)

			// Load and return the final assistant message
			finalMsg, err := ps.loadMessage(ctx, assistantMsgID)
			if err != nil {
				return nil, fmt.Errorf("failed to load final message: %w", err)
			}

			// Debug: log what we're returning
			fmt.Printf("DEBUG: Returning message with %d parts\n", len(finalMsg.Parts))
			for i, part := range finalMsg.Parts {
				fmt.Printf("  Part %d: Type=%s\n", i, part.Type)
				if part.Type == PartTypeText {
					if tc, ok := part.Content.(TextContent); ok {
						fmt.Printf("    Text: %s\n", tc.Text)
					}
				}
			}

			return finalMsg, nil
		}

		// Default: continue loop (this shouldn't happen often)
		ps.statusTracker.SetStep(sessionID, "Continuing conversation")
	}

	// Hit max iterations
	ps.statusTracker.SetStatus(sessionID, StatusIdle)
	return nil, fmt.Errorf("max iterations (%d) reached", maxIterations)
}

// generateID generates a random ID
func generateID() string {
	bytes := make([]byte, 16)
	rand.Read(bytes)
	return hex.EncodeToString(bytes)
}

// loadMessages loads all messages for a session
func (ps *PromptService) loadMessages(ctx context.Context, sessionID SessionID) ([]Message, error) {
	messageRows, err := ps.db.GetMessages(string(sessionID))
	if err != nil {
		return nil, err
	}

	messages := make([]Message, 0, len(messageRows))
	for _, msgRow := range messageRows {
		partRows, err := ps.db.GetParts(msgRow.ID)
		if err != nil {
			return nil, err
		}

		parts := make([]Part, 0, len(partRows))
		for _, partRow := range partRows {
			part, err := ps.parsePart(partRow)
			if err != nil {
				continue // Skip unparseable parts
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

// loadMessage loads a single message
func (ps *PromptService) loadMessage(ctx context.Context, messageID MessageID) (*Message, error) {
	partRows, err := ps.db.GetParts(string(messageID))
	if err != nil {
		return nil, err
	}

	parts := make([]Part, 0, len(partRows))
	for _, partRow := range partRows {
		part, err := ps.parsePart(partRow)
		if err != nil {
			continue
		}
		parts = append(parts, *part)
	}

	// We need to get the message row to get session ID and role
	// For now, we'll extract from parts
	var sessionID SessionID
	var role MessageRole
	if len(parts) > 0 {
		sessionID = parts[0].SessionID
		// Assume assistant for now
		role = RoleAssistant
	}

	return &Message{
		ID:        messageID,
		SessionID: sessionID,
		Role:      role,
		Parts:     parts,
	}, nil
}

// parsePart parses a storage part into a Part
func (ps *PromptService) parsePart(row storage.PartRow) (*Part, error) {
	part := &Part{
		ID:        PartID(row.ID),
		SessionID: SessionID(row.SessionID),
		MessageID: MessageID(row.MessageID),
		Type:      PartType(row.Type),
		Time: PartTime{
			Created: row.TimeCreated,
		},
	}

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

// insertReminders adds contextual reminders to messages
func (ps *PromptService) insertReminders(ctx context.Context, agentName string, messages []Message) []Message {
	// For plan mode, insert plan instructions
	if agentName == "plan" {
		// Check if we already have reminders
		hasReminder := false
		for _, msg := range messages {
			for _, part := range msg.Parts {
				if part.Type == PartTypeText {
					if content, ok := part.Content.(TextContent); ok {
						if strings.Contains(content.Text, "PLAN MODE") {
							hasReminder = true
							break
						}
					}
				}
			}
		}

		if !hasReminder && len(messages) > 0 {
			// Add plan reminder to last user message
			lastUserIdx := -1
			for i := len(messages) - 1; i >= 0; i-- {
				if messages[i].Role == RoleUser {
					lastUserIdx = i
					break
				}
			}

			if lastUserIdx >= 0 {
				planReminder := Part{
					ID:        MakePartID("reminder_" + generateID()),
					SessionID: messages[lastUserIdx].SessionID,
					MessageID: messages[lastUserIdx].ID,
					Type:      PartTypeText,
					Content: TextContent{
						Text: "\n\n[PLAN MODE]: Create a detailed plan before executing. Use explore agents if needed.",
					},
				}
				messages[lastUserIdx].Parts = append(messages[lastUserIdx].Parts, planReminder)
			}
		}
	}

	return messages
}

// buildSystemPrompt constructs the system prompt for the AI
// This is CRITICAL - it tells the AI who it is and what it can do
func (ps *PromptService) buildSystemPrompt(ctx context.Context, sessionID SessionID, agentName string, model *ModelRef) (string, error) {
	ag, err := ps.agents.Get(ctx, agentName)
	if err != nil {
		return "", err
	}

	var parts []string

	// 1. Agent description
	if ag.Description != "" {
		parts = append(parts, ag.Description)
	}

	// 2. Agent mode/instructions
	if ag.Mode != "" {
		parts = append(parts, fmt.Sprintf("\nMode: %s", ag.Mode))
	}

	// 3. Available tools
	toolNames := ps.tools.List()
	if len(toolNames) > 0 {
		parts = append(parts, fmt.Sprintf("\nYou have access to the following tools: %s", strings.Join(toolNames, ", ")))
	}

	// 4. Agent-specific prompt
	if ag.Prompt != "" {
		parts = append(parts, "\n"+ag.Prompt)
	}

	// 5. Session context (working directory)
	sess, err := ps.db.GetSession(string(sessionID))
	if err == nil && sess != nil {
		if sess.Directory != "" {
			parts = append(parts, fmt.Sprintf("\nWorking Directory: %s", sess.Directory))
			parts = append(parts, "\nIMPORTANT: When using file paths with tools, use absolute paths.")
			parts = append(parts, fmt.Sprintf("Example: To read main.go, use %s/main.go", sess.Directory))
		}
	}

	// 6. General instructions
	parts = append(parts, `

Always explain your reasoning and be transparent about what you're doing.
When editing files, read them first to understand the context.
Test your changes when possible.
Ask for clarification if the task is ambiguous.`)

	return strings.Join(parts, "\n"), nil
}

// toProviderMessages converts session messages to provider messages
func (ps *PromptService) toProviderMessages(messages []Message) []provider.Message {
	provMsgs := make([]provider.Message, 0, len(messages))

	for _, msg := range messages {
		var allText []string

		for _, part := range msg.Parts {
			switch part.Type {
			case PartTypeText:
				if content, ok := part.Content.(TextContent); ok {
					allText = append(allText, content.Text)
				}

			case PartTypeToolCall:
				if content, ok := part.Content.(ToolCallContent); ok {
					// Format tool call as text since Ollama doesn't support native tool responses
					argsJSON, _ := json.Marshal(content.Arguments)
					toolText := fmt.Sprintf("[Tool Call: %s with arguments %s]", content.ToolName, string(argsJSON))
					allText = append(allText, toolText)
				}

			case PartTypeToolResult:
				if content, ok := part.Content.(ToolResultContent); ok {
					// Format tool result as text
					if content.IsError {
						allText = append(allText, fmt.Sprintf("[Tool Error: %s]", content.Content))
					} else {
						allText = append(allText, fmt.Sprintf("[Tool Result:\n%s\n]", content.Content))
					}
				}
			}
		}

		if len(allText) > 0 {
			provMsgs = append(provMsgs, provider.Message{
				Role: string(msg.Role),
				Content: []provider.MessagePart{
					{Type: "text", Text: strings.Join(allText, "\n\n")},
				},
			})
		}
	}

	return provMsgs
}

// getToolSchemas gets tool schemas for the AI
func (ps *PromptService) getToolSchemas(ctx context.Context, agentName string) []provider.ToolSchema {
	toolIDs := ps.tools.List()
	schemas := make([]provider.ToolSchema, 0, len(toolIDs))

	for _, toolID := range toolIDs {
		t, err := ps.tools.Get(toolID)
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
func (ps *PromptService) executeTool(ctx context.Context, call *provider.ToolCall, sessionID SessionID, messageID MessageID) (string, error) {
	log.Printf("[EXECUTE TOOL] Called for tool: %s (ID: %s)", call.Name, call.ID)
	log.Printf("[EXECUTE TOOL] Arguments: %v", call.Arguments)

	t, err := ps.tools.Get(call.Name)
	if err != nil {
		log.Printf("[EXECUTE TOOL ERROR] Tool not found: %s", call.Name)
		return "", fmt.Errorf("tool not found: %s", call.Name)
	}

	toolCtx := tool.NewContext(string(sessionID), string(messageID), call.ID)
	toolCtx.Ask = func(permission, pattern string) error {
		// TODO: Implement permission checking
		return nil
	}
	toolCtx.SetMetadata = func(title string, metadata map[string]any) {
		// TODO: Store metadata
	}

	log.Printf("[EXECUTE TOOL] About to call Execute() for tool: %s", call.Name)
	result, err := t.Execute(ctx, call.Arguments, toolCtx)
	if err != nil {
		log.Printf("[EXECUTE TOOL ERROR] Execute failed for %s: %v", call.Name, err)
		return "", err
	}

	log.Printf("[EXECUTE TOOL SUCCESS] Tool %s returned: %s (length: %d)", call.Name, result.Output, len(result.Output))
	return result.Output, nil
}

// savePart saves a part to the database
func (ps *PromptService) savePart(sessionID SessionID, messageID MessageID, partType PartType, content any) error {
	partID := MakePartID("part_" + generateID())

	contentJSON, err := json.Marshal(content)
	if err != nil {
		return fmt.Errorf("failed to marshal content: %w", err)
	}

	return ps.db.InsertPart(storage.PartRow{
		ID:          string(partID),
		SessionID:   string(sessionID),
		MessageID:   string(messageID),
		Type:        string(partType),
		Content:     string(contentJSON),
		TimeCreated: storage.Now(),
	})
}

// getProviderModel looks up the provider.Model for a given model ID
func (ps *PromptService) getProviderModel(modelID string) provider.Model {
	models := ps.provider.Models()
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
