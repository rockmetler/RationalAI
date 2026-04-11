package engine

import (
	"strings"
	"testing"

	"codegen/library"
)

func TestPatternValidatorDetectsMissingPatterns(t *testing.T) {
	lib := library.New()
	// Don't load patterns from disk - library will only have built-in snippets

	validator := NewPatternValidator(lib, "typescript")

	available, missing := validator.CheckAvailability()

	// Should have no TypeScript patterns (built-ins are Go only)
	if len(available) > 0 {
		t.Errorf("Expected no TypeScript patterns, got: %v", available)
	}

	if len(missing) == 0 {
		t.Error("Expected missing patterns for TypeScript, got none")
	}

	// Verify all required patterns are listed as missing
	for _, required := range RequiredPatterns {
		found := false
		for _, m := range missing {
			if m == required {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("Pattern %s should be in missing list", required)
		}
	}
}

func TestPatternGuidanceGeneratesHelpfulMessage(t *testing.T) {
	lib := library.New()
	validator := NewPatternValidator(lib, "python")

	guidance := validator.GenerateGuidance()

	// Verify guidance contains key information
	checks := []string{
		"Code Generation Guidance for python",
		"Missing patterns",
		"patterns/python/",
		"Once patterns are created",
		"handlers",
		"models",
		"schema",
		"validators",
	}

	for _, check := range checks {
		if !strings.Contains(guidance, check) {
			t.Errorf("Guidance message missing: %q", check)
		}
	}
}

func TestPatternGuidanceIncludesFileStructure(t *testing.T) {
	lib := library.New()
	validator := NewPatternValidator(lib, "csharp")

	guidance := validator.GenerateGuidance()

	// Verify file structure is shown
	if !strings.Contains(guidance, "Directory structure:") {
		t.Error("Guidance should include directory structure")
	}

	if !strings.Contains(guidance, "patterns/csharp/") {
		t.Error("Guidance should show csharp directory")
	}

	// Verify file extensions are language-appropriate
	if !strings.Contains(guidance, ".cs.tmpl") {
		t.Error("C# patterns should use .cs extension")
	}
}

func TestPatternGuidanceForGoWithMissingPatterns(t *testing.T) {
	lib := library.New()
	// Library is created with built-in Go patterns, but not loaded from disk
	// So we expect to find built-in patterns

	validator := NewPatternValidator(lib, "go")
	guidance := validator.GenerateGuidance()

	// Either all patterns are available (from built-ins) or some are missing
	// This test just verifies the guidance generation works
	if len(guidance) > 0 {
		// If guidance is generated, it should be helpful
		if !strings.Contains(guidance, "patterns/go/") {
			t.Error("Guidance should mention patterns directory")
		}
	}
}

func TestRequiredPatternsListIsComplete(t *testing.T) {
	expectedPatterns := []string{
		"handlers",
		"models",
		"schema",
		"validators",
		"main",
		"errors",
		"tests",
		"config",
	}

	if len(RequiredPatterns) != len(expectedPatterns) {
		t.Errorf("Expected %d required patterns, got %d", len(expectedPatterns), len(RequiredPatterns))
	}

	for _, expected := range expectedPatterns {
		found := false
		for _, actual := range RequiredPatterns {
			if expected == actual {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("Required pattern %q not found", expected)
		}
	}
}
