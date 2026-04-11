# Phase 2: Code Review & Refactoring for Existing Projects

## Vision

Enable RationalAI to analyze existing projects and suggest refactorings to align code with team patterns. Leverage trusted open-source linters and pattern matchers to provide high-confidence recommendations.

## Goals

1. **Load Existing Projects**: Terminal-based interface to analyze projects in-place
2. **Pattern Analysis**: Detect code that deviates from defined patterns
3. **Refactoring Suggestions**: Provide specific, actionable improvements
4. **Maintain Code Quality**: Use community-trusted tools (ESLint, golangci-lint, Semgrep, etc.)

## Architecture

### Phase 2 Workflow

```
User Project
    ↓
[Load Project] → Terminal Interface
    ↓
[Analyze Code] → Extract pattern matches
    ↓
[Run Linters] → Semgrep, golangci-lint, ESLint, etc.
    ↓
[Compare] → Pattern Library vs. Actual Code
    ↓
[Generate Suggestions] → Refactoring recommendations
    ↓
[Present to User] → Review and apply changes
```

### Components to Build

#### 1. Project Loader
- **Input**: Project path
- **Output**: File structure, code inventory
- **Responsibility**: 
  - Discover source files by language
  - Build file index
  - Identify architecture from code structure

#### 2. Pattern Analyzer
- **Input**: Project code + Pattern Library
- **Output**: Pattern matches with confidence scores
- **Responsibility**:
  - Match code snippets to library patterns
  - Score similarity (using AST analysis for Go, tree-sitter for others)
  - Identify deviations

#### 3. Linter Interface
- **Input**: Project files, language
- **Output**: Lint results, violations, style issues
- **Supported Tools**:
  - **Go**: golangci-lint (format, naming, complexity, bugs)
  - **TypeScript/JS**: ESLint (style, best practices)
  - **Python**: Pylint, Black (format, style)
  - **Rust**: Clippy (idioms, performance)
  - **All**: Semgrep (security, logic patterns)

#### 4. Refactoring Suggester
- **Input**: Pattern mismatches + linter violations
- **Output**: Specific refactoring recommendations
- **Responsibility**:
  - Propose specific code changes
  - Explain why (pattern conformance, readability, etc.)
  - Provide confidence score

#### 5. CLI Interface
- **Commands**:
  ```bash
  rational-ai analyze <project-path>
  rational-ai suggest <project-path> [--language go]
  rational-ai apply <project-path> <suggestion-id>
  rational-ai interactive <project-path>
  ```

## Implementation Plan

### Phase 2a: Foundation (Weeks 1-2)
- [ ] Project loader: Discover and index source files
- [ ] Language detection from file extensions
- [ ] Architecture inference from code structure
- [ ] Build file graph (imports, dependencies)

### Phase 2b: Pattern Analysis (Weeks 2-3)
- [ ] Enhanced Analyzer: Pattern matching with scores
- [ ] Snippet comparison: Similarity scoring
- [ ] Deviation detection: Code vs. patterns
- [ ] Confidence scoring algorithm

### Phase 2c: Linter Integration (Weeks 3-4)
- [ ] Linter wrapper interface
- [ ] golangci-lint integration for Go
- [ ] ESLint integration for TypeScript
- [ ] Semgrep integration for all languages
- [ ] Pylint integration for Python

### Phase 2d: Suggestion Engine (Week 4-5)
- [ ] Refactoring rule engine
- [ ] Merge pattern + linter violations
- [ ] Generate actionable suggestions
- [ ] Prioritize by impact and confidence

### Phase 2e: CLI & UX (Week 5-6)
- [ ] Terminal UI for project analysis
- [ ] Interactive mode for reviewing suggestions
- [ ] Apply suggestions with automatic formatting
- [ ] Progress tracking and logging

## Data Structures

### ProjectMetadata
```go
type ProjectMetadata struct {
    Path          string
    Language      string // "go", "typescript", "python", "rust", "mixed"
    Architecture  string // Inferred from code structure
    Files         []*SourceFile
    Dependencies  map[string]string // Package -> version
    Stats         ProjectStats
}

type SourceFile struct {
    Path       string
    Language   string
    Size       int64
    Imports    []string
    Exports    []string
    Functions  []*Function
    Types      []*Type
    Violations []Violation // From linters
}

type ProjectStats struct {
    TotalFiles    int
    TotalLines    int
    Languages     []string
    Patterns      []string // Detected architectures
    Deviations    int      // Code not matching patterns
    LintIssues    int
}
```

### AnalysisResult
```go
type AnalysisResult struct {
    Project         *ProjectMetadata
    PatternMatches  []*PatternMatch
    LintViolations  []*Violation
    Suggestions     []*RefactoringSuggestion
    Score           float64 // Overall pattern conformance (0-1)
}

type RefactoringSuggestion struct {
    ID            string
    File          string
    Line          int
    Type          string // "pattern", "style", "performance", "security"
    Current       string // Current code snippet
    Suggested     string // Proposed code snippet
    Explanation   string
    Confidence    float64 // 0-1
    Impact        string  // "high", "medium", "low"
}
```

## Example Workflow

```bash
$ rational-ai analyze ./my-api-project

Analyzing project: my-api-project
├─ Language: Go
├─ Architecture: REST API (rest_simple)
└─ Files: 42 source files

Scanning for patterns...
✓ 28/42 files match rest_simple patterns
✗ 14/42 files have deviations

Running linters...
✓ golangci-lint: 8 issues
✓ Semgrep: 3 security findings

Pattern Conformance: 66%
├─ Handlers: 90% match
├─ Models: 85% match
├─ Validators: 40% match (needs work)
└─ Errors: 80% match

Suggestions Generated: 14
├─ High Impact: 3
├─ Medium Impact: 6
└─ Low Impact: 5

View suggestions with: rational-ai suggest ./my-api-project
```

## Integration with Phase 1

- **Pattern Library**: Use library to load team patterns
- **Request Structure**: Extended to support file-based code analysis
- **Workers**: Reuse code generation templates for comparison
- **Analyzer**: Enhanced AST matching for pattern detection
- **Architecture**: Pattern -> code mapping (reverse of generation)

## Success Criteria

1. **Accuracy**: > 90% precision on pattern deviation detection
2. **Confidence**: Suggestions include scores; user can filter by confidence
3. **Usability**: Analyze 1000-file project in < 30 seconds
4. **Safety**: Never modify code without explicit user approval
5. **Extensibility**: Easy to add new linters and rules

## Future Enhancements

- [ ] IDE integration (VSCode extension showing pattern deviations)
- [ ] Automatic PR generation with suggested changes
- [ ] Machine learning model to predict optimal refactorings
- [ ] Pattern learning from project history (what actually improved quality?)
- [ ] Team-wide pattern conformance dashboard
- [ ] Pre-commit hooks to prevent pattern drift

## Risk Mitigation

- **Tool Availability**: Gracefully handle missing linters (skip, don't fail)
- **False Positives**: Conservative confidence thresholds; require review
- **Performance**: Cache analysis results; incremental updates
- **Safety**: Dry-run mode shows changes before applying
- **Compatibility**: Support multiple linter versions

## Success Metrics

- Velocity: Reduce refactoring time by 50%
- Quality: Increase pattern conformance from 65% → 90%
- Adoption: > 80% of suggestions accepted by teams
- Satisfaction: User feedback score > 4/5
