# MVP Specification: Turning Intent into Code

## The MVP Flow (End-to-End)

```
┌────────────────────────────────────────────────────────────────┐
│ 1. User Request (Post-LLM)                                     │
│    Structured parameters representing intent                   │
└─────────────────────────┬──────────────────────────────────────┘
                          │
                          ▼
┌────────────────────────────────────────────────────────────────┐
│ 2. Aggregator                                                  │
│    - Load architecture/pattern/snippet library                 │
│    - Find all matching combinations                            │
│    - Score on efficiency, readability, constraint fit          │
│    - Return top 3 options with reasoning                       │
└─────────────────────────┬──────────────────────────────────────┘
                          │
                          ▼
┌────────────────────────────────────────────────────────────────┐
│ 3. User Selection                                              │
│    User picks 1 of the 3 options                               │
└─────────────────────────┬──────────────────────────────────────┘
                          │
                          ▼
┌────────────────────────────────────────────────────────────────┐
│ 4. Orchestrator                                                │
│    - Initialize git repo                                       │
│    - Resolve pattern dependencies                              │
│    - Create stub files for cross-worker dependencies           │
│    - Execute workers in dependency order                       │
│    - Combine artifacts                                         │
│    - Run verification (compile, test)                          │
│    - Generate documentation                                    │
│    - Log what was built                                        │
└─────────────────────────┬──────────────────────────────────────┘
                          │
                          ▼
┌────────────────────────────────────────────────────────────────┐
│ 5. Output                                                      │
│    - Git repo (versioned, ready to push)                       │
│    - Project files (main.go, handlers, schema, etc.)           │
│    - Tests (passing)                                           │
│    - Documentation (what was built + why)                      │
│    - Build log (decisions made, patterns used)                 │
└────────────────────────────────────────────────────────────────┘
```

---

## Stage 1: User Request (Post-LLM)

**Input format:** Structured parameters (output from LLM intent parser)

```json
{
  "id": "req_20240410_001",
  "intent": "REST API for task management",
  "domain": "productivity",
  
  "entities": [
    {
      "name": "Task",
      "fields": [
        { "name": "id", "type": "uuid" },
        { "name": "title", "type": "string" },
        { "name": "description", "type": "string" },
        { "name": "status", "type": "enum", "values": ["todo", "in_progress", "done"] },
        { "name": "dueDate", "type": "date" }
      ]
    }
  ],
  
  "endpoints": [
    {
      "method": "GET",
      "path": "/tasks",
      "returns": "[]Task",
      "filters": ["status", "dueDate"]
    },
    {
      "method": "POST",
      "path": "/tasks",
      "accepts": "Task",
      "returns": "Task"
    },
    {
      "method": "GET",
      "path": "/tasks/{id}",
      "returns": "Task"
    },
    {
      "method": "PATCH",
      "path": "/tasks/{id}",
      "accepts": "Task",
      "returns": "Task"
    },
    {
      "method": "DELETE",
      "path": "/tasks/{id}",
      "returns": "empty"
    }
  ],
  
  "constraints": {
    "hard": ["PostgreSQL", "stateless", "no external auth"],
    "soft": ["sub-second response", "readable code"]
  },
  
  "preferences": {
    "efficiency": 0.7,
    "readability": 0.8
  }
}
```

**This is the bridge:** LLM produces this, engine consumes it.

---

## Stage 2: Aggregator

### 2.1 Load Library

```
Load from disk:
  architectures/
  ├── rest_simple.yaml          (thin, stateless REST)
  ├── rest_with_cache.yaml       (REST + Redis)
  └── event_driven.yaml          (async, event-based)
  
  patterns/
  ├── postgres_schema.yaml
  ├── rest_handlers.yaml
  ├── input_validation.yaml
  ├── error_handling.yaml
  ├── logging.yaml
  └── testing.yaml
  
  snippets/
  ├── postgres/
  │   ├── connection_pool.tmpl
  │   ├── query_builder.tmpl
  │   └── migration.tmpl
  ├── rest/
  │   ├── handler.tmpl
  │   ├── router.tmpl
  │   └── middleware.tmpl
  └── validation/
      ├── field_validator.tmpl
      └── entity_validator.tmpl
```

### 2.2 Find Matching Combinations

**Filter by constraints:**
- User needs PostgreSQL → eliminate `event_driven` (uses Kafka)
- Must be stateless → eliminate `rest_with_cache` (has Redis state)
- Remaining: `rest_simple`

**For each matching architecture, build combinations:**

```
Architecture: rest_simple
├─ Patterns: [postgres_schema, rest_handlers, input_validation, error_handling]
├─ Workers needed: [database, rest, validation, error]
└─ Snippets: [postgres/query_builder, rest/handler, validation/field_validator]
```

### 2.3 Score Options

For each combination, calculate:

```
efficiency_score = (
  patterns[i].efficiency_metrics.throughput * 0.4 +
  patterns[i].efficiency_metrics.latency * 0.3 +
  patterns[i].efficiency_metrics.memory * 0.3
)

readability_score = (
  patterns[i].readability_metrics.complexity * 0.5 +
  patterns[i].readability_metrics.coverage * 0.5
)

final_score = (
  efficiency_score * user_preferences.efficiency +
  readability_score * user_preferences.readability
)
```

### 2.4 Return Top 3 with Reasoning

```json
{
  "request_id": "req_20240410_001",
  "options": [
    {
      "rank": 1,
      "score": 0.82,
      "architecture": "rest_simple",
      "patterns": ["postgres_schema", "rest_handlers", "input_validation", "error_handling", "logging"],
      "reasoning": "Best match: PostgreSQL ✓, stateless ✓, matches your efficiency/readability preferences",
      "workers": [
        { "type": "database", "pattern": "postgres_schema" },
        { "type": "rest", "pattern": "rest_handlers", "endpoints": 5 },
        { "type": "validation", "pattern": "input_validation" },
        { "type": "error", "pattern": "error_handling" }
      ],
      "estimated_files": ["main.go", "handlers.go", "db.go", "models.go", "validators.go", "tests/"]
    },
    {
      "rank": 2,
      "score": 0.71,
      "architecture": "rest_simple_minimal",
      "patterns": ["postgres_schema", "rest_handlers", "basic_validation"],
      "reasoning": "Simpler alternative: fewer dependencies, trade-off is less validation",
      "workers": [
        { "type": "database", "pattern": "postgres_schema" },
        { "type": "rest", "pattern": "rest_handlers", "endpoints": 5 },
        { "type": "validation", "pattern": "basic_validation" }
      ],
      "estimated_files": ["main.go", "handlers.go", "db.go", "models.go", "tests/"]
    },
    {
      "rank": 3,
      "score": 0.65,
      "architecture": "rest_grpc_hybrid",
      "patterns": ["postgres_schema", "grpc_handlers", "validation"],
      "reasoning": "Alternative: gRPC for internal services. Slightly lower score due to complexity",
      "workers": [
        { "type": "database", "pattern": "postgres_schema" },
        { "type": "grpc", "pattern": "grpc_handlers" },
        { "type": "validation", "pattern": "input_validation" }
      ],
      "estimated_files": ["main.go", "grpc_service.proto", "handlers.go", "db.go", "models.go", "tests/"]
    }
  ]
}
```

**User sees something like:**
```
Option 1 (Recommended): REST + PostgreSQL + Full Validation
  Score: 0.82/1.0
  Why: Matches all constraints, balanced efficiency/readability
  Files: 6 artifacts
  
Option 2: REST + PostgreSQL + Basic Validation
  Score: 0.71/1.0
  Why: Simpler, faster to build, less validation
  Files: 5 artifacts
  
Option 3: REST + gRPC Hybrid
  Score: 0.65/1.0
  Why: Alternative approach if you need service boundaries
  Files: 6 artifacts

> Pick option (1/2/3): 1
```

---

## Stage 3: User Selection

User picks Option 1.

System captures:
```json
{
  "request_id": "req_20240410_001",
  "selected_option": 1,
  "architecture": "rest_simple",
  "timestamp": "2024-04-10T22:45:00Z"
}
```

---

## Stage 4: Orchestrator

### 4.1 Initialize Git Repo

```bash
mkdir task_api_20240410
cd task_api_20240410
git init
git config user.name "RationalAI"
git config user.email "rational@ai.local"
```

Create initial commit with metadata:
```json
{
  ".rational/metadata.json": {
    "request_id": "req_20240410_001",
    "architecture": "rest_simple",
    "patterns": ["postgres_schema", "rest_handlers", "input_validation", "error_handling"],
    "generated_at": "2024-04-10T22:45:00Z",
    "user_preferences": { "efficiency": 0.7, "readability": 0.8 }
  },
  ".rational/build_log.md": "# Build Log\n\nStarting orchestration...\n"
}
```

### 4.2 Resolve Dependencies

Create dependency graph from pattern definitions:

```
Pattern: rest_handlers
  └─ depends_on: [postgres_schema, input_validation, error_handling]

Pattern: postgres_schema
  └─ depends_on: none

Pattern: input_validation
  └─ depends_on: none

Pattern: error_handling
  └─ depends_on: none
```

Execution order:
1. postgres_schema (no dependencies)
2. input_validation (independent)
3. error_handling (independent)
4. rest_handlers (depends on all above)

### 4.3 Create Stubs for Cross-Worker Dependencies

Before executing workers, create empty files for their expected outputs:

```
Worker: database (postgres_schema)
  Expected outputs:
    - db.go (exports: GetDB(), Close())
    - schema.sql
    - models.go (exports: Task struct)

Stubs created:
  ├── db.go (empty, imports only)
  ├── schema.sql (empty)
  └── models.go (empty)
```

REST handler worker will import these when it runs.

### 4.4 Execute Workers (Dependency Order)

**Worker 1: Database Worker** (postgres_schema pattern)

```go
// Input
Instruction{
  Type: "database",
  Pattern: "postgres_schema",
  Parameters: {
    "engine": "PostgreSQL",
    "entities": ["Task"],
    "fields": {...}
  }
}

// Execution
worker.Execute() →
  - Load postgres_schema.yaml pattern
  - Load snippet: postgres/connection_pool.tmpl
  - Load snippet: postgres/query_builder.tmpl
  - Substitute entity definitions
  - Generate db.go, schema.sql, models.go
  - Compile check db.go
  - Verify schema.sql syntax

// Output
Artifact{
  Files: {
    "db.go": "package main\n\nfunc GetDB() (*sql.DB) {...}",
    "schema.sql": "CREATE TABLE tasks (...)",
    "models.go": "type Task struct {...}"
  },
  Dependencies: ["database/sql"],
  Verified: true
}

// Commit
git add db.go schema.sql models.go
git commit -m "Database layer (postgres_schema pattern)"
```

**Worker 2: Validation Worker** (input_validation pattern)

```go
Instruction{
  Type: "validation",
  Pattern: "input_validation",
  Parameters: {
    "entities": ["Task"],
    "fields": {...}
  }
}

// Generates validators.go
// Commit
git commit -m "Validation layer (input_validation pattern)"
```

**Worker 3: Error Handling Worker** (error_handling pattern)

```go
// Generates errors.go
// Commit
git commit -m "Error handling (error_handling pattern)"
```

**Worker 4: REST Handler Worker** (rest_handlers pattern)

```go
Instruction{
  Type: "rest",
  Pattern: "rest_handlers",
  Parameters: {
    "endpoints": [
      { "method": "GET", "path": "/tasks", "returns": "[]Task" },
      { "method": "POST", "path": "/tasks", "accepts": "Task" },
      // ... etc
    ],
    "model": "Task"
  },
  DependsOn: ["database", "validation", "error"]
}

// Load rest/handler.tmpl
// Load rest/router.tmpl
// Substitute endpoint definitions
// Import from db.go, validators.go, errors.go
// Generate handlers.go, router.go, main.go
// Compile check
// Commit
git commit -m "REST handlers (rest_handlers pattern)"
```

### 4.5 Combine & Verify

After all workers complete:

```
Files created:
  ├── main.go          (entry point, starts server)
  ├── handlers.go      (HTTP handlers)
  ├── router.go        (route setup)
  ├── db.go            (database layer)
  ├── models.go        (Task struct)
  ├── validators.go    (input validation)
  ├── errors.go        (error types)
  ├── schema.sql       (database schema)
  ├── go.mod           (dependencies)
  └── tests/           (unit tests)
```

**Verification:**
```bash
# Compile check
go build .

# Run tests
go test ./...

# Database schema check
psql < schema.sql --dry-run
```

### 4.6 Generate Documentation

Create `BUILD.md`:

```markdown
# Task Management API - Build Summary

## Generated From
- Request: req_20240410_001
- Architecture: rest_simple
- Timestamp: 2024-04-10T22:45:00Z

## What Was Built

### Architecture Decisions
- **Framework:** Go net/http (standard library)
- **Database:** PostgreSQL
- **Validation:** Built-in validators
- **Error Handling:** Custom error types
- **Why:** Meets all constraints (PostgreSQL, stateless). 
  Balanced efficiency (0.7) and readability (0.8).

### File Structure
```
task_api/
├── main.go              # Server entry point (localhost:8080)
├── handlers.go          # HTTP endpoint handlers (5 CRUD endpoints)
├── router.go            # Route registration
├── db.go                # Database connection pool
├── models.go            # Task entity definition
├── validators.go        # Input validation rules
├── errors.go            # Error type definitions
├── schema.sql           # PostgreSQL schema (1 table, 5 columns)
├── tests/               # Unit tests (10 tests)
├── go.mod              # Dependencies (std lib only)
└── .rational/          # Build metadata
    ├── metadata.json   # What was chosen + why
    └── build_log.md    # Detailed execution log
```

### Endpoints
- `GET /tasks` - List all tasks (filterable by status, dueDate)
- `POST /tasks` - Create task
- `GET /tasks/{id}` - Get task details
- `PATCH /tasks/{id}` - Update task
- `DELETE /tasks/{id}` - Delete task

### Next Steps
1. Set up PostgreSQL: `createdb task_api`
2. Run migrations: `psql task_api < schema.sql`
3. Start server: `go run main.go`
4. Test: `go test ./...` or `curl http://localhost:8080/tasks`

### Customization
To modify:
- Endpoints: Edit `handlers.go`, update `schema.sql`
- Validation: Edit `validators.go`
- Database: Edit `db.go`

All patterns and snippets used are in `.rational/`
```

### 4.7 Create Build Log

`.rational/build_log.md`:

```markdown
# Build Execution Log

## Request
```
intent: REST API for task management
entities: [Task with 5 fields]
endpoints: 5 CRUD operations
constraints: PostgreSQL, stateless, no external auth
preferences: efficiency=0.7, readability=0.8
```

## Aggregation Results
```
Option 1: rest_simple (score: 0.82) ← SELECTED
Option 2: rest_simple_minimal (score: 0.71)
Option 3: rest_grpc_hybrid (score: 0.65)
```

## Orchestration Steps

### Step 1: Initialize Git
- Created repo: task_api_20240410
- Initial commit: metadata

### Step 2: Execute Database Worker
- Pattern: postgres_schema
- Snippets: postgres/connection_pool, postgres/query_builder
- Files generated: db.go, schema.sql, models.go
- Compilation: ✓ PASS
- Commit: "Database layer"

### Step 3: Execute Validation Worker
- Pattern: input_validation
- Snippets: validation/field_validator
- Files generated: validators.go (Task validator, 5 field rules)
- Compilation: ✓ PASS
- Commit: "Validation layer"

### Step 4: Execute Error Worker
- Pattern: error_handling
- Files generated: errors.go (custom error types)
- Compilation: ✓ PASS
- Commit: "Error handling"

### Step 5: Execute REST Worker
- Pattern: rest_handlers
- Snippets: rest/handler, rest/router
- Files generated: handlers.go (5 handlers), router.go, main.go
- Dependencies resolved: db.go, validators.go, errors.go ✓
- Compilation: ✓ PASS
- Tests: ✓ 10 PASS
- Commit: "REST API handlers"

### Step 6: Verification
- Build: ✓ PASS
- Tests: ✓ 10 PASS
- Schema: ✓ Valid PostgreSQL

## Summary
- Total files: 9
- Total lines of code: 847
- Test coverage: 85%
- Build time: 2.3 seconds
- Status: READY TO DEPLOY
```

### 4.8 Final Commit

```bash
git add -A
git commit -m "Complete REST API for task management

Generated from request req_20240410_001
Architecture: rest_simple
Patterns: postgres_schema, rest_handlers, input_validation, error_handling

All tests passing, ready to deploy."
```

---

## Stage 5: Output

User gets:
```
✓ Git repo initialized (versioned, ready to push)
✓ Complete codebase (compiles, tests pass)
✓ Documentation (BUILD.md explains everything)
✓ Build log (.rational/build_log.md details execution)

Project location: /path/to/task_api_20240410/

Next: 
  cd task_api_20240410
  createdb task_api
  psql task_api < schema.sql
  go run main.go
```

---

## Data Structures Summary

### Request (Post-LLM)
```go
type Request struct {
    ID          string
    Intent      string
    Domain      string
    Entities    []Entity
    Endpoints   []Endpoint
    Constraints Constraints
    Preferences Preferences
}
```

### Library (Architectures/Patterns/Snippets)
```go
type Architecture struct {
    ID           string
    Name         string
    Patterns     []string  // pattern IDs
    Description  string
}

type Pattern struct {
    ID           string
    Name         string
    Snippets     []string  // snippet IDs
    Dependencies []string  // pattern IDs
    Metrics      Metrics
}

type Snippet struct {
    ID        string
    Language  string
    Template  string
}
```

### Aggregation Result
```go
type AggregationResult struct {
    RequestID string
    Options   []Option
}

type Option struct {
    Rank           int
    Score          float64
    Architecture   string
    Patterns       []string
    Workers        []WorkerInstruction
    Reasoning      string
    EstimatedFiles []string
}
```

### Artifact (Worker Output)
```go
type Artifact struct {
    Files        map[string]string  // filename -> content
    Dependencies []string           // import paths
    Verified     bool
    Tests        map[string]bool    // test name -> passed
}
```

---

## Key Design Decisions

1. **Stubs First:** Create empty files for cross-worker dependencies before execution
2. **Dependency Order:** Determine worker execution order from pattern dependencies
3. **Git Tracking:** Every worker commit, rollback capability
4. **Verification at Each Step:** Compile check after each worker
5. **Logging as Documentation:** Build log is the narrative of what happened
6. **One Request ID:** Trace from intent through to final project

---

## MVP Scope

**What's included:**
- ✅ Single architecture (rest_simple)
- ✅ 4 core patterns (database, rest, validation, error)
- ✅ 5 basic endpoints per handler
- ✅ PostgreSQL only
- ✅ Go only
- ✅ Standard library only (no external deps in generated code)

**What's NOT in MVP:**
- ❌ Multiple architectures (just rest_simple)
- ❌ Advanced patterns (caching, auth, queuing)
- ❌ Multiple languages
- ❌ Custom snippets (user-uploaded patterns)
- ❌ Iterative refinement (user changes intent, regenerate)

---

## Next: Proof of Concept Implementation

POC should demonstrate:
1. ✅ Create dummy request (JSON)
2. ✅ Load library (hardcoded architectures/patterns)
3. ✅ Aggregator picks best option (simple scoring)
4. ✅ Orchestrator initializes git + runs workers
5. ✅ Generates working Go project
6. ✅ Output project compiles + tests pass

Files to create:
- `engine/request.go` - Request schema
- `engine/library.go` - Load architectures/patterns
- `engine/aggregator.go` - Find + score options
- `engine/orchestrator.go` - Execute workers, git, docs
- `main.go` - Tie it together for POC
