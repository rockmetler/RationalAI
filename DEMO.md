# RationalAI Interactive Demo

## Quick Start

```bash
cd /home/rockmetler/source/RationalAI
go build -o rational ./main.go
./rational
```

## What You'll See

The interactive CLI walks you through the full code generation pipeline:

### Step 1: Describe Your API
```
============================================================
  RationalAI - Code Generation
============================================================

Step 1: Describe Your API
-------------------------
What do you want to build?: REST API for task management
What domain? (e.g., productivity, ecommerce): productivity

Code Preferences (0.0 = not important, 1.0 = very important):
Efficiency (speed/throughput) (default: 0.7): 0.7
Readability (clean, understandable code) (default: 0.8): 0.8
✓ Created request: req_interactive
```

**What happens:** Your input is converted to structured parameters (simulating LLM output)

---

### Step 2: Finding Architecture Options
```
Step 2: Finding Architecture Options
------------------------------------

[1] rest_simple
    Score: 0.86/1.0
    Score: 0.86/1.0 | ✓ Matches all hard constraints (PostgreSQL, stateless) 
    | ✓ Optimized for efficiency | ✓ Optimized for readability 
    | Estimated: 450 lines of code

Select option (1-1): 1
✓ Selected: rest_simple (Score: 0.86)
```

**What happens:** Engine scores available architectures and presents options

---

### Step 3: Review & Confirm
```
Step 3: Review & Confirm
------------------------

Architecture: rest_simple
Patterns: [postgres_schema validation error_handling rest_handlers]
Estimated Files: 9
Estimated LOC: 450

Proceed with generation? (y/n): y
```

**What happens:** You review the decision before code generation starts

---

### Step 4: Generating Code
```
Step 4: Generating Code
-----------------------
=== Build Log for req_interactive ===
Time: 2026-04-10T23:30:14+01:00
Architecture: rest_simple
Patterns: [postgres_schema validation error_handling rest_handlers]

Step 1: Initialize git repo
  Committed: Initial: metadata
✓ Git repo initialized

Step 2: Resolve dependencies
Execution order: [postgres_schema validation error_handling rest_handlers]

Step 3: Generate code
  Generated: errors.go
  Generated: handlers.go
  Generated: models.go
  Generated: validators.go
  Generated: handlers_test.go
  Generated: schema.sql
  Generated: main.go
  Generated: go.mod
  Generated: .gitignore
  Committed: Workers: all handlers, models, validators
✓ Code generated

Step 4: Verify compilation
  Ran: go mod tidy
  ✓ go build succeeded
  ✓ go test passed (884 bytes output)
✓ All checks passed

Step 5: Generate documentation
✓ Documentation generated

Step 6: Final commit
  Committed: Complete: REST API with all patterns
✓ Project complete
```

**What happens:** 
1. Git repo initialized with metadata
2. Code generated from patterns
3. Dependencies resolved and ordered
4. Project compiled and tested
5. Documentation created
6. Changes committed to git

---

### Step 5: Build Summary
```
============================================================
  Build Complete!
============================================================

Project Location: /tmp/task_api_generated
Build Time: 0.78 seconds
Files Generated: 9
Tests Passed: 6

Generated Files
---------------
  main.go
  handlers.go
  db.go
  models.go
  validators.go
  errors.go
  handlers_test.go
  schema.sql
  go.mod

Next Steps
----------

  cd /tmp/task_api_generated
  go run main.go
  curl http://localhost:8080/tasks
```

**What you get:**
- ✅ Working REST API project
- ✅ All tests passing
- ✅ Git history (3 commits)
- ✅ Database schema
- ✅ Validation layer
- ✅ Error handling
- ✅ Documentation (BUILD.md)

---

## Testing the Generated Project

```bash
cd /tmp/task_api_generated

# Run the server
go run main.go

# In another terminal, test the API
curl http://localhost:8080/tasks
curl -X POST http://localhost:8080/tasks
curl http://localhost:8080/tasks/123

# Run tests
go test -v ./...
```

---

## What's Happening Under the Hood

```
User Input (Natural Language)
    ↓
CLI UI (Gather preferences)
    ↓
Request Schema (Structured parameters)
    ↓
Aggregator (Score patterns)
    ↓
User Selection (Pick best option)
    ↓
Orchestrator (Execute workers)
    │
    ├─ Initialize git repo
    ├─ Resolve dependencies
    ├─ Generate code files
    ├─ Verify compilation
    ├─ Generate documentation
    └─ Commit to git
    ↓
Output (Complete, tested project)
```

---

## Key Features Demonstrated

### 1. **Intent-to-Code Pipeline**
- Natural language input → Structured intent
- Intent → Architecture selection
- Architecture → Code generation

### 2. **Deterministic Code Generation**
- No hallucination
- Every output is verified (compiles, tests pass)
- All decisions are traceable

### 3. **Git-Tracked Project**
- Every step is a commit
- Full revision history
- Rollback capability

### 4. **Performance**
- Full generation in <1 second
- Generated code compiles instantly
- All 6 tests pass in <5ms

### 5. **User Control**
- Preferences for efficiency vs. readability
- Option selection before generation
- Clear reasoning for each decision

---

## Try It Now

```bash
# Build
go build -o rational ./main.go

# Run interactively
./rational

# Or run automated test
bash test_cli.sh
```

The generated project will be in `/tmp/task_api_generated` (or your custom location).
