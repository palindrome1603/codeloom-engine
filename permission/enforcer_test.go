package permission

import (
	"testing"
)

func TestNewEnforcer(t *testing.T) {
	rules := []Rule{
		{Permission: "read", Pattern: "*.txt", Action: "allow"},
	}
	enforcer := NewEnforcer(rules)
	if enforcer == nil {
		t.Fatal("Expected enforcer to be created")
	}
}

func TestCheckAllow(t *testing.T) {
	rules := []Rule{
		{Permission: "read", Pattern: "*.txt", Action: "allow"},
	}
	enforcer := NewEnforcer(rules)
	
	err := enforcer.Check("read", "file.txt")
	if err != nil {
		t.Errorf("Expected permission to be allowed, got error: %v", err)
	}
}

func TestCheckDeny(t *testing.T) {
	rules := []Rule{
		{Permission: "read", Pattern: "*.txt", Action: "deny"},
	}
	enforcer := NewEnforcer(rules)
	
	err := enforcer.Check("read", "file.txt")
	if err == nil {
		t.Error("Expected permission to be denied")
	}
	
	if _, ok := err.(*PermissionDeniedError); !ok {
		t.Error("Expected PermissionDeniedError")
	}
}

func TestCheckNoMatchingRule(t *testing.T) {
	rules := []Rule{
		{Permission: "read", Pattern: "*.txt", Action: "allow"},
	}
	enforcer := NewEnforcer(rules)
	
	err := enforcer.Check("write", "file.txt")
	if err == nil {
		t.Error("Expected permission to be denied when no rule matches")
	}
}

func TestCheckAsk(t *testing.T) {
	rules := []Rule{
		{Permission: "read", Pattern: "*.txt", Action: "ask"},
	}
	enforcer := NewEnforcer(rules)
	
	err := enforcer.Check("read", "file.txt")
	if err == nil {
		t.Error("Expected permission to require user approval")
	}
	
	permErr, ok := err.(*PermissionDeniedError)
	if !ok {
		t.Error("Expected PermissionDeniedError")
	}
	if permErr.Reason != "user approval required" {
		t.Errorf("Expected 'user approval required', got '%s'", permErr.Reason)
	}
}

func TestPatternMatching(t *testing.T) {
	rules := []Rule{
		{Permission: "read", Pattern: "test/*.go", Action: "allow"},
	}
	enforcer := NewEnforcer(rules)
	
	tests := []struct {
		pattern string
		matches bool
	}{
		{"test/file.go", true},
		{"test/another.go", true},
		{"main.go", false},
		{"src/test.go", false},
	}

	for _, tt := range tests {
		err := enforcer.Check("read", tt.pattern)
		if tt.matches && err != nil {
			t.Errorf("Expected pattern '%s' to match", tt.pattern)
		}
		if !tt.matches && err == nil {
			t.Errorf("Expected pattern '%s' to not match", tt.pattern)
		}
	}
}

func TestPermissionDeniedError(t *testing.T) {
	err := &PermissionDeniedError{
		Permission: "write",
		Pattern:    "file.txt",
		Reason:     "explicitly denied",
	}
	
	expected := "permission denied: write for file.txt - explicitly denied"
	if err.Error() != expected {
		t.Errorf("Expected error message '%s', got '%s'", expected, err.Error())
	}
}
