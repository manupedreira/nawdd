// Package policy decides who may reach a given service.
package policy

import "slices"

// Kind says what a caller's ID refers to.
type Kind string

const (
	KindUser   Kind = "user"
	KindDevice Kind = "device"
	KindTag    Kind = "tag"
)

// Caller identifies who is making a request.
type Caller struct {
	Kind Kind   `json:"kind"`
	ID   string `json:"id"`
}

// Rule allows a request when every caller in All is present.
type Rule struct {
	All []Caller `json:"all"`
}

// Allowed reports whether callers satisfy at least one rule. If any
// caller has no Kind or no ID, the request is never allowed.
func Allowed(rules []Rule, callers []Caller) bool {
	for _, c := range callers {
		if c.Kind == "" || c.ID == "" {
			return false
		}
	}

	for _, rule := range rules {
		if matches(rule, callers) {
			return true
		}
	}

	return false
}

// matches reports whether every caller required by rule is present.
// A rule with no callers never matches.
func matches(rule Rule, callers []Caller) bool {
	if len(rule.All) == 0 {
		return false
	}

	for _, required := range rule.All {
		if !slices.Contains(callers, required) {
			return false
		}
	}

	return true
}
