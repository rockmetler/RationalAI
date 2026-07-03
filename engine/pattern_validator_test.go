package engine

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"text/template"

	"codegen/workers"
)

func TestValidateTemplateSyntaxError(t *testing.T) {
	// Broken template: unclosed if
	broken := `{{if .Name}} some content`

	result := validateTemplate(broken)
	if result.Passed {
		t.Errorf("expected validation to fail for broken template")
	}
	if result.Stage != "template_syntax" {
		t.Errorf("expected stage 'template_syntax', got %s", result.Stage)
	}
	if result.Summary == "" {
		t.Errorf("expected error summary, got empty")
	}
}

func TestValidateTemplateRenderSuccess(t *testing.T) {
	// Valid minimal template
	valid := `Hello {{.Name}}`

	result := validateTemplate(valid)
	if !result.Passed {
		t.Errorf("expected validation to pass for valid template, got: %s", result.Summary)
	}
}

func TestValidateTemplateRenderWithRange(t *testing.T) {
	// Template using range over Entities
	valid := `{{range .Entities}}type {{.Name}} struct {}{{end}}`

	result := validateTemplate(valid)
	if !result.Passed {
		t.Errorf("expected validation to pass for template with range, got: %s", result.Summary)
	}
}

func TestValidateCompileGoValid(t *testing.T) {
	// Skip if go is not available
	if _, err := exec.LookPath("go"); err != nil {
		t.Skip("go not on PATH")
	}

	tmpDir := t.TempDir()
	// Simple library package (not main, so no main() required)
	content := `package probe

type Strategy struct {
	Name string
}
`

	result := validateCompile(content, "go", "go", tmpDir)
	if !result.Passed {
		t.Errorf("expected valid Go code to compile, got: %s", result.Summary)
	}
}

func TestValidateCompileGoInvalid(t *testing.T) {
	// Skip if go is not available
	if _, err := exec.LookPath("go"); err != nil {
		t.Skip("go not on PATH")
	}

	tmpDir := t.TempDir()
	// Invalid Go: syntax error
	content := `package main

func Strategy( {
	return "broken"
}
`

	result := validateCompile(content, "go", "go", tmpDir)
	if result.Passed {
		t.Errorf("expected invalid Go code to fail compilation")
	}
	if result.Stage != "compile" {
		t.Errorf("expected stage 'compile', got %s", result.Stage)
	}
}

func TestValidateCompilePythonValid(t *testing.T) {
	// Skip if python is not available
	if _, err := exec.LookPath("python"); err != nil {
		t.Skip("python not on PATH")
	}

	tmpDir := t.TempDir()
	content := `class Strategy:
    def execute(self):
        return "result"
`

	result := validateCompile(content, "python", "py", tmpDir)
	if !result.Passed {
		t.Errorf("expected valid Python code to compile, got: %s", result.Summary)
	}
}

func TestValidateLintGoSkipsIfNotInstalled(t *testing.T) {
	// If golangci-lint is not installed, it should gracefully skip
	tmpDir := t.TempDir()

	// Don't pre-create any golangci-lint, so the linter will skip
	result := validateLint("go", tmpDir)

	// Should succeed with "skipped" message
	if !result.Passed {
		t.Errorf("expected graceful skip when linter not installed, got: %s", result.Summary)
	}
	if !strings.Contains(result.Summary, "skipped") {
		t.Errorf("expected summary to mention 'skipped', got: %s", result.Summary)
	}
}

func TestValidateLintPythonSkipsIfNotInstalled(t *testing.T) {
	tmpDir := t.TempDir()

	result := validateLint("python", tmpDir)

	// Should succeed with "skipped" message
	if !result.Passed {
		t.Errorf("expected graceful skip when linter not installed, got: %s", result.Summary)
	}
	if !strings.Contains(result.Summary, "skipped") {
		t.Errorf("expected summary to mention 'skipped', got: %s", result.Summary)
	}
}

func TestValidateLintTypeScriptSkipsIfNotInstalled(t *testing.T) {
	// Only run this test if npx is not available; otherwise skip
	if _, err := exec.LookPath("npx"); err == nil {
		t.Skip("npx is available, skipping skip test")
	}

	tmpDir := t.TempDir()
	result := validateLint("typescript", tmpDir)

	// Should succeed with "skipped" message
	if !result.Passed {
		t.Errorf("expected graceful skip when linter not installed, got: %s", result.Summary)
	}
	if !strings.Contains(result.Summary, "skipped") {
		t.Errorf("expected summary to mention 'skipped', got: %s", result.Summary)
	}
}

func TestRenderLogicSnippetForBool(t *testing.T) {
	snippet := `if {{.Expression}} { {{.Field}} = {{.TrueValue}} } else { {{.Field}} = {{.FalseValue}} }`
	ruleData := map[string]string{
		"Field":      "id",
		"Expression": "x > 0",
		"TrueValue":  "true",
		"FalseValue": "false",
	}

	trueRendered, err := renderLogicSnippetForBool(snippet, ruleData, true)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(trueRendered, "if true {") {
		t.Errorf("expected Expression forced to literal true, got: %s", trueRendered)
	}
	if strings.Contains(trueRendered, "x > 0") {
		t.Errorf("expected original Expression to be replaced, got: %s", trueRendered)
	}

	falseRendered, err := renderLogicSnippetForBool(snippet, ruleData, false)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(falseRendered, "if false {") {
		t.Errorf("expected Expression forced to literal false, got: %s", falseRendered)
	}

	// Original ruleData must be untouched (no aliasing bug)
	if ruleData["Expression"] != "x > 0" {
		t.Errorf("renderLogicSnippetForBool mutated caller's ruleData")
	}
}

func TestValidateLogicGateTestSkipsNonGoLanguage(t *testing.T) {
	req := PatternRequest{Language: "python", PatternName: "if_else"}
	result := validateLogicGateTest(req, "content", "py", t.TempDir(), "../patterns")
	if !result.Passed {
		t.Errorf("expected skip (Passed) for non-Go language, got: %s", result.Summary)
	}
}

func TestValidateLogicGateTestSkipsUnknownPatternName(t *testing.T) {
	req := PatternRequest{Language: "go", PatternName: "strategy"}
	result := validateLogicGateTest(req, "content", "go", t.TempDir(), "../patterns")
	if !result.Passed {
		t.Errorf("expected skip (Passed) for non-logic-gate pattern name, got: %s", result.Summary)
	}
}

func TestValidateLogicGateTestFailsWhenTestPatternMissing(t *testing.T) {
	tmpPatternsDir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(tmpPatternsDir, "go", "logic"), 0755); err != nil {
		t.Fatal(err)
	}

	req := PatternRequest{Language: "go", PatternName: "if_else", IsLogicGate: true}
	result := validateLogicGateTest(req, "if {{.Expression}} { {{.Field}} = {{.TrueValue}} }", "go", t.TempDir(), tmpPatternsDir)
	if result.Passed {
		t.Errorf("expected hard failure when linked test pattern is missing")
	}
	if result.Stage != "test" {
		t.Errorf("expected stage 'test', got %s", result.Stage)
	}
}

func TestValidateLogicGateTestPassesForFixedIfElse(t *testing.T) {
	if _, err := exec.LookPath("go"); err != nil {
		t.Skip("go not on PATH")
	}

	content, err := os.ReadFile("../patterns/go/logic/if_else.go.tmpl")
	if err != nil {
		t.Fatalf("failed to read shipped if_else.go.tmpl: %v", err)
	}

	tmpDir := t.TempDir()
	req := PatternRequest{Language: "go", PatternName: "if_else", IsLogicGate: true}

	compileResult := validateCompile(wrapLogicGateForValidation(string(content)), "go", "go", tmpDir)
	if !compileResult.Passed {
		t.Fatalf("expected wrapped if_else content to compile, got: %s\n%s", compileResult.Summary, compileResult.FullOutput)
	}

	result := validateLogicGateTest(req, string(content), "go", tmpDir, "../patterns")
	if !result.Passed {
		t.Errorf("expected fixed if_else.go.tmpl to pass its linked property test, got: %s\n%s", result.Summary, result.FullOutput)
	}
}

func TestValidateLogicGateTestCatchesTernaryRegression(t *testing.T) {
	if _, err := exec.LookPath("go"); err != nil {
		t.Skip("go not on PATH")
	}

	// The original, broken ternary content -- pinned here as a regression
	// check so this bug can't silently reappear. It's caught at the compile
	// gate already (invalid ".(type of ...)" syntax), before the new test
	// gate would even run.
	broken := `{{.Field}} = func() interface{} {
	if {{.Expression}} {
		return {{.TrueValue}}
	}
	return {{.FalseValue}}
}().(type of {{.Field}})`

	tmpDir := t.TempDir()
	result := validateCompile(wrapLogicGateForValidation(broken), "go", "go", tmpDir)
	if result.Passed {
		t.Errorf("expected the original broken ternary content to fail compilation")
	}
}

// TestModelsAndValidatorsCompileTogetherWithRealRule is a regression pin for
// a bug found while building the logic-gate test gate: models.go.tmpl and
// validators.go.tmpl are two halves of the same generated package (models.go
// declares the struct + calls Validate{{.Name}}, which validators.go.tmpl
// defines), but the pattern-authoring compile gate only ever validated them
// in isolation, so a real business rule (patternFixture's "name" field Rule)
// never actually got compiled as part of a real package until now. This
// pins that the two shipped templates compile together with a real rule
// attached, which requires validators.go.tmpl to alias fields as locals
// (rules reference bare field names, not t.FieldName) and models.go.tmpl to
// call Validate{{.Name}} with a pointer so field mutations from computed
// rules actually take effect on the caller's struct.
func TestModelsAndValidatorsCompileTogetherWithRealRule(t *testing.T) {
	if _, err := exec.LookPath("go"); err != nil {
		t.Skip("go not on PATH")
	}

	tmpDir := t.TempDir()
	if err := os.WriteFile(filepath.Join(tmpDir, "go.mod"), []byte(goModStub), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(tmpDir, "main.go"), []byte("package main\n\nfunc main() {}\n"), 0644); err != nil {
		t.Fatal(err)
	}

	for _, pair := range []struct{ src, dst string }{
		{"../patterns/go/models.go.tmpl", "models.go"},
		{"../patterns/go/validators.go.tmpl", "validators.go"},
	} {
		content, err := os.ReadFile(pair.src)
		if err != nil {
			t.Fatalf("read %s: %v", pair.src, err)
		}
		tmpl, err := template.New("probe").Funcs(workers.FuncMap).Parse(string(content))
		if err != nil {
			t.Fatalf("%s: parse: %v", pair.src, err)
		}
		var buf bytes.Buffer
		if err := tmpl.Execute(&buf, patternFixture); err != nil {
			t.Fatalf("%s: execute: %v", pair.src, err)
		}
		if err := os.WriteFile(filepath.Join(tmpDir, pair.dst), buf.Bytes(), 0644); err != nil {
			t.Fatal(err)
		}
	}

	cmd := exec.Command("go", "build", ".")
	cmd.Dir = tmpDir
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("models.go + validators.go failed to compile together with a real business rule attached: %s\n%s", err, out)
	}
}

func TestFirstLine(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"single line", "single line"},
		{"first line\nsecond line", "first line"},
		{"line1\n\nline3", "line1"},
		{"", ""},
	}

	for _, tt := range tests {
		got := firstLine(tt.input)
		if got != tt.expected {
			t.Errorf("firstLine(%q) = %q, want %q", tt.input, got, tt.expected)
		}
	}
}
