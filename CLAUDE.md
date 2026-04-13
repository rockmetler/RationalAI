# Claude Code Guidelines for RationalAI

**Full system architecture & capabilities:** See [SYSTEM_OVERVIEW.md](SYSTEM_OVERVIEW.md)

## Core Philosophy

**Fix the generator, not the generated code.**

When generated code is broken or incorrect:
1. **Do NOT patch the broken generated output** — creates technical debt and masks real problems
2. **Always fix the generation logic** (templates, rules, extraction patterns, language support)
3. **Regenerate the code** from the corrected generator

This ensures:
- ✅ Same bug won't repeat on future generations
- ✅ Knowledge base stays accurate across all languages
- ✅ Clean separation between generator and output
- ✅ Fixes automatically propagate to all 6 languages

## Pattern-Based Generation

### Adding/Modifying Patterns

When changing how code is generated:

1. **Edit the pattern file**, not the generated output
   - Located in: `patterns/{language}/{pattern}.{ext}.tmpl`
   - Examples: `patterns/go/handlers.go.tmpl`, `patterns/python/models.py.tmpl`

2. **Update template variables** to parameterize properly
   - Use: `{{.Entities}}`, `{{.Endpoints}}`, `{{.Fields}}`
   - Use: `{{toLower .Name}}`, `{{toUpper .Name}}`, `{{fieldTypeToSQL .GoType}}`

3. **Test across all languages**
   - If fixing handlers, test: Go, Python, TypeScript, C#
   - Pattern changes should work for all languages using that pattern

4. **Verify compilation** in each language
   - `go build ./` (Go)
   - `pytest` (Python)
   - `npm run build` (TypeScript)
   - `dotnet build` (C#)

### Pattern Template Variables

**Always available to patterns:**
```
{{.Entities}}           # Array of Entity with Name, Fields
{{.Endpoints}}          # Array of Endpoint with Name, Method, Path, Accepts, Returns
{{.Fields}}             # Array of Field with Name, GoType, Required
{{.ProjectName}}        # Project identifier
```

**Always available as functions:**
```
{{toLower .Name}}                    # Lowercase string
{{toUpper .Name}}                    # Uppercase string
{{fieldName .Name}}                  # Go-style identifier (ID, Title)
{{fieldTypeToSQL .GoType}}          # SQL type mapping
```

## Semantic Edit Loop

### Intent Mapper Architecture

The semantic edit loop requires LLM integration:

1. **IntentMapper** converts natural language to RequestDelta
   - Input: User intent ("add priority field") + current Request
   - LLM: Gemma (local) or Claude (API)
   - Output: RequestDelta (structured changes only)

2. **Wiring the LLM**
   - IntentMapper.SetLLM(llmClient) sets the LLM backend
   - LLMClient interface: `Generate(prompt string) (string, error)`
   - GemmaParser implements LLMClient for local Ollama

3. **Testing edits**
   - Run: `go test ./engine -run TestSemanticEditLoop -v`
   - Verifies: analysis, intent mapping, merging, regeneration

### 3-Way Merge Strategy

User edits are preserved using AST-based function matching:

1. **Old generated code** — from previous generation
2. **User's version** — with user edits
3. **New generated code** — from updated patterns
4. **Merge result** — combines generation + edits

**Never loses user code:**
- User-modified function bodies are preserved
- New functions from generation are added
- Conflicts are resolved by keeping user version

## Multi-Language Support

### Adding a New Language

Follow [PATTERN_GUIDANCE.md](PATTERN_GUIDANCE.md):

1. Create `patterns/{language}/` directory with 8 pattern files:
   - handlers, models, schema, validators, main, errors, tests, config

2. Implement patterns using template variables
   - See existing patterns as examples: `patterns/go/`, `patterns/python/`
   - All patterns must use same variable names for consistency

3. Test pattern loading:
   ```bash
   go test ./engine -run TestLoadPatternsFromDisk -v
   ```

4. Test code generation:
   ```bash
   go test ./engine -run TestMultiLanguageGeneration -v
   ```

5. The pattern guidance system will help users add support for new languages

### Pattern Files Required

Every language must have these 8 patterns:

| Pattern | Purpose | Template Variables |
|---------|---------|------------------|
| handlers | REST endpoints | {{.Endpoints}} |
| models | Data structures | {{.Entities}}, {{.Fields}} |
| schema | Database schema | {{.Entities}} (universal SQL) |
| validators | Input validation | {{.Entities}} |
| main | Entry point | {{.Endpoints}} |
| errors | Error types | (no variables) |
| tests | Test code | {{.Endpoints}}, {{.Entities}} |
| config | Dependencies | (no variables, but per-language) |

## Testing Standards

### Test Coverage Requirements

- **Pattern loading:** Verify patterns load from disk
- **Multi-language generation:** Test each language separately
- **Template rendering:** Check variable substitution works
- **Semantic edits:** Full E2E including analysis, intent mapping, merge
- **Compilation:** Generated code must compile in target language

### Running Tests

```bash
# All tests
go test ./... -v

# Pattern tests
go test ./engine -run Pattern -v

# Multi-language
go test ./workers -run MultiLanguage -v

# Semantic edits
go test ./engine -run SemanticEditLoop -v
```

### Test Expectations

- ✅ All tests pass
- ✅ 101+ tests across 4 packages
- ✅ No warnings or race conditions
- ✅ E2E tests verify real workflows

## Code Quality

### Before committing:

1. **Run tests:** `go test ./...` must pass
2. **Build succeeds:** `go build ./...` no errors
3. **No unused code:** Unused imports/variables create confusion
4. **Documentation updated:** If behavior changed, update README or docs
5. **Commit message clear:** "Add/Fix/Refactor X" with why

### Commit Style

Use imperative mood and reference the philosophy:

```
Good:  "Implement pattern guidance for new languages"
Bad:   "Added some pattern stuff"

Good:  "Fix handlers template to work with all 6 languages"
Bad:   "Fix handler bug"
```

## Avoid

❌ **Hardcoded language-specific logic** in orchestrator/generator
- Instead: Use patterns and template variables

❌ **Generating code to fix generated code**
- Instead: Fix the template/pattern

❌ **Special cases for specific languages**
- Instead: Use parameterized patterns

❌ **Comments explaining generated code**
- Instead: Make the pattern/template self-explanatory

## Performance Expectations

- **Pattern loading:** <10ms (from disk)
- **Code generation:** <100ms (template rendering)
- **Semantic analysis:** <500ms (AST parsing)
- **LLM intent mapping:** ~500ms (Gemma) or 2-3s (Claude API)
- **3-way merge:** <50ms (function-based comparison)
