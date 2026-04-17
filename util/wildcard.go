package util

import (
	"regexp"
	"runtime"
	"sort"
	"strings"
)

// Wildcard provides wildcard pattern matching utilities
type Wildcard struct{}

// Match checks if a string matches a wildcard pattern
// Supports * (any sequence) and ? (single char)
func Match(str, pattern string) bool {
	// Normalize path separators
	str = strings.ReplaceAll(str, "\\", "/")
	pattern = strings.ReplaceAll(pattern, "\\", "/")

	// Escape special regex characters except * and ?
	escaped := pattern
	escaped = regexp.QuoteMeta(escaped)
	
	// Restore * and ? then convert to regex
	escaped = strings.ReplaceAll(escaped, "\\*", ".*")
	escaped = strings.ReplaceAll(escaped, "\\?", ".")

	// Handle "command *" pattern - make trailing part optional
	// This allows "ls *" to match both "ls" and "ls -la"
	if strings.HasSuffix(escaped, " .*") {
		escaped = escaped[:len(escaped)-3] + "( .*)?"
	}

	// Case-insensitive on Windows, case-sensitive elsewhere
	var flags string
	if runtime.GOOS == "windows" {
		flags = "(?si)"
	} else {
		flags = "(?s)"
	}

	pattern = flags + "^" + escaped + "$"
	matched, err := regexp.MatchString(pattern, str)
	if err != nil {
		return false
	}
	return matched
}

// All finds the last matching value from a pattern map
func All(input string, patterns map[string]any) any {
	// Sort patterns by length (ascending), then alphabetically
	type entry struct {
		pattern string
		value   any
	}
	
	entries := make([]entry, 0, len(patterns))
	for pattern, value := range patterns {
		entries = append(entries, entry{pattern, value})
	}
	
	sort.Slice(entries, func(i, j int) bool {
		if len(entries[i].pattern) != len(entries[j].pattern) {
			return len(entries[i].pattern) < len(entries[j].pattern)
		}
		return entries[i].pattern < entries[j].pattern
	})
	
	var result any
	for _, e := range entries {
		if Match(input, e.pattern) {
			result = e.value
		}
	}
	return result
}

// StructuredInput represents a parsed command with head and tail
type StructuredInput struct {
	Head string
	Tail []string
}

// AllStructured finds matching value for structured input (command parsing)
func AllStructured(input StructuredInput, patterns map[string]any) any {
	// Sort patterns by length (ascending), then alphabetically
	type entry struct {
		pattern string
		value   any
	}
	
	entries := make([]entry, 0, len(patterns))
	for pattern, value := range patterns {
		entries = append(entries, entry{pattern, value})
	}
	
	sort.Slice(entries, func(i, j int) bool {
		if len(entries[i].pattern) != len(entries[j].pattern) {
			return len(entries[i].pattern) < len(entries[j].pattern)
		}
		return entries[i].pattern < entries[j].pattern
	})
	
	var result any
	for _, e := range entries {
		parts := strings.Fields(e.pattern)
		if len(parts) == 0 {
			continue
		}
		
		if !Match(input.Head, parts[0]) {
			continue
		}
		
		if len(parts) == 1 || matchSequence(input.Tail, parts[1:]) {
			result = e.value
		}
	}
	return result
}

// matchSequence checks if a sequence of items matches a sequence of patterns
func matchSequence(items, patterns []string) bool {
	if len(patterns) == 0 {
		return true
	}
	
	pattern := patterns[0]
	rest := patterns[1:]
	
	if pattern == "*" {
		return matchSequence(items, rest)
	}
	
	for i := 0; i < len(items); i++ {
		if Match(items[i], pattern) && matchSequence(items[i+1:], rest) {
			return true
		}
	}
	return false
}
