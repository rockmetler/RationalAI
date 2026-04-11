# Semantic Edit Loop: Phase Specification (Refined)

## Overview

Users should be able to iteratively refine generated code through natural language prompts, while preserving manual edits.

```
Generate: "REST API for task management"
  ↓ [produces: models.go, handlers.go, schema.sql, tests]
  ↓ [user edits handler logic, preserves generated structure]
  ↓
Edit: "add priority field to Task, make it sortable"
  ↓ [system analyzes current code using library snippets as grammar]
  ↓ [LLM converts intent to semantic delta (at Request level)]
  ↓ [system merges delta with current Request]
  ↓ [system regenerates affected files only]
  ↓ [user edits preserved in non-regenerated sections]
  ↓
Output: Updated project with new field + user edits intact
```

---

## Current Architecture (What Exists)

```
Library (library/definitions.go)
├── Snippets (Go templates with {{.Field}} placeholders)
│   └── db_models, rest_handler, rest_router, validators, errors
├── Patterns (define which snippets compose + dependencies)
│   └── postgres_schema, rest_handlers, validation, error_handling
└── Architectures (define pattern combinations)
    └── rest_simple: [postgres_schema, validation, error_handling, rest_handlers]

Request Schema (engine/request.go)
├── Entities []*Entity{Name, Fields[]*Field{Name, Type, Required}}
├── Endpoints []*Endpoint{Method, Path, Accepts, Returns}
├── Constraints{Hard[], Soft[]}
└── Preferences{Efficiency, Readability}

Generation (workers/generator.go → orchestrator.go)
├── GenerateMain() → string (Go code)
├── GenerateHandlers() → string (Go code)
├── GenerateModels() → string (Go code)
└── [etc] → orchestrator writes to disk
```

---

## Refined Architecture: Request ↔ Code Loop

```
┌───────────────────────────────────────────────────┐
│         Request Schema (Semantic Model)           │
│  Entities, Endpoints, Constraints, Preferences    │
└────────────────┬────────────────────┬─────────────┘
                 │                    │
                 ↓                    ↓
            [Generator]         [Analyzer]
         (current code)      (NEW: reverse)
            workers/           engine/
            generator         analyzer/
                 │                    │
                 ↓                    ↑
         ┌───────────────────────────┐
         │  Go Code Files (on disk)  │
         │  (may have user edits)    │
         └───────────────────────────┘

**Key:** Analyzer uses Library snippets as grammar/patterns to match code
```

---

## Detailed Components (Refined)

### 1. RequestDelta Schema

```go
// engine/delta.go - NEW FILE

type RequestDelta struct {
  // Entity modifications
  EntityDeltas map[string]*EntityDelta  // entity name → changes
  
  // Endpoint modifications  
  EndpointDeltas map[string]*EndpointDelta  // endpoint path → changes
  
  // New entities
  AddEntities []*Entity
  
  // New endpoints
  AddEndpoints []*Endpoint
  
  // Removals
  RemoveEntities []string  // entity names
  RemoveEndpoints []string // endpoint paths
  
  // Metadata
  CreatedAt time.Time
  Intent    string  // original user intent
}

type EntityDelta struct {
  AddFields    []*Field
  RemoveFields []string
  // Note: Field modification happens at Request merge time
}

type EndpointDelta struct {
  // Endpoint metadata can change
  NewMethod   string  // if empty, no change
  NewPath     string  // if empty, no change
  NewReturns  string  // if empty, no change
}
```

### 2. Code Analyzer (Reverse Engineering)

New package: `engine/analyzer/`

Uses **library snippets as grammar**. Key insight: library snippets are the canonical forms.

```go
// engine/analyzer/analyzer.go - NEW PACKAGE

type Analyzer struct {
  Library *library.Library
}

func (a *Analyzer) ReverseEngineer(projectPath string) (*Request, *CodeMap, error) {
  // Main entry point
  // Returns: reconstructed Request + mapping of file→snippet
  
  // 1. Load all .go files from projectPath
  // 2. For each file, identify which snippets it matches
  // 3. Extract parameters from matches
  // 4. Reconstruct Request
  // 5. Create CodeMap (tracks which snippet produced which file)
}

// Snippet matching: given Go code, find best-matching snippet
func (a *Analyzer) MatchSnippets(code string) []*SnippetMatch {
  // Returns ranked list of matching snippets (confidence score)
  // Uses AST comparison:
  //   - Parse generated code (AST1)
  //   - Parse snippet template with dummy data (AST2)
  //   - Compare structure similarity
  // Fuzzy matching for variations (formatting, comments, etc.)
}

type SnippetMatch struct {
  Snippet    *library.Snippet
  Confidence float64  // 0-1
  Parameters map[string]interface{}  // extracted {{.Field}} values
}

// Parameter extraction: reverse template substitution
func (a *Analyzer) ExtractParameters(code string, snippet *library.Snippet) (map[string]interface{}, error) {
  // Given code that matches a snippet, extract what was substituted
  // Example:
  //   Snippet: "type {{.EntityName}} struct { {{range .Fields}}{{.Name}} {{.GoType}}\n{{end}} }"
  //   Code:    "type Task struct { id string\ntitle string\n}"
  //   Extract: {EntityName: "Task", Fields: [{Name: "id", GoType: "string"}, ...]}
  
  // Strategy: Parse both as AST, compare structure, extract values
}

// CodeMap tracks file→pattern→snippet relationships
type CodeMap struct {
  FileToSnippets map[string][]*SnippetMatch  // models.go → [db_models snippet]
  PatternUsage   map[string]bool             // which patterns were detected
}

// Reconstruction: build Request from extracted data
func (a *Analyzer) ReconstructRequest(codeMap *CodeMap) (*Request, error) {
  // Combine all extracted parameters into single Request
  // Use library pattern dependencies to ensure consistency
}
```

### 3. Edit Detection

```go
// engine/analyzer/edits.go - NEW FILE

type EditLog struct {
  Original        map[string]string  // filename → original content
  Current         map[string]string  // filename → current content
  UserEdits       map[string][]*Edit // filename → list of changes
  UnchangedFiles  []string           // files user didn't edit
}

type Edit struct {
  Type    string // "added_lines", "modified_lines", "removed_lines"
  Lines   []int  // affected line numbers
  Content string
}

func DetectEdits(original, current map[string]string) *EditLog {
  // Diff original vs current for each file
  // Use line-based diff (git-style)
  // Return: what user changed where
}
```

### 4. LLM Intent Mapper

```go
// engine/intent_mapper.go - NEW FILE

type IntentMapper struct {
  Client *anthropic.Client  // Anthropic API client
}

func (im *IntentMapper) MapIntent(intent string, currentReq *Request) (*RequestDelta, error) {
  // Convert user intent to RequestDelta
  // Prompt LLM with:
  //   - Current Request state (as JSON)
  //   - User intent (natural language)
  //   - Explanation of RequestDelta schema
  //   - Valid operations
  
  // Returns RequestDelta in structured JSON format
  
  prompt := fmt.Sprintf(`You are a semantic code editor. Given the current code structure 
    and a user's intent, output the minimal changes needed.
    
    Current Request:
    %s
    
    User Intent:
    "%s"
    
    Output ONLY valid JSON RequestDelta. No explanation.`, 
    marshalRequest(currentReq), intent)
  
  response := im.Client.Messages.New(...)
  delta := parseRequestDelta(response.Content)
  
  return delta, nil
}
```

### 5. Request Merge

```go
// engine/request.go - ADD METHODS

func (r *Request) ApplyDelta(delta *RequestDelta) (*Request, error) {
  merged := r.Clone()
  
  // Merge entity changes
  for name, entityDelta := range delta.EntityDeltas {
    entity := merged.GetEntity(name)
    if entity == nil {
      return nil, fmt.Errorf("entity not found: %s", name)
    }
    // Add fields
    for _, field := range entityDelta.AddFields {
      entity.AddField(field.Name, field.Type)
    }
    // Remove fields
    for _, fieldName := range entityDelta.RemoveFields {
      entity.RemoveField(fieldName)
    }
  }
  
  // Add new entities
  merged.Entities = append(merged.Entities, delta.AddEntities...)
  
  // Remove entities
  for _, name := range delta.RemoveEntities {
    merged.RemoveEntity(name)
  }
  
  // Merge endpoint changes
  // ... similar to entities
  
  return merged, nil
}
```

### 6. Smart Regeneration (Updated Orchestrator)

```go
// engine/orchestrator.go - ADD METHOD

func (o *Orchestrator) RegenerateWithEdits(
  currentReq *Request,
  newReq *Request,
  editLog *analyzer.EditLog,
) error {
  // Regenerate only files affected by Request changes
  
  // 1. Detect which files changed due to Request
  affectedFiles := o.determineAffectedFiles(currentReq, newReq)
  // Task entity changed? → models.go, validators.go, schema.sql
  // Endpoint added? → handlers.go, router.go
  
  // 2. Generate fresh code for affected files
  files := map[string]string{
    "models.go": workers.GenerateModels(newReq.Entities),
    // ... other affected files
  }
  
  // 3. For files with user edits, merge
  for file, newCode := range files {
    if editLog.HasUserEdits(file) {
      // Merge: try to reapply user edits on new code
      merged, conflicts := o.mergeEdits(
        editLog.Original[file],
        newCode,
        editLog.UserEdits[file],
      )
      if conflicts > 0 {
        // Write with conflict markers
        o.writeWithConflictMarkers(file, merged)
      } else {
        o.writeFile(file, merged)
      }
    } else {
      // No user edits, just write fresh code
      o.writeFile(file, newCode)
    }
  }
  
  // 4. Verify compilation
  return o.verify()
}

func (o *Orchestrator) mergeEdits(original, newGenerated string, userEdits []*analyzer.Edit) (string, int) {
  // Simple merge strategy:
  // 1. Apply user edits to new code
  // 2. Try to preserve line regions
  // 3. If conflicts, use 3-way merge or insert conflict markers
  
  // Returns: merged code + number of conflicts
  
  // Implementation: Use a diff/merge library or implement line-based merge
}
```

---

## Workflow

### CLI Extension

```bash
# Initial generation
$ rational generate
? What do you want to build?: REST API for tasks
✓ Generated project at /tmp/task_api_generated

# User edits code...

# Incremental edit
$ cd /tmp/task_api_generated
$ rational edit
? What changes?: add priority field to Task, make it optional
✓ Analyzed current code
✓ Extracted Request state
✓ Applied delta
✓ Regenerated affected files
✓ User edits preserved in handlers.go

? Review changes? [y/n]: y
[shows diff]
```

### Detailed Flow

```
1. User: "add priority field"
   ↓
2. System: Analyze current project
   - Load all .go files
   - Match code blocks to library snippets
   - Extract: Task entity = {id, title, status, createdAt}
   - Detect edits: lines 45-67 in handlers.go modified
   ↓
3. System: Get current Request
   - CurrentReq.Entities[Task].Fields = [id, title, status, createdAt]
   ↓
4. LLM: Map intent to delta
   - Prompt: "User wants to add priority field, which is optional integer"
   - LLM returns: RequestDelta{
       EntityDeltas: {
         Task: {
           AddFields: [{Name: "priority", Type: "int", Required: false}]
         }
       }
     }
   ↓
5. System: Merge
   - UpdatedReq = CurrentReq.ApplyDelta(delta)
   - UpdatedReq.Entities[Task].Fields = [id, title, status, priority, createdAt]
   ↓
6. System: Identify affected files
   - models.go: changed (new field)
   - schema.sql: changed (new column)
   - handlers.go: potentially affected (but user edited, so be careful)
   - validators.go: changed (new validation rule)
   ↓
7. System: Regenerate
   - models.go: full regenerate with new priority field
   - schema.sql: full regenerate with new column + indexes
   - validators.go: full regenerate with priority validator
   - handlers.go: regenerate + reapply user edits
   ↓
8. System: Verify
   - go build
   - go test
   - Schema valid
   ↓
9. Output: Updated project with priority field + user edits intact
```

---

## Success Criteria

- [ ] Analyzer can reconstruct original Request from any generated project with 100% accuracy
- [ ] Analyzer detects user edits with 95%+ accuracy (false positives on formatting acceptable)
- [ ] LLM mapper converts natural language intents to RequestDeltas correctly (10/10 test cases)
- [ ] Merge strategy preserves user edits in non-affected code sections
- [ ] E2E test: generate → edit → prompt change → regenerate → success
- [ ] Conflict detection and user-friendly error messages

---

## Known Challenges (from Code Review)

### Challenge 1: Snippet Templates are Complex

**Problem:** Library snippets use Go text/template with:
- `{{range}}` loops (for Entities, Endpoints, Fields)
- Pipe functions (`{{.Name | ToTitle}}`)
- Conditionals and nested ranges
- JSON tag formatting with backticks

**Example (db_models snippet):**
```
{{range .Entities}}
type {{.Name}} struct {
{{range .Fields}}	{{.Name | ToTitle}} {{.GoType}} `json:"{{.Name}}"`
{{end}}}
{{end}}
```

**Mitigation:**
- Parse templates as AST (analyze structure, not just text)
- Extract {{.Field}} references to understand template contract
- When matching code against template, compare structure not text
- Build a template analysis tool first (understand what template outputs)

### Challenge 2: Multiple Snippets per File

**Problem:** Generated models.go contains output from `db_models` snippet (entities). But handlers.go contains output from `rest_handler` snippet (endpoints). Same file can have multiple snippets.

**Example:** handlers.go combines:
- `rest_handler` snippet (handler functions)
- `rest_router` snippet (route setup)
- Possibly `rest_main` snippet (main function) — though that was moved to main.go

**Mitigation:**
- Track file→[snippets] mapping
- Each snippet output has boundaries (we know where it starts/ends)
- Regenerate one snippet at a time, recombine carefully

### Challenge 3: Current Generator Returns Hardcoded Strings

**Problem:** Current `workers/generator.go` has functions like:
```go
func GenerateMain() string { return "package main\n\nfunc main() { ... }" }
func GenerateHandlers(endpoints any) string { return "..." }
```

These are not using the library snippets—they're hardcoded returns.

**Implication for this phase:**
- When we implement the analyzer, we need to match against what ACTUALLY gets generated
- May need to refactor generator to use library.Snippets directly
- Or accept that we're reverse-engineering the output not the templates

**Mitigation:**
- For Phase 7.5, match against actual generated output
- Consider refactoring generator to use library.Snippet templates in Phase 8+
- Document what each GenerateX() produces for reverse engineering

### Challenge 4: Parameter Extraction Ambiguity

**Problem:** If we extract "Task" as entity name from generated code, how do we know if it was:
- Generated with `Entities=[Task{...}]` 
- Or manually added by user
- Or partially user-modified

**Example:**
```go
type Task struct {           // was this in original snippet output?
  ID string `json:"id"`
  Priority int `json:"priority"` // or was this user-added?
}
```

**Mitigation:**
- Store original generated code in `.rational/original_models.go` alongside metadata
- OR use git history (original file is in git history)
- OR be conservative: flag uncertain extractions for user review

### Challenge 5: User Edits Inside Generated Structures

**Problem:** User might edit inside a `{{range}}` loop in generated code:
```go
// GENERATED:
{{range .Endpoints}}
func handle{{.Name}}(w http.ResponseWriter, r *http.Request) {
  // TODO: implement
  w.WriteHeader(http.StatusOK)
}
{{end}}

// USER EDITS (adds logic inside the handler):
func handleGetTasks(w http.ResponseWriter, r *http.Request) {
  // Custom implementation
  tasks := db.Query(...)
  w.WriteHeader(http.StatusOK)
  json.Encode(w, tasks)
}
```

Regenerating with a new endpoint order/count becomes complex.

**Mitigation:**
- Treat handler bodies as "editable regions"
- When regenerating handlers.go, preserve the body of each handler
- Match handlers by name (handleGetTasks, handleCreateTask, etc.)
- Merge strategy: keep handler names, update signatures if endpoint spec changed, keep bodies

---

## Testing Strategy (Refined)

### Unit Tests (Per Component)

**Snippet Matching:**
- [ ] Match db_models snippet against generated models.go (exact)
- [ ] Match db_models with reformatted code (spacing, comments)
- [ ] No false positives (shouldn't match wrong snippet)
- [ ] Confidence scoring (high for exact, lower for variations)
- Test on: 20+ code samples from actual generation

**Parameter Extraction:**
- [ ] Extract Entities from db_models match
- [ ] Extract Fields with types and JSON tags
- [ ] Handle {{range}} loops correctly
- [ ] No false extractions
- Test: 10 generated code → extracted Parameters → verify accuracy

**Edit Detection:**
- [ ] Detect added lines (user additions)
- [ ] Detect modified lines (user changes)
- [ ] Detect removed lines (user deletions)
- [ ] Track line numbers accurately
- [ ] Ignore formatting-only changes (optional)

**Request Merge:**
- [ ] Add field to entity
- [ ] Remove field from entity
- [ ] Add endpoint
- [ ] Remove endpoint
- [ ] Add new entity
- [ ] Test idempotence: merge(merge(req, d1), d2) == merge(req, combine(d1,d2))

**LLM Intent Mapping:**
- [ ] Parse LLM response to valid RequestDelta
- [ ] Handle 10 different intents correctly
- [ ] Reject invalid deltas with clear error
- [ ] Examples:
  - "add priority field to Task"
  - "make status field optional"
  - "add GET /tasks/{id}/history endpoint"
  - "remove dueDate field"

### Integration Tests

**Full E2E Workflow:**
1. Generate: "REST API for tasks"
2. Analyze: Read generated code
3. Edit: Modify handler on lines 45-67
4. Intent: "add priority field to Task"
5. Merge: Apply delta to current Request
6. Regenerate: Create updated models.go, handlers.go, schema.sql
7. Verify: Project still compiles + tests pass
8. Assert: Handler edits preserved

**Conflict Scenarios:**
- [ ] User edits conflicting with regeneration
- [ ] Multiple deltas in sequence
- [ ] Incompatible changes (e.g., remove field used in endpoint)

### Scenario Tests

```go
// scenarios/add_field_scenario_test.go
func TestScenario_AddFieldToEntity(t *testing.T) {
  // 1. Generate: REST API with Task entity (id, title, status)
  // 2. Edit: Manually modify handlers.go lines 45-67
  // 3. Analyze: Reconstruct current Request
  // 4. Intent: "add priority field to Task as integer"
  // 5. Merge: Apply delta
  // 6. Regenerate: Only affected files
  // 7. Verify: priority in models.go, schema.sql, validators.go
  // 8. Assert: handler edits still there, project builds
}

// scenarios/add_endpoint_scenario_test.go
func TestScenario_AddEndpoint(t *testing.T) {
  // Similar flow but adding new endpoint
}

// scenarios/multiple_edits_scenario_test.go
func TestScenario_MultipleSequentialEdits(t *testing.T) {
  // Generate → edit1 → analyze → intent1 → regenerate
  // → edit2 → analyze → intent2 → regenerate
  // Verify all changes compose correctly
}
```

---

## Implementation Order (Realistic)

1. **RequestDelta schema** (foundation) - 1 day
   - engine/delta.go with EntityDelta, EndpointDelta

2. **Edit Detection** (prerequisite) - 2 days
   - Line-based diff between original and current code
   - Build EditLog tracking what changed

3. **Request Merge** (foundation) - 1 day
   - Add Clone(), ApplyDelta() to Request
   - Handle entity/endpoint add/remove/modify

4. **Snippet Matching** (hardest part) - 5-7 days
   - Go AST parsing of both template and code
   - Similarity scoring algorithm
   - Confidence thresholds and ranking
   - This is the core of reverse engineering

5. **Parameter Extraction** (depends on matcher) - 3-4 days
   - Reverse template substitution
   - Extract {{.Field}} values from matched code
   - Handle range loops and conditionals in templates

6. **Semantic Reconstruction** - 2 days
   - Combine all extracted parameters
   - Build Request from CodeMap
   - Validate consistency with library patterns

7. **LLM Intent Mapper** - 2 days
   - Prompt engineering for RequestDelta output
   - JSON parsing + validation
   - Test on 10+ example intents

8. **Smart Regenerator** - 3 days
   - Determine affected files from Request delta
   - Implement merge strategy (line-based or 3-way)
   - Conflict detection and markers

9. **E2E Integration & CLI** - 2 days
   - CLI command "rational edit"
   - Full workflow integration
   - User prompts and diff review

10. **Comprehensive Testing** - 3-4 days
    - Unit tests for each component
    - Scenario tests (add field, add endpoint, etc.)
    - Integration tests (full loop)

---

## Files to Create/Modify

**New Files:**
```
engine/
├── delta.go                    # RequestDelta, EntityDelta schemas
├── intent_mapper.go            # LLM intent → RequestDelta
└── analyzer/                   # NEW PACKAGE
    ├── analyzer.go             # Main Analyzer + ReverseEngineer()
    ├── matcher.go              # MatchSnippets() using AST
    ├── extractor.go            # ExtractParameters()
    ├── reconstructor.go        # ReconstructRequest()
    └── edits.go                # EditLog + DetectEdits()

tests/
├── analyzer/                   # NEW PACKAGE
│   ├── matcher_test.go         # Snippet matching accuracy
│   ├── extractor_test.go       # Parameter extraction
│   ├── reconstructor_test.go   # Request reconstruction
│   └── edits_test.go           # Edit detection
├── intent_mapper_test.go       # LLM mapping + JSON parsing
├── delta_test.go               # RequestDelta merging
└── scenarios/                  # E2E scenario tests (use existing structure)
    ├── add_field_test.go
    ├── add_endpoint_test.go
    └── multiple_edits_test.go
```

**Modified Files:**
```
engine/
├── request.go                  # Add Clone(), GetEntity(), RemoveEntity()
│                               # Add ApplyDelta() method
├── orchestrator.go             # Add RegenerateWithEdits()
│                               # Add determineAffectedFiles()
│                               # Add mergeEdits()
└── errors.go                   # Add error types for analyzer

cli/
├── app.go                       # Add editFlow() alongside generateFlow()
└── ui.go                        # Add prompts for edit workflow

main.go                          # Route to edit vs generate based on flag/prompt
```
