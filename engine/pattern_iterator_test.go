package engine

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestDeriveExtension(t *testing.T) {
	tests := []struct {
		language string
		expected string
	}{
		{"go", "go"},
		{"csharp", "cs"},
		{"c#", "cs"},
		{"python", "py"},
		{"typescript", "ts"},
	}

	pi := NewPatternIterator(nil, "")
	for _, tt := range tests {
		got := pi.deriveExtension(tt.language)
		if got != tt.expected {
			t.Errorf("deriveExtension(%s) = %s, want %s", tt.language, got, tt.expected)
		}
	}
}

func TestBuildInitialPromptContainsLanguageAndPattern(t *testing.T) {
	pi := NewPatternIterator(nil, "")
	req := PatternRequest{
		Language:    "go",
		PatternName: "strategy",
		Description: "Strategy pattern for algorithm selection",
	}

	prompt := pi.buildInitialPrompt(req, "")

	if !strings.Contains(prompt, "go") {
		t.Errorf("initial prompt missing language 'go'")
	}
	if !strings.Contains(prompt, "strategy") {
		t.Errorf("initial prompt missing pattern name 'strategy'")
	}
	if !strings.Contains(prompt, "Strategy pattern") {
		t.Errorf("initial prompt missing description")
	}
}

func TestBuildRetryPromptContainsErrorStage(t *testing.T) {
	pi := NewPatternIterator(nil, "")
	req := PatternRequest{
		Language:    "go",
		PatternName: "observer",
		Description: "Observer pattern",
	}
	lastErr := IterationError{
		Iteration:  2,
		Stage:      "compile",
		Summary:    "undefined variable",
		FullOutput: "compile error: undefined",
	}

	prompt := pi.buildRetryPrompt(req, "old template", lastErr)

	if !strings.Contains(prompt, "compile") {
		t.Errorf("retry prompt missing stage 'compile'")
	}
	if !strings.Contains(prompt, "undefined variable") {
		t.Errorf("retry prompt missing error summary")
	}
}

func TestWritePatternFile(t *testing.T) {
	tmpDir := t.TempDir()
	tmpPatternsDir := filepath.Join(tmpDir, "patterns")
	os.MkdirAll(tmpPatternsDir, 0755)

	pi := NewPatternIterator(nil, tmpPatternsDir)
	req := PatternRequest{
		Language:    "go",
		PatternName: "factory",
	}
	content := "package main\n\ntype {{.Name}} struct {}"

	err := pi.writePatternFile(req, content)
	if err != nil {
		t.Fatalf("writePatternFile failed: %v", err)
	}

	expectedPath := filepath.Join(tmpPatternsDir, "go", "factory.go.tmpl")
	if _, err := os.Stat(expectedPath); os.IsNotExist(err) {
		t.Errorf("expected pattern file not created at %s", expectedPath)
	}

	// Verify content
	fileContent, err := os.ReadFile(expectedPath)
	if err != nil {
		t.Fatalf("failed to read written file: %v", err)
	}
	if string(fileContent) != content {
		t.Errorf("written content mismatch. got %q, want %q", string(fileContent), content)
	}
}

func TestWritePatternFileRoutesLogicGateToLogicDir(t *testing.T) {
	tmpDir := t.TempDir()
	tmpPatternsDir := filepath.Join(tmpDir, "patterns")
	os.MkdirAll(tmpPatternsDir, 0755)

	pi := NewPatternIterator(nil, tmpPatternsDir)
	req := PatternRequest{
		Language:    "go",
		PatternName: "if_else",
		IsLogicGate: true,
	}
	content := "{{.Field}} = {{.TrueValue}}"

	if err := pi.writePatternFile(req, content); err != nil {
		t.Fatalf("writePatternFile failed: %v", err)
	}

	expectedPath := filepath.Join(tmpPatternsDir, "go", "logic", "if_else.go.tmpl")
	if _, err := os.Stat(expectedPath); os.IsNotExist(err) {
		t.Errorf("expected logic-gate pattern file created at %s", expectedPath)
	}

	notExpectedPath := filepath.Join(tmpPatternsDir, "go", "if_else.go.tmpl")
	if _, err := os.Stat(notExpectedPath); err == nil {
		t.Errorf("logic-gate pattern should not be written to top-level language dir %s", notExpectedPath)
	}
}

func TestBuildRetryPromptContainsTestStage(t *testing.T) {
	pi := NewPatternIterator(nil, "")
	req := PatternRequest{
		Language:    "go",
		PatternName: "if_else",
		Description: "If/else logic gate",
	}
	lastErr := IterationError{
		Iteration:  2,
		Stage:      "test",
		Summary:    "expected Field == TrueValue, got false",
		FullOutput: "--- FAIL: TestIfElseGate",
	}

	prompt := pi.buildRetryPrompt(req, "old template", lastErr)

	if !strings.Contains(prompt, "property test") {
		t.Errorf("retry prompt missing 'test' stage guidance")
	}
	if !strings.Contains(prompt, "expected Field == TrueValue, got false") {
		t.Errorf("retry prompt missing error summary")
	}
}

func TestFindExamplePatternFallback(t *testing.T) {
	tmpDir := t.TempDir()
	tmpPatternsDir := filepath.Join(tmpDir, "patterns")
	os.MkdirAll(filepath.Join(tmpPatternsDir, "go"), 0755)

	pi := NewPatternIterator(nil, tmpPatternsDir)

	// No examples exist
	example := pi.findExamplePattern("go")
	if example != "" {
		t.Errorf("expected empty string when no examples found, got %q", example)
	}

	// Create a models file
	modelsPath := filepath.Join(tmpPatternsDir, "go", "models.go.tmpl")
	os.WriteFile(modelsPath, []byte("type User struct {}"), 0644)

	example = pi.findExamplePattern("go")
	if !strings.Contains(example, "User") {
		t.Errorf("expected to find models content in example")
	}
}
