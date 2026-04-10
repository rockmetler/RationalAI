# Research Agenda: Intent-Driven Code Generation

## Problem Statement

Current state: Pattern recognition + template storage engine
Desired state: Complete system that turns user intent into verified code

**Gap:** How to bridge intent → engine → workers → output

---

## Core Research Questions

### 1. Intent Classification & Parameterization

**Q:** How does the LLM extract parameters from natural language intent?

**Context:**
- User says: "Build a REST API for blog posts with PostgreSQL"
- LLM must extract:
  ```json
  {
    "intent": "REST API",
    "domain": "blog",
    "entities": ["Post"],
    "constraints": ["PostgreSQL"],
    "preferences": { "efficiency": 0.7, "readability": 0.8 }
  }
  ```

**Sub-questions:**
- What parameters does the engine need? Intent we can infer from content, so we can link this to stored architecture objects which can also have scores. Idea being, architectures will contain patterns which contain snippets - this should be modular enough for us to generate complex concepts with ease. and give users choices of codestyles with various pros/cons
- How to handle ambiguous intent? ("scalable" could mean efficiency or throughput), if its ambiguous we go back to the user. We're here to turn intent into code, so we ask for clarification, specifics if we're missing particulars for our target arch.
- How to infer missing parameters? (User doesn't say "readability preference"), we ask or assume a natural medium, readability lean.
- How to detect conflicting constraints? ("must be stateless" + "cache session state") defer to user. refuse to advance.

**Research approaches:**
- Structured extraction (Claude function calling)
- Parameter schemas for different domains (blog, ecommerce, messaging)
- Confidence scoring (when uncertain, ask user clarifying questions)

---

### 2. Pattern Scoring & Ranking

**Q:** How to score architectural patterns on multiple dimensions?

**Context:**
```
score = w₁·efficiency + w₂·readability + w₃·constraint_satisfaction
```

**Sub-questions:**
- How to define "efficiency" for a pattern? (throughput? latency? resource usage?) these will be scored individually, if we're doing this we'll have to be granular
- How to measure "readability"? (cyclomatic complexity? lines of code?) Sonarcube and linters have concepts of readability, due to industry usage we should defer to their rule styles.
- What constraints are hard (must satisfy) vs. soft (prefer)? defer to user, hard constraints are compiler based.
- How to weight trade-offs? (80% efficiency, 20% readability vs. 50/50?) defer to user's request/input
- How to handle patterns with unknowable scores? (new patterns from users), patterns must be scored - either by users, the system or a linter/sonarqube/codequality module

**Research approaches:**
- Multi-criteria decision analysis (MCDA) literature
- Feature extraction for pattern scoring
- Learning from user feedback ("I don't like this choice")
- Constraint satisfaction problems (SMT solvers)

---

### 3. Worker Design & Composition

**Q:** How do workers combine cleanly without conflicts?

**Context:**
```
Instruction 1: REST Handler → handlers.go
Instruction 2: Database → schema.sql, models.go
Instruction 3: Validation → validators.go
```

Issues:
- Do workers overwrite the same file? No, one file per worker.
- How to resolve import conflicts? unsure on this one?
- What if one worker depends on another's output? create stubs and then analyze for our stub pattern to update correctly.

**Sub-questions:**
- Worker interface: how specific should instructions be? the workers are running our generator, so we'll know the input output spec
- Dependency declaration: how do workers express "I need database models"? return status codes to orchestrator.
- File organization: who decides where code goes?
- Conflict resolution: REST handler needs validation, but they're separate workers? same solution as dependencies, all files must pass tests and compile.

**Research approaches:**
- Dependency graphs (instruction dependencies)
- File namespace management
- Worker capabilities / requirements declarations
- Composition patterns from systems architecture

---

### 4. Pattern Library Design

**Q:** How should users define patterns that workers can use? 

**Context:**
```json
{
  "id": "rest_handler",
  "template": "func {{.Name}}(w http.ResponseWriter, r *http.Request) { ... }",
  "parameters": [ { "name": "Name", "type": "string" } ],
  "metrics": { "efficiency": 0.9, "readability": 0.8 }
}
```

**Sub-questions:**
- What format? (JSON, YAML, Go structs?) Go structs seems most logical.
- How to version patterns? (pattern v1 vs. v2)? version property
- How to validate patterns? (does template have syntax errors?) attempt to compile it, we'll need a file uploaded with a pattern package to say 'Yes I'm tested'.
- How to measure efficiency/readability without executing? we may have to run compilation tests in a container, but thats ok!
- How to handle pattern dependencies? (REST handler requires Router pattern) - we should be able to import patterns as dependencies and then work out an order of execution there.
- How to support multiple languages? We'll get there after go, MVP is go!

**Research approaches:**
- Template language design (Jinja2, handlebars, Go templates)
- Pattern metadata schemas
- Static analysis for pattern validation
- Multi-language AST (MLCPD dataset)

---

### 5. Assembly & Orchestration

**Q:** How to combine worker outputs into a cohesive project? - workers produce artifacts into one folder and then this is served to the user. Alternatively, we serve diffs of files to save on compute?

**Context:**
```
Worker outputs:
  - handlers.go (from REST worker)
  - schema.sql (from DB worker)
  - models.go (from DB worker)
  - validators.go (from Validation worker)

Must combine into:
  - main.go (entry point)
  - go.mod (dependencies)
  - internal/ (organized code)
  - db/ (schema + migrations)
```

**Sub-questions:**
- Project structure: who decides the file layout? - the user can pick from opinionated layouts otherwise, we use the census agreed standards for the lang.
- Imports: how to resolve cross-worker dependencies? already solved earlier in doc.
- Verification: how to check the combined project compiles? we run it in a container! and also accept user commands for advanced operation
- Iteration: if user changes intent, which workers re-run? we use git to track versioning on the orchestrator, from there we can decide if the project is in a functioning state. If yes, pivot from here or suggest reset/revert. If no, revert to previous state and pivot or suggest reset/revert of edited pattern.

**Research approaches:**
- Project templates
- Dependency resolution (like package managers)
- Incremental code generation (only re-generate changed parts)
- Project state tracking

---

## Research Tracks

### Track A: Intent Understanding
- [ ] Intent classification taxonomy (what are all possible intents?)
- [ ] Parameter schema design
- [ ] Ambiguity resolution strategies
- [ ] User feedback loop design

**Deliverable:** Intent parser spec + examples

---

### Track B: Scoring & Ranking
- [ ] Define metrics (efficiency, readability, etc.)
- [ ] Multi-criteria scoring algorithm
- [ ] Constraint handling (hard vs. soft)
- [ ] Learning from user preferences

**Deliverable:** Scoring algorithm + examples

---

### Track C: Worker Framework
- [ ] Worker interface design
- [ ] Instruction schema
- [ ] Dependency declaration
- [ ] Conflict resolution

**Deliverable:** Worker interface spec + example workers

---

### Track D: Pattern Library
- [ ] Pattern format + schema
- [ ] Validation + testing
- [ ] Metric measurement strategies
- [ ] Multi-language support

**Deliverable:** Pattern library spec + validator tool

---

### Track E: Assembly & Orchestration
- [ ] Project structure templates
- [ ] Dependency resolution
- [ ] Verification strategies
- [ ] Incremental generation

**Deliverable:** Orchestrator spec + implementation

---

## Open Questions (Philosophy)

1. **User Control vs. Automation**
   - How much should users override engine decisions?
   - Should there be a "quick mode" that just picks top-ranked pattern?

2. **Pattern Library Scope**
   - Should we provide default patterns or let users build from scratch?
   - How many patterns is "enough"?

3. **LLM Role Boundaries**
   - Should LLM suggest intent classification if unsure?
   - Should LLM learn from user feedback to improve future classifications?

4. **Determinism Guarantee**
   - Given same intent + preferences, should output always be identical?
   - Or is some randomness OK (exploration)?

5. **Feedback Loop**
   - How to capture "I don't like this code" and improve future outputs?
   - Should patterns evolve based on usage?

---

## Experimental Validation

### Experiment 1: Intent Classification Accuracy
- Collect 50 user intents (describe what you want)
- Run through LLM parser
- Measure: are extracted parameters correct?
- Metric: precision, recall, F1 score

### Experiment 2: Scoring Correlation
- Rank patterns by score
- Generate code from top-N patterns
- Have users rate results
- Metric: does high score correlate with user preference?

### Experiment 3: Worker Composition
- Generate code for complex intents (REST API + Auth + Validation)
- Check: do workers compose without conflicts?
- Metric: success rate, conflict types

### Experiment 4: Pattern Library Coverage
- Collect intents in target domain (e.g., backends)
- Measure: how many intents can be covered with N patterns?
- Metric: coverage vs. pattern count

---

## Literature & References

### Intent Understanding
- Semantic parsing (Berant et al., 2013)
- Natural language to SQL (WikiSQL, Spider)
- Clarification question generation

### Pattern Scoring
- Multi-criteria decision analysis (Saaty, 1980)
- Feature engineering for code (Allamanis et al., 2018)
- Program synthesis trade-offs

### Worker Composition
- Distributed systems orchestration (Kubernetes, Docker Compose)
- Dataflow graph execution (Apache Beam, Spark)
- Dependency graphs in package managers

### Pattern Libraries
- Design pattern catalogs (Gang of Four)
- Software architecture patterns (POSA)
- DSL design (Fowler, 2010)

---

## Next Steps

1. **Define Intent Schema** (Track A)
   - What parameters does the engine need?
   - How do we validate intent?

2. **Implement Scoring Algorithm** (Track B)
   - Build proof-of-concept scorer
   - Test on real patterns

3. **Design Worker Interface** (Track C)
   - Specify instruction format
   - Implement 1-2 example workers

4. **Build Pattern Schema** (Track D)
   - Define pattern JSON format
   - Create validator

5. **Prototype Orchestrator** (Track E)
   - Implement basic assembly
   - Test on multi-worker scenarios

---

## Questions for Discussion

- [ ] Should patterns include execution examples? (show what code looks like)
- [ ] How to handle breaking changes in pattern formats?
- [ ] Should the engine expose "reasoning" to users? (explain why this pattern)
- [ ] Can patterns be composed? (combine REST + Cache patterns)
- [ ] Should efficiency/readability be measured statically or dynamically?
