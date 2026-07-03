package engine

import (
	"os/exec"
	"strings"
	"testing"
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
