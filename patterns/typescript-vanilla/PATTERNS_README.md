# RationalAI Pattern Libraries

Comprehensive pattern libraries for multiple languages and frameworks.

## Available Branches

### TypeScript
- **`feature/typescript-vanilla`** - Vanilla TypeScript with Express.js
  - Hello World webpage
  - REST API with Express
  - Portal application

- **`feature/typescript-nextjs`** - Next.js 14+
  - Hello World Next.js page
  - REST API using Next.js route handlers
  - Full-stack portal

### Go
- **`feature/go`** - Go 1.21+
  - Hello World HTTP server
  - Complete REST API with net/http
  - Production-ready patterns

### C#
- **`feature/csharp`** - .NET 8.0+
  - Console hello world
  - ASP.NET Core REST API
  - Minimal APIs

## Using the Patterns

### Quick Start

```bash
# Clone specific branch
git clone --branch feature/typescript-vanilla <repo>

# Copy patterns to your RationalAI instance
cp patterns/typescript-vanilla/* your-rationalai/patterns/

# Use patterns for code generation
```

### Pattern Structure

Each pattern library follows this structure:

```
patterns/
├── {language}-{framework}/
│   ├── hello-world/
│   │   ├── main.{ext}.tmpl
│   │   ├── package.json.tmpl
│   │   └── config files
│   ├── rest-api/
│   │   ├── server.{ext}.tmpl
│   │   └── dependencies
│   └── portal/
│       └── full-stack patterns
```

## Pattern Features

### Hello World
- Minimal example
- No external dependencies
- Shows language basics
- Template variables for customization

### REST API
- CRUD endpoints (GET, POST, PATCH, DELETE)
- JSON serialization
- Error handling
- Production patterns

### Portal (TypeScript only)
- Full-stack example
- Frontend + Backend integration
- Database schema patterns
- Authentication example

## Template Variables

Common variables in templates:

```
{{.Title}}           - Project title
{{.Description}}    - Project description
{{.EntityName}}     - Singular entity name
{{.EntityPlural}}   - Plural entity name
{{.ProjectName}}    - Project name (kebab-case)
{{.Fields}}         - Entity fields
{{.Name}}           - Field name
{{.Type}}           - Field type
```

## Contributing

To add patterns:

1. Create a new branch: `feature/{language}-{framework}`
2. Add patterns to `patterns/{language}-{framework}/`
3. Test with RationalAI code generation
4. Document in this README

## License

Same as RationalAI
