# RationalAI Quick Start

## Phase 1: Language-Agnostic Pattern System ✅

Teams can define their code styles by uploading pattern files.

### Adding a New Language

1. Create pattern files in `patterns/{language}/`:
   ```bash
   mkdir -p patterns/python
   cp my_models.py patterns/python/models.py
   cp my_handlers.py patterns/python/handlers.py
   cp my_schema.sql patterns/python/schema.sql
   ```

2. Use templates with placeholder syntax:
   ```python
   # patterns/python/models.py
   {{range .Entities}}
   class {{.Name}}:
       {{range .Fields}}{{.Name}}: {{pythonType .GoType}}
       {{end}}
   {{end}}
   ```

3. Request code generation with language:
   ```go
   req := &Request{
       Language: "python",
       Architecture: "rest_api",
       Entities: [...],
       Endpoints: [...],
   }
   ```

See `patterns/README.md` for complete guide.

## Phase 2: Code Review for Existing Projects 🚀

### Analyze Existing Projects

```bash
# Summary analysis
rational-ai analyze ./my-project

# Detailed breakdown
rational-ai analyze ./my-project --format detailed

# JSON output
rational-ai analyze ./my-project --format json
```

### Interactive Project Explorer

```bash
rational-ai interactive ./my-project

# Commands:
# - analyze     Show project summary
# - files       List source files
# - patterns    Show detected patterns
# - suggest     Get refactoring suggestions
# - help        Show commands
# - quit        Exit
```

### Get Refactoring Suggestions

```bash
rational-ai suggest ./my-project
```

## Current Capabilities

### Phase 1 - Code Generation
- ✅ Language-agnostic pattern system
- ✅ Go code generation
- ✅ TypeScript code generation
- ✅ Template-based code synthesis
- ✅ Multi-language support ready (Python, Rust, Java)

### Phase 2 - Project Analysis
- ✅ Project loader and indexer
- ✅ Language auto-detection
- ✅ Architecture inference
- ✅ Import dependency extraction
- ✅ File statistics and analysis
- 🔄 Pattern conformance analysis (in progress)
- 🔄 External linter integration (coming soon)
- 🔄 Refactoring suggestions (coming soon)

## Project Structure

```
RationalAI/
├── patterns/              # Team-defined code patterns
│   ├── go/               # Go patterns (models, handlers, etc.)
│   ├── typescript/       # TypeScript patterns
│   └── README.md         # Pattern system guide
├── engine/               # Core generation & analysis engine
│   ├── request.go        # Request struct with Language/Architecture
│   ├── project_loader.go # Project analysis (Phase 2)
│   └── analyzer/         # Go AST analysis
├── workers/              # Code generation workers
│   └── generator.go      # Template-based generation
├── library/              # Pattern library management
│   └── loader.go         # Disk-based pattern loading
├── cli/                  # Command-line interface
│   └── phase2_analyze.go # Phase 2 CLI commands
└── PHASE_2_IMPLEMENTATION.md  # Phase 2 design doc
```

## Next Steps

1. **Pattern Addition**
   - Add Python patterns to `patterns/python/`
   - Add Rust patterns to `patterns/rust/`
   - Teams upload their own patterns

2. **Pattern Analysis Integration**
   - Compare project code against team patterns
   - Score pattern conformance (0-100%)
   - Identify deviations and improvements

3. **Linter Integration**
   - golangci-lint for Go
   - ESLint for TypeScript
   - Semgrep for all languages
   - Pylint for Python

4. **Refactoring Suggestions**
   - Merge pattern violations with linter results
   - Provide specific, actionable changes
   - Display confidence scores

5. **User Experience**
   - Apply suggestions with one command
   - Track refactoring progress
   - Generate before/after diffs

## Key Files

- `LANGUAGE_AGNOSTIC_DESIGN.md` - Phase 1 architecture
- `PHASE_2_IMPLEMENTATION.md` - Phase 2 plan and design
- `patterns/README.md` - How to add new language patterns
- `engine/project_loader.go` - Project analysis engine
- `workers/generator.go` - Code generation from patterns
- `library/definitions.go` - Pattern library definitions

## Contributing

### To Add a Language

1. Create pattern files in `patterns/{language}/`
2. Test with sample entities and endpoints
3. Document in `patterns/README.md`

### To Extend Analysis

1. Add detection logic to `project_loader.go`
2. Write tests in `project_loader_test.go`
3. Update CLI commands in `cli/phase2_analyze.go`

## Testing

```bash
# Run all tests
go test ./...

# Test Phase 1 (patterns)
go test ./library ./workers -v

# Test Phase 2 (project analysis)
go test ./engine -run TestProjectLoader -v
```

## Support

For questions about:
- **Pattern system**: See `patterns/README.md`
- **Phase 1 architecture**: See `LANGUAGE_AGNOSTIC_DESIGN.md`
- **Phase 2 design**: See `PHASE_2_IMPLEMENTATION.md`
- **Code generation**: See `workers/generator.go`
- **Project analysis**: See `engine/project_loader.go`
