package kb

import (
	"testing"
)

func TestAddRule(t *testing.T) {
	kb := New()
	rule := &Rule{
		ID:       "error_check_v1",
		Name:     "Error Check Pattern",
		Pattern:  "error_handler",
		Template: `if {{.ErrorVar}} != nil { return {{.ErrorVar}} }`,
		Verified: true,
		Language: "go",
	}

	err := kb.AddRule(rule)
	if err != nil {
		t.Fatalf("AddRule failed: %v", err)
	}

	// Should not allow duplicate
	err = kb.AddRule(rule)
	if err == nil {
		t.Error("expected error for duplicate rule, got nil")
	}
}

func TestAddRule_NoID(t *testing.T) {
	kb := New()
	rule := &Rule{
		Name:     "No ID Rule",
		Pattern:  "test",
		Template: "code",
	}

	err := kb.AddRule(rule)
	if err == nil {
		t.Error("expected error for rule with no ID")
	}
}

func TestGetRule(t *testing.T) {
	kb := New()
	rule := &Rule{
		ID:       "test_rule",
		Name:     "Test Rule",
		Pattern:  "test",
		Template: "template",
		Verified: true,
		Language: "go",
	}

	kb.AddRule(rule)

	retrieved, err := kb.GetRule("test_rule")
	if err != nil {
		t.Fatalf("GetRule failed: %v", err)
	}

	if retrieved.Name != "Test Rule" {
		t.Errorf("expected name 'Test Rule', got %q", retrieved.Name)
	}
}

func TestGetRule_NotFound(t *testing.T) {
	kb := New()

	_, err := kb.GetRule("nonexistent")
	if err == nil {
		t.Error("expected error for nonexistent rule")
	}
}

func TestGetRulesForPattern(t *testing.T) {
	kb := New()

	rule1 := &Rule{ID: "r1", Pattern: "error_handler", Language: "go"}
	rule2 := &Rule{ID: "r2", Pattern: "error_handler", Language: "go"}
	rule3 := &Rule{ID: "r3", Pattern: "interface_impl", Language: "go"}

	kb.AddRule(rule1)
	kb.AddRule(rule2)
	kb.AddRule(rule3)

	patterns := kb.GetRulesForPattern("error_handler")
	if len(patterns) != 2 {
		t.Errorf("expected 2 rules, got %d", len(patterns))
	}

	patterns = kb.GetRulesForPattern("nonexistent")
	if len(patterns) != 0 {
		t.Errorf("expected 0 rules for nonexistent pattern, got %d", len(patterns))
	}
}

func TestGetRulesForLanguage(t *testing.T) {
	kb := New()

	goRule := &Rule{ID: "go1", Pattern: "error_handler", Language: "go"}
	tsRule := &Rule{ID: "ts1", Pattern: "error_handler", Language: "ts"}
	goRule2 := &Rule{ID: "go2", Pattern: "interface_impl", Language: "go"}

	kb.AddRule(goRule)
	kb.AddRule(tsRule)
	kb.AddRule(goRule2)

	goRules := kb.GetRulesForLanguage("go")
	if len(goRules) != 2 {
		t.Errorf("expected 2 Go rules, got %d", len(goRules))
	}

	tsRules := kb.GetRulesForLanguage("ts")
	if len(tsRules) != 1 {
		t.Errorf("expected 1 TS rule, got %d", len(tsRules))
	}
}

func TestAddExample(t *testing.T) {
	kb := New()

	example1 := `if err != nil { return err }`
	example2 := `if err != nil { log.Fatal(err) }`

	kb.AddExample("error_handler", example1)
	kb.AddExample("error_handler", example2)

	examples := kb.GetExamples("error_handler")
	if len(examples) != 2 {
		t.Errorf("expected 2 examples, got %d", len(examples))
	}

	if examples[0] != example1 {
		t.Errorf("expected first example to be %q, got %q", example1, examples[0])
	}
}

func TestDeleteRule(t *testing.T) {
	kb := New()

	rule := &Rule{
		ID:       "delete_me",
		Pattern:  "test",
		Template: "code",
	}

	kb.AddRule(rule)
	if kb.RuleCount() != 1 {
		t.Errorf("expected 1 rule, got %d", kb.RuleCount())
	}

	err := kb.DeleteRule("delete_me")
	if err != nil {
		t.Fatalf("DeleteRule failed: %v", err)
	}

	if kb.RuleCount() != 0 {
		t.Errorf("expected 0 rules after deletion, got %d", kb.RuleCount())
	}
}

func TestDeleteRule_NotFound(t *testing.T) {
	kb := New()

	err := kb.DeleteRule("nonexistent")
	if err == nil {
		t.Error("expected error when deleting nonexistent rule")
	}
}

func TestRuleCount(t *testing.T) {
	kb := New()

	if kb.RuleCount() != 0 {
		t.Errorf("expected 0 rules initially, got %d", kb.RuleCount())
	}

	kb.AddRule(&Rule{ID: "r1", Pattern: "test"})
	if kb.RuleCount() != 1 {
		t.Errorf("expected 1 rule, got %d", kb.RuleCount())
	}

	kb.AddRule(&Rule{ID: "r2", Pattern: "test"})
	if kb.RuleCount() != 2 {
		t.Errorf("expected 2 rules, got %d", kb.RuleCount())
	}
}

func TestAllRules(t *testing.T) {
	kb := New()

	kb.AddRule(&Rule{ID: "r1", Pattern: "test", Language: "go"})
	kb.AddRule(&Rule{ID: "r2", Pattern: "test", Language: "ts"})

	all := kb.AllRules()
	if len(all) != 2 {
		t.Errorf("expected 2 rules, got %d", len(all))
	}
}

func TestConcurrentAddRule(t *testing.T) {
	kb := New()

	// Add rules concurrently to test mutex
	done := make(chan bool, 2)

	go func() {
		kb.AddRule(&Rule{ID: "r1", Pattern: "test"})
		done <- true
	}()

	go func() {
		kb.AddRule(&Rule{ID: "r2", Pattern: "test"})
		done <- true
	}()

	<-done
	<-done

	if kb.RuleCount() != 2 {
		t.Errorf("expected 2 rules after concurrent adds, got %d", kb.RuleCount())
	}
}
