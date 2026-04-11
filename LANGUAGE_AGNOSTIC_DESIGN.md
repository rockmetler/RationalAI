# Language-Agnostic Pattern System

## Vision
System capabilities limited only by user-provided code files. No recompilation needed to add languages or patterns.

## Hybrid Analysis Strategy

### Go: Full AST Analysis
- Parse existing Go code with Go AST
- Extract types, functions, imports
- Match against library patterns
- Intelligently merge changes while preserving user code
- Learn from existing code structure

### Other Languages: Pattern-from-Code
- Users extract patterns from their existing code
- Upload to `patterns/{language}/`
- System uses as authoritative templates
- No language-specific parsing needed
- Users guarantee perfect style match

**Result:** Go gets intelligent analysis + merging. All languages get user-controlled style. Win-win.

---

## Architecture

### Pattern Storage
```
patterns/
├── go/
│   ├── rest_handler.go
│   ├── postgres_schema.go
│   ├── validators.go
│   ├── errors.go
│   └── models.go
├── typescript/
│   ├── rest_handler.ts
│   ├── postgres_schema.ts
│   ├── validators.ts
│   ├── errors.ts
│   └── models.ts
├── python/
│   ├── rest_handler.py
│   └── ...
└── rust/
    └── ...
```

### Pattern File Format
- **Filename:** `{pattern-name}.{language-extension}`
- **Content:** Actual code with `{{.Variable}}` placeholders
- **Metadata:** Inferred from directory structure

Example: `patterns/go/rest_handler.go`
```go
package main

import (
	"encoding/json"
	"net/http"
	"log"
)

{{range .Endpoints}}
func handle{{.Name}}(w http.ResponseWriter, r *http.Request) {
	log.Printf("{{.Method}} {{.Path}}")
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
}
{{end}}

func setupRoutes() {
{{range .Endpoints}}	http.HandleFunc("{{.Path}}", handle{{.Name}})
{{end}}}
```

## Request Structure (Updated)

```go
type Request struct {
    ID        string
    Intent    string
    Domain    string
    Language  string  // NEW: "go", "typescript", "python", etc.
    Entities  []*Entity
    Endpoints []*Endpoint
}
```

## Pattern Library (Refactored)

```go
type PatternLibrary struct {
    root      string                          // patterns/ directory
    patterns  map[string]map[string]string    // [language][patternID] → file content
}

// Load from disk
func (lib *PatternLibrary) Load(root string) error {
    // Scan patterns/{language}/*.{ext}
    // Store content keyed by [language][patternName]
}

// Get pattern for language
func (lib *PatternLibrary) GetPattern(language, patternID string) (string, error) {
    return lib.patterns[language][patternID], nil
}

// List available languages
func (lib *PatternLibrary) Languages() []string {
    // Return keys from patterns map
}

// List available patterns for language
func (lib *PatternLibrary) Patterns(language string) []string {
    // Return keys from patterns[language] map
}
```

## Worker Interface (Simplified)

```go
type Worker interface {
    // Load pattern from library and render
    Generate(language string, patternID string, request *Request) (string, error)
}

// Example: REST Handler Worker
func GenerateHandlers(language string, endpoints []*Endpoint) (string, error) {
    lib := GetPatternLibrary()
    pattern, err := lib.GetPattern(language, "rest_handler")
    if err != nil {
        return "", err // Pattern not found for language
    }
    
    ctx := map[string]interface{}{
        "Endpoints": endpoints,
    }
    return RenderTemplate(pattern, ctx)
}
```

## Workflow

1. **User uploads patterns:**
   ```bash
   mkdir -p patterns/go
   cp my_handlers.go patterns/go/rest_handler.go
   
   mkdir -p patterns/typescript
   cp my_handlers.ts patterns/typescript/rest_handler.ts
   ```

2. **User requests code:**
   ```go
   req := &Request{
       Language: "typescript",  // NEW
       Endpoints: [...],
   }
   ```

3. **System generates:**
   - Load `patterns/typescript/rest_handler.ts`
   - Render with Request data
   - Return TypeScript code

4. **Add new language (zero rebuild):**
   ```bash
   mkdir -p patterns/python
   cp python_handlers.py patterns/python/rest_handler.py
   # System immediately supports Python
   ```

## Scaling Matrix

|Language|Handler|Schema|Validators|Errors|Models|
|--------|-------|-------|-----------|-------|-------|
|Go|✓|✓|✓|✓|✓|
|TypeScript|✓|✓|✓|✓|✓|
|Python|✓|✓|✓|✓|✓|
|Rust|✓|✓|✓|✓|✓|
|Java|✓|✓|✓|✓|✓|

Add row: create `patterns/{language}/` + upload 5 files. Done.

## Benefits

- ✅ No code changes to add language
- ✅ No recompilation
- ✅ Teams fully control code style
- ✅ Copy/paste real code as patterns
- ✅ Language-agnostic system core
- ✅ Scales infinitely

## Analyzer Integration

For Go specifically, the Analyzer provides advanced capabilities:

```go
analyzer := NewAnalyzer(lib)

// Parse existing Go code
matches, err := analyzer.MatchSnippets(existingCode, "handlers.go")
// Returns: []*SnippetMatch with confidence scores

// Extract Request from code
extractedRequest := analyzer.ReverseEngineer(matches)

// Merge changes intelligently
merged := analyzer.MergeWithPreservation(oldCode, newCode, userEdits)
```

For other languages:
```
User provides pattern from TypeScript code → System loads → Uses as template
User provides pattern from Python code → System loads → Uses as template
No analyzer needed - the user-provided code IS the specification
```

---

## Implementation Order

1. Refactor PatternLibrary to load from disk (patterns/{language}/*.{ext})
2. Update Request to include Language + Architecture
3. Update workers to query library by language
4. Create patterns/{go,typescript}/ with sample patterns (from real code)
5. Update tests to verify multi-language generation
6. **Keep Analyzer for Go** - already works for intelligent merging
7. Document how to add new languages: "Upload your code as patterns, system uses it"
