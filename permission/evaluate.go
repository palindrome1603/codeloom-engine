package permission

import "codeloom-engine/util"

// Rule represents a permission rule
type Rule struct {
	Permission string
	Pattern    string
	Action     Action
}

// Evaluate finds the most specific matching rule for a permission and pattern
// Returns the last (most specific) matching rule, or a default "ask" rule if no match
func Evaluate(permission, pattern string, rulesets ...[]Rule) Rule {
	// Flatten all rulesets into a single slice
	var rules []Rule
	for _, ruleset := range rulesets {
		rules = append(rules, ruleset...)
	}

	// Find the last matching rule (most specific)
	var match *Rule
	for i := range rules {
		rule := &rules[i]
		if util.Match(permission, rule.Permission) && util.Match(pattern, rule.Pattern) {
			match = rule
		}
	}

	if match != nil {
		return *match
	}

	// Default to "ask" if no rule matches
	return Rule{
		Action:     ActionAsk,
		Permission: permission,
		Pattern:    "*",
	}
}
