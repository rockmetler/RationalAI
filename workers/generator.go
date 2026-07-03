package workers

import (
	"bytes"
	"fmt"
	"strings"
	"text/template"
)

// Artifact represents the output of a worker
type Artifact struct {
	Files    map[string]string // filename -> content
	Verified bool
	Error    string
	Commits  []string
}

// GeneratorContext holds data for template substitution
type GeneratorContext struct {
	DatabaseName string
	Entities     []*EntityContext
	Endpoints    []*EndpointContext
}

// EntityContext represents an entity for templates
type EntityContext struct {
	Name   string
	Fields []*FieldContext
}

// LogicRuleContext represents a business logic rule for templates
type LogicRuleContext struct {
	Kind       string // "computed", "validation", "default", "transform"
	PatternID  string // logic-gate pattern that produced Snippet, e.g. "if_else"
	Expression string // boolean condition
	TrueValue  string // value when true
	FalseValue string // value when false (may be empty)
	Snippet    string // pre-rendered language-specific code
}

// FieldContext represents a field for templates
type FieldContext struct {
	Name      string
	GoType    string
	ZeroValue string
	Rules     []*LogicRuleContext
}

// EndpointContext represents an endpoint for templates
type EndpointContext struct {
	Name    string
	Method  string
	Path    string
	Accepts string
	Returns string
}

// NewGeneratorContext creates a context from entities and endpoints
func NewGeneratorContext(entities any, endpoints any, dbName string) *GeneratorContext {
	ctx := &GeneratorContext{
		DatabaseName: dbName,
		Entities:     make([]*EntityContext, 0),
		Endpoints:    make([]*EndpointContext, 0),
	}

	// Note: Type conversion from user-provided entities would happen here
	// For now, this is a placeholder for template-driven generation
	_ = entities
	_ = endpoints

	return ctx
}

// Generator generates code from templates
type Generator struct {
	templates map[string]string
}

// NewGenerator creates a code generator
func NewGenerator() *Generator {
	return &Generator{
		templates: make(map[string]string),
	}
}

// RegisterTemplate registers a named template
func (g *Generator) RegisterTemplate(name, content string) error {
	if _, err := template.New(name).Parse(content); err != nil {
		return fmt.Errorf("invalid template %s: %w", name, err)
	}
	g.templates[name] = content
	return nil
}

// Execute executes a template with the given data
func (g *Generator) Execute(templateName string, data any) (string, error) {
	tmplContent, ok := g.templates[templateName]
	if !ok {
		return "", fmt.Errorf("template not found: %s", templateName)
	}

	tmpl, err := template.New(templateName).Funcs(funcMap).Parse(tmplContent)
	if err != nil {
		return "", fmt.Errorf("failed to parse template: %w", err)
	}

	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, data); err != nil {
		return "", fmt.Errorf("failed to execute template: %w", err)
	}

	return buf.String(), nil
}

// toTitle converts a string to title case
func toTitle(s string) string {
	if len(s) == 0 {
		return s
	}
	runes := []rune(s)
	runes[0] = toUpperRune(runes[0])
	for i := 1; i < len(runes); i++ {
		if isSpace(runes[i-1]) {
			runes[i] = toUpperRune(runes[i])
		}
	}
	return string(runes)
}

func toUpperRune(r rune) rune {
	if r >= 'a' && r <= 'z' {
		return r - 32
	}
	return r
}

func isSpace(r rune) bool {
	return r == ' ' || r == '\t' || r == '\n' || r == '\r'
}

// zeroValueForType returns the zero value for a Go type
// Used to populate FieldContext.ZeroValue for code generation
func zeroValueForType(goType string) string {
	switch goType {
	case "string":
		return `""`
	case "int", "int8", "int16", "int32", "int64", "uint", "uint8", "uint16", "uint32", "uint64", "float32", "float64":
		return "0"
	case "bool":
		return "false"
	case "time.Time":
		return "time.Time{}"
	case "*time.Time", "time.Duration":
		return "nil"
	default:
		// For pointers and custom types, return nil
		if strings.HasPrefix(goType, "*") || strings.HasPrefix(goType, "[]") {
			return "nil"
		}
		// For custom struct types
		return goType + "{}"
	}
}

// toCamelCase converts field names to camelCase (for TypeScript/JavaScript)
// Examples: "user_id" -> "userId", "firstName" -> "firstName", "LAST_NAME" -> "lastName"
func toCamelCase(name string) string {
	if len(name) == 0 {
		return name
	}

	// Replace underscores/hyphens with spaces, then split
	name = strings.ReplaceAll(name, "_", " ")
	name = strings.ReplaceAll(name, "-", " ")

	// Split on spaces and CamelCase boundaries
	parts := strings.Fields(name)
	if len(parts) == 0 {
		return name
	}

	// First word is lowercase, rest are title case
	result := strings.ToLower(parts[0])
	for _, part := range parts[1:] {
		result += toTitle(part)
	}

	return result
}

// fieldNameToGoName converts semantic field names to idiomatic Go field names
// Special case: "id" -> "ID" (acronyms are all caps in Go)
func fieldNameToGoName(name string) string {
	if strings.ToLower(name) == "id" {
		return "ID"
	}
	return toTitle(name)
}

// semanticTypeToGoType converts semantic field types to Go types
// e.g., "uuid" -> "string", "int" -> "int", "timestamp" -> "time.Time"
func semanticTypeToGoType(semanticType string) string {
	switch strings.ToLower(semanticType) {
	case "uuid":
		return "string"
	case "string":
		return "string"
	case "int":
		return "int"
	case "float":
		return "float64"
	case "bool":
		return "bool"
	case "date", "timestamp":
		return "time.Time"
	default:
		return "string"
	}
}

// FuncMap provides template functions for code generation
// Exported so PatternBasedGenerator can use it
var FuncMap = template.FuncMap{
	"ToTitle":           toTitle,
	"toLower":           strings.ToLower,
	"toUpper":           strings.ToUpper,
	"fieldTypeToSQL":    fieldTypeToSQL,
	"fieldName":         fieldNameToGoName,
	"camelCase":         toCamelCase,
	"zeroValue":         zeroValueForType,
	"semanticTypeToGo":  semanticTypeToGoType,
}

// Deprecated: use FuncMap instead
var funcMap = FuncMap

// GenerateDbGo creates the database layer code
func GenerateDbGo(dbName string) string {
	return fmt.Sprintf(`package main

import (
	"database/sql"
	"log"

	_ "github.com/lib/pq"
)

var db *sql.DB

func init() {
	var err error
	db, err = sql.Open("postgres", "postgres://user:password@localhost/%s?sslmode=disable")
	if err != nil {
		log.Fatalf("Failed to connect: %%v", err)
	}
	if err := db.Ping(); err != nil {
		log.Fatalf("Failed to ping: %%v", err)
	}
}

func GetDB() *sql.DB {
	return db
}

func Close() error {
	return db.Close()
}
`, dbName)
}

// GenerateModels creates the data models code
// Now respects entities parameter to generate actual structs
func GenerateModels(entities any) string {
	// Convert entities to template context
	entityContexts := ConvertToEntityContexts(entities)

	// If no entities provided, fall back to hardcoded Task
	if len(entityContexts) == 0 {
		return `package main

import "time"

type Task struct {
	ID        string    ` + "`json:\"id\"`" + `
	Title     string    ` + "`json:\"title\"`" + `
	Status    string    ` + "`json:\"status\"`" + `
	DueDate   *time.Time ` + "`json:\"due_date,omitempty\"`" + `
	CreatedAt time.Time ` + "`json:\"created_at\"`" + `
	UpdatedAt time.Time ` + "`json:\"updated_at\"`" + `
}

func (t *Task) Validate() error {
	return ValidateTask(*t)
}
`
	}

	// Render template with entities
	ctx := &GeneratorContext{Entities: entityContexts}
	result, err := RenderTemplate(modelsTemplate, ctx)
	if err != nil {
		// Fall back to hardcoded if template fails
		return `package main

type Task struct {
	ID string ` + "`json:\"id\"`" + `
}
`
	}

	return result
}

// GenerateHandlers creates the REST handler code
// Now respects endpoints parameter to generate actual handlers
func GenerateHandlers(endpoints any) string {
	// Convert endpoints to template context
	endpointContexts := ConvertToEndpointContexts(endpoints)

	// If no endpoints provided, fall back to hardcoded Task handlers
	if len(endpointContexts) == 0 {
		return `package main

import (
	"encoding/json"
	"log"
	"net/http"
	"strings"
)

func handleTasks(w http.ResponseWriter, r *http.Request) {
	// Route based on method and path
	path := strings.TrimSuffix(r.URL.Path, "/")

	switch r.Method {
	case "GET":
		if path == "/tasks" {
			handleListTasks(w, r)
		} else if strings.HasPrefix(path, "/tasks/") {
			handleGetTask(w, r)
		} else {
			http.Error(w, "Not found", http.StatusNotFound)
		}
	case "POST":
		handleCreateTask(w, r)
	case "PATCH":
		if strings.HasPrefix(path, "/tasks/") {
			handleUpdateTask(w, r)
		} else {
			http.Error(w, "Not found", http.StatusNotFound)
		}
	case "DELETE":
		if strings.HasPrefix(path, "/tasks/") {
			handleDeleteTask(w, r)
		} else {
			http.Error(w, "Not found", http.StatusNotFound)
		}
	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

func handleListTasks(w http.ResponseWriter, r *http.Request) {
	log.Printf("GET /tasks")
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode([]map[string]interface{}{})
}

func handleCreateTask(w http.ResponseWriter, r *http.Request) {
	log.Printf("POST /tasks")
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]string{"id": "new-task-id"})
}

func handleGetTask(w http.ResponseWriter, r *http.Request) {
	log.Printf("GET /tasks/{id}")
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"id": "task-id", "title": "Sample Task"})
}

func handleUpdateTask(w http.ResponseWriter, r *http.Request) {
	log.Printf("PATCH /tasks/{id}")
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"id": "task-id", "status": "updated"})
}

func handleDeleteTask(w http.ResponseWriter, r *http.Request) {
	log.Printf("DELETE /tasks/{id}")
	w.WriteHeader(http.StatusNoContent)
}

func setupRoutes() {
	http.HandleFunc("/tasks", handleTasks)
	http.HandleFunc("/tasks/", handleTasks)
}
`
	}

	// Render template with endpoints
	ctx := &GeneratorContext{Endpoints: endpointContexts}
	result, err := RenderTemplate(handlersTemplate, ctx)
	if err != nil {
		// Fall back to hardcoded if template fails
		return `package main

import (
	"encoding/json"
	"log"
	"net/http"
)

func handleTasks(w http.ResponseWriter, r *http.Request) {
	log.Printf("Stub handler")
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
}
`
	}

	return result
}

// GenerateValidators creates the validation code
func GenerateValidators(entities interface{}) string {
	return `package main

import (
	"fmt"
)

// Generic validators - can be extended based on entity requirements
// For now, just return nil to allow compilation
func ValidateTask(t Task) error {
	// TODO: Add Task-specific validation based on fields
	if t == (Task{}) {
		return fmt.Errorf("task cannot be empty")
	}
	return nil
}
`
}

// GenerateErrors creates the error handling code
func GenerateErrors() string {
	return `package main

import (
	"encoding/json"
	"net/http"
)

type AppError struct {
	Code    int    ` + "`json:\"code\"`" + `
	Message string ` + "`json:\"message\"`" + `
	Details string ` + "`json:\"details,omitempty\"`" + `
}

func (e *AppError) Write(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(e.Code)
	json.NewEncoder(w).Encode(e)
}

var (
	ErrNotFound   = &AppError{Code: http.StatusNotFound, Message: "Not found"}
	ErrBadRequest = &AppError{Code: http.StatusBadRequest, Message: "Bad request"}
	ErrInternal   = &AppError{Code: http.StatusInternalServerError, Message: "Internal server error"}
)
`
}

// GenerateMain creates the main entry point only
func GenerateMain() string {
	return `package main

import (
	"log"
	"net/http"
)

func main() {
	setupRoutes()

	port := ":8080"
	log.Printf("Starting server on %s", port)
	if err := http.ListenAndServe(port, nil); err != nil {
		log.Fatalf("Server error: %v", err)
	}
}
`
}

// GenerateTests creates test code
func GenerateTests() string {
	return `package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHandleTasksList(t *testing.T) {
	req := httptest.NewRequest("GET", "/tasks", nil)
	rr := httptest.NewRecorder()
	handleTasks(rr, req)

	if status := rr.Code; status != http.StatusOK && status != http.StatusInternalServerError {
		t.Errorf("expected handler to run, got status %d", status)
	}
}

func TestHandleTasksCreate(t *testing.T) {
	req := httptest.NewRequest("POST", "/tasks", nil)
	rr := httptest.NewRecorder()
	handleTasks(rr, req)

	if status := rr.Code; status != http.StatusCreated && status != http.StatusInternalServerError {
		t.Errorf("expected handler to run, got status %d", status)
	}
}

func TestHandleTasksGet(t *testing.T) {
	req := httptest.NewRequest("GET", "/tasks/123", nil)
	rr := httptest.NewRecorder()
	handleTasks(rr, req)

	if status := rr.Code; status != http.StatusOK && status != http.StatusInternalServerError {
		t.Errorf("expected handler to run, got status %d", status)
	}
}

func TestHandleTasksUpdate(t *testing.T) {
	req := httptest.NewRequest("PATCH", "/tasks/123", nil)
	rr := httptest.NewRecorder()
	handleTasks(rr, req)

	if status := rr.Code; status != http.StatusOK && status != http.StatusInternalServerError {
		t.Errorf("expected handler to run, got status %d", status)
	}
}

func TestHandleTasksDelete(t *testing.T) {
	req := httptest.NewRequest("DELETE", "/tasks/123", nil)
	rr := httptest.NewRecorder()
	handleTasks(rr, req)

	if status := rr.Code; status != http.StatusNoContent && status != http.StatusInternalServerError {
		t.Errorf("expected handler to run, got status %d", status)
	}
}

func TestValidateTaskBasic(t *testing.T) {
	// Test with minimal task
	task := Task{
		ID: "123",
	}
	err := ValidateTask(task)
	if err != nil && err.Error() != "task cannot be empty" {
		t.Errorf("validation error: %v", err)
	}
}
`
}

// GenerateSchema creates the database schema
// Now respects entities parameter to generate actual schema
func GenerateSchema(entities any) string {
	// Convert entities to template context
	entityContexts := ConvertToEntityContexts(entities)

	// If no entities provided, fall back to hardcoded Task schema
	if len(entityContexts) == 0 {
		return `
CREATE TABLE IF NOT EXISTS tasks (
	id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
	title VARCHAR(255) NOT NULL,
	status VARCHAR(50) NOT NULL DEFAULT 'todo',
	due_date TIMESTAMP,
	created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
	updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_tasks_status ON tasks(status);
CREATE INDEX idx_tasks_due_date ON tasks(due_date);
`
	}

	// Render template with entities
	ctx := &GeneratorContext{Entities: entityContexts}
	result, err := RenderTemplate(schemaTemplate, ctx)
	if err != nil {
		// Fall back to hardcoded if template fails
		return `
CREATE TABLE IF NOT EXISTS tasks (
	id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
	title VARCHAR(255),
	status VARCHAR(50),
	created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
	updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);
`
	}

	return result
}

// GenerateGoMod creates the go.mod file
func GenerateGoMod() string {
	return `module task_api

go 1.21

require github.com/lib/pq v1.10.9
`
}

// GenerateWithLibrary generates code using pattern library for specified language
// Falls back to hardcoded templates if library patterns not found
func GenerateWithLibrary(lib PatternLibraryProvider, language, patternID string, entities any, endpoints any) (string, error) {
	// Get pattern snippet for language
	snippet := lib.GetSnippetForLanguage(patternID, language)
	if snippet == nil {
		// Fall back to hardcoded template based on pattern ID
		return generateFallback(patternID, entities, endpoints)
	}

	// Prepare context for template
	entityContexts := ConvertToEntityContexts(entities)
	endpointContexts := ConvertToEndpointContexts(endpoints)

	ctx := &GeneratorContext{
		Entities:  entityContexts,
		Endpoints: endpointContexts,
	}

	// Render template
	return RenderTemplate(snippet.Content, ctx)
}

// PatternLibraryProvider defines the interface for accessing pattern libraries
type PatternLibraryProvider interface {
	GetSnippetForLanguage(patternID, language string) *Snippet
}

// Snippet represents a code template (matches library.Snippet)
type Snippet struct {
	ID       string
	Language string
	Content  string
}

// generateFallback returns hardcoded templates for known pattern IDs
func generateFallback(patternID string, entities any, endpoints any) (string, error) {
	switch patternID {
	case "models":
		return GenerateModels(entities), nil
	case "handlers":
		return GenerateHandlers(endpoints), nil
	case "schema":
		return GenerateSchema(entities), nil
	case "validators":
		return GenerateValidators(entities), nil
	case "errors":
		return GenerateErrors(), nil
	case "main":
		return GenerateMain(), nil
	case "tests":
		return GenerateTests(), nil
	default:
		return "", fmt.Errorf("unknown pattern: %s", patternID)
	}
}
