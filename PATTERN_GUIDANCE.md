# Pattern Guidance System

When users attempt to generate code for a language that lacks pattern templates, RationalAI provides intelligent, actionable guidance to help them add support for that language.

## How It Works

### 1. Pattern Availability Detection

When you try to generate code for a language:

```go
req := NewRequest("my-api", "rest api", "Task")
req.Language = "rust"  // Not yet supported

orch := NewOrchestrator("/tmp/my-api", "my-api", "REST", []string{})
orch.generateFiles(req)
```

The orchestrator automatically checks which patterns are available:

```
=== Code Generation Guidance for rust ===

✓ Available patterns: (none)
✗ Missing patterns:  handlers, models, schema, validators, main, errors, tests, config

To support rust code generation, create these pattern files:

# Create: patterns/rust/handlers.rs.tmpl
This pattern should generate REST endpoint handler functions.
...

Directory structure:
patterns/rust/
├── handlers.rs.tmpl
├── models.rs.tmpl
├── schema.sql
├── validators.rs.tmpl
├── main.rs.tmpl
├── errors.rs.tmpl
├── tests.rs.tmpl
└── config.tmpl
```

### 2. Template Guidance for Each Pattern

Each pattern includes specific guidance:

#### handlers
- Generate REST endpoint handler functions
- Template variables: `{{.Endpoints}}` with Name, Method, Path
- Language-specific example provided

#### models
- Generate data model definitions
- Template variables: `{{.Entities}}` with Name, Fields
- Shows field-by-field structure

#### schema
- Generate database schema (CREATE TABLE, indexes)
- Template variables: `{{.Entities}}`
- Always SQL-based (universal)

#### validators
- Generate input validation functions
- Template variables: `{{.Entities}}`
- Validates required fields, formats, ranges

#### main
- Generate application entry point
- Go: `func main() {}`
- TypeScript: module initialization
- Python: `if __name__ == "__main__":`
- C#: `static void Main()`

#### errors
- Generate error handling code
- Go: error types and functions
- TypeScript: custom error classes
- Python/C#: exception classes

#### tests
- Generate test code
- Template variables: `{{.Endpoints}}` for test cases
- Language-specific test framework

#### config
- Generate dependency/configuration files
- Go: `go.mod`
- TypeScript: `package.json`
- Python: `requirements.txt`
- C#: `Project.csproj`

## Adding Support for a New Language

### Step 1: Create Pattern Directory

```bash
mkdir -p patterns/your-language
```

### Step 2: Create Required Pattern Files

Each pattern file uses `.tmpl` extension with language-specific extensions:

```bash
patterns/your-language/
├── handlers.YOUR_EXT.tmpl      # REST handlers
├── models.YOUR_EXT.tmpl        # Data models
├── schema.sql                  # Database schema (universal)
├── validators.YOUR_EXT.tmpl    # Validation functions
├── main.YOUR_EXT.tmpl          # Entry point
├── errors.YOUR_EXT.tmpl        # Error handling
├── tests.YOUR_EXT.tmpl         # Test code
└── config.tmpl                 # Config file (e.g., go.mod → package.json)
```

### Step 3: Implement Each Pattern

Use template variables provided by RationalAI:

**handlers.rs.tmpl** (Rust example):
```rust
{{range .Endpoints}}
#[handler]
pub async fn {{toLower .Name}}() -> Result<String> {
    // Implement {{.Method}} {{.Path}}
    Ok("{{.Name}}".to_string())
}
{{end}}
```

**models.rs.tmpl** (Rust example):
```rust
{{range .Entities}}
#[derive(Debug, Serialize, Deserialize)]
pub struct {{.Name}} {
    {{range .Fields}}
    pub {{toLower .Name}}: {{.GoType}},
    {{end}}
}
{{end}}
```

**validators.rs.tmpl** (Rust example):
```rust
{{range .Entities}}
pub fn validate_{{toLower .Name}}(obj: &{{.Name}}) -> Result<()> {
    // Validation logic
    Ok(())
}
{{end}}
```

### Step 4: Test Pattern Generation

```bash
# After creating patterns, try generating code for your language
rational generate --language rust --template crud --entities Task
```

### Step 5: File Extensions Map

Use the correct file extensions for your language:

| Language | handlers | models | validators | main | errors | tests | config |
|----------|----------|--------|-----------|------|--------|-------|--------|
| Go | .go.tmpl | .go.tmpl | .go.tmpl | .go.tmpl | .go.tmpl | .go.tmpl | .mod |
| TypeScript | .ts.tmpl | .ts.tmpl | .ts.tmpl | .ts.tmpl | .ts.tmpl | .ts.tmpl | .json.tmpl |
| Python | .py.tmpl | .py.tmpl | .py.tmpl | .py.tmpl | .py.tmpl | .py.tmpl | .txt |
| C# | .cs.tmpl | .cs.tmpl | .cs.tmpl | .cs.tmpl | .cs.tmpl | .cs.tmpl | .csproj |

## Logic Gate Patterns (patterns/{lang}/logic/)

Business-logic rules extracted from user intent (`LogicRule{Kind, Field, Expression, TrueValue, FalseValue}`) are rendered via one of 6 logic-gate patterns, matched to the rule by `LogicPatternMatcher` based on number of conditions, whether an else-branch is needed, and user efficiency/readability/complexity preferences:

| ID | Shape | Has else |
|----|-------|----------|
| `simple_if` | Single condition, no else | No |
| `if_else` | Single condition with else | Yes |
| `ternary` | Inline conditional expression | Yes |
| `early_return` | Guard clause | No |
| `switch_case` | Discrete value matching | Yes |
| `delegate` | Delegated computation | No |

Each lives at `patterns/{lang}/logic/{id}.{ext}.tmpl` and is rendered with a flat data map: `{Field, Expression, TrueValue, FalseValue, GoType}` — no other context (no entity name, no other fields) is available inside a logic-gate snippet.

### Linked test patterns

Every logic-gate pattern must have a linked property-test file at `patterns/{lang}/logic/{id}_test.{ext}.tmpl` (flat in the same directory — the loader does not recurse into subdirectories, so a nested `logic/tests/` folder would be silently ignored). This is enforced by `PatternIterator`'s "test" validation gate (`engine/pattern_validator.go`'s `validateLogicGateTest`), which currently only runs for Go and only at authoring time (via `PatternRequest.IsLogicGate`).

The test pattern can't fuzz arbitrary inputs to `Expression` (its free variables and types aren't represented in the data map), so instead it tests the snippet's *shape*: the gate re-renders the same production snippet with `Expression` forced to the literal `true` and `false`, and the linked test asserts `Field` lands on `TrueValue`/`FalseValue` accordingly. See `patterns/go/logic/if_else_test.go.tmpl` for the reference shape — the gate computes `SnippetTrue`/`SnippetFalse` and passes them into the test template's data alongside `Field`/`TrueValue`/`FalseValue`/`GoType`.

## Template Functions Available

All patterns have access to these helper functions:

- `{{toLower .Name}}` - Convert to lowercase
- `{{toUpper .Name}}` - Convert to uppercase
- `{{fieldName .Name}}` - Convert to idiomatic field name (e.g., "id" → "ID" in Go)
- `{{fieldTypeToSQL .GoType}}` - Convert type to SQL (in schema patterns)

## Example: Adding Node.js Support

### 1. Create directory
```bash
mkdir patterns/nodejs
```

### 2. Create patterns

**patterns/nodejs/handlers.js.tmpl**:
```javascript
{{range .Endpoints}}
app.{{toLower .Method}}('{{.Path}}', (req, res) => {
  // {{.Name}} handler
  res.json({ status: 'ok' });
});
{{end}}
```

**patterns/nodejs/models.js.tmpl**:
```javascript
{{range .Entities}}
class {{.Name}} {
  constructor(data) {
    {{range .Fields}}
    this.{{toLower .Name}} = data.{{toLower .Name}};
    {{end}}
  }
}
module.exports.{{.Name}} = {{.Name}};
{{end}}
```

### 3. Generate!

```bash
rational generate --language nodejs --template crud --entities Task
```

RationalAI will generate complete Node.js code using your patterns!

## Real-World Example: TypeScript Support

We already support TypeScript across multiple frameworks:

- **patterns/typescript-vanilla/** - Plain TypeScript
- **patterns/typescript-nextjs/** - Next.js framework

Users can specify the framework in their request, and RationalAI generates appropriate code.

## Troubleshooting

### Pattern Not Found Errors

When you see:
```
Error: schema pattern not available for language xyz
```

This means `patterns/xyz/schema.sql` doesn't exist. Create it following the guidance output.

### Template Variable Errors

If you get `can't evaluate field Name`:
- Verify you're using the correct context variable names
- Use `{{.Endpoints}}` for endpoint-related patterns
- Use `{{.Entities}}` for entity-related patterns

### Missing Functions

If template functions fail:
- Verify function names are correct: `toLower`, `toUpper`, `fieldName`, `fieldTypeToSQL`
- Check that functions are being called with the right parameters

## Contributing New Language Support

To contribute support for a new language to RationalAI:

1. Create patterns for all 8 required templates
2. Test with real code generation
3. Verify the generated code compiles/runs
4. Submit a PR with the patterns directory

Join the RationalAI community and help expand language support!
