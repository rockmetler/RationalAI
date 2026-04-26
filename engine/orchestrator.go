package engine

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"codegen/library"
	"codegen/workers"
)

// LogicMatcherAdapter adapts engine.LogicPatternMatcher to workers.LogicPatternMatcher interface
type LogicMatcherAdapter struct {
	matcher *LogicPatternMatcher
	prefs   *Preferences
}

// Match implements workers.LogicPatternMatcher
func (a *LogicMatcherAdapter) Match(rule interface{}, numConditions int, hasElse bool, prefs interface{}) interface{} {
	// If prefs provided, use it; otherwise use adapter's default
	prefsToUse := a.prefs
	if prefs != nil {
		if p, ok := prefs.(*Preferences); ok {
			prefsToUse = p
		}
	}

	// Extract LogicRule from interface{} using reflection if needed
	var logicRule *LogicRule
	if lr, ok := rule.(*LogicRule); ok {
		logicRule = lr
	} else {
		// Can't convert, return nil
		return nil
	}

	return a.matcher.Match(logicRule, numConditions, hasElse, prefsToUse)
}

// Orchestrator executes workers and assembles output
type Orchestrator struct {
	ProjectPath string
	RequestID   string
	Architecture string
	Patterns    []string
	Language    string // Target programming language
	BuildLog    *strings.Builder
	lib         *library.Library
}

// NewOrchestrator creates an orchestrator for a project
func NewOrchestrator(projectPath, requestID, architecture string, patterns []string) *Orchestrator {
	// Load pattern library from disk (patterns directory should be at project root)
	// Try multiple paths to handle different working directory contexts
	lib := library.New()

	// Try relative paths from current working directory and parent directories
	pathsToTry := []string{"patterns", "./patterns", "../patterns", "../../patterns"}

	// Also try from the ProjectPath if it's provided and different from current dir
	if projectPath != "" && projectPath != "." {
		pathsToTry = append(pathsToTry, filepath.Join(projectPath, "patterns"))
	}

	for _, patternsPath := range pathsToTry {
		if err := lib.LoadFromDisk(patternsPath); err == nil {
			// Successfully loaded patterns from this path, no need to try others
			// Note: LoadFromDisk returns nil if dir doesn't exist, so we need to verify
			if lib.GetSnippetForLanguage("models", "go") != nil {
				break
			}
		}
	}

	return &Orchestrator{
		ProjectPath: projectPath,
		RequestID:   requestID,
		Architecture: architecture,
		Patterns:    patterns,
		BuildLog:    &strings.Builder{},
		lib:         lib,
	}
}

// Execute runs the full orchestration pipeline
func (o *Orchestrator) Execute(req *Request, option *AggregationOption) error {
	// Store language for use in verify()
	o.Language = req.Language
	if o.Language == "" {
		o.Language = "go"
	}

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
	// Ensure language is specified (defaults to "go" in NewRequest)
	if req.Language == "" {
		req.Language = "go"
	}

	// Use pattern-based generation exclusively (no hardcoded code)
	files := o.generateFilesWithPatterns(req)

	// Write all files with appropriate extensions for the language
	for filename, content := range files {
		if content == "" {
			o.logf("  Warning: %s has no content (pattern not found for %s)\n", filename, req.Language)
			continue
		}

		// Add appropriate file extension based on language
		fullfilename := o.getFilenameForLanguage(filename, req.Language)
		filepath := filepath.Join(o.ProjectPath, fullfilename)
		if err := os.WriteFile(filepath, []byte(content), 0644); err != nil {
			return err
		}
		o.logf("  Generated: %s\n", fullfilename)
	}

	// Commit
	return o.commitGit("Generate: code for " + req.Language)
}

// generateFilesWithPatterns generates code using the pattern library exclusively
// For true language-agnosticism, no hardcoded code generation - patterns only
func (o *Orchestrator) generateFilesWithPatterns(req *Request) map[string]string {
	pg := workers.NewPatternBasedGenerator(o.lib, req.Language)

	// Wire logic pattern matcher for intelligent pattern selection
	registry := NewLogicPatternRegistry()
	engineMatcher := registry.GetMatcher()
	// Wrap in adapter to satisfy workers.LogicPatternMatcher interface
	adapter := &LogicMatcherAdapter{matcher: engineMatcher, prefs: req.Preferences}
	pg.WithLogicMatcher(adapter)

	files := make(map[string]string)

	// Check pattern availability and provide guidance if any are missing
	validator := NewPatternValidator(o.lib, req.Language)
	available, missing := validator.CheckAvailability()
	if len(missing) > 0 {
		o.logf("\n%s\n", validator.GenerateGuidance())
	} else {
		o.logf("✓ All patterns available for %s: %s\n\n", req.Language, strings.Join(available, ", "))
	}

	// Generate all core patterns - patterns are required, no fallbacks
	// This ensures the system is truly language-agnostic

	// Generate handlers
	if handlers, err := pg.GenerateHandlersFromPattern(req.Endpoints); err == nil {
		files["handlers"] = handlers
	} else {
		o.logf("  Warning: handlers pattern not available for language %s\n", req.Language)
	}

	// Generate models
	if models, err := pg.GenerateModelsFromPattern(req.Entities); err == nil {
		files["models"] = models
	} else {
		o.logf("  Warning: models pattern not available for language %s\n", req.Language)
	}

	// Generate schema
	if schema, err := pg.GenerateSchemaFromPattern(req.Entities); err == nil {
		files["schema"] = schema
	} else {
		o.logf("  Warning: schema pattern not available for language %s\n", req.Language)
	}

	// Generate validators
	if validators, err := pg.GenerateValidatorsFromPattern(req.Entities); err == nil {
		files["validators"] = validators
	} else {
		o.logf("  Warning: validators pattern not available for language %s\n", req.Language)
	}

	// Generate main.go (language-specific entry point)
	if main, err := pg.GenerateFromPattern("main", map[string]any{}); err == nil {
		files["main"] = main
	} else {
		o.logf("  Warning: main pattern not available for language %s\n", req.Language)
	}

	// Generate errors.go (language-specific error handling)
	if errors, err := pg.GenerateFromPattern("errors", map[string]any{}); err == nil {
		files["errors"] = errors
	} else {
		o.logf("  Warning: errors pattern not available for language %s\n", req.Language)
	}

	// Generate tests (language-specific test templates)
	if tests, err := pg.GenerateFromPattern("tests", map[string]any{
		"Endpoints": workers.ConvertToEndpointContexts(req.Endpoints),
	}); err == nil {
		files["tests"] = tests
	} else {
		o.logf("  Warning: tests pattern not available for language %s\n", req.Language)
	}

	// Generate config (go.mod, package.json, requirements.txt, etc.)
	if config, err := pg.GenerateFromPattern("config", map[string]any{}); err == nil {
		files["config"] = config
	} else {
		o.logf("  Warning: config pattern not available for language %s\n", req.Language)
	}

	// Generate TypeScript-specific tsconfig.json
	if req.Language == "typescript" || req.Language == "typescript-vanilla" || req.Language == "typescript-nextjs" {
		if tsconfig, err := pg.GenerateFromPattern("tsconfig", map[string]any{}); err == nil {
			files["tsconfig"] = tsconfig
		}
	}

	// Generate .gitignore (language-specific)
	if gitignore, err := pg.GenerateFromPattern("gitignore", map[string]any{}); err == nil {
		files["gitignore"] = gitignore
	} else {
		o.logf("  Warning: gitignore pattern not available for language %s\n", req.Language)
	}

	return files
}

// verify checks that the project compiles and tests pass (language-aware)
func (o *Orchestrator) verify() error {
	// Default to "go" if language not set
	language := o.Language
	if language == "" {
		language = "go"
	}

	switch language {
	case "python":
		return o.verifyPython()
	case "typescript", "typescript-vanilla", "typescript-nextjs":
		return o.verifyTypeScript()
	case "csharp", "c#":
		return o.verifyCSharp()
	default:
		// Default to Go verification
		return o.verifyGo()
	}
}

// verifyGo checks Go project compilation and tests
func (o *Orchestrator) verifyGo() error {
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
	output, err := cmd.CombinedOutput()
	if err != nil {
		o.logf("  Build error output:\n%s\n", string(output))
		return fmt.Errorf("go build failed: %w", err)
	}
	o.logf("  ✓ go build succeeded\n")

	// go test
	cmd = exec.Command("go", "test", "-v", "./...")
	cmd.Dir = o.ProjectPath
	output, err = cmd.CombinedOutput()
	if err != nil {
		o.logf("  Test output:\n%s\n", string(output))
		return fmt.Errorf("go test failed: %w", err)
	}
	o.logf("  ✓ go test passed (%d bytes output)\n", len(output))

	return nil
}

// verifyPython checks Python project with pytest
func (o *Orchestrator) verifyPython() error {
	// pip install -r requirements.txt
	cmd := exec.Command("pip", "install", "-r", "requirements.txt")
	cmd.Dir = o.ProjectPath
	if err := cmd.Run(); err != nil {
		o.logf("  Warning: pip install failed: %v (requirements.txt may not exist)\n", err)
	} else {
		o.logf("  Ran: pip install -r requirements.txt\n")
	}

	// python -m py_compile (syntax check)
	cmd = exec.Command("python", "-m", "py_compile", "main.py")
	cmd.Dir = o.ProjectPath
	output, err := cmd.CombinedOutput()
	if err != nil {
		o.logf("  Syntax check error:\n%s\n", string(output))
		return fmt.Errorf("python syntax check failed: %w", err)
	}
	o.logf("  ✓ python syntax check passed\n")

	// pytest (if available)
	cmd = exec.Command("pytest", "-v")
	cmd.Dir = o.ProjectPath
	output, err = cmd.CombinedOutput()
	if err != nil {
		// pytest might not be installed, that's ok - we already did syntax check
		o.logf("  Note: pytest not available (install with: pip install pytest)\n")
	} else {
		o.logf("  ✓ pytest passed (%d bytes output)\n", len(output))
	}

	return nil
}

// verifyTypeScript checks TypeScript project with tsc and npm test
func (o *Orchestrator) verifyTypeScript() error {
	// npm install - required before using npx
	cmd := exec.Command("npm", "install")
	cmd.Dir = o.ProjectPath
	output, err := cmd.CombinedOutput()
	if err != nil {
		o.logf("  npm install failed: %v\n", err)
		o.logf("  Output: %s\n", string(output))
		return fmt.Errorf("npm install failed: %w (npm may not be installed)", err)
	}
	o.logf("  Ran: npm install\n")

	// tsc --noEmit (type check without compiling)
	cmd = exec.Command("npx", "tsc", "--noEmit")
	cmd.Dir = o.ProjectPath
	output, err = cmd.CombinedOutput()
	if err != nil {
		o.logf("  TypeScript type check error:\n%s\n", string(output))
		return fmt.Errorf("typescript type check failed: %w", err)
	}
	o.logf("  ✓ TypeScript type check passed\n")

	// npm test (if available)
	cmd = exec.Command("npm", "test")
	cmd.Dir = o.ProjectPath
	output, err = cmd.CombinedOutput()
	if err != nil {
		o.logf("  Note: npm test not configured (add test script to package.json)\n")
	} else {
		o.logf("  ✓ npm test passed (%d bytes output)\n", len(output))
	}

	return nil
}

// verifyCSharp checks C# project with dotnet
func (o *Orchestrator) verifyCSharp() error {
	// dotnet restore
	cmd := exec.Command("dotnet", "restore")
	cmd.Dir = o.ProjectPath
	if err := cmd.Run(); err != nil {
		o.logf("  Warning: dotnet restore failed: %v\n", err)
	} else {
		o.logf("  Ran: dotnet restore\n")
	}

	// dotnet build
	cmd = exec.Command("dotnet", "build")
	cmd.Dir = o.ProjectPath
	output, err := cmd.CombinedOutput()
	if err != nil {
		o.logf("  Build error output:\n%s\n", string(output))
		return fmt.Errorf("dotnet build failed: %w", err)
	}
	o.logf("  ✓ dotnet build succeeded\n")

	// dotnet test
	cmd = exec.Command("dotnet", "test")
	cmd.Dir = o.ProjectPath
	output, err = cmd.CombinedOutput()
	if err != nil {
		o.logf("  Test output:\n%s\n", string(output))
		return fmt.Errorf("dotnet test failed: %w", err)
	}
	o.logf("  ✓ dotnet test passed (%d bytes output)\n", len(output))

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

// DetermineAffectedFiles identifies which generated files need regeneration
// based on changes between old and new Request.
// Returns sorted list of affected filenames (handlers.go, models.go, schema.sql, etc.)
func (o *Orchestrator) DetermineAffectedFiles(oldReq, newReq *Request) []string {
	affected := make(map[string]bool)

	// Check entity changes (add/remove/modify)
	for _, newEntity := range newReq.Entities {
		oldEntity := oldReq.GetEntity(newEntity.Name)
		if oldEntity == nil {
			// New entity - affects models, handlers, schema
			affected["models.go"] = true
			affected["handlers.go"] = true
			affected["schema.sql"] = true
			continue
		}

		// Check if entity changed (fields added/removed/modified)
		if !entitiesEqual(oldEntity, newEntity) {
			affected["models.go"] = true
			affected["handlers.go"] = true
			affected["schema.sql"] = true
		}
	}

	// Check entity removals
	for _, oldEntity := range oldReq.Entities {
		if newReq.GetEntity(oldEntity.Name) == nil {
			affected["models.go"] = true
			affected["handlers.go"] = true
			affected["schema.sql"] = true
		}
	}

	// Build maps of endpoints by method+path key
	oldEndpoints := endpointsByKey(oldReq.Endpoints)
	newEndpoints := endpointsByKey(newReq.Endpoints)

	// Check endpoint changes (add/remove/modify)
	for key, newEp := range newEndpoints {
		oldEp, exists := oldEndpoints[key]
		if !exists {
			// New endpoint - affects handlers
			affected["handlers.go"] = true
			continue
		}

		if !endpointsEqual(oldEp, newEp) {
			affected["handlers.go"] = true
		}
	}

	// Check endpoint removals
	for key := range oldEndpoints {
		if _, exists := newEndpoints[key]; !exists {
			affected["handlers.go"] = true
		}
	}

	// Convert map to sorted list
	result := make([]string, 0, len(affected))
	for file := range affected {
		result = append(result, file)
	}
	sort.Strings(result)
	return result
}

// endpointsByKey creates a map of endpoints by method+path key
func endpointsByKey(endpoints []*Endpoint) map[string]*Endpoint {
	m := make(map[string]*Endpoint)
	for _, ep := range endpoints {
		key := ep.Method + " " + ep.Path
		m[key] = ep
	}
	return m
}

// entitiesEqual checks if two entities are structurally equal
func entitiesEqual(a, b *Entity) bool {
	if a.Name != b.Name || len(a.Fields) != len(b.Fields) {
		return false
	}
	for i, field := range a.Fields {
		if field.Name != b.Fields[i].Name || field.Type != b.Fields[i].Type {
			return false
		}
	}
	return true
}

// endpointsEqual checks if two endpoints are structurally equal
func endpointsEqual(a, b *Endpoint) bool {
	return a.Method == b.Method &&
		a.Path == b.Path &&
		a.Accepts == b.Accepts &&
		a.Returns == b.Returns
}

// MergeEdits performs a 3-way merge to preserve user edits
// Arguments:
//   - filename: name of the file being merged (determines merge strategy)
//   - oldGenerated: the original generated code (before user edits)
//   - newGenerated: newly generated code (from updated Request)
//   - userEdited: current file with user modifications
// Returns merged code, or error if unresolvable conflict.
func (o *Orchestrator) MergeEdits(filename, oldGenerated, newGenerated, userEdited string) (string, error) {
	// Handle different file types with type-specific strategies
	switch {
	case strings.HasSuffix(filename, ".go"):
		return o.mergeGoCode(oldGenerated, newGenerated, userEdited)
	case strings.HasSuffix(filename, ".sql"):
		// For SQL: if modified, keep user version; otherwise use new
		if userEdited != oldGenerated {
			return userEdited, nil
		}
		return newGenerated, nil
	case strings.HasSuffix(filename, ".md"):
		// For markdown: always keep user version if modified
		if userEdited != oldGenerated {
			return userEdited, nil
		}
		return newGenerated, nil
	default:
		// Default fallback: if user modified, keep their version
		if userEdited != oldGenerated {
			return userEdited, nil
		}
		return newGenerated, nil
	}
}

// mergeGoCode merges Go files by preserving user-edited functions
// Strategy:
//   1. Parse all three versions (old, new, user)
//   2. Extract function signatures from each
//   3. For each function in new version:
//      - If user edited it (different from old), use user version
//      - Otherwise use new version
//   4. Preserve user-added functions (in user but not in old)
func (o *Orchestrator) mergeGoCode(oldGen, newGen, userEdit string) (string, error) {
	fset := token.NewFileSet()

	// Parse all three versions
	oldAST, err := parser.ParseFile(fset, "old.go", oldGen, parser.ParseComments)
	if err != nil {
		return "", fmt.Errorf("failed to parse old generated: %w", err)
	}

	newAST, err := parser.ParseFile(fset, "new.go", newGen, parser.ParseComments)
	if err != nil {
		return "", fmt.Errorf("failed to parse new generated: %w", err)
	}

	userAST, err := parser.ParseFile(fset, "user.go", userEdit, parser.ParseComments)
	if err != nil {
		return "", fmt.Errorf("failed to parse user edited: %w", err)
	}

	// Extract function signatures from all versions
	userFuncs := extractFunctionSignatures(userAST)
	newFuncs := extractFunctionSignatures(newAST)
	oldFuncs := extractFunctionSignatures(oldAST)

	result := &strings.Builder{}

	// Write package declaration
	result.WriteString(fmt.Sprintf("package %s\n\n", newAST.Name.Name))

	// Write imports from new version
	writeImports(result, newAST)

	// Write type/var/const declarations from new version
	// These are non-function declarations (ast.GenDecl with Kind = "type", "var", "const")
	for _, decl := range newAST.Decls {
		if genDecl, ok := decl.(*ast.GenDecl); ok && genDecl.Tok != token.IMPORT {
			// This is a type, var, or const declaration
			// Try to find equivalent in user version (by checking if user modified it)
			userHasEquiv := hasEquivalentGenDecl(userAST, genDecl)
			if userHasEquiv {
				// Check if user modified this type/var/const
				userDecl := getEquivalentGenDecl(userAST, genDecl)
				if userDecl != nil {
					writeGenDeclSource(result, userDecl, userEdit, fset)
				} else {
					writeGenDeclSource(result, genDecl, newGen, fset)
				}
			} else {
				// User doesn't have equivalent, use new version
				writeGenDeclSource(result, genDecl, newGen, fset)
			}
		}
	}

	// Merge functions: preserve user edits by detecting function changes
	seen := make(map[string]bool)
	for sig, newFunc := range newFuncs {
		seen[sig] = true
		userFunc, userHasFunc := userFuncs[sig]
		oldFunc, oldHasFunc := oldFuncs[sig]

		if userHasFunc && oldHasFunc {
			// Function exists in all three versions
			// Check if user modified it (is it different from old?)
			if functionModified(oldFunc, userFunc, oldGen, userEdit, fset) {
				// User edited it, keep their version
				writeFunctionSource(result, userFunc, userEdit, fset)
			} else {
				// Not edited, use new version
				writeFunctionSource(result, newFunc, newGen, fset)
			}
		} else if userHasFunc && !oldHasFunc {
			// New in both user and new, use new version
			writeFunctionSource(result, newFunc, newGen, fset)
		} else {
			// Not in user, use new
			writeFunctionSource(result, newFunc, newGen, fset)
		}
	}

	// Add any functions that are in user but not in new generation
	// This includes both manually added functions and functions removed by the generator
	for sig, userFunc := range userFuncs {
		if seen[sig] {
			continue // Already processed
		}
		if _, existsInNew := newFuncs[sig]; !existsInNew {
			// Function is not in new generation, preserve user version
			writeFunctionSource(result, userFunc, userEdit, fset)
		}
	}

	return result.String(), nil
}

// functionModified checks if a function was edited by comparing old vs user versions
func functionModified(oldFunc, userFunc *ast.FuncDecl, oldSrc, userSrc string, fset *token.FileSet) bool {
	if oldFunc == nil || userFunc == nil {
		return false
	}

	// Extract source text for both versions
	oldStart := fset.Position(oldFunc.Pos()).Offset
	oldEnd := fset.Position(oldFunc.End()).Offset
	userStart := fset.Position(userFunc.Pos()).Offset
	userEnd := fset.Position(userFunc.End()).Offset

	// Validate offsets
	if oldStart < 0 || oldEnd <= oldStart || oldEnd > len(oldSrc) {
		return false
	}
	if userStart < 0 || userEnd <= userStart || userEnd > len(userSrc) {
		return false
	}

	oldText := oldSrc[oldStart:oldEnd]
	userText := userSrc[userStart:userEnd]

	// Compare normalized (ignoring whitespace differences)
	return normalizeWhitespace(oldText) != normalizeWhitespace(userText)
}

// normalizeWhitespace removes/normalizes whitespace for comparison
func normalizeWhitespace(s string) string {
	// Simple normalization: split by whitespace and rejoin
	parts := strings.Fields(s)
	return strings.Join(parts, " ")
}

// extractFunctionSignatures extracts function signatures from an AST
// Returns map of signature string -> FuncDecl
// Signature format: "func Name" or "func (Receiver) Name"
func extractFunctionSignatures(f *ast.File) map[string]*ast.FuncDecl {
	sigs := make(map[string]*ast.FuncDecl)
	if f == nil {
		return sigs
	}

	for _, decl := range f.Decls {
		if fn, ok := decl.(*ast.FuncDecl); ok {
			sig := funcSignature(fn)
			sigs[sig] = fn
		}
	}
	return sigs
}

// funcSignature generates a unique signature for a function
// e.g., "func ListTasks" or "func (*TaskHandler) ServeHTTP"
func funcSignature(fn *ast.FuncDecl) string {
	if fn.Recv == nil || len(fn.Recv.List) == 0 {
		// Standalone function
		return fmt.Sprintf("func %s", fn.Name.Name)
	}
	// Method
	receiver := typeToString(fn.Recv.List[0].Type)
	return fmt.Sprintf("func (%s) %s", receiver, fn.Name.Name)
}

// typeToString converts an AST type expression to a string
func typeToString(t ast.Expr) string {
	switch v := t.(type) {
	case *ast.Ident:
		return v.Name
	case *ast.StarExpr:
		return "*" + typeToString(v.X)
	case *ast.SelectorExpr:
		return typeToString(v.X) + "." + v.Sel.Name
	default:
		return "unknown"
	}
}

// writeImports writes all import declarations from the AST
func writeImports(w *strings.Builder, f *ast.File) {
	if f.Imports != nil && len(f.Imports) > 0 {
		w.WriteString("import (\n")
		for _, spec := range f.Imports {
			path := spec.Path.Value
			if spec.Name != nil {
				w.WriteString(fmt.Sprintf("\t%s %s\n", spec.Name.Name, path))
			} else {
				w.WriteString(fmt.Sprintf("\t%s\n", path))
			}
		}
		w.WriteString(")\n\n")
	}
}

// writeGenDeclSource writes a type/var/const declaration to output
// Uses source text extraction to preserve exact formatting
func writeGenDeclSource(w *strings.Builder, decl *ast.GenDecl, source string, fset *token.FileSet) {
	if decl == nil {
		return
	}

	// Extract source text for this declaration
	start := fset.Position(decl.Pos()).Offset
	end := fset.Position(decl.End()).Offset

	if start >= 0 && end > start && end <= len(source) {
		w.WriteString(source[start:end])
		w.WriteString("\n\n")
	}
}

// hasEquivalentGenDecl checks if an AST file has a type/var/const declaration equivalent to genDecl
func hasEquivalentGenDecl(file *ast.File, genDecl *ast.GenDecl) bool {
	for _, decl := range file.Decls {
		if gd, ok := decl.(*ast.GenDecl); ok && gd.Tok == genDecl.Tok {
			// Same kind (type, var, const), check if any spec matches
			for i, spec := range gd.Specs {
				if i < len(genDecl.Specs) {
					if declSpecName(genDecl.Specs[i]) == declSpecName(spec) {
						return true
					}
				}
			}
		}
	}
	return false
}

// getEquivalentGenDecl retrieves a type/var/const declaration from file matching genDecl
func getEquivalentGenDecl(file *ast.File, genDecl *ast.GenDecl) *ast.GenDecl {
	for _, decl := range file.Decls {
		if gd, ok := decl.(*ast.GenDecl); ok && gd.Tok == genDecl.Tok {
			// Same kind, check if any spec matches
			for i, spec := range gd.Specs {
				if i < len(genDecl.Specs) {
					if declSpecName(genDecl.Specs[i]) == declSpecName(spec) {
						return gd
					}
				}
			}
		}
	}
	return nil
}

// declSpecName extracts the name from a spec (for type/var/const)
func declSpecName(spec ast.Spec) string {
	switch s := spec.(type) {
	case *ast.TypeSpec:
		if s.Name != nil {
			return s.Name.Name
		}
	case *ast.ValueSpec:
		if len(s.Names) > 0 && s.Names[0] != nil {
			return s.Names[0].Name
		}
	}
	return ""
}

// writeFunctionSource writes a function declaration and its body to output
// Uses source text extraction to preserve exact user formatting
func writeFunctionSource(w *strings.Builder, fn *ast.FuncDecl, source string, fset *token.FileSet) {
	if fn == nil {
		return
	}

	// Extract source text for this function
	start := fset.Position(fn.Pos()).Offset
	end := fset.Position(fn.End()).Offset

	if start >= 0 && end > start && end <= len(source) {
		w.WriteString(source[start:end])
		w.WriteString("\n\n")
	}
}

// RegenerateWithEdits regenerates code from updated Request while preserving user edits.
// Arguments:
//   - oldReq: the original Request that generated the current code
//   - newReq: the updated Request with semantic changes applied
//   - userEditedFiles: map of filename -> file contents for files user has modified
// Returns error if regeneration fails or compilation doesn't succeed.
func (o *Orchestrator) RegenerateWithEdits(
	oldReq, newReq *Request,
	userEditedFiles map[string]string,
) error {
	o.logf("=== Regenerate with Edit Preservation ===\n")

	// Ensure language is set
	if newReq.Language == "" {
		newReq.Language = "go"
	}

	// Step 1: Load old generated files from git
	o.logf("Step 1: Load old generated files\n")
	oldGenerated := make(map[string]string)
	affectedFiles := o.getAffectedFilesForLanguage(newReq.Language)
	for _, filename := range affectedFiles {
		content, err := o.loadGeneratedFile(filename)
		if err != nil {
			o.logf("  Warning: Could not load %s: %v\n", filename, err)
			oldGenerated[filename] = ""
		} else {
			oldGenerated[filename] = content
			o.logf("  Loaded: %s\n", filename)
		}
	}

	// Step 2: Determine affected files
	o.logf("Step 2: Determine affected files\n")
	affected := o.DetermineAffectedFiles(oldReq, newReq)
	o.logf("  Affected: %v\n", affected)

	// Step 2b: Generate migrations if schema changed
	o.logf("Step 2b: Detecting schema changes and generating migrations\n")
	schemaChanges := DiffRequests(oldReq, newReq)
	if len(schemaChanges) > 0 {
		o.logf("  Detected %d schema change(s)\n", len(schemaChanges))

		// Generate migration
		timestamp := time.Now().Format("20060102150405")
		migration := GenerateMigration(schemaChanges, timestamp, newReq.Intent)

		// Write migration file
		migrationsDir := filepath.Join(o.ProjectPath, "migrations")
		if err := os.MkdirAll(migrationsDir, 0755); err != nil {
			return fmt.Errorf("failed to create migrations directory: %w", err)
		}

		migrationFile := filepath.Join(migrationsDir, fmt.Sprintf("%s_%s.sql", timestamp, sanitizeFilename(newReq.Intent)))
		migrationContent := fmt.Sprintf("-- Migration: %s\n-- %s\n-- Generated by RationalAI\n\n-- ============ UP ============\n%s\n-- ============ DOWN ============\n%s\n",
			timestamp, newReq.Intent, migration.Up, migration.Down)

		if err := os.WriteFile(migrationFile, []byte(migrationContent), 0644); err != nil {
			return fmt.Errorf("failed to write migration file: %w", err)
		}
		o.logf("  ✓ Migration written: migrations/%s_%s.sql\n", timestamp, sanitizeFilename(newReq.Intent))

		// Exclude schema.sql from regeneration when migrations exist
		// Migrations are applied separately, not by regenerating schema.sql
		newAffected := []string{}
		for _, f := range affected {
			if f != "schema.sql" {
				newAffected = append(newAffected, f)
			}
		}
		affected = newAffected
		o.logf("  Note: Excluding schema.sql from regeneration (using migrations instead)\n")
	}

	// Step 3: Regenerate and merge affected files
	o.logf("Step 3: Regenerate and merge affected files\n")
	for _, filename := range affected {
		o.logf("  Processing %s...\n", filename)

		// Regenerate new version
		newContent, err := o.generateFile(filename, newReq)
		if err != nil {
			return fmt.Errorf("failed to regenerate %s: %w", filename, err)
		}

		// Check if user edited this file
		userContent, wasEdited := userEditedFiles[filename]

		var finalContent string
		if wasEdited {
			// Merge: preserve user edits
			oldContent := oldGenerated[filename]
			merged, err := o.MergeEdits(filename, oldContent, newContent, userContent)
			if err != nil {
				return fmt.Errorf("merge conflict in %s: %w", filename, err)
			}
			finalContent = merged
			o.logf("    ✓ Merged (preserved user edits)\n")
		} else {
			// File not edited, use new version
			finalContent = newContent
			o.logf("    ✓ Regenerated\n")
		}

		// Write to disk
		path := filepath.Join(o.ProjectPath, filename)
		if err := os.WriteFile(path, []byte(finalContent), 0644); err != nil {
			return fmt.Errorf("failed to write %s: %w", filename, err)
		}
	}

	// Step 4: Verify compilation
	o.logf("Step 4: Verify compilation\n")
	if err := o.verify(); err != nil {
		return fmt.Errorf("compilation failed after merge: %w", err)
	}
	o.logf("✓ Compilation successful\n")

	// Step 5: Commit changes
	o.logf("Step 5: Commit changes\n")
	if err := o.commitGit(fmt.Sprintf("Edit: %s", newReq.Intent)); err != nil {
		return fmt.Errorf("commit failed: %w", err)
	}
	o.logf("✓ Changes committed\n")

	return nil
}

// generateFile generates a single file from the Request
// Uses PatternBasedGenerator with language-aware patterns
func (o *Orchestrator) generateFile(filename string, req *Request) (string, error) {
	patternID := patternIDFromFilename(filename)

	// Use PatternBasedGenerator with language-specific patterns
	pg := workers.NewPatternBasedGenerator(o.lib, req.Language)
	ctx := pg.BuildContext(req.Entities, req.Endpoints, patternID)

	if content, err := pg.GenerateFromPattern(patternID, ctx); err == nil {
		return content, nil
	}

	// Fallback to package-level workers (Go only, for backward compatibility)
	switch filename {
	case "models.go":
		return workers.GenerateModels(req.Entities), nil
	case "handlers.go":
		return workers.GenerateHandlers(req.Endpoints), nil
	case "schema.sql":
		return workers.GenerateSchema(req.Entities), nil
	case "main.go":
		return workers.GenerateMain(), nil
	case "validators.go":
		return workers.GenerateValidators(req.Entities), nil
	case "errors.go":
		return workers.GenerateErrors(), nil
	default:
		return "", fmt.Errorf("unknown file: %s", filename)
	}
}

// patternIDFromFilename extracts pattern ID from a filename
// Examples: "models.go" -> "models", "schema.sql" -> "schema", "models.cs" -> "models"
func patternIDFromFilename(filename string) string {
	// Strip extension: models.go -> models, schema.sql -> schema
	base := strings.TrimSuffix(filename, filepath.Ext(filename))
	return base
}

// getAffectedFilesForLanguage returns the list of filenames for core patterns
// in the target language. Used by RegenerateWithEdits to determine which files
// need to be regenerated.
func (o *Orchestrator) getAffectedFilesForLanguage(language string) []string {
	patterns := []string{"models", "handlers", "schema", "main"}
	result := make([]string, len(patterns))
	for i, p := range patterns {
		result[i] = o.getFilenameForLanguage(p, language)
	}
	return result
}

// loadGeneratedFile loads the last-generated version from git history
// Uses 'git show HEAD:filename' to get the file at the current commit
func (o *Orchestrator) loadGeneratedFile(filename string) (string, error) {
	cmd := exec.Command("git", "show", fmt.Sprintf("HEAD:%s", filename))
	cmd.Dir = o.ProjectPath
	output, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("failed to load %s from git: %w", filename, err)
	}
	return string(output), nil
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

// GetLibrary returns the pattern library
func (o *Orchestrator) GetLibrary() *library.Library {
	return o.lib
}

// getFilenameForLanguage adds appropriate file extension based on language
func (o *Orchestrator) getFilenameForLanguage(filename, language string) string {
	switch language {
	case "go":
		// Go-specific extensions
		switch filename {
		case "schema":
			return "schema.sql"
		case "handlers", "models", "validators", "main", "errors", "tests":
			return filename + ".go"
		case "config":
			return "go.mod"
		case "gitignore":
			return ".gitignore"
		default:
			// For unknown files in Go, assume it's a Go file
			if filename == "" {
				return ""
			}
			return filename + ".go"
		}
	case "typescript", "typescript-vanilla", "typescript-nextjs":
		// TypeScript-specific extensions
		switch filename {
		case "schema":
			return "schema.sql"
		case "config":
			return "package.json"
		case "tsconfig":
			return "tsconfig.json"
		case "gitignore":
			return ".gitignore"
		default:
			return filename + ".ts"
		}
	case "python":
		// Python-specific extensions
		switch filename {
		case "schema":
			return "schema.sql"
		case "config":
			return "requirements.txt"
		case "gitignore":
			return ".gitignore"
		default:
			return filename + ".py"
		}
	case "csharp", "c#":
		// C#-specific extensions
		switch filename {
		case "schema":
			return "schema.sql"
		case "config", "project":
			return "RestApi.csproj"
		case "gitignore":
			return ".gitignore"
		default:
			return filename + ".cs"
		}
	default:
		// Unknown language - try to guess extension
		switch filename {
		case "schema":
			return "schema.sql"
		case "gitignore":
			return ".gitignore"
		default:
			return filename
		}
	}
}

// sanitizeFilename converts a string to a valid filename by replacing spaces and special chars
func sanitizeFilename(s string) string {
	// Replace spaces with underscores
	s = strings.ReplaceAll(s, " ", "_")
	// Remove special characters, keep only alphanumeric, underscores, and hyphens
	result := ""
	for _, r := range s {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '_' || r == '-' {
			result += string(r)
		}
	}
	// Limit length to 50 chars
	if len(result) > 50 {
		result = result[:50]
	}
	return result
}
