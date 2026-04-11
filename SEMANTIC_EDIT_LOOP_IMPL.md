# Semantic Edit Loop Implementation Plan

**Status:** Ready for implementation  
**Target Completion:** 6-8 implementation sessions  
**Core Risk:** Merge strategy complexity (mitigated below)

---

## Overview: Remaining Work

The semantic edit loop enables:
```
User generates code → User manually edits code → User requests semantic change
    ↓
System analyzes current code → reconstructs current Request
System maps user intent → RequestDelta (semantic changes)
System merges: current Request + delta = updated Request  
System regenerates with merge strategy
Output: Updated code with user edits preserved
```

**What's Done:**
- ✅ `RequestDelta` schema (engine/delta.go)
- ✅ `Request.ApplyDelta()` merge logic (engine/request.go:98-166)
- ✅ Code Analyzer with AST matching (engine/analyzer/analyzer.go, 15/15 tests passing)
- ✅ Edit detection (engine/analyzer/edits.go)
- ✅ Intent mapper scaffold (engine/intent_mapper.go)

**What Remains (4 major components):**
1. Orchestrator helpers: `determineAffectedFiles()`, `mergeEdits()`
2. Orchestrator orchestration: `RegenerateWithEdits()`
3. CLI integration: "edit" mode command
4. E2E test: Full workflow validation

---

## Implementation Plan: Step-by-Step

### Step 1: Implement Helper Methods in Orchestrator

**Purpose:** Identify which files changed due to Request modifications and merge user edits back in.

**Files:**
- Modify: `engine/orchestrator.go`

**What to Add:**

#### 1a. `DetermineAffectedFiles(oldReq, newReq *Request) []string`

Determines which generated files need regeneration based on Request changes.

```go
// Returns list of files affected by Request changes
// Example: if Task entity gained a "priority" field:
//   handlers.go (task handlers affected)
//   models.go (Task model affected)
//   schema.sql (Task table DDL affected)
func (o *Orchestrator) DetermineAffectedFiles(oldReq, newReq *Request) []string {
    affected := make(map[string]bool)
    
    // 1. Check entity changes
    for _, newEntity := range newReq.Entities {
        oldEntity := oldReq.GetEntity(newEntity.Name)
        if oldEntity == nil {
            // New entity - affects models + handlers + schema
            affected["models.go"] = true
            affected["handlers.go"] = true
            affected["schema.sql"] = true
            continue
        }
        
        // Check field changes (add/remove/modify)
        if !entitiesEqual(oldEntity, newEntity) {
            affected["models.go"] = true
            affected["handlers.go"] = true
            affected["schema.sql"] = true
        }
    }
    
    // 2. Check entity removals
    for _, oldEntity := range oldReq.Entities {
        if newReq.GetEntity(oldEntity.Name) == nil {
            affected["models.go"] = true
            affected["handlers.go"] = true
            affected["schema.sql"] = true
        }
    }
    
    // 3. Check endpoint changes
    for _, newEp := range newReq.Endpoints {
        oldEp := oldReq.GetEndpoint(newEp.Path)
        if oldEp == nil {
            // New endpoint - affects handlers + router
            affected["handlers.go"] = true
            affected["router.go"] = true
            continue
        }
        
        if !endpointsEqual(oldEp, newEp) {
            affected["handlers.go"] = true
            affected["router.go"] = true
        }
    }
    
    // 4. Check endpoint removals
    for _, oldEp := range oldReq.Endpoints {
        if newReq.GetEndpoint(oldEp.Path) == nil {
            affected["handlers.go"] = true
            affected["router.go"] = true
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
```

**Test Strategy:**
- Test case 1: Add field to existing entity
  - Input: Task{id, title} → Task{id, title, priority}
  - Expected: ["models.go", "handlers.go", "schema.sql"]
- Test case 2: Add new entity
  - Input: Entities{Task} → Entities{Task, Comment}
  - Expected: ["models.go", "handlers.go", "schema.sql"]
- Test case 3: Remove endpoint
  - Input: [GET /tasks, POST /tasks] → [GET /tasks]
  - Expected: ["handlers.go", "router.go"]

---

#### 1b. `MergeEdits(oldFile, newGenerated, userEdited string) (string, error)`

Three-way merge: take user-edited code, apply new generation on top, preserve user changes.

**Strategy:** Merge by structure (don't do line-by-line diff):
1. Parse newGenerated and userEdited as AST
2. For each top-level function/struct in newGenerated:
   - If user edited that function (by matching signature), use user version
   - If new in generated, add it
3. Preserve unmodified generated code

```go
// MergeEdits performs a 3-way merge to preserve user edits
// Returns merged code, or error if unresolvable conflict
func (o *Orchestrator) MergeEdits(filename, oldGenerated, newGenerated, userEdited string) (string, error) {
    // Special handling for different file types
    switch {
    case strings.HasSuffix(filename, ".go"):
        return o.mergeGoCode(oldGenerated, newGenerated, userEdited)
    case strings.HasSuffix(filename, ".sql"):
        return o.mergeSQLCode(oldGenerated, newGenerated, userEdited)
    case strings.HasSuffix(filename, ".md"):
        // Markdown: keep user version if modified, otherwise use new
        return userEdited, nil
    default:
        // Default: if modified, keep user version
        if userEdited != oldGenerated {
            return userEdited, nil
        }
        return newGenerated, nil
    }
}

// mergeGoCode merges Go files by function signatures
func (o *Orchestrator) mergeGoCode(oldGen, newGen, userEdit string) (string, error) {
    // Parse all three versions
    fset := token.NewFileSet()
    oldAST, err := parser.ParseFile(fset, "old.go", oldGen, parser.ParseComments)
    if err != nil {
        return "", fmt.Errorf("failed to parse old: %w", err)
    }
    
    newAST, err := parser.ParseFile(fset, "new.go", newGen, parser.ParseComments)
    if err != nil {
        return "", fmt.Errorf("failed to parse new: %w", err)
    }
    
    userAST, err := parser.ParseFile(fset, "user.go", userEdit, parser.ParseComments)
    if err != nil {
        return "", fmt.Errorf("failed to parse user: %w", err)
    }
    
    // Build map of user-edited functions by signature
    userFuncs := o.extractFunctionSignatures(userAST)
    newFuncs := o.extractFunctionSignatures(newAST)
    oldFuncs := o.extractFunctionSignatures(oldAST)
    
    // Merge strategy:
    // For each function in newGenerated:
    //   - If user edited it (signature matches), take user version
    //   - Else take new version
    result := &strings.Builder{}
    result.WriteString(fmt.Sprintf("package %s\n\n", newAST.Name.Name))
    
    // Copy imports from new
    o.writeImports(result, newAST)
    
    // Merge functions
    for sig, newFunc := range newFuncs {
        if userFunc, edited := userFuncs[sig]; edited {
            // User edited this function, keep it
            o.writeFunctionSource(result, userFunc, userEdit)
        } else {
            // Not edited, use new version
            o.writeFunctionSource(result, newFunc, newGen)
        }
    }
    
    // Add any new functions from userAST that weren't in old
    for sig, userFunc := range userFuncs {
        if _, existedBefore := oldFuncs[sig]; !existedBefore {
            // User added this function manually, keep it
            o.writeFunctionSource(result, userFunc, userEdit)
        }
    }
    
    return result.String(), nil
}

// extractFunctionSignatures extracts (receiver, funcName) → *ast.FuncDecl
// e.g., ("", "ListTasks") or ("*TaskHandler", "ServeHTTP")
func (o *Orchestrator) extractFunctionSignatures(f *ast.File) map[string]*ast.FuncDecl {
    sigs := make(map[string]*ast.FuncDecl)
    for _, decl := range f.Decls {
        if fn, ok := decl.(*ast.FuncDecl); ok {
            sig := o.funcSignature(fn)
            sigs[sig] = fn
        }
    }
    return sigs
}

func (o *Orchestrator) funcSignature(fn *ast.FuncDecl) string {
    if fn.Recv == nil {
        return fmt.Sprintf("func %s", fn.Name.Name)
    }
    // Method
    receiver := o.typeString(fn.Recv.List[0].Type)
    return fmt.Sprintf("func (%s) %s", receiver, fn.Name.Name)
}
```

**Test Strategy:**
- Test case 1: User edited function body
  - Old: `func ListTasks() { /* gen code */ }`
  - New: `func ListTasks() { /* new gen code */ }`
  - User: `func ListTasks() { /* user custom code */ }`
  - Expected: User version preserved
  
- Test case 2: New function added to generated
  - Old: `func ListTasks() {...}, func CreateTask() {...}`
  - New: `func ListTasks() {...}, func CreateTask() {...}, func GetTask() {...}`
  - User: `func ListTasks() {...}, func CreateTask() {...}`
  - Expected: GetTask from new, others unchanged

- Test case 3: User added new function manually
  - Old: `func ListTasks() {...}`
  - New: `func ListTasks() {...}, func Validate() {...}`
  - User: `func ListTasks() {...}, func Helper() {...}`
  - Expected: ListTasks (new), Validate (new), Helper (user-added preserved)

---

### Step 2: Implement Orchestrator.RegenerateWithEdits()

**Purpose:** Orchestrate the full regeneration process with edit preservation.

**File:**
- Modify: `engine/orchestrator.go`

**Code:**

```go
// RegenerateWithEdits regenerates code from updated Request while preserving user edits
// Workflow:
//   1. Save old generated files (before user edits)
//   2. Determine affected files based on Request changes
//   3. For each affected file:
//      a. Regenerate from newReq
//      b. If file was modified by user, merge with user changes
//      c. If not modified, use new version
//   4. Verify compilation
//   5. Commit changes
func (o *Orchestrator) RegenerateWithEdits(
    oldReq, newReq *Request, 
    userEditedFiles map[string]string, // filename → file contents
) error {
    o.logf("=== Regenerate with Edit Preservation ===\n")
    
    // Step 1: Load old generated files from git
    o.logf("Step 1: Load old generated files\n")
    oldGenerated := make(map[string]string)
    for _, filename := range []string{"models.go", "handlers.go", "schema.sql", "router.go"} {
        content, err := o.loadGeneratedFile(filename)
        if err != nil {
            o.logf("Warning: Could not load %s: %v\n", filename, err)
            oldGenerated[filename] = ""
        } else {
            oldGenerated[filename] = content
        }
    }
    
    // Step 2: Determine affected files
    o.logf("Step 2: Determine affected files\n")
    affected := o.DetermineAffectedFiles(oldReq, newReq)
    o.logf("Affected files: %v\n", affected)
    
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
                // If merge fails, present conflict markers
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
    
    // Step 5: Commit
    o.logf("Step 5: Commit changes\n")
    if err := o.commitGit(fmt.Sprintf("Edit: %s", newReq.Intent)); err != nil {
        return fmt.Errorf("commit failed: %w", err)
    }
    o.logf("✓ Changes committed\n")
    
    return nil
}

// generateFile generates a single file from the Request
// This delegates to existing generator workers
func (o *Orchestrator) generateFile(filename string, req *Request) (string, error) {
    switch filename {
    case "models.go":
        return workers.GenerateModels(req)
    case "handlers.go":
        return workers.GenerateHandlers(req)
    case "schema.sql":
        return workers.GenerateSchema(req)
    case "router.go":
        return workers.GenerateRouter(req)
    default:
        return "", fmt.Errorf("unknown file: %s", filename)
    }
}

// loadGeneratedFile loads the last-generated version from git history
func (o *Orchestrator) loadGeneratedFile(filename string) (string, error) {
    // Use git show to get the file at HEAD
    cmd := exec.Command("git", "show", fmt.Sprintf("HEAD:%s", filename))
    cmd.Dir = o.ProjectPath
    output, err := cmd.Output()
    if err != nil {
        return "", err
    }
    return string(output), nil
}
```

**Test Strategy:**
- Integration test: 
  1. Generate initial Task CRUD API
  2. User manually modifies handler logic
  3. Call RegenerateWithEdits with "add priority field"
  4. Verify priority field added to models
  5. Verify user handler edits preserved
  6. Verify compilation succeeds

---

### Step 3: CLI Integration - Edit Command

**Purpose:** User-facing command to trigger semantic edit loop.

**File:**
- Modify: `cli/app.go`

**Workflow:**

```
$ rational edit --intent "add priority field to Task"

1. Analyze current code → reconstruct Request
2. Parse intent → call IntentMapper → RequestDelta
3. Apply delta to current Request
4. Preview changes
5. Regenerate with merge
```

**Code:**

```go
// Add to app.go

// EditCommand represents the "edit" command
type EditCommand struct {
    ProjectPath string
    Intent      string
    Preview     bool // Show diff before applying
}

// Execute runs the edit workflow
func (cmd *EditCommand) Execute() error {
    // Step 1: Load current project state
    log.Printf("1. Analyzing current project...\n")
    analyzer := analyzer.NewAnalyzer(globalLibrary) // inject library
    currentReq, editedFiles, err := cmd.reconstructRequest(analyzer)
    if err != nil {
        return fmt.Errorf("failed to analyze project: %w", err)
    }
    log.Printf("   ✓ Reconstructed Request: %v entities, %v endpoints\n", 
        len(currentReq.Entities), len(currentReq.Endpoints))
    
    // Step 2: Map intent to delta
    log.Printf("2. Mapping intent to semantic changes...\n")
    mapper := engine.NewIntentMapper()
    delta, err := mapper.MapIntent(cmd.Intent, currentReq)
    if err != nil {
        return fmt.Errorf("failed to map intent: %w", err)
    }
    log.Printf("   ✓ Generated RequestDelta with %d changes\n", 
        len(delta.EntityDeltas) + len(delta.EndpointDeltas))
    
    // Step 3: Apply delta
    log.Printf("3. Applying semantic changes...\n")
    newReq, err := currentReq.ApplyDelta(delta)
    if err != nil {
        return fmt.Errorf("failed to apply delta: %w", err)
    }
    
    // Step 4: Preview (optional)
    if cmd.Preview {
        log.Printf("4. Preview (showing diff):\n")
        cmd.showDiff(currentReq, newReq)
        resp, err := cmd.promptYesNo("Continue with regeneration?")
        if err != nil || !resp {
            return fmt.Errorf("regeneration cancelled")
        }
    }
    
    // Step 5: Regenerate with merge
    log.Printf("4. Regenerating code with edit preservation...\n")
    orch := engine.NewOrchestrator(cmd.ProjectPath, newReq.ID, "REST", []string{})
    if err := orch.RegenerateWithEdits(currentReq, newReq, editedFiles); err != nil {
        return fmt.Errorf("regeneration failed: %w", err)
    }
    
    log.Printf("✓ Project updated successfully\n")
    return nil
}

// reconstructRequest analyzes current code and reconstructs the Request
func (cmd *EditCommand) reconstructRequest(a *analyzer.Analyzer) (*engine.Request, map[string]string, error) {
    editedFiles := make(map[string]string)
    currentReq := engine.NewRequest("edit-"+time.Now().Format("20060102150405"), "", "")
    
    // Analyze each file
    for _, filename := range []string{"models.go", "handlers.go", "schema.sql", "router.go"} {
        path := filepath.Join(cmd.ProjectPath, filename)
        content, err := os.ReadFile(path)
        if err != nil {
            return nil, nil, err
        }
        
        fileStr := string(content)
        editedFiles[filename] = fileStr
        
        // Try to match snippets
        matches, err := a.MatchSnippets(fileStr, filename)
        if err != nil {
            return nil, nil, err
        }
        
        // Extract semantics from matches
        for _, match := range matches {
            // Use parameters to reconstruct Request
            // This depends on Analyzer.ExtractSemantics() implementation
            cmd.integrateMatchIntoRequest(currentReq, match, filename)
        }
    }
    
    return currentReq, editedFiles, nil
}
```

**Test Strategy:**
- CLI test:
  1. Run `rational init --template crud --entities Task`
  2. Manually edit handlers.go
  3. Run `rational edit --intent "add priority field"`
  4. Verify output shows updated models + merged handlers

---

### Step 4: E2E Test

**Purpose:** Full workflow validation.

**File:**
- Create: `engine/e2e_test.go`

**Test:**

```go
func TestSemanticEditLoop(t *testing.T) {
    // Setup: Create temp project directory
    tmpDir := t.TempDir()
    projectID := "e2e-test-" + time.Now().Format("20060102150405")
    
    // Step 1: Generate initial CRUD API
    t.Log("Step 1: Generate initial CRUD API")
    initialReq := createTaskCRUDRequest()
    orch := engine.NewOrchestrator(tmpDir, projectID, "REST", []string{})
    if err := orch.Execute(initialReq, &engine.AggregationOption{}); err != nil {
        t.Fatalf("initial generation failed: %v", err)
    }
    
    // Verify initial state
    modelsGo := readFile(t, filepath.Join(tmpDir, "models.go"))
    handlersGo := readFile(t, filepath.Join(tmpDir, "handlers.go"))
    if !strings.Contains(modelsGo, "type Task struct") {
        t.Fatal("models.go missing Task struct")
    }
    
    // Commit initial state
    commitGit(t, tmpDir, "Initial: Task CRUD API")
    
    // Step 2: User manually edits handler
    t.Log("Step 2: User manually edits handler")
    userHandlers := strings.ReplaceAll(handlersGo,
        "func (h *TaskHandler) ListTasks",
        "// Custom listing logic\nfunc (h *TaskHandler) ListTasks",
    )
    writeFile(t, filepath.Join(tmpDir, "handlers.go"), userHandlers)
    
    // Step 3: User requests semantic edit
    t.Log("Step 3: Apply semantic edit: add priority field")
    analyzer := analyzer.NewAnalyzer(globalLibrary)
    currentReq, editedFiles, err := analyzeProject(t, tmpDir, analyzer)
    if err != nil {
        t.Fatalf("project analysis failed: %v", err)
    }
    
    // Verify analysis accuracy
    if len(currentReq.Entities) != 1 {
        t.Fatalf("expected 1 entity, got %d", len(currentReq.Entities))
    }
    taskEnt := currentReq.Entities[0]
    if taskEnt.Name != "Task" {
        t.Fatalf("expected Task entity, got %s", taskEnt.Name)
    }
    
    // Map intent to delta
    mapper := engine.NewIntentMapper()
    delta, err := mapper.MapIntent("add priority field to Task", currentReq)
    if err != nil {
        t.Fatalf("intent mapping failed: %v", err)
    }
    
    // Apply delta
    newReq, err := currentReq.ApplyDelta(delta)
    if err != nil {
        t.Fatalf("delta application failed: %v", err)
    }
    
    // Verify delta applied correctly
    newTask := newReq.GetEntity("Task")
    if newTask == nil {
        t.Fatal("Task entity missing after delta")
    }
    if newTask.GetField("priority") == nil {
        t.Fatal("priority field not added to Task")
    }
    
    // Step 4: Regenerate with edit preservation
    t.Log("Step 4: Regenerate with edit preservation")
    if err := orch.RegenerateWithEdits(currentReq, newReq, editedFiles); err != nil {
        t.Fatalf("regeneration failed: %v", err)
    }
    
    // Verify results
    newModelsGo := readFile(t, filepath.Join(tmpDir, "models.go"))
    newHandlersGo := readFile(t, filepath.Join(tmpDir, "handlers.go"))
    
    // 4a. Priority field added
    if !strings.Contains(newModelsGo, "Priority") {
        t.Fatal("priority field not in regenerated models.go")
    }
    
    // 4b. User edits preserved
    if !strings.Contains(newHandlersGo, "Custom listing logic") {
        t.Fatal("user handler edits not preserved")
    }
    
    // 4c. Compilation succeeds
    if err := verifyCompilation(t, tmpDir); err != nil {
        t.Fatalf("compilation failed: %v", err)
    }
    
    t.Log("✓ E2E test passed: semantic edits applied, user edits preserved")
}

// Helper: Create a Task CRUD Request
func createTaskCRUDRequest() *engine.Request {
    req := engine.NewRequest("e2e-task-crud", "crud api for tasks", "Task")
    task := req.AddEntity("Task")
    task.AddField("id", "uuid")
    task.AddField("title", "string")
    task.AddField("status", "string")
    task.AddField("createdAt", "date")
    
    req.AddEndpoint("GET", "/tasks", "", "[]Task")
    req.AddEndpoint("POST", "/tasks", "Task", "Task")
    req.AddEndpoint("GET", "/tasks/{id}", "", "Task")
    req.AddEndpoint("PATCH", "/tasks/{id}", "Task", "Task")
    req.AddEndpoint("DELETE", "/tasks/{id}", "", "empty")
    
    return req
}
```

---

## Risk Mitigation

| Risk | Impact | Mitigation |
|------|--------|-----------|
| **Merge conflicts unresolvable** | Workflow blocked | Fallback: present diff, ask user to resolve manually. Future: improve conflict detection. |
| **AST parsing fails on user code** | Edit preservation breaks | Graceful degradation: use new version if merge fails (logged as warning). |
| **Regenerated code doesn't compile** | Breaking change | Verify compilation before committing. Rollback to previous commit if needed. |
| **Analysis reconstructs wrong Request** | Cascading errors | Unit test Analyzer against 20+ code samples. Use high confidence threshold (>0.80) for matches. |
| **Intent mapper misunderstands intent** | Wrong delta generated | Validate delta against current Request. Show delta preview before applying. |
| **File type not supported** | Silent data loss | Default fallback for unknown file types: keep user version if modified, otherwise new. Log warning. |

---

## Implementation Order (Recommended)

1. **Step 1a:** Implement `DetermineAffectedFiles()`
   - Simplest: just data structure traversal
   - No I/O, no external dependencies
   - Easy to test in isolation

2. **Step 1b:** Implement `MergeEdits()` with Go file focus
   - Core complexity: 3-way merge
   - Test heavily with hand-crafted examples
   - Later: add SQL, markdown, other formats

3. **Step 2:** Implement `RegenerateWithEdits()` orchestration
   - Wires together pieces from steps 1a, 1b, and existing code
   - Calls git, runs compiler, commits
   - Natural integration point

4. **Step 3:** CLI integration
   - User-facing layer
   - Depends on steps 1-2, plus existing Analyzer and IntentMapper
   - Test manually first, then automate

5. **Step 4:** E2E test
   - Validation of full workflow
   - Use generated examples (Task CRUD API)
   - Smoke test: generate → edit → semantic change → regenerate

---

## Success Criteria

### Unit Tests (per step)
- **Step 1a:** DetermineAffectedFiles identifies correct files for 5+ scenarios
- **Step 1b:** MergeEdits preserves user edits in 5+ Go code scenarios, handles conflicts gracefully
- **Step 2:** RegenerateWithEdits orchestrates 3 file types without error
- **Step 3:** CLI parses arguments, calls orchestrator, shows output

### Integration Tests
- Analyze generated code → reconstruct 100% accurate Request
- Analyze edited code → detect 100% of user changes
- Merge edited + newly generated → preserve user edits and include new code
- Compilation succeeds post-merge

### E2E Test
- Generate Task CRUD → User edits handler → Request "add priority" → Regenerate
  - ✓ Priority field added to models, schema, handlers
  - ✓ User handler edits preserved
  - ✓ Code compiles
  - ✓ Git history clean (no merge commits)

---

## Key Design Decisions: Settled

### 1. Merge Strategy: AST-based (not conflict markers)

**Decision:** Match functions by signature, preserve user-edited functions.

**Why:** 
- No merge markers in source (cleaner UX)
- Natural for Go (functions are renameable, method receivers are static)
- Scales to other languages (methods in Python, Java, etc.)

**Alternative Rejected:** Line-by-line diff3 merge → too fragile, creates noise.

---

### 2. Affected Files Detection: Structural (not pattern-based)

**Decision:** Traverse Request entities/endpoints, check for changes, return file list.

**Why:**
- Simple, deterministic
- Works for any architecture (REST, GraphQL, gRPC with extensions)
- Easy to audit (code is obvious)

**Alternative Rejected:** Hardcoded rules per-file → not extensible.

---

### 3. Compilation Verification: Always required

**Decision:** Run `go build` after merge, fail if errors.

**Why:**
- Catches merge errors early (before user sees them)
- Guarantees output is compilable
- Takes <1s (acceptable UX)

**Alternative Rejected:** Skip if no conflicts → false sense of safety.

---

## Integration with Existing Code

### Workers (existing)
- `workers.GenerateModels(req *Request) string`
- `workers.GenerateHandlers(req *Request) string`
- `workers.GenerateSchema(req *Request) string`
- `workers.GenerateRouter(req *Request) string`

These are already implemented and called by `Orchestrator.generateFiles()`. Step 2 will call `generateFile()` for affected files only.

### Library (existing)
- `library.Library` has snippets as grammar
- Analyzer matches code against snippets (15/15 tests passing)
- This is our source of truth for "what generated code looks like"

### Intent Mapper (existing skeleton)
- `IntentMapper.MapIntent(intent string, current *Request) (*RequestDelta, error)`
- Framework is in place, needs Gemma/Claude API wiring (user's concern, not ours)

### CLI (existing)
- `cli/app.go` has `GenerateCommand`
- Add `EditCommand` alongside it
- Both use `engine.Orchestrator`

---

## Testing Checklist

- [ ] DetermineAffectedFiles: 5 unit tests pass
- [ ] MergeEdits: 8 unit tests pass (5 Go merge scenarios, 1 SQL, 1 markdown, 1 unknown)
- [ ] RegenerateWithEdits: integration test (generate → merge → verify)
- [ ] CLI: manual smoke test (edit --intent "...", verify output)
- [ ] E2E: full workflow (generate CRUD → edit → semantic change → regenerate)
- [ ] Compilation: post-merge builds without errors
- [ ] Regression: existing GenerateCommand still works

---

## Deployment Strategy

1. **Branch:** `feature/semantic-edit-loop`
2. **Commit structure:**
   - Commit 1: Step 1a (DetermineAffectedFiles + tests)
   - Commit 2: Step 1b (MergeEdits + tests)
   - Commit 3: Step 2 (RegenerateWithEdits + integration test)
   - Commit 4: Step 3 (CLI + smoke test)
   - Commit 5: Step 4 (E2E test)
3. **PR:** Single PR, all commits
4. **Merge:** Squash to main (one clean commit: "Feat: semantic edit loop")

---

## Post-Implementation

### Future Enhancements
- SQL merge strategy (handle ALTER TABLE conflicts)
- Markdown merge (preserve user docs)
- Conflict markers as fallback (for complex merges)
- Audit trail (log which edits were preserved, which were lost)
- Undo/redo (store old Request + delta in `.rational/history/`)

### Monitoring
- Log merge conflicts (file + signature)
- Track regeneration performance (timing per step)
- Monitor compilation failures
