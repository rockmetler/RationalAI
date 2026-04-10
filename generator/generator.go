package generator

import (
	"bytes"
	"fmt"
	"text/template"

	"codegen/kb"
)

// CodeGenerator synthesizes code from rules
// [Cited: Template-based code generation - arxiv.org/abs/2206.05239]
type CodeGenerator struct {
	kb *kb.KnowledgeBase
}

func New(knowledge *kb.KnowledgeBase) *CodeGenerator {
	return &CodeGenerator{kb: knowledge}
}

// GenerateFromPattern generates code matching a pattern
// Returns generated code or error if no valid rule found
func (cg *CodeGenerator) GenerateFromPattern(pattern string, data map[string]interface{}) (string, error) {
	rules := cg.kb.GetRulesForPattern(pattern)
	if len(rules) == 0 {
		return "", fmt.Errorf("no rules found for pattern %q", pattern)
	}

	// Prefer verified rules
	rule := rules[0]
	for _, r := range rules {
		if r.Verified {
			rule = r
			break
		}
	}

	return cg.GenerateFromRule(rule, data)
}

// GenerateFromRule generates code from a specific rule
func (cg *CodeGenerator) GenerateFromRule(rule *kb.Rule, data map[string]interface{}) (string, error) {
	if rule == nil {
		return "", fmt.Errorf("rule cannot be nil")
	}

	tmpl, err := template.New("code").Parse(rule.Template)
	if err != nil {
		return "", fmt.Errorf("template parse error: %v", err)
	}

	var buf bytes.Buffer
	err = tmpl.Execute(&buf, data)
	if err != nil {
		return "", fmt.Errorf("template execution error: %v", err)
	}

	return buf.String(), nil
}

// GenerateForLanguage generates code for a specific language
func (cg *CodeGenerator) GenerateForLanguage(pattern string, language string, data map[string]interface{}) (string, error) {
	rules := cg.kb.GetRulesForPattern(pattern)

	// Filter for language
	var langRules []*kb.Rule
	for _, rule := range rules {
		if rule.Language == language {
			langRules = append(langRules, rule)
		}
	}

	if len(langRules) == 0 {
		return "", fmt.Errorf("no rules found for pattern %q in language %q", pattern, language)
	}

	// Prefer verified
	rule := langRules[0]
	for _, r := range langRules {
		if r.Verified {
			rule = r
			break
		}
	}

	return cg.GenerateFromRule(rule, data)
}

// ValidateRuleTemplate checks if a template is valid
func (cg *CodeGenerator) ValidateRuleTemplate(templateStr string) error {
	_, err := template.New("validate").Parse(templateStr)
	return err
}
