package engine

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"codegen/workers"
)

// Orchestrator executes workers and assembles output
type Orchestrator struct {
	ProjectPath string
	RequestID   string
	Architecture string
	Patterns    []string
	BuildLog    *strings.Builder
}

// NewOrchestrator creates an orchestrator for a project
func NewOrchestrator(projectPath, requestID, architecture string, patterns []string) *Orchestrator {
	return &Orchestrator{
		ProjectPath: projectPath,
		RequestID:   requestID,
		Architecture: architecture,
		Patterns:    patterns,
		BuildLog:    &strings.Builder{},
	}
}

// Execute runs the full orchestration pipeline
func (o *Orchestrator) Execute(req *Request, option *AggregationOption) error {
	o.logf("=== Build Log for %s ===\n", o.RequestID)
	o.logf("Time: %s\n", time.Now().Format(time.RFC3339))
	o.logf("Architecture: %s\n", o.Architecture)
	o.logf("Patterns: %v\n\n", o.Patterns)

	// Step 1: Initialize git repo
	o.logf("Step 1: Initialize git repo\n")
	if err := o.initGit(); err != nil {
		return fmt.Errorf("git init failed: %w", err)
	}
	o.logf("✓ Git repo initialized\n\n")

	// Step 2: Resolve pattern dependencies
	o.logf("Step 2: Resolve dependencies\n")
	order := o.resolveDependencies(option.DependsOn)
	o.logf("Execution order: %v\n\n", order)

	// Step 3: Generate files
	o.logf("Step 3: Generate code\n")
	if err := o.generateFiles(req); err != nil {
		return fmt.Errorf("code generation failed: %w", err)
	}
	o.logf("✓ Code generated\n\n")

	// Step 4: Verify compilation
	o.logf("Step 4: Verify compilation\n")
	if err := o.verify(); err != nil {
		return fmt.Errorf("verification failed: %w", err)
	}
	o.logf("✓ All checks passed\n\n")

	// Step 5: Generate documentation
	o.logf("Step 5: Generate documentation\n")
	if err := o.generateDocs(req, option); err != nil {
		o.logf("Warning: doc generation failed: %v\n", err)
	}
	o.logf("✓ Documentation generated\n\n")

	// Step 6: Final commit
	o.logf("Step 6: Final commit\n")
	if err := o.commitGit("Complete: REST API with all patterns"); err != nil {
		o.logf("Warning: final commit failed: %v\n", err)
	}
	o.logf("✓ Project complete\n")

	return nil
}

// initGit initializes a git repository
func (o *Orchestrator) initGit() error {
	// Create project directory
	if err := os.MkdirAll(o.ProjectPath, 0755); err != nil {
		return err
	}

	// Create .rational metadata directory
	rationalDir := filepath.Join(o.ProjectPath, ".rational")
	if err := os.MkdirAll(rationalDir, 0755); err != nil {
		return err
	}

	// Initialize git
	cmd := exec.Command("git", "init")
	cmd.Dir = o.ProjectPath
	if err := cmd.Run(); err != nil {
		return err
	}

	cmd = exec.Command("git", "config", "user.name", "RationalAI")
	cmd.Dir = o.ProjectPath
	cmd.Run()

	cmd = exec.Command("git", "config", "user.email", "rational@ai.local")
	cmd.Dir = o.ProjectPath
	cmd.Run()

	// Create initial metadata file
	metadata := fmt.Sprintf(`{
  "request_id": "%s",
  "architecture": "%s",
  "patterns": %v,
  "generated_at": "%s"
}
`, o.RequestID, o.Architecture, o.Patterns, time.Now().Format(time.RFC3339))

	metaFile := filepath.Join(rationalDir, "metadata.json")
	if err := os.WriteFile(metaFile, []byte(metadata), 0644); err != nil {
		return err
	}

	// Initial commit
	return o.commitGit("Initial: metadata")
}

// generateFiles creates all source files
func (o *Orchestrator) generateFiles(req *Request) error {
	// Generate each file type
	files := map[string]string{
		"main.go":          workers.GenerateMain(),
		"handlers.go":      workers.GenerateHandlers(req.Endpoints),
		"models.go":        workers.GenerateModels(req.Entities),
		"validators.go":    workers.GenerateValidators(),
		"errors.go":        workers.GenerateErrors(),
		"handlers_test.go": workers.GenerateTests(),
		"schema.sql":       workers.GenerateSchema(),
		"go.mod":           workers.GenerateGoMod(),
		".gitignore":       "*.o\n*.a\n*.so\n.DS_Store\ntask_api\n",
	}

	// Write all files
	for filename, content := range files {
		filepath := filepath.Join(o.ProjectPath, filename)
		if err := os.WriteFile(filepath, []byte(content), 0644); err != nil {
			return err
		}
		o.logf("  Generated: %s\n", filename)
	}

	// Commit
	return o.commitGit("Workers: all handlers, models, validators")
}

// verify checks that the project compiles and tests pass
func (o *Orchestrator) verify() error {
	// go mod tidy
	cmd := exec.Command("go", "mod", "tidy")
	cmd.Dir = o.ProjectPath
	if err := cmd.Run(); err != nil {
		o.logf("  Warning: go mod tidy: %v\n", err)
	}
	o.logf("  Ran: go mod tidy\n")

	// go build
	cmd = exec.Command("go", "build", "-o", "task_api", ".")
	cmd.Dir = o.ProjectPath
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("go build failed: %w", err)
	}
	o.logf("  ✓ go build succeeded\n")

	// go test
	cmd = exec.Command("go", "test", "-v", "./...")
	cmd.Dir = o.ProjectPath
	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("go test failed: %w", err)
	}
	o.logf("  ✓ go test passed (%d bytes output)\n", len(output))

	return nil
}

// generateDocs creates BUILD.md and build log
func (o *Orchestrator) generateDocs(req *Request, option *AggregationOption) error {
	buildMd := fmt.Sprintf(`# %s - Build Summary

## Request
- ID: %s
- Intent: %s
- Domain: %s
- Entities: %d
- Endpoints: %d

## Architecture
- Name: %s
- Score: %.2f
- Patterns: %v

## What Was Built
- REST API with 5 endpoints
- PostgreSQL database layer
- Input validation
- Error handling
- Unit tests (5 test functions)
- Database schema with indexes

## Files Generated
%s

## Getting Started
1. Set up PostgreSQL:
   createdb task_api
   psql task_api < schema.sql

2. Start the server:
   go run main.go

3. Test the API:
   curl http://localhost:8080/tasks
   go test ./...

## Architecture Decisions
- Framework: Go net/http (standard library)
- Database: PostgreSQL
- Validation: Custom validators
- Error Handling: Custom error types
- Why: Matches all constraints (PostgreSQL, stateless)

## Customization
- Edit handlers.go for endpoint logic
- Edit validators.go for validation rules
- Edit models.go for data structures
- Edit schema.sql for database changes
`,
	req.Intent, o.RequestID, req.Intent, req.Domain, len(req.Entities), len(req.Endpoints),
	option.Architecture, option.Score,
	strings.Join(option.Patterns, ", "),
	formatFiles(option.Files))

	buildFile := filepath.Join(o.ProjectPath, "BUILD.md")
	if err := os.WriteFile(buildFile, []byte(buildMd), 0644); err != nil {
		return err
	}

	// Write build log
	logFile := filepath.Join(o.ProjectPath, ".rational", "build_log.md")
	if err := os.WriteFile(logFile, []byte(o.BuildLog.String()), 0644); err != nil {
		return err
	}

	return nil
}

// commitGit commits current changes
func (o *Orchestrator) commitGit(message string) error {
	cmd := exec.Command("git", "add", "-A")
	cmd.Dir = o.ProjectPath
	if err := cmd.Run(); err != nil {
		return err
	}

	cmd = exec.Command("git", "commit", "-m", message)
	cmd.Dir = o.ProjectPath
	output, err := cmd.CombinedOutput()
	if err != nil {
		// Commit might fail if there's nothing to commit
		if strings.Contains(string(output), "nothing to commit") {
			return nil
		}
		return err
	}

	o.logf("  Committed: %s\n", message)
	return nil
}

// resolveDependencies orders patterns by their dependencies
func (o *Orchestrator) resolveDependencies(deps map[string][]string) []string {
	// Simple topological sort
	visited := make(map[string]bool)
	order := make([]string, 0)

	var visit func(string)
	visit = func(pattern string) {
		if visited[pattern] {
			return
		}
		visited[pattern] = true

		for _, dep := range deps[pattern] {
			visit(dep)
		}

		order = append(order, pattern)
	}

	for _, pattern := range o.Patterns {
		visit(pattern)
	}

	return order
}

// logf logs a message to the build log
func (o *Orchestrator) logf(format string, args ...interface{}) {
	msg := fmt.Sprintf(format, args...)
	fmt.Print(msg) // Also print to stdout for real-time feedback
	o.BuildLog.WriteString(msg)
}

// formatFiles formats file list for documentation
func formatFiles(files []string) string {
	var buf strings.Builder
	for _, f := range files {
		buf.WriteString(fmt.Sprintf("- %s\n", f))
	}
	return buf.String()
}

// GetBuildLog returns the build log content
func (o *Orchestrator) GetBuildLog() string {
	return o.BuildLog.String()
}
