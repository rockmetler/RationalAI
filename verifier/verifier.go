package verifier

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// VerificationResult holds compile and test results
type VerificationResult struct {
	CompileOK bool
	TestsPass bool
	Error     string
	Output    string
	Code      string
}

// Verifier validates generated code
type Verifier struct {
	tempDir string
}

func New(tempDir string) (*Verifier, error) {
	// Create temp dir if it doesn't exist
	if err := os.MkdirAll(tempDir, 0755); err != nil {
		return nil, err
	}

	return &Verifier{tempDir: tempDir}, nil
}

// CompileGoCode checks if code compiles
func (v *Verifier) CompileGoCode(filename string, code string) *VerificationResult {
	if filename == "" {
		filename = "generated.go"
	}

	// Wrap bare snippets in a valid Go file so go vet can parse them.
	// Named return "err error" puts err in scope for error-handler snippets.
	fileCode := code
	if !bytes.HasPrefix([]byte(strings.TrimSpace(code)), []byte("package ")) {
		fileCode = "package main\nfunc _snippet() (err error) {\n" + code + "\nreturn nil\n}\n"
	}

	// Write to temp file
	tmpFile := filepath.Join(v.tempDir, filename)
	err := os.WriteFile(tmpFile, []byte(fileCode), 0644)
	if err != nil {
		return &VerificationResult{
			CompileOK: false,
			Error:     fmt.Sprintf("write failed: %v", err),
			Code:      code,
		}
	}

	// Run go vet on the file
	cmd := exec.Command("go", "vet", tmpFile)
	var out bytes.Buffer
	cmd.Stderr = &out
	cmd.Stdout = &out

	err = cmd.Run()
	if err != nil {
		return &VerificationResult{
			CompileOK: false,
			Error:     out.String(),
			Output:    out.String(),
			Code:      fileCode,
		}
	}

	return &VerificationResult{
		CompileOK: true,
		Output:    out.String(),
		Code:      fileCode,
	}
}

// CheckSyntax validates Go syntax without a full build
func (v *Verifier) CheckSyntax(code string) error {
	tmpFile := filepath.Join(v.tempDir, "syntax_check.go")
	
	err := os.WriteFile(tmpFile, []byte(code), 0644)
	if err != nil {
		return err
	}

	cmd := exec.Command("go", "parse", tmpFile)
	if err := cmd.Run(); err != nil {
		// go parse might not exist, try go vet instead
		cmd = exec.Command("go", "vet", tmpFile)
		if err := cmd.Run(); err != nil {
			return err
		}
	}

	return nil
}

// BuildPackage builds a Go package
func (v *Verifier) BuildPackage(pkgDir string) *VerificationResult {
	cmd := exec.Command("go", "build", pkgDir)
	
	var out bytes.Buffer
	cmd.Stderr = &out
	cmd.Stdout = &out

	err := cmd.Run()
	if err != nil {
		return &VerificationResult{
			CompileOK: false,
			Error:     out.String(),
			Output:    out.String(),
		}
	}

	return &VerificationResult{
		CompileOK: true,
		Output:    out.String(),
	}
}

// Cleanup removes temporary files
func (v *Verifier) Cleanup() error {
	return os.RemoveAll(v.tempDir)
}
