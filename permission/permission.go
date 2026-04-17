package permission

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"codeloom-engine/util"
)

// Action defines the permission level
type Action string

const (
	ActionAllow Action = "allow"
	ActionDeny  Action = "deny"
	ActionAsk   Action = "ask"
)

// Ruleset is a collection of permission rules
type Ruleset []Rule

// Request represents a permission request
type Request struct {
	ID         PermissionID
	SessionID  string
	Permission string
	Patterns   []string
	Metadata   map[string]any
	Always     []string
	Tool       *ToolInfo
}

// ToolInfo contains tool-specific permission request data
type ToolInfo struct {
	MessageID string
	CallID    string
}

// Reply represents a user's response to a permission request
type Reply string

const (
	ReplyOnce   Reply = "once"
	ReplyAlways Reply = "always"
	ReplyReject Reply = "reject"
)

// Approval represents stored permission approvals
type Approval struct {
	ProjectID string
	Patterns  []string
}

// Event types for permission system
type Event interface {
	isPermissionEvent()
}

type AskedEvent struct {
	Request Request
}

func (AskedEvent) isPermissionEvent() {}

type RepliedEvent struct {
	SessionID string
	RequestID PermissionID
	Reply     Reply
}

func (RepliedEvent) isPermissionEvent() {}

// Errors
type RejectedError struct {
	message string
}

func (e RejectedError) Error() string {
	return "The user rejected permission to use this specific tool call."
}

type CorrectedError struct {
	Feedback string
}

func (e CorrectedError) Error() string {
	return fmt.Sprintf("The user rejected permission to use this specific tool call with the following feedback: %s", e.Feedback)
}

type DeniedError struct {
	Ruleset Ruleset
}

func (e DeniedError) Error() string {
	rules, _ := json.Marshal(e.Ruleset)
	return fmt.Sprintf("The user has specified a rule which prevents you from using this specific tool call. Here are some of the relevant rules %s", string(rules))
}

// Service defines the permission service interface
type Service interface {
	// Ask requests permission to perform an action
	Ask(ctx context.Context, input AskInput) error

	// Reply responds to a permission request
	Reply(ctx context.Context, input ReplyInput) error

	// List returns all pending permission requests
	List(ctx context.Context) ([]Request, error)
}

// AskInput is the input for asking permission
type AskInput struct {
	Request
	Ruleset Ruleset
}

// ReplyInput is the input for replying to a permission request
type ReplyInput struct {
	RequestID PermissionID
	Reply     Reply
	Message   string
}

// FromConfig converts a configuration map to a Ruleset
func FromConfig(cfg map[string]any) Ruleset {
	rules := make(Ruleset, 0)

	for key, value := range cfg {
		switch v := value.(type) {
		case string:
			// Simple string value: "edit": "allow"
			rules = append(rules, Rule{
				Permission: key,
				Action:     Action(v),
				Pattern:    "*",
			})

		case map[string]any:
			// Nested map: "read": { "*.env": "ask", "*": "allow" }
			for pattern, actionValue := range v {
				if actionStr, ok := actionValue.(string); ok {
					rules = append(rules, Rule{
						Permission: key,
						Pattern:    expandPath(pattern),
						Action:     Action(actionStr),
					})
				}
			}
		}
	}

	return rules
}

// Merge combines multiple rulesets into one
// Later rulesets override earlier ones
func Merge(rulesets ...Ruleset) Ruleset {
	merged := make(Ruleset, 0)
	for _, ruleset := range rulesets {
		merged = append(merged, ruleset...)
	}
	return merged
}

// Disabled returns the set of tools that are disabled by the ruleset
func Disabled(tools []string, ruleset Ruleset) map[string]bool {
	editTools := map[string]bool{
		"edit":        true,
		"write":       true,
		"apply_patch": true,
		"multiedit":   true,
	}

	result := make(map[string]bool)
	for _, tool := range tools {
		permission := tool
		if editTools[tool] {
			permission = "edit"
		}

		// Find the last matching rule
		var lastRule *Rule
		for i := range ruleset {
			if util.Match(permission, ruleset[i].Permission) {
				lastRule = &ruleset[i]
			}
		}

		if lastRule != nil && lastRule.Pattern == "*" && lastRule.Action == ActionDeny {
			result[tool] = true
		}
	}
	return result
}

// expandPath expands ~ and $HOME in paths
func expandPath(pattern string) string {
	if strings.HasPrefix(pattern, "~/") {
		home, _ := os.UserHomeDir()
		return filepath.Join(home, pattern[2:])
	}
	if pattern == "~" {
		home, _ := os.UserHomeDir()
		return home
	}
	if strings.HasPrefix(pattern, "$HOME/") {
		home, _ := os.UserHomeDir()
		return filepath.Join(home, pattern[6:])
	}
	if strings.HasPrefix(pattern, "$HOME") {
		home, _ := os.UserHomeDir()
		return home + pattern[5:]
	}
	return pattern
}
