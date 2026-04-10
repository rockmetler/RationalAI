# RationalAI: Intent-Driven Code Generation Architecture

## Vision

**Code is just turning intent into instruction.**

Build a system where:
1. Users describe *what* they want (natural language)
2. LLM understands intent → extracts parameters
3. Deterministic engine scores architectural patterns
4. Workers execute code generation in parallel
5. Results assembled and explained back to user

No hallucination. No magic. Just clear intent → structured instruction → verified code.

---

## Pipeline Overview

```
User Intent (Natural Language)
    │
    ├─→ [LLM: Intent Parser]
    │   └─→ Extract parameters + context
    │
    ├─→ [Engine: Pattern Scorer]
    │   └─→ Match patterns + evaluate trade-offs
    │
    ├─→ [Workers: Code Generation]
    │   ├─→ REST Handler Worker
    │   ├─→ Database Schema Worker
    │   ├─→ Validation Worker
    │   ├─→ Error Handler Worker
    │   └─→ ... (user-defined workers)
    │
    ├─→ [Assembly: Orchestrator]
    │   └─→ Combine artifacts + verify dependencies
    │
    └─→ [LLM: Explainer]
        └─→ "Here's what was built and why"
```

---

## Core Components

### 1. Intent Parser (LLM)

**Input:** Natural language  
**Output:** Structured parameters

```json
{
  "intent": "REST API for user management",
  "domain": "user_service",
  "patterns_hint": null,
  "constraints": ["PostgreSQL", "read-heavy"],
  "preferences": {
    "efficiency": 0.8,
    "readability": 0.6
  }
}
```

**LLM's responsibility:**
- Classify intent from natural language
- Extract domain-specific entities
- Infer constraints from description
- Detect user preferences (explicit or implicit)

**Never:** Generate code. Only parse and classify.

---

### 2. Pattern Scoring Engine (Deterministic)

**Input:** Parameters + pattern library  
**Output:** Ranked list of pattern combinations

```
Algorithm: Scoring + Ranking
```

For each applicable pattern combination:
```
score = w₁·efficiency(pattern) + w₂·readability(pattern) + constraints_satisfied(pattern)
```

User can configure weights:
```json
{
  "scoring": {
    "efficiency_weight": 0.6,
    "readability_weight": 0.4
  },
  "hard_constraints": [
    "must use PostgreSQL",
    "must be stateless"
  ]
}
```

**Engine responsibilities:**
- Load pattern library
- Filter applicable patterns (based on constraints)
- Score combinations
- Return ranked solutions with reasoning

**Example output:**
```json
{
  "rank": 1,
  "pattern": "REST + PostgreSQL + Connection Pool",
  "score": 0.85,
  "reasoning": "High efficiency (0.9) + good readability (0.8)",
  "instructions": [
    { "type": "rest_handler", "endpoint": "/users", "methods": ["GET", "POST"] },
    { "type": "database", "engine": "PostgreSQL", "entities": ["User"] },
    { "type": "validation", "level": "strict" }
  ]
}
```

---

### 3. Workers (Parallel Code Generation)

Each worker executes a single instruction type.

```go
type Instruction struct {
    Type       string                 // "rest_handler", "database", etc.
    Parameters map[string]interface{} // Worker-specific params
}

type Worker interface {
    Execute(instruction Instruction) (Artifact, error)
}

type Artifact struct {
    Files      map[string]string // filename → code
    Dependencies []string         // other artifacts needed
    Verified   bool              // passed compilation check
}
```

**Worker responsibilities:**
- Load template for its pattern
- Substitute parameters
- Generate code
- Verify (compile, syntax, type check)
- Return artifact or error

**Example workers:**
```go
// RESTHandlerWorker generates HTTP handlers
type RESTHandlerWorker struct {
    patterns PatternLibrary
    verifier *Verifier
}

// DatabaseWorker generates schema + migrations
type DatabaseWorker struct {
    patterns PatternLibrary
    verifier *Verifier
}

// ValidationWorker generates input validation
type ValidationWorker struct {
    patterns PatternLibrary
    verifier *Verifier
}
```

Workers run **in parallel** (one per instruction).

---

### 4. Assembly Orchestrator

**Input:** Ranked instructions + parallel worker outputs  
**Output:** Complete project (files + structure)

```
Responsibilities:
- Wait for all workers to complete
- Check artifact dependencies are satisfied
- Combine files into project structure
- Verify no conflicts (imports, naming)
- Return packaged project
```

Example:
```
Instructions: [REST, Database, Validation, ErrorHandling]
Workers execute in parallel:
  REST Worker        → handlers.go, router.go
  Database Worker    → schema.sql, migrations/
  Validation Worker  → validators.go
  Error Worker       → errors.go
Assembly combines → Project{
  Files: all above
  Structure: main.go, go.mod, internal/, db/
  Dependencies: checked + resolved
}
```

---

### 5. Explainer (LLM)

**Input:** Selected pattern + generated code + reasoning  
**Output:** Human-readable explanation

```
"I built you a REST API using:
- FastHTTP handlers (efficiency optimized)
- PostgreSQL with connection pooling (your constraint)
- Input validation (strict mode)

Why these choices?
- FastHTTP scores 0.9 on efficiency vs. Gin's 0.7
- PostgreSQL required by your constraints
- Strict validation matches your domain (user data)

Files generated:
- handlers.go (HTTP endpoints)
- schema.sql (database schema)
- validators.go (input checks)
"
```

---

## Pattern Library (User-Managed)

Users define patterns, workers use them.

**Pattern format:**
```json
{
  "id": "rest_handler",
  "language": "go",
  "category": "http",
  "template": "package main\n\nfunc {{.HandlerName}}(w http.ResponseWriter, r *http.Request) {\n  {{.Body}}\n}\n",
  "parameters": [
    {
      "name": "HandlerName",
      "type": "string",
      "description": "Name of the HTTP handler function"
    },
    {
      "name": "Body",
      "type": "string",
      "description": "Handler implementation"
    }
  ],
  "metrics": {
    "efficiency": 0.9,
    "readability": 0.8
  }
}
```

Patterns stored in:
```
patterns/
├── rest_handler.json
├── database_schema.json
├── validation.json
├── error_handling.json
└── custom_patterns/
    └── user_domain.json
```

---

## Instruction Schema

Bridge between engine output and worker execution.

```go
type Instruction struct {
    // Required
    Type       string                 // Worker type: "rest_handler", "database", etc.
    WorkerID   string                 // Which worker executes this
    PatternID  string                 // Which pattern template to use
    
    // Parameters for template substitution
    Parameters map[string]interface{}
    
    // Dependencies on other instructions
    DependsOn  []string              // instruction IDs this depends on
    
    // Scoring/ranking info
    Score      float64               // from engine
    Reasoning  string                // why this instruction was chosen
}
```

**Example:**
```json
{
  "type": "rest_handler",
  "workerID": "rest_worker",
  "patternID": "rest_handler",
  "parameters": {
    "endpoint": "/users",
    "methods": ["GET", "POST"],
    "validators": ["email", "name"]
  },
  "dependsOn": ["database_instruction_1"],
  "score": 0.85,
  "reasoning": "Best efficiency/readability trade-off for read-heavy workload"
}
```

---

## Data Flow Example

### Scenario: "Build a REST API for a blog"

```
1. User Input
   └─→ "Build a REST API for managing blog posts and comments"

2. Intent Parser (LLM)
   └─→ {
       intent: "REST API",
       domain: "blog",
       entities: ["Post", "Comment"],
       constraints: ["PostgreSQL", "JWT auth"],
       preferences: { efficiency: 0.7, readability: 0.8 }
     }

3. Pattern Scorer (Engine)
   Evaluates patterns:
   - REST + PostgreSQL + JWT: score 0.82
   - GraphQL + MongoDB + OAuth: score 0.65
   - gRPC + PostgreSQL: score 0.71
   
   Selects top-ranked → generates instructions:
   └─→ [
         { type: "rest_handler", endpoint: "/posts", methods: ["GET", "POST"] },
         { type: "rest_handler", endpoint: "/comments", methods: ["GET", "POST"] },
         { type: "database", entities: ["Post", "Comment"] },
         { type: "auth", method: "JWT" },
         { type: "validation", rules: ["email", "content"] }
       ]

4. Workers Execute (Parallel)
   REST Handler Worker → handlers.go
   Database Worker     → schema.sql, models.go
   Auth Worker        → jwt.go
   Validation Worker  → validators.go
   
5. Assembly
   └─→ Project {
         files: [handlers.go, schema.sql, models.go, jwt.go, validators.go],
         structure: main.go, go.mod, cmd/, internal/
       }

6. Explainer (LLM)
   └─→ "Built a REST API for your blog with:
         - FastHTTP handlers (your efficiency preference)
         - PostgreSQL (your constraint)
         - JWT authentication (your security requirement)
         - Validation for email, content, etc.
        Files: 5 generated, ready to deploy"
```

---

## How This Differs from CLAUDE.md

**CLAUDE.md** philosophy:
- Avoid LLMs for code synthesis
- Extract patterns from real codebases
- Learn rules deterministically
- Zero hallucination

**This architecture** philosophy:
- Use LLMs for intent understanding + explanation
- Use deterministic rules for code generation
- Score patterns on user values (efficiency, readability)
- Workers are the synthesis layer (not the LLM)

**Key insight:** LLMs are good at *understanding intent* and *explaining results*, not at *synthesizing code correctly*.

---

## Implementation Roadmap

### Phase 1: Core Engine
- [ ] Intent parameter schema
- [ ] Pattern scoring algorithm
- [ ] Worker interface + registry
- [ ] Assembly orchestrator

### Phase 2: Initial Workers
- [ ] REST Handler Worker
- [ ] Database Schema Worker
- [ ] Validation Worker
- [ ] Error Handling Worker

### Phase 3: Pattern Library
- [ ] User-editable patterns
- [ ] Pattern import/export
- [ ] Pattern metrics (efficiency, readability)
- [ ] Constraint validation

### Phase 4: LLM Integration
- [ ] Intent parser (GPT-4 → parameters)
- [ ] Explainer (results → human explanation)
- [ ] Interactive refinement (user asks for changes)

### Phase 5: Advanced Features
- [ ] Constraint solver (SMT-based scoring)
- [ ] Pattern composition rules
- [ ] Multi-language support
- [ ] Dependency graph analysis

---

## Success Criteria

1. **Determinism:** Given same intent + preferences → same output
2. **Explainability:** User understands why each pattern was chosen
3. **Composability:** Workers combine cleanly without conflicts
4. **Extensibility:** Users can add new workers + patterns
5. **Auditability:** All decisions traceable (intent → engine → worker → code)

---

## Questions for Future Design

1. How do workers handle conflicts? (e.g., two workers write to same file)
2. How are pattern dependencies managed? (e.g., REST needs Router)
3. How does the engine learn from user feedback? ("I don't like this choice")
4. Can users override engine decisions?
5. What's the format for multi-language patterns?

---

## References

- Pattern composition: Software architecture, design patterns
- Scoring functions: Multi-criteria decision analysis (MCDA)
- Worker orchestration: Distributed systems, task scheduling
- Template synthesis: Program synthesis literature
