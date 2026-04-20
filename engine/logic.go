package engine

import (
	"fmt"
	"strings"
)

// LogicMetrics represents efficiency, readability, and complexity scores for a logic pattern
type LogicMetrics struct {
	Efficiency          float64 // 0-1
	Readability         float64 // 0-1
	CognitiveComplexity float64 // 0-1, lower is simpler
}

// LogicRule represents an extracted business rule attached to a field
type LogicRule struct {
	Kind       string // "computed", "validation", "default", "transform"
	Field      string // target field name (e.g., "Legacy")
	Expression string // condition (e.g., "Year < 2010")
	TrueValue  string // result when condition is true (e.g., "true")
	FalseValue string // result when false, empty = no else branch
}

// LogicGatePattern describes a reusable code structure for expressing a rule
type LogicGatePattern struct {
	ID          string      // "simple_if", "if_else", "switch_case", etc.
	Description string
	MinConds    int         // minimum number of conditions it handles
	MaxConds    int         // maximum (-1 = unlimited)
	HasElse     bool        // whether it includes an else branch
	Metrics     LogicMetrics
}

// ScoredLogicPattern is a pattern matched to a rule with its score
type ScoredLogicPattern struct {
	Pattern    *LogicGatePattern
	Score      float64
	Confidence float64
}

// LogicPatternMatcher matches business rules to the best logic gate pattern
type LogicPatternMatcher struct {
	patterns map[string]*LogicGatePattern
}

// NewLogicPatternMatcher creates a matcher with registered patterns
func NewLogicPatternMatcher(patterns map[string]*LogicGatePattern) *LogicPatternMatcher {
	return &LogicPatternMatcher{
		patterns: patterns,
	}
}

// Match returns the best pattern for the given rule based on number of conditions
// and user preferences for efficiency vs readability
func (m *LogicPatternMatcher) Match(rule *LogicRule, numConditions int, hasElse bool, prefs *Preferences) *ScoredLogicPattern {
	candidates := m.findCandidates(numConditions, hasElse)

	if len(candidates) == 0 {
		// Fallback to simple_if
		if pattern, ok := m.patterns["simple_if"]; ok {
			return &ScoredLogicPattern{
				Pattern:    pattern,
				Score:      m.scorePattern(pattern, prefs),
				Confidence: 0.5,
			}
		}
		return nil
	}

	// Score all candidates and return the best
	best := candidates[0]
	bestScore := m.scorePattern(best, prefs)

	for _, pattern := range candidates[1:] {
		score := m.scorePattern(pattern, prefs)
		if score > bestScore {
			best = pattern
			bestScore = score
		}
	}

	return &ScoredLogicPattern{
		Pattern:    best,
		Score:      bestScore,
		Confidence: 0.9,
	}
}

// findCandidates returns patterns that can handle the given number of conditions
func (m *LogicPatternMatcher) findCandidates(numConditions int, hasElse bool) []*LogicGatePattern {
	var candidates []*LogicGatePattern

	for _, pattern := range m.patterns {
		// Check if pattern handles this number of conditions
		if numConditions < pattern.MinConds || (pattern.MaxConds != -1 && numConditions > pattern.MaxConds) {
			continue
		}

		// Check if pattern matches else-branch requirement
		if hasElse && !pattern.HasElse {
			continue
		}

		candidates = append(candidates, pattern)
	}

	return candidates
}

// scorePattern applies user preferences to pattern metrics
func (m *LogicPatternMatcher) scorePattern(pattern *LogicGatePattern, prefs *Preferences) float64 {
	if prefs == nil {
		prefs = &Preferences{Efficiency: 0.33, Readability: 0.33, Complexity: 0.33}
	}

	totalPref := prefs.Efficiency + prefs.Readability + prefs.Complexity
	if totalPref == 0 {
		totalPref = 1.0
	}

	effWeight := prefs.Efficiency / totalPref
	readWeight := prefs.Readability / totalPref
	complexWeight := prefs.Complexity / totalPref

	// Complexity is inverted: lower is better
	return (effWeight * pattern.Metrics.Efficiency) + (readWeight * pattern.Metrics.Readability) + (complexWeight * (1 - pattern.Metrics.CognitiveComplexity))
}

// PatternHint suggests which pattern might be best for a rule based on keywords in the expression
func (m *LogicPatternMatcher) PatternHint(rule *LogicRule) string {
	expr := strings.ToLower(rule.Expression)

	// Early return patterns for validation/guards
	if strings.Contains(expr, "null") || strings.Contains(expr, "empty") || strings.Contains(expr, "nil") {
		return "early_return"
	}

	// Switch/case for value matching
	if strings.Contains(expr, "==") && strings.Count(expr, "==") >= 2 {
		return "switch_case"
	}

	// Default to simple_if
	return "simple_if"
}

// ValidateRule checks if a LogicRule has required fields filled
func (r *LogicRule) Validate() error {
	if r.Field == "" {
		return fmt.Errorf("LogicRule: Field is required")
	}
	if r.Expression == "" {
		return fmt.Errorf("LogicRule: Expression is required")
	}
	if r.TrueValue == "" {
		return fmt.Errorf("LogicRule: TrueValue is required")
	}
	return nil
}
