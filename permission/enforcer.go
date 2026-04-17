package permission

import (
	"fmt"
	"path/filepath"
)

type PermissionDeniedError struct {
	Permission string
	Pattern    string
	Reason     string
}

func (e *PermissionDeniedError) Error() string {
	return fmt.Sprintf("permission denied: %s for %s - %s",
		e.Permission, e.Pattern, e.Reason)
}

type Enforcer struct {
	rules []Rule
}

func NewEnforcer(rules []Rule) *Enforcer {
	return &Enforcer{rules: rules}
}

func (e *Enforcer) Check(permission, pattern string) error {
	var matchedRule *Rule
	for i := range e.rules {
		rule := &e.rules[i]
		if rule.Permission == permission {
			if matches, _ := filepath.Match(rule.Pattern, pattern); matches {
				matchedRule = rule
				break
			}
		}
	}

	if matchedRule == nil {
		return &PermissionDeniedError{
			Permission: permission,
			Pattern:    pattern,
			Reason:     "no matching rule found",
		}
	}

	switch matchedRule.Action {
	case "allow":
		return nil
	case "deny":
		return &PermissionDeniedError{
			Permission: permission,
			Pattern:    pattern,
			Reason:     "explicitly denied by rule",
		}
	case "ask":
		return &PermissionDeniedError{
			Permission: permission,
			Pattern:    pattern,
			Reason:     "user approval required",
		}
	default:
		return &PermissionDeniedError{
			Permission: permission,
			Pattern:    pattern,
			Reason:     "invalid rule action",
		}
	}
}
