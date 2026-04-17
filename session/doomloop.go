package session

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"

	"codeloom-engine/provider"
)

// DoomLoopDetector detects when the AI is stuck in a loop
// calling the same tool repeatedly with same arguments
type DoomLoopDetector struct {
	callHistory []string
	maxHistory  int
	threshold   int // How many identical calls trigger doom
}

// NewDoomLoopDetector creates a new doom loop detector
func NewDoomLoopDetector() *DoomLoopDetector {
	return &DoomLoopDetector{
		callHistory: make([]string, 0),
		maxHistory:  50,  // Keep last 50 calls
		threshold:   3,   // 3 identical calls = doom loop
	}
}

// IsDoomed checks if a tool call indicates a doom loop
func (d *DoomLoopDetector) IsDoomed(call *provider.ToolCall) bool {
	// Create a signature for this call
	signature := d.createSignature(call)

	// Add to history
	d.callHistory = append(d.callHistory, signature)

	// Trim history if too long
	if len(d.callHistory) > d.maxHistory {
		d.callHistory = d.callHistory[len(d.callHistory)-d.maxHistory:]
	}

	// Count consecutive identical calls
	count := d.countConsecutiveIdentical(signature)

	// Doom loop if too many identical calls
	return count >= d.threshold
}

// createSignature creates a unique signature for a tool call
func (d *DoomLoopDetector) createSignature(call *provider.ToolCall) string {
	// Serialize arguments
	argsJSON, err := json.Marshal(call.Arguments)
	if err != nil {
		argsJSON = []byte("{}")
	}

	// Create hash of tool name + arguments
	data := fmt.Sprintf("%s:%s", call.Name, string(argsJSON))
	hash := sha256.Sum256([]byte(data))

	return fmt.Sprintf("%x", hash[:8]) // Use first 8 bytes as signature
}

// countConsecutiveIdentical counts how many times the same signature
// appears consecutively at the end of history
func (d *DoomLoopDetector) countConsecutiveIdentical(signature string) int {
	count := 0
	for i := len(d.callHistory) - 1; i >= 0; i-- {
		if d.callHistory[i] == signature {
			count++
		} else {
			break
		}
	}
	return count
}

// Reset clears the call history
func (d *DoomLoopDetector) Reset() {
	d.callHistory = make([]string, 0)
}

// GetHistory returns the call history (for debugging)
func (d *DoomLoopDetector) GetHistory() []string {
	return d.callHistory
}
