package library

// Architecture represents a system architecture composition
type Architecture struct {
	ID          string
	Name        string
	Description string
	Verb        string   // e.g., "CRUD", "WORKER", "EVENT_DRIVEN" - architectural intent
	Patterns    []string // pattern IDs in dependency order
}

// Pattern represents a reusable code pattern with required snippets
type Pattern struct {
	ID           string
	Name         string
	Description  string
	Snippets     []string // snippet IDs
	Dependencies []string // pattern IDs that must execute first
	Metrics      PatternMetrics
}

// PatternMetrics describes how a pattern scores on efficiency, readability, and complexity
type PatternMetrics struct {
	Efficiency          float64 // 0-1, higher is faster/more efficient
	Readability         float64 // 0-1, higher is more readable
	CognitiveComplexity float64 // 0-1, lower is simpler (inverted for scoring)
}

// Snippet is a code template with substitution placeholders
type Snippet struct {
	ID       string
	Language string
	Content  string // Go code with {{.Field}} placeholders
}

// Library holds all available architectures, patterns, and snippets
// It implements the LibraryProvider interface from engine package
type Library struct {
	architectures map[string]*Architecture
	patterns      map[string]*Pattern
	snippets      map[string]*Snippet
}

// Verify Library implements the interface (compile-time check)
var _ interface {
	GetArchitecture(id string) interface{}
	GetPattern(id string) interface{}
} = (*Library)(nil)

// New creates and initializes the library with built-in definitions
func New() *Library {
	lib := &Library{
		architectures: make(map[string]*Architecture),
		patterns:      make(map[string]*Pattern),
		snippets:      make(map[string]*Snippet),
	}
	lib.registerPatterns()
	lib.registerSnippets()
	lib.registerArchitectures()
	return lib
}

// NewWithDiskPatterns creates and initializes the library, loading patterns from disk
// Falls back to built-in patterns if disk load fails
func NewWithDiskPatterns(patternsDir string) *Library {
	lib := New()
	// Try to load patterns from disk (non-blocking - uses built-in if fails)
	_ = lib.LoadFromDisk(patternsDir)
	return lib
}

// GetArchitecture returns an architecture by ID as a map
func (l *Library) GetArchitecture(id string) interface{} {
	arch := l.architectures[id]
	if arch == nil {
		return nil
	}
	return map[string]interface{}{
		"ID":       arch.ID,
		"Patterns": arch.Patterns,
	}
}

// GetPattern returns a pattern by ID as a map
func (l *Library) GetPattern(id string) interface{} {
	pattern := l.patterns[id]
	if pattern == nil {
		return nil
	}
	return map[string]interface{}{
		"ID": pattern.ID,
		"Metrics": map[string]interface{}{
			"Efficiency":  pattern.Metrics.Efficiency,
			"Readability": pattern.Metrics.Readability,
		},
		"Dependencies": pattern.Dependencies,
	}
}

// GetSnippet returns a snippet by ID
func (l *Library) GetSnippet(id string) *Snippet {
	return l.snippets[id]
}

// GetSnippets returns multiple snippets by ID
func (l *Library) GetSnippets(ids []string) []*Snippet {
	result := make([]*Snippet, 0, len(ids))
	for _, id := range ids {
		if s := l.GetSnippet(id); s != nil {
			result = append(result, s)
		}
	}
	return result
}

// GetAllSnippets returns all snippets in the library
func (l *Library) GetAllSnippets() map[string]*Snippet {
	return l.snippets
}

// ListArchitectures returns all architectures in the library
func (l *Library) ListArchitectures() []*Architecture {
	result := make([]*Architecture, 0, len(l.architectures))
	for _, arch := range l.architectures {
		result = append(result, arch)
	}
	return result
}

// registerPatterns defines all available patterns
func (l *Library) registerPatterns() {
	l.patterns["postgres_schema"] = &Pattern{
		ID:           "postgres_schema",
		Name:         "PostgreSQL Schema",
		Description:  "Database connection pool and schema setup",
		Snippets:     []string{"db_connection", "db_models"},
		Dependencies: []string{},
		Metrics: PatternMetrics{
			Efficiency:          0.9,
			Readability:         0.8,
			CognitiveComplexity: 0.2, // Low: just setup
		},
	}

	l.patterns["rest_handlers"] = &Pattern{
		ID:           "rest_handlers",
		Name:         "REST Handlers",
		Description:  "HTTP handlers for REST endpoints",
		Snippets:     []string{"rest_handler", "rest_router", "rest_main"},
		Dependencies: []string{"postgres_schema", "validation", "error_handling"},
		Metrics: PatternMetrics{
			Efficiency:          0.85,
			Readability:         0.85,
			CognitiveComplexity: 0.5, // Medium: routing, error handling
		},
	}

	l.patterns["validation"] = &Pattern{
		ID:           "validation",
		Name:         "Input Validation",
		Description:  "Request input validation and sanitization",
		Snippets:     []string{"validators"},
		Dependencies: []string{},
		Metrics: PatternMetrics{
			Efficiency:          0.8,
			Readability:         0.9,
			CognitiveComplexity: 0.4, // Medium-low: conditionals for validation
		},
	}

	l.patterns["error_handling"] = &Pattern{
		ID:           "error_handling",
		Name:         "Error Handling",
		Description:  "Centralized error types and handling",
		Snippets:     []string{"errors"},
		Dependencies: []string{},
		Metrics: PatternMetrics{
			Efficiency:          0.95,
			Readability:         0.85,
			CognitiveComplexity: 0.3, // Low-medium: type definitions
		},
	}
}

// registerSnippets defines all code templates
func (l *Library) registerSnippets() {
	l.snippets["db_connection"] = &Snippet{
		ID:       "db_connection",
		Language: "go",
		Content: `package main

import (
	"database/sql"
	"fmt"
	"log"

	_ "github.com/lib/pq"
)

var db *sql.DB

func init() {
	var err error
	db, err = sql.Open("postgres", "postgres://user:password@localhost/{{.DatabaseName}}?sslmode=disable")
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	if err := db.Ping(); err != nil {
		log.Fatalf("Failed to ping database: %v", err)
	}
}

func GetDB() *sql.DB {
	return db
}

func Close() error {
	return db.Close()
}
`,
	}

	l.snippets["db_models"] = &Snippet{
		ID:       "db_models",
		Language: "go",
		Content: `package main

{{range .Entities}}
type {{.Name}} struct {
{{range .Fields}}	{{.Name | ToTitle}} {{.GoType}} ` + "`json:\"{{.Name}}\"`" + `
{{end}}}

{{end}}
`,
	}

	l.snippets["rest_handler"] = &Snippet{
		ID:       "rest_handler",
		Language: "go",
		Content: `package main

import (
	"encoding/json"
	"net/http"
	"log"
)

{{range .Endpoints}}
func handle{{.Name}}(w http.ResponseWriter, r *http.Request) {
	if r.Method != "{{.Method}}" {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	log.Printf("%s %s", r.Method, r.URL.Path)
	w.Header().Set("Content-Type", "application/json")

	// TODO: implement {{.Method}} {{.Path}}
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
}

{{end}}
`,
	}

	l.snippets["rest_router"] = &Snippet{
		ID:       "rest_router",
		Language: "go",
		Content: `package main

import (
	"net/http"
)

func setupRoutes() {
{{range .Endpoints}}	http.HandleFunc("{{.Path}}", handle{{.Name}})
{{end}}}
`,
	}

	l.snippets["rest_main"] = &Snippet{
		ID:       "rest_main",
		Language: "go",
		Content: `package main

import (
	"fmt"
	"log"
	"net/http"
)

func main() {
	setupRoutes()

	port := ":8080"
	log.Printf("Starting server on %s", port)
	if err := http.ListenAndServe(port, nil); err != nil {
		log.Fatalf("Server failed: %v", err)
	}
}
`,
	}

	l.snippets["validators"] = &Snippet{
		ID:       "validators",
		Language: "go",
		Content: `package main

import (
	"fmt"
	"strings"
)

{{range .Entities}}
func Validate{{.Name}}(e {{.Name}}) error {
{{range .Fields}}	if err := validate{{.Name}}(e.{{.Name | ToTitle}}); err != nil {
		return fmt.Errorf("{{.Name}}: %w", err)
	}
{{end}}	return nil
}

{{range .Fields}}func validate{{.Name}}(v {{.GoType}}) error {
	if v == {{.ZeroValue}} {
		return fmt.Errorf("{{.Name}} required")
	}
	return nil
}

{{end}}{{end}}
`,
	}

	l.snippets["errors"] = &Snippet{
		ID:       "errors",
		Language: "go",
		Content: `package main

import (
	"encoding/json"
	"fmt"
	"net/http"
)

type AppError struct {
	Code    int    ` + "`json:\"code\"`" + `
	Message string ` + "`json:\"message\"`" + `
	Details string ` + "`json:\"details,omitempty\"`" + `
}

func (e *AppError) Error() string {
	return e.Message
}

func (e *AppError) WriteResponse(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(e.Code)
	json.NewEncoder(w).Encode(e)
}

var (
	ErrNotFound     = &AppError{Code: http.StatusNotFound, Message: "Not found"}
	ErrBadRequest   = &AppError{Code: http.StatusBadRequest, Message: "Bad request"}
	ErrInternal     = &AppError{Code: http.StatusInternalServerError, Message: "Internal server error"}
	ErrUnauthorized = &AppError{Code: http.StatusUnauthorized, Message: "Unauthorized"}
)
`,
	}
}

// registerArchitectures defines available architectures
func (l *Library) registerArchitectures() {
	l.architectures["rest_simple"] = &Architecture{
		ID:          "rest_simple",
		Name:        "Simple REST API",
		Description: "Stateless REST API backed by PostgreSQL with validation",
		Verb:        "CRUD",
		Patterns:    []string{"postgres_schema", "validation", "error_handling", "rest_handlers"},
	}
}
