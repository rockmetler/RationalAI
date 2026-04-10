package main

import (
	"testing"

	"codegen/extractor"
	"codegen/generator"
	"codegen/kb"
	"codegen/parser"
	"codegen/verifier"
)

// TestFullPipeline_ParseToGenerate tests the complete flow
func TestFullPipeline_ParseToGenerate(t *testing.T) {
	// Step 1: Parse
	src := `package main

import "fmt"

func SafeRead() error {
	data, err := ioutil.ReadFile("test.txt")
	if err != nil {
		return err
	}
	fmt.Println(string(data))
	return nil
}

func Simple() {
	println("no error handling")
}
`

	parsed, err := parser.ParseGoString(src)
	if err != nil {
		t.Fatalf("parse failed: %v", err)
	}

	if parsed.GetFunctionCount() != 2 {
		t.Errorf("expected 2 functions, got %d", parsed.GetFunctionCount())
	}

	// Step 2: Extract patterns
	ext := extractor.New()
	patterns := ext.ExtractFunctionPatterns(parsed.File)

	if len(patterns) != 2 {
		t.Errorf("expected 2 patterns, got %d", len(patterns))
	}

	// Should have found error handler
	foundErrorHandler := false
	for _, p := range patterns {
		if p.Kind == "error_handler" {
			foundErrorHandler = true
		}
	}

	if !foundErrorHandler {
		t.Error("expected error_handler pattern")
	}

	// Step 3: Knowledge Base + rules
	knowledge := kb.New()
	errorRule := &kb.Rule{
		ID:       "error_v1",
		Pattern:  "error_handler",
		Template: `if {{.Err}} != nil { return {{.Err}} }`,
		Verified: true,
		Language: "go",
	}
	knowledge.AddRule(errorRule)

	// Step 4: Generate
	gen := generator.New(knowledge)
	generated, err := gen.GenerateFromPattern("error_handler", map[string]interface{}{
		"Err": "err",
	})

	if err != nil {
		t.Fatalf("generation failed: %v", err)
	}

	if generated != "if err != nil { return err }" {
		t.Errorf("unexpected generated code: %s", generated)
	}

	// Step 5: Verify
	tempDir := t.TempDir()
	verifier, err := verifier.New(tempDir)
	if err != nil {
		t.Fatalf("verifier init failed: %v", err)
	}
	defer verifier.Cleanup()

	verifyResult := verifier.CompileGoCode("test.go", generated)
	if !verifyResult.CompileOK {
		t.Errorf("compilation failed: %s", verifyResult.Error)
	}
}

// TestIntegration_MultiplePatterns tests handling multiple pattern types
func TestIntegration_MultiplePatterns(t *testing.T) {
	src := `package main

type Reader interface {
	Read(p []byte) (n int, err error)
}

func ProcessError() error {
	if err := doSomething(); err != nil {
		return err
	}
	return nil
}

func NoError() int {
	return 42
}
`

	parsed, err := parser.ParseGoString(src)
	if err != nil {
		t.Fatalf("parse failed: %v", err)
	}

	ext := extractor.New()
	funcPatterns := ext.ExtractFunctionPatterns(parsed.File)
	ifacePatterns := ext.ExtractInterfacePatterns(parsed.File)

	if len(funcPatterns) != 2 {
		t.Errorf("expected 2 function patterns, got %d", len(funcPatterns))
	}

	if len(ifacePatterns) != 1 {
		t.Errorf("expected 1 interface pattern, got %d", len(ifacePatterns))
	}

	// Verify interface detection
	if ifacePatterns[0].Kind != "interface" {
		t.Errorf("expected interface kind, got %q", ifacePatterns[0].Kind)
	}

	// Verify error handler detection
	foundErrorHandler := false
	for _, p := range funcPatterns {
		if p.Kind == "error_handler" && p.HasErrorCheck {
			foundErrorHandler = true
		}
	}

	if !foundErrorHandler {
		t.Error("expected to find error handler with error check")
	}
}

// TestIntegration_LanguageSpecificGeneration tests multi-language generation
func TestIntegration_LanguageSpecificGeneration(t *testing.T) {
	knowledge := kb.New()

	// Add Go rule
	goRule := &kb.Rule{
		ID:       "error_go",
		Pattern:  "error_handler",
		Template: `if {{.Err}} != nil { return {{.Err}} }`,
		Language: "go",
		Verified: true,
	}

	// Add TypeScript rule
	tsRule := &kb.Rule{
		ID:       "error_ts",
		Pattern:  "error_handler",
		Template: `if ({{.Err}}) { throw {{.Err}}; }`,
		Language: "ts",
		Verified: true,
	}

	knowledge.AddRule(goRule)
	knowledge.AddRule(tsRule)

	gen := generator.New(knowledge)

	// Generate for Go
	goCode, err := gen.GenerateForLanguage("error_handler", "go", map[string]interface{}{
		"Err": "err",
	})
	if err != nil {
		t.Fatalf("Go generation failed: %v", err)
	}

	if goCode != "if err != nil { return err }" {
		t.Errorf("unexpected Go code: %s", goCode)
	}

	// Generate for TypeScript
	tsCode, err := gen.GenerateForLanguage("error_handler", "ts", map[string]interface{}{
		"Err": "error",
	})
	if err != nil {
		t.Fatalf("TS generation failed: %v", err)
	}

	if tsCode != "if (error) { throw error; }" {
		t.Errorf("unexpected TS code: %s", tsCode)
	}
}

// TestIntegration_KnowledgeBase_RuleMatching tests KB pattern matching
func TestIntegration_KnowledgeBase_RuleMatching(t *testing.T) {
	knowledge := kb.New()

	// Add multiple rules for same pattern
	rule1 := &kb.Rule{ID: "r1", Pattern: "error", Language: "go", Template: "template1", Verified: true}
	rule2 := &kb.Rule{ID: "r2", Pattern: "error", Language: "ts", Template: "template2", Verified: false}
	rule3 := &kb.Rule{ID: "r3", Pattern: "interface", Language: "go", Template: "template3", Verified: true}

	knowledge.AddRule(rule1)
	knowledge.AddRule(rule2)
	knowledge.AddRule(rule3)

	// Query by pattern
	errorRules := knowledge.GetRulesForPattern("error")
	if len(errorRules) != 2 {
		t.Errorf("expected 2 error rules, got %d", len(errorRules))
	}

	// Query by language
	goRules := knowledge.GetRulesForLanguage("go")
	if len(goRules) != 2 {
		t.Errorf("expected 2 Go rules, got %d", len(goRules))
	}

	// Add examples
	knowledge.AddExample("error", "if err != nil { return err }")
	knowledge.AddExample("error", "if err != nil { panic(err) }")

	examples := knowledge.GetExamples("error")
	if len(examples) != 2 {
		t.Errorf("expected 2 examples, got %d", len(examples))
	}
}

// TestIntegration_CodeGeneration_ComplexTemplate tests complex template usage
func TestIntegration_CodeGeneration_ComplexTemplate(t *testing.T) {
	knowledge := kb.New()

	funcTemplate := `func {{.FuncName}}({{.Params}}) {{.Returns}} {
	{{.Body}}
	{{.ErrorHandling}}
}`

	rule := &kb.Rule{
		ID:       "func_template",
		Pattern:  "function",
		Template: funcTemplate,
		Language: "go",
		Verified: true,
	}

	knowledge.AddRule(rule)
	gen := generator.New(knowledge)

	code, err := gen.GenerateFromPattern("function", map[string]interface{}{
		"FuncName":       "ReadFile",
		"Params":         "filename string",
		"Returns":        "[]byte, error",
		"Body":           "data, err := ioutil.ReadFile(filename)",
		"ErrorHandling":  "if err != nil { return nil, err }",
	})

	if err != nil {
		t.Fatalf("generation failed: %v", err)
	}

	if code == "" {
		t.Error("expected non-empty generated code")
	}
}
