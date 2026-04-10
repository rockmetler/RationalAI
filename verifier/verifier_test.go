package verifier

import (
	"os"
	"testing"
)

func TestNew(t *testing.T) {
	tempDir := t.TempDir()

	v, err := New(tempDir)
	if err != nil {
		t.Fatalf("New failed: %v", err)
	}

	if v == nil {
		t.Error("expected verifier, got nil")
	}
}

func TestCompileGoCode_ValidCode(t *testing.T) {
	tempDir := t.TempDir()
	v, err := New(tempDir)
	if err != nil {
		t.Fatalf("New failed: %v", err)
	}

	code := `package main

func Add(a, b int) int {
	return a + b
}
`

	result := v.CompileGoCode("test.go", code)
	
	if !result.CompileOK {
		t.Errorf("expected compile to succeed, error: %s", result.Error)
	}

	if result.Code != code {
		t.Error("expected code to be preserved")
	}
}

func TestCompileGoCode_InvalidCode(t *testing.T) {
	tempDir := t.TempDir()
	v, err := New(tempDir)
	if err != nil {
		t.Fatalf("New failed: %v", err)
	}

	code := `package main

func Broken(
`

	result := v.CompileGoCode("broken.go", code)
	
	if result.CompileOK {
		t.Error("expected compile to fail for invalid code")
	}

	if result.Error == "" {
		t.Error("expected error message for invalid code")
	}
}

func TestCompileGoCode_DefaultFilename(t *testing.T) {
	tempDir := t.TempDir()
	v, err := New(tempDir)
	if err != nil {
		t.Fatalf("New failed: %v", err)
	}

	code := `package main

func main() {}
`

	result := v.CompileGoCode("", code)
	
	// Should succeed (uses default filename)
	if !result.CompileOK {
		t.Errorf("expected compile to succeed with default filename, error: %s", result.Error)
	}
}

func TestCheckSyntax_Valid(t *testing.T) {
	tempDir := t.TempDir()
	v, err := New(tempDir)
	if err != nil {
		t.Fatalf("New failed: %v", err)
	}

	code := `package main

import "fmt"

func main() {
	fmt.Println("Hello")
}
`

	err = v.CheckSyntax(code)
	if err != nil {
		t.Errorf("expected syntax check to pass, got error: %v", err)
	}
}

func TestCheckSyntax_Invalid(t *testing.T) {
	tempDir := t.TempDir()
	v, err := New(tempDir)
	if err != nil {
		t.Fatalf("New failed: %v", err)
	}

	code := `package main

func broken {
`

	err = v.CheckSyntax(code)
	if err == nil {
		t.Error("expected syntax check to fail for invalid code")
	}
}

func TestCleanup(t *testing.T) {
	tempDir := t.TempDir()
	
	// Create a file in temp dir
	testFile := tempDir + "/test.txt"
	if err := os.WriteFile(testFile, []byte("test"), 0644); err != nil {
		t.Fatalf("failed to create test file: %v", err)
	}

	v := &Verifier{tempDir: tempDir}
	
	// File should exist
	if _, err := os.Stat(testFile); err != nil {
		t.Fatalf("test file should exist before cleanup: %v", err)
	}

	err := v.Cleanup()
	if err != nil {
		t.Fatalf("Cleanup failed: %v", err)
	}

	// Directory should be removed
	if _, err := os.Stat(tempDir); err == nil {
		t.Error("temp directory should be removed after cleanup")
	}
}

func TestVerificationResult(t *testing.T) {
	result := &VerificationResult{
		CompileOK: true,
		TestsPass: false,
		Error:     "some error",
		Output:    "some output",
		Code:      "package main",
	}

	if !result.CompileOK {
		t.Error("CompileOK should be true")
	}

	if result.TestsPass {
		t.Error("TestsPass should be false")
	}

	if result.Error != "some error" {
		t.Errorf("Error should be 'some error', got %q", result.Error)
	}
}
