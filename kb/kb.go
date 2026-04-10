package kb

import (
	"fmt"
	"sync"
)

// Rule is a deterministic code generation rule
// [Cited: Program synthesis via rules - arxiv.org/abs/1711.04436]
type Rule struct {
	ID          string                 // unique ID
	Name        string
	Pattern     string                 // pattern to match on (e.g., "error_handler")
	Template    string                 // code template with {{placeholders}}
	Constraints map[string]string      // validation rules
	Verified    bool                   // has this been tested?
	Language    string                 // "go", "ts", "csharp"
}

// KnowledgeBase stores all learned patterns and rules
type KnowledgeBase struct {
	mu       sync.RWMutex
	rules    map[string]*Rule
	examples map[string][]string // pattern -> verified code examples
}

func New() *KnowledgeBase {
	return &KnowledgeBase{
		rules:    make(map[string]*Rule),
		examples: make(map[string][]string),
	}
}

// AddRule registers a new rule
func (kb *KnowledgeBase) AddRule(rule *Rule) error {
	kb.mu.Lock()
	defer kb.mu.Unlock()

	if rule.ID == "" {
		return fmt.Errorf("rule ID cannot be empty")
	}

	if _, exists := kb.rules[rule.ID]; exists {
		return fmt.Errorf("rule %s already exists", rule.ID)
	}

	kb.rules[rule.ID] = rule
	return nil
}

// GetRule retrieves a specific rule by ID
func (kb *KnowledgeBase) GetRule(id string) (*Rule, error) {
	kb.mu.RLock()
	defer kb.mu.RUnlock()

	rule, exists := kb.rules[id]
	if !exists {
		return nil, fmt.Errorf("rule %s not found", id)
	}

	return rule, nil
}

// GetRulesForPattern retrieves all rules matching a pattern
func (kb *KnowledgeBase) GetRulesForPattern(pattern string) []*Rule {
	kb.mu.RLock()
	defer kb.mu.RUnlock()

	var matched []*Rule
	for _, rule := range kb.rules {
		if rule.Pattern == pattern {
			matched = append(matched, rule)
		}
	}
	return matched
}

// GetRulesForLanguage retrieves rules for a specific language
func (kb *KnowledgeBase) GetRulesForLanguage(lang string) []*Rule {
	kb.mu.RLock()
	defer kb.mu.RUnlock()

	var matched []*Rule
	for _, rule := range kb.rules {
		if rule.Language == lang {
			matched = append(matched, rule)
		}
	}
	return matched
}

// AddExample adds a verified code example for a pattern
func (kb *KnowledgeBase) AddExample(pattern string, example string) {
	kb.mu.Lock()
	defer kb.mu.Unlock()

	kb.examples[pattern] = append(kb.examples[pattern], example)
}

// GetExamples retrieves verified examples for a pattern
func (kb *KnowledgeBase) GetExamples(pattern string) []string {
	kb.mu.RLock()
	defer kb.mu.RUnlock()

	return kb.examples[pattern]
}

// DeleteRule removes a rule
func (kb *KnowledgeBase) DeleteRule(id string) error {
	kb.mu.Lock()
	defer kb.mu.Unlock()

	if _, exists := kb.rules[id]; !exists {
		return fmt.Errorf("rule %s not found", id)
	}

	delete(kb.rules, id)
	return nil
}

// RuleCount returns number of rules in KB
func (kb *KnowledgeBase) RuleCount() int {
	kb.mu.RLock()
	defer kb.mu.RUnlock()

	return len(kb.rules)
}

// AllRules returns all rules
func (kb *KnowledgeBase) AllRules() []*Rule {
	kb.mu.RLock()
	defer kb.mu.RUnlock()

	var rules []*Rule
	for _, rule := range kb.rules {
		rules = append(rules, rule)
	}
	return rules
}
