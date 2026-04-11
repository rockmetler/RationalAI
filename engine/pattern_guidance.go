package engine

import (
	"fmt"
	"strings"

	"codegen/library"
)

// PatternValidator checks pattern availability and provides guidance
type PatternValidator struct {
	lib      *library.Library
	language string
}

// NewPatternValidator creates a validator for a language
func NewPatternValidator(lib *library.Library, language string) *PatternValidator {
	return &PatternValidator{
		lib:      lib,
		language: language,
	}
}

// RequiredPatterns lists all patterns needed for code generation
var RequiredPatterns = []string{
	"handlers",
	"models",
	"schema",
	"validators",
	"main",
	"errors",
	"tests",
	"config",
}

// CheckAvailability checks which patterns are available for the language
func (pv *PatternValidator) CheckAvailability() (available, missing []string) {
	for _, pattern := range RequiredPatterns {
		if snippet := pv.lib.GetSnippetForLanguage(pattern, pv.language); snippet != nil {
			available = append(available, pattern)
		} else {
			missing = append(missing, pattern)
		}
	}
	return
}

// GenerateGuidance creates helpful error message with next steps
func (pv *PatternValidator) GenerateGuidance() string {
	available, missing := pv.CheckAvailability()

	if len(missing) == 0 {
		return "" // All patterns available, no guidance needed
	}

	guidance := &strings.Builder{}
	guidance.WriteString(fmt.Sprintf("\n=== Code Generation Guidance for %s ===\n\n", pv.language))
	guidance.WriteString(fmt.Sprintf("✓ Available patterns: %s\n", strings.Join(available, ", ")))
	guidance.WriteString(fmt.Sprintf("✗ Missing patterns:  %s\n\n", strings.Join(missing, ", ")))

	guidance.WriteString(fmt.Sprintf("To support %s code generation, create these pattern files:\n\n", pv.language))

	// Generate file creation instructions
	for _, pattern := range missing {
		guidance.WriteString(pv.getPatternTemplate(pattern))
		guidance.WriteString("\n")
	}

	guidance.WriteString(fmt.Sprintf("\nDirectory structure:\n"))
	guidance.WriteString(fmt.Sprintf("patterns/%s/\n", pv.language))
	for _, pattern := range RequiredPatterns {
		ext := pv.getExtensionForPattern(pattern)
		guidance.WriteString(fmt.Sprintf("├── %s%s\n", pattern, ext))
	}

	guidance.WriteString(fmt.Sprintf("\nOnce patterns are created, RationalAI will automatically generate %s code.\n", pv.language))

	return guidance.String()
}

// getPatternTemplate returns a template with instructions for creating a pattern file
func (pv *PatternValidator) getPatternTemplate(pattern string) string {
	switch pattern {
	case "handlers":
		return fmt.Sprintf(`# Create: patterns/%s/handlers%s

This pattern should generate REST endpoint handler functions.
Template variables available:
  - {{.Endpoints}} - list of endpoint definitions with Name, Method, Path, Accepts, Returns

Example structure:
  {{range .Endpoints}}
  func handle{{.Name}}(w http.ResponseWriter, r *http.Request) {
    // Implement {{.Method}} {{.Path}}
  }
  {{end}}
`, pv.language, pv.getExtensionForPattern(pattern))

	case "models":
		return fmt.Sprintf(`# Create: patterns/%s/models%s

This pattern should generate data model definitions.
Template variables available:
  - {{.Entities}} - list of entities with Name, Fields (containing Name, GoType)

Example structure:
  {{range .Entities}}
  type {{.Name}} struct {
    {{range .Fields}}{{fieldName .Name}} {{.GoType}}{{end}}
  }
  {{end}}
`, pv.language, pv.getExtensionForPattern(pattern))

	case "schema":
		return fmt.Sprintf(`# Create: patterns/%s/schema.sql

This pattern should generate database schema (CREATE TABLE statements, indexes, etc).
Template variables available:
  - {{.Entities}} - list of entities with Name, Fields (containing Name, GoType)

Example structure:
  {{range .Entities}}
  CREATE TABLE {{toLower .Name}}s (
    {{range .Fields}}{{toLower .Name}} {{fieldTypeToSQL .GoType}},{{end}}
    created_at TIMESTAMP DEFAULT NOW()
  );
  {{end}}
`, pv.language)

	case "validators":
		return fmt.Sprintf(`# Create: patterns/%s/validators%s

This pattern should generate input validation functions.
Template variables available:
  - {{.Entities}} - list of entities with Name, Fields

Example structure:
  {{range .Entities}}
  func Validate{{.Name}}(t {{.Name}}) error {
    // Validation logic
    return nil
  }
  {{end}}
`, pv.language, pv.getExtensionForPattern(pattern))

	case "main":
		return fmt.Sprintf(`# Create: patterns/%s/main%s

This pattern should generate the main entry point / initialization code.

For Go: function main() {}
For TypeScript: module initialization
For Python: if __name__ == "__main__":
For C#: static void Main()
`, pv.language, pv.getExtensionForPattern(pattern))

	case "errors":
		return fmt.Sprintf(`# Create: patterns/%s/errors%s

This pattern should generate error handling code.

For Go: error types and handling functions
For TypeScript: custom error classes
For Python: exception classes
For C#: exception classes
`, pv.language, pv.getExtensionForPattern(pattern))

	case "tests":
		return fmt.Sprintf(`# Create: patterns/%s/tests%s

This pattern should generate test code.
Template variables available:
  - {{.Endpoints}} - list of endpoints to test

For Go: *_test.go files with test functions
For TypeScript: .test.ts or .spec.ts files
For Python: test_*.py files
For C#: *Tests.cs files
`, pv.language, pv.getExtensionForPattern(pattern))

	case "config":
		return fmt.Sprintf(`# Create: patterns/%s/config%s

This pattern should generate dependency/configuration files.

For Go: go.mod (module definition)
For TypeScript: package.json (npm dependencies)
For Python: requirements.txt (pip dependencies)
For C#: Project.csproj (project configuration)
`, pv.language, pv.getExtensionForPattern(pattern))

	default:
		return fmt.Sprintf("# Pattern: %s\n# Define %s pattern for %s\n", pattern, pattern, pv.language)
	}
}

// getExtensionForPattern returns the appropriate file extension for a pattern
func (pv *PatternValidator) getExtensionForPattern(pattern string) string {
	switch pv.language {
	case "go":
		switch pattern {
		case "schema":
			return ".sql"
		case "config":
			return ".mod"
		case "handlers", "models", "validators", "main", "errors", "tests":
			return ".go.tmpl"
		}
	case "typescript", "typescript-vanilla", "typescript-nextjs":
		switch pattern {
		case "schema":
			return ".sql"
		case "config":
			return ".json.tmpl"
		case "handlers", "models", "validators", "main", "errors", "tests":
			return ".ts.tmpl"
		}
	case "python":
		switch pattern {
		case "schema":
			return ".sql"
		case "config":
			return ".txt"
		case "handlers", "models", "validators", "main", "errors", "tests":
			return ".py.tmpl"
		}
	case "csharp", "c#":
		switch pattern {
		case "schema":
			return ".sql"
		case "config":
			return ".csproj"
		case "handlers", "models", "validators", "main", "errors", "tests":
			return ".cs.tmpl"
		}
	}
	return ".tmpl"
}
