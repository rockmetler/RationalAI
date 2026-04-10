package extractor

import (
	"go/parser"
	"go/token"
	"testing"
)

func TestExtractFunctionPatterns_ErrorHandler(t *testing.T) {
	src := `package main

func SafeRead() error {
	data, err := ioutil.ReadFile("test.txt")
	if err != nil {
		return err
	}
	return nil
}
`
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "", src, 0)
	if err != nil {
		t.Fatalf("parse error: %v", err)
	}

	extractor := New()
	patterns := extractor.ExtractFunctionPatterns(file)

	if len(patterns) == 0 {
		t.Fatal("expected to find patterns, got none")
	}

	pattern := patterns[0]
	if pattern.Kind != "error_handler" {
		t.Errorf("expected kind 'error_handler', got %q", pattern.Kind)
	}

	if !pattern.HasErrorReturn {
		t.Error("expected HasErrorReturn to be true")
	}

	if !pattern.HasErrorCheck {
		t.Error("expected HasErrorCheck to be true")
	}
}

func TestExtractFunctionPatterns_MultiplePatterns(t *testing.T) {
	src := `package main

func Add(a, b int) int {
	return a + b
}

func Process() error {
	if err := someFunc(); err != nil {
		return err
	}
	return nil
}

func PrintHello() {
	println("hello")
}
`
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "", src, 0)
	if err != nil {
		t.Fatalf("parse error: %v", err)
	}

	extractor := New()
	patterns := extractor.ExtractFunctionPatterns(file)

	if len(patterns) != 3 {
		t.Errorf("expected 3 patterns, got %d", len(patterns))
	}

	// Check that error handler pattern was identified
	foundErrorHandler := false
	for _, p := range patterns {
		if p.Kind == "error_handler" {
			foundErrorHandler = true
		}
	}

	if !foundErrorHandler {
		t.Error("expected to find error_handler pattern")
	}
}

func TestExtractInterfacePatterns(t *testing.T) {
	src := `package main

type Reader interface {
	Read(p []byte) (n int, err error)
	Close() error
}

type Writer interface {
	Write(p []byte) (n int, err error)
	Close() error
}
`
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "", src, 0)
	if err != nil {
		t.Fatalf("parse error: %v", err)
	}

	extractor := New()
	patterns := extractor.ExtractInterfacePatterns(file)

	if len(patterns) != 2 {
		t.Errorf("expected 2 interface patterns, got %d", len(patterns))
	}

	if patterns[0].Kind != "interface" {
		t.Errorf("expected kind 'interface', got %q", patterns[0].Kind)
	}
}

func TestExtractFunctionPatterns_SimpleFunction(t *testing.T) {
	src := `package main

func SimpleFunc() {
	println("no error handling")
}
`
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "", src, 0)
	if err != nil {
		t.Fatalf("parse error: %v", err)
	}

	extractor := New()
	patterns := extractor.ExtractFunctionPatterns(file)

	pattern := patterns[0]
	if pattern.HasErrorCheck {
		t.Error("expected HasErrorCheck to be false for simple function")
	}

	if pattern.HasErrorReturn {
		t.Error("expected HasErrorReturn to be false")
	}
}

func TestAddPattern(t *testing.T) {
	extractor := New()

	pattern := &Pattern{
		Name: "test_pattern",
		Kind: "function",
	}

	extractor.AddPattern(pattern)
	all := extractor.GetAllPatterns()

	if len(all) != 1 {
		t.Errorf("expected 1 pattern, got %d", len(all))
	}

	if all[0].Name != "test_pattern" {
		t.Errorf("expected pattern name 'test_pattern', got %q", all[0].Name)
	}
}
