# Snippet Matching Algorithm (Spike Design)

## Problem

Given Go code and a library of code snippets (Go templates), identify which snippet(s) produced it, with a confidence score.

Example:
- **Code:** `type Task struct { Id string\n Title string\n }`
- **Snippet:** `type {{.EntityName}} struct { {{range .Fields}}{{.Name}} {{.GoType}}\n{{end}} }`
- **Goal:** Match code → snippet, extract {EntityName: "Task", Fields: [...]}, confidence: 0.95

## Approach: AST-Based Structure Comparison

### Key Insight

Don't compare text or tokens—compare **AST structure**. This handles:
- Formatting differences (spacing, newlines)
- Comments (ignored in AST)
- Order variations (if allowed)
- User edits that preserve structure

### Algorithm Phases

#### Phase 1: Analyze Template Structure

For each snippet template, determine what it outputs:

```go
func AnalyzeTemplateStructure(snippet) {
  // Parse template as Go text/template
  // Identify:
  //   1. What {{.Field}} placeholders exist?
  //   2. What {{range}} loops exist? Over what?
  //   3. What static code exists?
  //   4. What Go constructs are defined? (structs, funcs, etc.)
  
  // Result: TemplateStructure{
  //   Fields: ["EntityName", "Fields", "GoType"]
  //   Loops: ["Entities", "Fields"]  (what ranges are used)
  //   StaticImports: ["database/sql"]
  //   Defines: ["types"]  (struct definitions)
  // }
}
```

#### Phase 2: Parse Code

Parse the actual generated code into an AST:

```go
func ParseCode(code string) *ast.File {
  // Use Go's go/parser to get full AST
  // Extract relevant nodes:
  //   - TypeSpec (struct definitions)
  //   - FuncDecl (function definitions)
  //   - ImportSpec (imports)
  //   - etc.
}
```

#### Phase 3: Extract Structure from Code

From the AST, extract a structure similar to template structure:

```go
func ExtractCodeStructure(astFile) CodeStructure {
  // Walk AST and collect:
  // - Type definitions (what structs exist?)
  // - Function definitions (what functions?)
  // - Imports (what packages?)
  // - Pattern: Do we see a struct with N fields? (matches template pattern)
  //
  // Result: CodeStructure{
  //   Types: ["Task"]
  //   TypeFields: {Task: ["Id", "Title", "Status"]}
  //   Functions: ["handleGetTasks", "handleCreateTask"]
  //   Imports: ["encoding/json", "net/http"]
  // }
}
```

#### Phase 4: Score Match

Compare template structure vs code structure:

```go
func ComputeConfidence(templateStruct, codeStruct) float64 {
  // Score based on:
  
  // 1. Pattern match (does code match template pattern?)
  //    - Template expects N structs → code has N structs? (+20%)
  //    - Template expects functions → code has functions? (+20%)
  //    - Template uses ranges → code has multiple similar items? (+20%)
  
  // 2. Field count match
  //    - Template defines X fields → code has ~X fields? (+20%)
  //    - More fields = user edits (+5% per field)
  //    - Missing fields = -10% per field
  
  // 3. Type signatures
  //    - Do field types match? (string, int, etc.) (+15%)
  
  // 4. Structural match
  //    - Static code patterns match? (imports, package, etc.) (+5%)
  
  // Max: 1.0 (100% match)
  // Min: 0.0 (no match)
  
  // Confidence levels:
  // 0.95+ : Definitely this snippet
  // 0.80-0.95 : Very likely (minor diffs)
  // 0.65-0.80 : Probably (user edits)
  // 0.50-0.65 : Uncertain
  // <0.50 : Not this snippet
}
```

#### Phase 5: Extract Parameters

If confident this is the right snippet, reverse the template substitution:

```go
func ExtractParameters(code string, template string, confidence float64) map[string]interface{} {
  // Match code AST against template structure
  // For each {{.Field}}, find what was substituted:
  
  // Example:
  // Template: "type {{.EntityName}} struct"
  // Code: "type Task struct"
  // Extract: EntityName = "Task"
  
  // For ranges:
  // Template: "{{range .Fields}}{{.Name}} {{.GoType}}"
  // Code: "Id string\nTitle string\nStatus string"
  // Extract: Fields = [{Name: "Id", GoType: "string"}, ...]
  
  // High confidence (>0.85): Precise extraction
  // Medium confidence (0.65-0.85): Extract with caveats (user may have edited)
  // Low confidence: Don't trust extraction
}
```

### Implementation Roadmap

**Step 1: Template Analysis (Hard)**
- Parse Go text/template syntax
- Extract {{.Field}} references
- Understand {{range}} loops and their variables
- Build TemplateStructure representation

**Step 2: Code Parsing (Easy)**
- Use Go's `go/parser` and `go/ast`
- Walk AST and extract structures
- Build CodeStructure representation

**Step 3: Structural Comparison (Medium)**
- Compare template pattern vs code pattern
- Implement scoring heuristics
- Test on known code samples

**Step 4: Parameter Extraction (Hard)**
- Match code elements to template placeholders
- Handle ranges and nested structures
- Reverse substitution

### Testing Strategy

```
Test 1: Exact Match
  Generate code from snippet → Match it back
  Expected: SnippetID correct, Confidence > 0.95
  
Test 2: User Formatting
  Add comments, change spacing → Match again
  Expected: SnippetID correct, Confidence > 0.85
  
Test 3: User Edits
  Add/remove fields → Match again
  Expected: SnippetID correct, Confidence > 0.70
  
Test 4: No False Positives
  Unrelated code → Match
  Expected: Confidence < 0.50 for all snippets
  
Test 5: Parameter Extraction
  Generate code → Match → Extract parameters
  Expected: Extracted params == original input params
```

### Risk Areas

**Risk 1: Template parsing is complex**
- Go text/template has nested syntax (pipes, conditionals, ranges)
- Mitigation: Start with simple templates (db_models), add complexity gradually

**Risk 2: AST structure is fragile**
- Small code changes might not show in AST
- Mitigation: Focus on type/function signatures, not implementation details

**Risk 3: User edits confuse matching**
- Code structure changes → different AST → lower confidence
- Mitigation: Accept lower confidence thresholds for heavily-edited code

### Success Criteria (for spike)

- [ ] Can match all 5 library snippets (db_connection, db_models, rest_handler, validators, errors)
- [ ] Exact-match confidence > 0.95
- [ ] Confidence degrades gracefully with user edits (0.70+ for minor edits)
- [ ] No false positives (unrelated code matches with <0.50)
- [ ] Parameter extraction works for at least 3 snippets
- [ ] Tests pass for all scenarios above

### What Success Means

If spike succeeds:
- We can identify code origin (which snippet produced it)
- We can extract semantic structure from generated code
- This enables the full semantic edit loop

If spike fails:
- AST comparison might not be sufficient
- May need heuristic/ML approach instead
- Or may need better template analysis
