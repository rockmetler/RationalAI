package workers

import (
	"testing"

	"codegen/library"
)

// TestLogicRuleContextPatternIDPopulated verifies that renderLogicRuleSnippet
// (via ConvertToEntityContextsWithLogic) records which logic-gate pattern ID
// produced Snippet, not just the rendered string.
func TestLogicRuleContextPatternIDPopulated(t *testing.T) {
	type Rule struct {
		Kind       string
		Field      string
		Expression string
		TrueValue  string
		FalseValue string
	}
	type Field struct {
		Name  string
		Type  string
		Rules []*Rule
	}
	type Entity struct {
		Name   string
		Fields []*Field
	}

	entities := []*Entity{
		{
			Name: "Car",
			Fields: []*Field{
				{
					Name: "legacy",
					Type: "bool",
					Rules: []*Rule{
						{Kind: "computed", Field: "legacy", Expression: "Year < 2010", TrueValue: "true", FalseValue: "false"},
					},
				},
			},
		},
	}

	lib := library.NewWithDiskPatterns("../patterns")

	contexts := ConvertToEntityContextsWithLogic(entities, lib, "go")
	if len(contexts) != 1 {
		t.Fatalf("expected 1 entity context, got %d", len(contexts))
	}
	if len(contexts[0].Fields) != 1 {
		t.Fatalf("expected 1 field context, got %d", len(contexts[0].Fields))
	}
	field := contexts[0].Fields[0]
	if len(field.Rules) != 1 {
		t.Fatalf("expected 1 rendered rule, got %d", len(field.Rules))
	}

	rule := field.Rules[0]
	if rule.PatternID != "if_else" {
		t.Errorf("expected PatternID 'if_else' (no matcher -> heuristic fallback with else branch), got %q", rule.PatternID)
	}
	if rule.Snippet == "" {
		t.Errorf("expected non-empty rendered Snippet")
	}
}
