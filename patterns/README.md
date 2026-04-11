# Pattern Library Documentation

## Overview

The RationalAI pattern library enables language-agnostic code generation. Teams define their code styles by uploading example files as patterns, which the system then uses to generate code in any language.

## Directory Structure

```
patterns/
├── go/
│   ├── models.go
│   ├── handlers.go
│   ├── schema.sql
│   ├── validators.go
│   └── ... (other Go patterns)
├── typescript/
│   ├── models.ts
│   ├── handlers.ts
│   ├── schema.sql
│   ├── validators.ts
│   └── ... (other TypeScript patterns)
├── python/
│   ├── models.py
│   └── ... (Python patterns)
└── README.md (this file)
```

## How It Works

### Pattern File Format

Each pattern file is a **code template** with placeholder variables using Go template syntax:

- **Filename:** `{pattern-name}.{language-extension}`
- **Content:** Actual code with `{{.Variable}}` placeholders
- **Language:** Inferred from file extension (.go, .ts, .py, etc.)

### Placeholder Variables

Templates have access to:

**Entity/Model Data:**
- `{{.Entities}}` - List of entities to generate code for
  - `{{.Name}}` - Entity name (e.g., "Task")
  - `{{.Fields}}` - List of fields
    - `{{.Name}}` - Field name (e.g., "title")
    - `{{.GoType}}` - Go type representation (e.g., "string", "int")

**Endpoint Data:**
- `{{.Endpoints}}` - List of REST endpoints
  - `{{.Name}}` - Handler name (e.g., "ListTasks")
  - `{{.Method}}` - HTTP method (e.g., "GET")
  - `{{.Path}}` - URL path (e.g., "/tasks")
  - `{{.Accepts}}` - Input type or empty
  - `{{.Returns}}` - Return type

**Template Functions:**
- `{{toLower .Name}}` - Convert to lowercase
- `{{toUpper .Name}}` - Convert to uppercase
- `{{fieldName .Name}}` - Convert field name to idiomatic style (handles "id" → "ID")
- `{{fieldTypeToSQL .GoType}}` - Convert Go type to SQL type

### Example Pattern: models.go

```go
package main

import "time"

{{range .Entities}}
type {{.Name}} struct {
{{range .Fields}}	{{fieldName .Name}} {{.GoType}} `json:"{{toLower .Name}}"`
{{end}}	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (t *{{.Name}}) Validate() error {
	return Validate{{.Name}}(*t)
}
{{end}}
```

When rendered with entities `[{Name: "Task", Fields: [...]}]`, generates:

```go
package main

import "time"

type Task struct {
	Id    string    `json:"id"`
	Title string    `json:"title"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (t *Task) Validate() error {
	return ValidateTask(*t)
}
```

## Adding a New Language

### Step 1: Create Language Directory

```bash
mkdir -p patterns/{language}
```

For example, for Python:
```bash
mkdir -p patterns/python
```

### Step 2: Extract Patterns from Your Code

Choose real, production code from your team as the basis for patterns:

1. **models.{ext}** - Data model/entity definitions
2. **handlers.{ext}** - REST endpoint handlers
3. **schema.sql** - Database schema (SQL, same for all languages)
4. **validators.{ext}** - Input validation logic
5. **errors.{ext}** - Error handling

### Step 3: Templatize Your Code

Replace specific values with template variables:

**Before (your actual code):**
```go
func handleGetTask(w http.ResponseWriter, r *http.Request) {
    log.Printf("GET /tasks/{id}")
    // ...
}
```

**After (template):**
```go
{{range .Endpoints}}
func handle{{.Name}}(w http.ResponseWriter, r *http.Request) {
    log.Printf("{{.Method}} {{.Path}}")
    // ...
}
{{end}}
```

### Step 4: Upload to Pattern Directory

```bash
cp my_models.py patterns/python/models.py
cp my_handlers.py patterns/python/handlers.py
cp schema.sql patterns/python/schema.sql
cp my_validators.py patterns/python/validators.py
cp my_errors.py patterns/python/errors.py
```

### Step 5: Update Request

When making code generation requests, specify the language:

```go
req := &Request{
    Language: "python",      // NEW: tells system which patterns to use
    Architecture: "rest_api", // NEW: determines pattern set
    Entities: [...],
    Endpoints: [...],
}
```

## Best Practices

### 1. Start with Real Code

Don't write patterns from scratch. Extract from your team's actual, working code. This ensures:
- Patterns match your team's real style
- They've already been tested
- They reflect your conventions and libraries

### 2. Keep Patterns Focused

Each pattern file should represent **one concept**:
- `models.go` = only entity/model definitions
- `handlers.go` = only REST handlers, not models
- `schema.sql` = only database schema, not application code

### 3. Use Template Functions Wisely

- Use `toLower` for database column names
- Use `fieldName` for proper Go identifier naming (handles "id" → "ID")
- Use `fieldTypeToSQL` for type conversions
- Keep template logic simple - complex logic belongs in your code

### 4. Document Special Conventions

If your patterns rely on specific conventions, note them:

```go
// patterns/go/handlers.go
// Convention: Handler names follow pattern "handle{EntityName}{Action}"
// e.g., handleTaskCreate, handleTaskUpdate

{{range .Endpoints}}
func handle{{.Name}}(w http.ResponseWriter, r *http.Request) {
    // ...
}
{{end}}
```

### 5. Include All Dependencies

Make sure patterns include all imports, setup code, and dependencies your generated code needs.

## Language Coverage

Currently supported:

| Language | Models | Handlers | Schema | Validators | Errors |
|----------|--------|----------|--------|-----------|--------|
| Go       | ✅     | ✅       | ✅     | ✅        | ✅     |
| TypeScript | ✅   | ✅       | ✅     | ✅        | 🔄     |
| Python   | 🔄     | 🔄       | ✅     | 🔄        | 🔄     |
| Rust     | 🔄     | 🔄       | ✅     | 🔄        | 🔄     |
| Java     | 🔄     | 🔄       | ✅     | 🔄        | 🔄     |

✅ = Implemented
🔄 = Ready for contribution

## Contributing New Language Patterns

### To Add Python Support:

1. Create `patterns/python/` directory
2. Extract Python versions of:
   - `models.py` - Dataclass or SQLAlchemy models
   - `handlers.py` - Flask/FastAPI route handlers
   - `validators.py` - Pydantic validators
   - `errors.py` - Custom exception classes
3. Submit patterns to the repository
4. Update this README with status

### File Naming Convention

Always use lowercase names matching the pattern:
- `models.{ext}` for data models
- `handlers.{ext}` for HTTP handlers
- `schema.sql` for database schema (always SQL, independent of language)
- `validators.{ext}` for validation logic
- `errors.{ext}` for error handling

## How the System Uses Patterns

1. **User provides Request** with Language="python", Architecture="rest_api"
2. **System loads patterns** from `patterns/python/`
3. **System renders each pattern** with your entities and endpoints:
   - Inserts template variables (entity names, field types, etc.)
   - Preserves your exact code style and conventions
4. **System generates** language-specific code files
5. **Your team reviews** - code matches your style perfectly

## Troubleshooting

### "Pattern not found for language"

The pattern file doesn't exist. Check:
- File is in `patterns/{language}/` directory
- Filename matches pattern name (e.g., `models.go` not `model.go`)
- File extension matches language (.go, .ts, .py, etc.)

### Generated code has wrong type names

Check your template variable usage:
- Use `{{.Name}}` for entity/field names
- Use `{{fieldName .Name}}` for Go identifiers (handles "id" → "ID")
- Use `{{toLower .Name}}` for database objects

### Import statements are missing

Make sure your pattern file includes all necessary imports. The system only generates what's in the template - it doesn't add imports automatically.

## Future Enhancements

- [ ] Pattern versioning (patterns/{language}/{pattern}/{version}/)
- [ ] Pattern composition (chains of dependent patterns)
- [ ] Custom template functions per language
- [ ] Automatic pattern validation
- [ ] Pattern performance metrics (efficiency, readability scores)

Hubris.