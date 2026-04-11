# Phase 8: Parameterized Code Generation

**Goal:** Make code generation respect `Request` parameters instead of using hardcoded templates.

**Current State:** 9 hardcoded Generate functions ignore their parameters  
**Target State:** Generate different code based on actual entities and endpoints  
**Blocker:** Without this, semantic edits won't produce different code  

---

## Scope: Critical Workers (Highest ROI)

### 1. GenerateModels(entities) → Parameterized
**Current:** Hardcoded `Task` struct  
**Target:** Generate struct for each entity in `entities`

```go
// Before: Always generates Task
type Task struct { ... }

// After: Generates what user requested
type Task struct { ... }
type Comment struct { ... }
type User struct { ... }
```

**Template Needed:**
```go
{{range .Entities}}
type {{.Name}} struct {
{{range .Fields}}
	{{.Name}} {{.GoType}} ` + "`json:\"{{.JSONName}}\"`" + `
{{end}}
}
{{end}}
```

### 2. GenerateHandlers(endpoints) → Parameterized  
**Current:** Hardcoded Task handlers (GET /tasks, POST /tasks, etc.)  
**Target:** Generate handlers for actual endpoints

```go
// Before: Always handles /tasks, /tasks/{id}
func handleTasks(w http.ResponseWriter, r *http.Request) { ... }
func handleListTasks(w http.ResponseWriter, r *http.Request) { ... }

// After: Generates handlers based on endpoints
func handleTasks(w http.ResponseWriter, r *http.Request) { ... }
func handleComments(w http.ResponseWriter, r *http.Request) { ... }
func handleListTasks(w http.ResponseWriter, r *http.Request) { ... }
func handleListComments(w http.ResponseWriter, r *http.Request) { ... }
```

**Complexity:** Medium (routing logic + method dispatch)

### 3. GenerateSchema(entities) → Parameterized
**Current:** Hardcoded Task table  
**Target:** CREATE TABLE for each entity

```sql
-- Before
CREATE TABLE tasks (...)

-- After
CREATE TABLE tasks (...)
CREATE TABLE comments (...)
CREATE TABLE users (...)
```

**Template:** Straightforward SQL generation

---

## Scope: Non-Critical (Can Stay Hardcoded or Simplified)

- **GenerateMain()** - Entry point, mostly constant
- **GenerateGoMod()** - Dependencies, mostly constant
- **GenerateValidators()** - Can be simplified
- **GenerateErrors()** - Can be simplified
- **GenerateTests()** - Can be simplified
- **GenerateDbGo()** - Already takes dbName parameter

---

## Implementation Plan

### Step 1: Create Template Registry
**File:** `workers/templates.go` (new)

Define Go templates as constants:
```go
const modelTemplate = `{{range .Entities}}...{{end}}`
const handlerTemplate = `{{range .Endpoints}}...{{end}}`
const schemaTemplate = `{{range .Entities}}...{{end}}`
```

### Step 2: Refactor GenerateModels()
**File:** `workers/generator.go`

```go
func GenerateModels(entities any) string {
    ctx := convertEntitiesToContext(entities)
    gen := NewGenerator()
    gen.RegisterTemplate("models", modelTemplate)
    result, _ := gen.Execute("models", ctx)
    return result
}

func convertEntitiesToContext(entities any) *GeneratorContext {
    // Type assert to []*engine.Entity
    // Convert to []*EntityContext
}
```

### Step 3: Refactor GenerateHandlers()
Similar to GenerateModels, but with endpoints

### Step 4: Refactor GenerateSchema()
Similar pattern for SQL generation

### Step 5: Test Coverage
**File:** `workers/generator_test.go` (new/expanded)

For each critical worker:
- Test 1: Single entity → correct struct
- Test 2: Multiple entities → all structs generated
- Test 3: Field type mapping (uuid → string, etc.)
- Test 4: Endpoint method + path → correct handler names
- Test 5: SQL table generation

### Step 6: Validate with Semantic Loop
Test that semantic edits now produce different code:
- Generate v1 with Task
- Edit: add Comment entity
- Regenerate v2 with Task + Comment
- Verify: Comment struct in models, handlers for comments, table in schema

---

## Success Criteria

- [ ] GenerateModels respects entities (test with 1, 2, 3 entities)
- [ ] GenerateHandlers respects endpoints (test with different methods/paths)
- [ ] GenerateSchema respects entities
- [ ] All new tests passing
- [ ] Semantic loop produces different code (v1 vs v2 different when entities change)
- [ ] Compilation still succeeds

---

## Risk Mitigation

| Risk | Mitigation |
|------|-----------|
| Templates too complex | Start with simple templates, iterate |
| Type conversion fails | Write explicit converters, test separately |
| Breaks existing flows | Keep old functions, refactor one at a time |
| Field type mapping wrong | Create comprehensive type mapping table |

---

## Effort Estimate
- Step 1 (templates): 30 min
- Step 2 (GenerateModels): 45 min
- Step 3 (GenerateHandlers): 60 min
- Step 4 (GenerateSchema): 30 min
- Step 5 (tests): 45 min
- Step 6 (validation): 30 min

**Total: ~3-4 hours**

---

## Validation Workflow

```
1. Refactor GenerateModels
   ↓
2. Test with []*engine.Entity input
   ↓
3. Refactor GenerateHandlers
   ↓
4. Test with []*engine.Endpoint input
   ↓
5. Refactor GenerateSchema
   ↓
6. Run semantic loop E2E test
   - Generate v1 (Task only)
   - Edit code
   - Semantic change: add Comment entity
   - Regenerate v2
   - Verify: Comment in models, handlers, schema
   - Verify compilation
   ↓
7. Commit when all tests pass
```

---

## Next Phase (After Phase 8)

Once Phase 8 complete:
- Semantic edits will actually produce different code ✓
- Analyzer parameter extraction becomes critical
- IntentMapper LLM wiring unblocked
- Real-world testing (Option 4) ready to go

