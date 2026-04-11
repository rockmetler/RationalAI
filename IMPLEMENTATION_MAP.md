# Implementation Roadmap: From Current to Vision

## Where We Are

Current system = **Foundation Layers** (Patterns 1-5 from README)

```
Input: Go code
  ↓
[Parser] → AST
  ↓
[Extractor] → Patterns detected
  ↓
[KB] → Rules stored
  ↓
[Generator] → Code from templates
  ↓
[Verifier] → Compilation check
  ↓
Output: Verified code
```

**What this is:** A pattern recognition + template substitution engine

**What this is NOT:** A complete intent-driven system

---

## Where We're Going

Complete system = **Full Pipeline** (from ARCHITECTURE.md)

```
Intent (NL)
  ↓
[LLM: Intent Parser] → Parameters
  ↓
[Engine: Scorer] → Ranked patterns
  ↓
[Workers: Generators] → Parallel code gen
  ├─ Worker 1
  ├─ Worker 2
  └─ Worker N
  ↓
[Orchestrator: Assembly] → Project files
  ↓
[LLM: Explainer] → Result explanation
  ↓
Output: Complete working codebase
```

---

## Implementation Phases

### Phase 1: Refactor Foundation (NOW)

**Goal:** Reorganize existing code to support workers

**Tasks:**
- [ ] Extract core patterns (Generator + Verifier are reusable)
- [ ] Define Worker interface
- [ ] Create Instruction schema
- [ ] Implement WorkerRegistry

**Current code → New location:**
```
generator/ → worker/base_worker.go (template of all workers)
verifier/  → worker/verifier.go (used by all workers)
kb/        → patterns/ (pattern library)
```

**Deliverable:** Worker framework + 1 example worker

---

### Phase 2: Build Intent Parser (RESEARCH)

**Goal:** LLM understands intent → extracts parameters

**Tasks:**
- [ ] Define Intent schema (what parameters needed?)
- [ ] Write intent parser (Claude function calls)
- [ ] Create parameter validators
- [ ] Test on example intents

**Files to create:**
```
engine/
├── intent.go      # Intent schema
└── parser.go      # Intent parser (calls LLM)
```

**Deliverable:** Intent parser that works for 1 domain (e.g., REST API)

---

### Phase 3: Build Pattern Scorer (ALGORITHM)

**Goal:** Engine ranks patterns on efficiency/readability/constraints

**Tasks:**
- [ ] Define scoring function
- [ ] Implement constraint checker
- [ ] Create pattern metrics
- [ ] Test on example patterns

**Files to create:**
```
engine/
├── scorer.go      # Scoring algorithm
├── metrics.go     # Define efficiency, readability
└── constraints.go # Constraint handling
```

**Deliverable:** Scorer that ranks 5+ patterns correctly

---

### Phase 4: Build Worker Registry (INFRASTRUCTURE)

**Goal:** Manage workers, execute instructions

**Tasks:**
- [ ] Define Instruction schema
- [ ] Implement WorkerRegistry
- [ ] Implement parallel execution
- [ ] Implement dependency tracking

**Files to create:**
```
engine/
├── instruction.go # Instruction schema
├── registry.go    # Worker registry
└── executor.go    # Parallel execution
```

**Deliverable:** Registry that manages + executes workers

---

### Phase 5: Implement Initial Workers (CODE GEN)

**Goal:** 3-4 working workers that can build a simple system

**Tasks:**
- [ ] REST Handler Worker (from existing generator)
- [ ] Database Worker (new)
- [ ] Validation Worker (new)
- [ ] Error Handler Worker (existing)

**Architecture:**
```
workers/
├── rest_handler/
│   ├── worker.go
│   ├── templates/
│   │   ├── handler.tmpl
│   │   └── router.tmpl
│   └── tests/
├── database/
├── validation/
└── error_handling/
```

**Deliverable:** 4 working workers, 1 test scenario

---

### Phase 6: Build Orchestrator (ASSEMBLY)

**Goal:** Combine worker outputs into cohesive project

**Tasks:**
- [ ] Project structure templates
- [ ] Dependency resolver
- [ ] File combiner
- [ ] Verification (does project compile?)

**Files to create:**
```
engine/
├── orchestrator.go    # Main orchestrator
├── project.go         # Project structure
└── resolver.go        # Dependency resolution
```

**Deliverable:** Orchestrator that builds a complete project from workers

---

### Phase 7: Build Pattern Library (STORAGE)

**Goal:** Users can define and manage patterns

**Tasks:**
- [ ] Pattern schema (JSON format)
- [ ] Pattern validator
- [ ] Library loader/saver
- [ ] Pattern editor

**Files to create:**
```
patterns/
├── schema.go      # Pattern struct + validation
├── library.go     # Library management
├── builtin/       # Default patterns
│   ├── rest.json
│   ├── database.json
│   └── validation.json
└── user/          # User patterns
```

**Deliverable:** Pattern library system + 3 builtin patterns

---

### Phase 8: Integrate LLM (EXPLANATION)

**Goal:** Explain what was built and why

**Tasks:**
- [ ] Design explanation template
- [ ] Implement explainer (calls LLM)
- [ ] Format output for users
- [ ] Add feedback collection

**Files to create:**
```
engine/
├── explainer.go      # Generates explanations
└── feedback.go       # Collect user feedback
```

**Deliverable:** Explainer that users find helpful

---

### Phase 9: End-to-End Integration (VALIDATION)

**Goal:** Full pipeline works for target scenarios

**Tasks:**
- [ ] Integration test (intent → code → working project)
- [ ] Performance profiling
- [ ] Error handling/recovery
- [ ] Documentation

**Deliverable:** E2E tests + working examples

---

### Phase 7.5: Semantic Edit Loop (CRITICAL)

**Goal:** Enable users to iteratively refine generated code through natural language prompts while preserving manual edits.

**Why:** MVP generates complete code, but users can't make changes without losing work on regeneration. This phase enables the development loop.

**Architecture:**
- Request schema as lingua franca (code ↔ Request bidirectional)
- Analyzer: reverse-engineer code → Request (via library pattern matching)
- LLM Intent Mapper: natural language → RequestDelta
- Smart Regenerator: selective file regeneration + merge strategy

**Tasks:**
- [ ] RequestDelta schema
- [ ] Snippet Matcher (code block → matching snippet)
- [ ] Parameter Extractor (snippet substitution extraction)
- [ ] Semantic Reconstructor (Request extraction from code)
- [ ] Edit Detector (user changes vs generated)
- [ ] LLM Intent Mapper (intent → RequestDelta)
- [ ] Request Merge logic
- [ ] Smart Regenerator (affected file detection + merge)
- [ ] CLI integration ("edit" command)

**Deliverable:** Full semantic edit loop with E2E tests

**Success Criteria:**
- [ ] Analyzer reconstructs original Request with 100% accuracy
- [ ] Edit detection 95%+ accurate
- [ ] LLM mapper converts intents to RequestDeltas (10/10 test cases)
- [ ] E2E: generate → edit → prompt → regenerate → user edits preserved

---

### Phase 10: Advanced Features (FUTURE)

- [ ] Constraint solver (SMT-based scoring)
- [ ] Pattern composition (REST + Auth + Cache)
- [ ] Multi-language support
- [ ] User feedback loop
- [ ] Pattern versioning & migration

---

## Current Code Mapping

### Reusable Components

```
parser/          → Keep as-is (used by Pattern extraction)
extractor/       → Keep as-is (detect patterns in code)
kb/              → Refactor → patterns/ (pattern storage)
generator/       → Core of Worker (all workers use templates)
verifier/        → All workers use (verification step)
```

### New Components Needed

```
engine/
├── intent.go      # Intent parser (LLM)
├── scorer.go      # Pattern ranking
├── orchestrator.go # Assembly
└── registry.go     # Worker management

workers/
├── base.go         # Worker interface
├── rest_handler/
├── database/
├── validation/
└── error_handler/

patterns/
├── schema.go       # Pattern format
└── library.go      # Pattern storage

main.go            # Update CLI to use engine
```

---

## Success Metrics

### Phase 1
- ✅ Worker interface defined
- ✅ 1 worker implemented (REST Handler)

### Phase 2
- ✅ Intent parser works on 10 test intents
- ✅ Parameter extraction >90% accurate

### Phase 3
- ✅ Scorer ranks 5+ patterns
- ✅ Top-ranked pattern matches user preference 80%+ of time

### Phase 4
- ✅ Registry manages 3+ workers
- ✅ Parallel execution works without conflicts

### Phase 5
- ✅ 4 workers generate working code
- ✅ Scenario test: FizzBuzz + HelloWorld pass

### Phase 6
- ✅ Orchestrator builds valid Go projects
- ✅ Project compiles without modification

### Phase 7
- ✅ Users can add custom patterns
- ✅ Patterns are validated before use

### Phase 8
- ✅ Explainer provides useful context
- ✅ Users understand decisions

### Phase 9
- ✅ E2E pipeline works
- ✅ Users can build real systems with it

---

## Risk Mitigation

| Risk | Mitigation |
|------|-----------|
| Intent parser is inaccurate | Start with narrow domain (REST APIs) |
| Workers conflict on files | Clear file ownership rules + validation |
| Pattern library grows unmanaged | Versioning + metadata validation |
| Performance degrades | Parallel execution, caching |
| Users can't extend | Good documentation + examples |

---

## Timeline Estimate

Rough estimates (very rough):

- Phase 1: 1-2 weeks (refactor foundation)
- Phase 2: 2-3 weeks (intent parser research)
- Phase 3: 2-3 weeks (scoring algorithm)
- Phase 4: 1 week (infrastructure)
- Phase 5: 2-3 weeks (workers)
- Phase 6: 2 weeks (orchestrator)
- Phase 7: 1-2 weeks (pattern library)
- Phase 8: 1 week (explainer)
- Phase 9: 1-2 weeks (integration)
- Phase 10: Ongoing (advanced features)

**Total: 3-4 months** to MVP (fully working E2E)

---

## Open Questions

1. **Scope creep:** Should workers support all Go patterns or start narrow?
2. **Pattern design:** Do we provide defaults or require users to define?
3. **Feedback loop:** How to collect + use user feedback?
4. **Multi-language:** Phase 10 or earlier?
5. **Constraints:** Hard constraints only or soft preferences?

---

## Decision Points

- [ ] Target domain: REST APIs? Microservices? General backends?
- [ ] Pattern library: User-managed or pre-built defaults?
- [ ] Scoring: Static algorithm or ML-based?
- [ ] Workers: Start with 2-3 or go straight to 10?
