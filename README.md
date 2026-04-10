# RationalAI: Intent-Driven Code Generation

**Turn user intent into verified, working code.**

```
Intent (Natural Language)
    ↓
[Engine] Score patterns, pick best match
    ↓
[Workers] Generate code in parallel
    ↓
[Orchestrator] Verify, test, commit to git
    ↓
Working Project (compiles, tests pass)
```

---

## Quick Start

### Build & Run

```bash
go build -o rational ./main.go
./rational
```

**Tip:** For faster intent parsing with local Gemma:
- Install [Ollama](https://ollama.ai)
- Run `ollama pull gemma:7b`
- Start server: `ollama serve`
- Then run RationalAI (auto-detects Gemma)

Without Ollama, the system falls back to interactive prompts.

### Interactive Flow

1. **Describe your API** - What do you want to build?
2. **Review options** - Engine shows top architecture (scored 0-1.0)
3. **Confirm** - Review patterns, files, LOC estimate
4. **Generate** - Code created, tested, git-tracked
5. **Deploy** - Project ready to run

### Example Session

```
============================================================
  RationalAI - Code Generation
============================================================

What do you want to build?: REST API for tasks
What domain? (e.g., productivity, ecommerce): productivity
Efficiency preference (default: 0.7): 0.7
Readability preference (default: 0.8): 0.8

✓ Created request: req_interactive

Finding Architecture Options...

[1] rest_simple
    Score: 0.86/1.0
    ✓ Matches all constraints (PostgreSQL, stateless)
    ✓ Optimized for efficiency & readability

Select option: 1

Architecture: rest_simple
Patterns: [postgres_schema validation error_handling rest_handlers]
Files: 9 | LOC: 450

Proceed? (y/n): y

Generating Code...
✓ Git repo initialized
✓ Code generated (9 files)
✓ Tests passed (5/5)
✓ Documentation created

Project: /tmp/task_api_generated
Build Time: 0.78 seconds
Files: 9 | Tests: 5 ✓
```

---

## Generated Project

Run the generated code:

```bash
cd /tmp/task_api_generated
go run .                    # Start server on :8080
go test ./...               # Run tests
```

Test the API:

```bash
# GET /tasks
curl http://localhost:8080/tasks

# POST /tasks
curl -X POST http://localhost:8080/tasks

# GET /tasks/{id}
curl http://localhost:8080/tasks/123
```

---

## How It Works

### 1. Request (Post-LLM Intent)

User intent becomes structured parameters:
- **Intent**: What to build (REST API, microservice, etc.)
- **Domain**: Problem domain (productivity, ecommerce, etc.)
- **Constraints**: Hard (PostgreSQL, stateless) & soft (fast, readable)
- **Preferences**: Efficiency vs. readability weights

### 2. Aggregator (Pattern Scoring)

Engine scores available architectures:
- Load architecture library (patterns + snippets)
- Score each on efficiency, readability, constraint fit
- Rank by composite score
- Return top options with reasoning

### 3. Selection (User Picks)

User reviews and selects best option:
- See score breakdown
- Understand why pattern was chosen
- Approve before code generation

### 4. Orchestrator (Code Generation)

Workers execute in dependency order:
1. **Initialize** git repo with metadata
2. **Resolve** pattern dependencies
3. **Generate** code files from templates
4. **Verify** compilation + tests
5. **Document** BUILD.md + build log
6. **Commit** to git

### 5. Output (Working Project)

Complete, tested, git-tracked project:
- ✅ All files compile
- ✅ All tests pass
- ✅ Database schema provided
- ✅ Full git history
- ✅ Documentation included

---

## Architecture

### Packages

```
engine/
├── request.go        # Request schema (post-LLM)
├── aggregator.go     # Pattern scoring & selection
├── orchestrator.go   # Execution engine
└── errors.go         # Error types

library/
└── definitions.go    # Hardcoded architectures, patterns, snippets

workers/
└── generator.go      # Code generation from templates

cli/
├── ui.go            # Terminal UI
└── app.go           # Main CLI application

main.go             # Entry point
```

### Data Flow

```
Request Schema
    ↓
Aggregator (filters by constraints, scores by preferences)
    ↓
AggregationOption (ranked architecture + patterns)
    ↓
Orchestrator (executes workers, manages git)
    ↓
Artifact (generated files)
    ↓
Project (written to disk, git-tracked)
```

---

## Key Features

### ✅ Deterministic Code Generation
- No hallucination (no LLM synthesis)
- All outputs verified (compile + test)
- Decisions are traceable

### ✅ User-Controlled Scoring
- Weight efficiency vs. readability
- Define hard constraints
- See scoring breakdown

### ✅ Git-Tracked Projects
- Every step is a commit
- Full revision history
- Rollback capability

### ✅ Performance
- Generation in <1 second
- Code compiles instantly
- Tests pass in <5ms

### ✅ Clean Code
- Standard library only
- No external dependencies
- Follows Go conventions

### ✅ Optional Local LLM (Gemma)
- Auto-detects local Ollama + Gemma
- ~500ms intent parsing (vs 1-2s interactive)
- Graceful fallback to interactive mode
- Zero API calls, privacy-first

---

## Customization

### User Preferences

Adjust efficiency vs. readability:
```
Efficiency: 0.8 (prioritize speed/throughput)
Readability: 0.6 (clean, understandable code)
```

### Hard Constraints

Require specific technologies:
```
Constraints: [PostgreSQL, stateless, no_external_auth]
```

### Pattern Library

Library is in `library/definitions.go`:
- Architectures (rest_simple)
- Patterns (postgres_schema, validation, error_handling, rest_handlers)
- Snippets (database, handlers, validators, errors)

To add patterns: Edit `library/definitions.go` and add rules.

---

## Testing

### Run Tests

```bash
# All tests
go test ./...

# Specific package
go test ./engine -v
go test ./workers -v

# With coverage
go test -cover ./...
```

### Automated Demo

Test the full flow with automated input:

```bash
(echo "REST API"; echo "test"; echo "0.7"; echo "0.8"; echo "1"; echo "y") | go run main.go
```

---

## Project Status

### ✅ Implemented (MVP)

- [x] Request schema
- [x] Pattern aggregator with scoring
- [x] Orchestrator with worker execution
- [x] Code generator (templates + substitution)
- [x] Git integration
- [x] Terminal UI
- [x] Documentation generation
- [x] Test generation & verification
- [x] Local LLM intent parsing (Gemma/Ollama)
- [x] Prompt optimization framework

### 🔄 Next Phase

- [ ] Multiple architectures (add gRPC, event-driven, etc.)
- [ ] User-defined patterns (upload custom patterns)
- [ ] Interactive pattern builder
- [ ] Multi-language support (TypeScript, Python, etc.)
- [ ] Incremental generation (regenerate on changes)
- [ ] Prompt optimization learning (analyze feedback, improve prompts)

---

## Documentation

- **[ARCHITECTURE.md](ARCHITECTURE.md)** - Full system design & philosophy
- **[GEMMA_SETUP.md](GEMMA_SETUP.md)** - Local LLM setup with Ollama
- **[DEMO.md](DEMO.md)** - Interactive walkthrough
- **[IMPLEMENTATION_MAP.md](IMPLEMENTATION_MAP.md)** - Implementation phases
- **[RESEARCH.md](RESEARCH.md)** - Open research questions
- **[MVP_SPEC.md](MVP_SPEC.md)** - Detailed MVP specification

---

## Philosophy

**Code = Intent → Instruction**

- **Intent**: User describes what they want
- **Instruction**: Engine picks patterns + generates code
- **Workers**: Execute in parallel
- **Output**: Verified, tested, documented

**Why determinism over LLMs?**

- ✅ Auditable (every decision is traceable)
- ✅ Reproducible (same input → same output)
- ✅ Verifiable (all code compiles & tests pass)
- ✅ Fast (template substitution, not token generation)
- ✅ Secure (no hallucination, no prompt injection)

---

## Contributing

1. Add tests first (TDD)
2. Ensure `go test ./...` passes
3. Update documentation
4. Submit PR

---

## License

MIT
