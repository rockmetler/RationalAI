package generator

import (
	"strings"
	"testing"

	"codegen/kb"
)

func TestGenerateFromPattern_Success(t *testing.T) {
	knowledge := kb.New()
	rule := &kb.Rule{
		ID:       "error_v1",
		Pattern:  "error_handler",
		Template: `if {{.ErrorVar}} != nil { return {{.ErrorVar}} }`,
		Verified: true,
		Language: "go",
	}
	knowledge.AddRule(rule)

	gen := New(knowledge)

	result, err := gen.GenerateFromPattern("error_handler", map[string]interface{}{
		"ErrorVar": "err",
	})

	if err != nil {
		t.Fatalf("GenerateFromPattern failed: %v", err)
	}

	if !strings.Contains(result, "if err != nil") {
		t.Errorf("expected error check in output, got: %s", result)
	}
}

func TestGenerateFromPattern_NoRules(t *testing.T) {
	knowledge := kb.New()
	gen := New(knowledge)

	_, err := gen.GenerateFromPattern("nonexistent", map[string]interface{}{})

	if err == nil {
		t.Error("expected error for nonexistent pattern, got nil")
	}
}

func TestGenerateFromPattern_PreferVerified(t *testing.T) {
	knowledge := kb.New()

	unverified := &kb.Rule{
		ID:       "unverified",
		Pattern:  "test",
		Template: `unverified code`,
		Verified: false,
		Language: "go",
	}

	verified := &kb.Rule{
		ID:       "verified",
		Pattern:  "test",
		Template: `verified code`,
		Verified: true,
		Language: "go",
	}

	knowledge.AddRule(unverified)
	knowledge.AddRule(verified)

	gen := New(knowledge)
	result, err := gen.GenerateFromPattern("test", map[string]interface{}{})

	if err != nil {
		t.Fatalf("GenerateFromPattern failed: %v", err)
	}

	if !strings.Contains(result, "verified") {
		t.Errorf("expected verified rule to be used, got: %s", result)
	}
}

func TestGenerateFromRule(t *testing.T) {
	rule := &kb.Rule{
		ID:       "test",
		Template: `func {{.FuncName}}() { {{.Body}} }`,
	}

	gen := New(kb.New())

	result, err := gen.GenerateFromRule(rule, map[string]interface{}{
		"FuncName": "MyFunc",
		"Body":     "println(\"hello\")",
	})

	if err != nil {
		t.Fatalf("GenerateFromRule failed: %v", err)
	}

	if !strings.Contains(result, "MyFunc") {
		t.Errorf("expected function name in output, got: %s", result)
	}
}

func TestGenerateFromRule_NilRule(t *testing.T) {
	gen := New(kb.New())

	_, err := gen.GenerateFromRule(nil, map[string]interface{}{})

	if err == nil {
		t.Error("expected error for nil rule")
	}
}

func TestGenerateForLanguage(t *testing.T) {
	knowledge := kb.New()

	goRule := &kb.Rule{
		ID:       "go_error",
		Pattern:  "error_handler",
		Template: `if {{.Err}} != nil { return {{.Err}} }`,
		Language: "go",
		Verified: true,
	}

	tsRule := &kb.Rule{
		ID:       "ts_error",
		Pattern:  "error_handler",
		Template: `if ({{.Err}}) { throw {{.Err}}; }`,
		Language: "ts",
		Verified: true,
	}

	knowledge.AddRule(goRule)
	knowledge.AddRule(tsRule)

	gen := New(knowledge)

	goResult, err := gen.GenerateForLanguage("error_handler", "go", map[string]interface{}{"Err": "err"})
	if err != nil {
		t.Fatalf("GenerateForLanguage failed: %v", err)
	}

	if !strings.Contains(goResult, "return") {
		t.Errorf("expected Go-style return, got: %s", goResult)
	}

	tsResult, err := gen.GenerateForLanguage("error_handler", "ts", map[string]interface{}{"Err": "error"})
	if err != nil {
		t.Fatalf("GenerateForLanguage failed: %v", err)
	}

	if !strings.Contains(tsResult, "throw") {
		t.Errorf("expected TypeScript-style throw, got: %s", tsResult)
	}
}

func TestGenerateForLanguage_NotFound(t *testing.T) {
	knowledge := kb.New()
	gen := New(knowledge)

	_, err := gen.GenerateForLanguage("pattern", "nonexistent_lang", map[string]interface{}{})

	if err == nil {
		t.Error("expected error for nonexistent language")
	}
}

func TestValidateRuleTemplate(t *testing.T) {
	gen := New(kb.New())

	validTemplate := `if {{.Err}} != nil { return }`
	err := gen.ValidateRuleTemplate(validTemplate)
	if err != nil {
		t.Errorf("expected valid template, got error: %v", err)
	}

	invalidTemplate := `if {{.Err} != nil { return }`
	err = gen.ValidateRuleTemplate(invalidTemplate)
	if err == nil {
		t.Error("expected error for invalid template")
	}
}

func TestGenerateFromPattern_ComplexTemplate(t *testing.T) {
	knowledge := kb.New()

	rule := &kb.Rule{
		ID:      "complex",
		Pattern: "function_generator",
		Template: `func {{.Name}}({{.Params}}) {{.Returns}} {
	{{.Body}}
}`,
		Language: "go",
		Verified: true,
	}

	knowledge.AddRule(rule)
	gen := New(knowledge)

	result, err := gen.GenerateFromPattern("function_generator", map[string]interface{}{
		"Name":    "Calculate",
		"Params":  "a, b int",
		"Returns": "int",
		"Body":    "return a + b",
	})

	if err != nil {
		t.Fatalf("GenerateFromPattern failed: %v", err)
	}

	if !strings.Contains(result, "func Calculate") {
		t.Errorf("expected function declaration, got: %s", result)
	}

	if !strings.Contains(result, "return a + b") {
		t.Errorf("expected body in output, got: %s", result)
	}
}
