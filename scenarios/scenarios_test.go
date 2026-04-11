package scenarios

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"codegen/generator"
	"codegen/kb"
	"codegen/verifier"
)

func TestScenario_HelloWorld(t *testing.T) {
	// Setup KB with templates for hello world
	knowledge := kb.New()
	knowledge.AddRule(&kb.Rule{
		ID:       "hello_world_fn",
		Pattern:  "hello_world",
		Template: `package scenarios

import "fmt"

func {{.FuncName}}() {
	fmt.Println("{{.Message}}")
}

func main() {
	{{.FuncName}}()
}`,
		Verified: true,
		Language: "go",
	})

	// Generate hello world code
	gen := generator.New(knowledge)
	code, err := gen.GenerateFromPattern("hello_world", map[string]interface{}{
		"FuncName": "PrintHello",
		"Message":  "Hello, World!",
	})

	if err != nil {
		t.Fatalf("Generation failed: %v", err)
	}

	// Verify generated code compiles
	tempDir := t.TempDir()
	v, err := verifier.New(tempDir)
	if err != nil {
		t.Fatalf("Verifier init failed: %v", err)
	}
	defer v.Cleanup()

	result := v.CompileGoCode("hello.go", code)
	if !result.CompileOK {
		t.Errorf("Generated code failed verification: %s", result.Error)
	}

	// Write and execute the generated code
	helloFile := filepath.Join(tempDir, "hello_generated.go")
	if err := os.WriteFile(helloFile, []byte(code), 0644); err != nil {
		t.Fatalf("Failed to write generated code: %v", err)
	}

	// Run the generated code
	cmd := exec.Command("go", "run", helloFile)
	output, err := cmd.Output()
	if err != nil {
		t.Errorf("Failed to execute generated code: %v", err)
	}

	if string(output) != "Hello, World!\n" {
		t.Errorf("Expected 'Hello, World!\\n', got %q", string(output))
	}

	t.Logf("✓ HelloWorld scenario passed - generated and executed successfully")
}

func TestScenario_FizzBuzz(t *testing.T) {
	// Setup KB with FizzBuzz template
	knowledge := kb.New()
	knowledge.AddRule(&kb.Rule{
		ID:       "fizzbuzz_fn",
		Pattern:  "fizzbuzz",
		Template: `package scenarios

import (
	"fmt"
)

func {{.FuncName}}(n int) {
	for i := 1; i <= n; i++ {
		output := ""
		if i%3 == 0 {
			output += "Fizz"
		}
		if i%5 == 0 {
			output += "Buzz"
		}
		if output == "" {
			output = fmt.Sprintf("%d", i)
		}
		fmt.Println(output)
	}
}

func main() {
	{{.FuncName}}({{.N}})
}`,
		Verified: true,
		Language: "go",
	})

	// Generate FizzBuzz code
	gen := generator.New(knowledge)
	code, err := gen.GenerateFromPattern("fizzbuzz", map[string]interface{}{
		"FuncName": "FizzBuzz",
		"N":        15,
	})

	if err != nil {
		t.Fatalf("Generation failed: %v", err)
	}

	// Verify generated code compiles
	tempDir := t.TempDir()
	v, err := verifier.New(tempDir)
	if err != nil {
		t.Fatalf("Verifier init failed: %v", err)
	}
	defer v.Cleanup()

	result := v.CompileGoCode("fizzbuzz.go", code)
	if !result.CompileOK {
		t.Errorf("Generated code failed verification: %s", result.Error)
	}

	// Write and execute the generated code
	fizzFile := filepath.Join(tempDir, "fizzbuzz_generated.go")
	if err := os.WriteFile(fizzFile, []byte(code), 0644); err != nil {
		t.Fatalf("Failed to write generated code: %v", err)
	}

	// Run the generated FizzBuzz
	cmd := exec.Command("go", "run", fizzFile)
	output, err := cmd.Output()
	if err != nil {
		t.Errorf("Failed to execute generated code: %v", err)
	}

	// Verify FizzBuzz output
	expectedLines := []string{
		"1", "2", "Fizz", "4", "Buzz", "Fizz", "7", "8", "Fizz",
		"Buzz", "11", "Fizz", "13", "14", "FizzBuzz",
	}

	actualLines := fmt.Sprintf("%s", string(output))
	t.Logf("Generated FizzBuzz output:\n%s", actualLines)

	// Basic validation: should contain FizzBuzz
	if len(output) == 0 {
		t.Error("Generated code produced no output")
	}

	for _, expected := range expectedLines {
		if !contains(string(output), expected) {
			t.Errorf("Expected output to contain %q", expected)
		}
	}

	t.Logf("✓ FizzBuzz scenario passed - generated and executed successfully")
}

// Helper function to check if output contains substring
func contains(output, substr string) bool {
	for _, line := range split(output, '\n') {
		if line == substr {
			return true
		}
	}
	return false
}

// Helper to split string by rune
func split(s string, sep rune) []string {
	var result []string
	var current string
	for _, r := range s {
		if r == sep {
			if current != "" {
				result = append(result, current)
				current = ""
			}
		} else {
			current += string(r)
		}
	}
	if current != "" {
		result = append(result, current)
	}
	return result
}
