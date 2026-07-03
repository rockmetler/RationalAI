package workers

import (
	"bytes"
	"fmt"
	"reflect"
	"strings"
	"text/template"

	"codegen/library"
)

// Helper functions for type conversion

// ConvertToEntityContexts converts entities to template contexts
// Uses reflection to handle any type that has Name and Fields
func ConvertToEntityContexts(entities any) []*EntityContext {
	return convertToEntityContextsInternal(entities, nil, "", nil)
}

// ConvertToEntityContextsWithLogic converts entities to template contexts and renders logic rule snippets
// Provides lib and language to render logic rule snippets for business rules
func ConvertToEntityContextsWithLogic(entities any, lib *library.Library, language string) []*EntityContext {
	return ConvertToEntityContextsWithLogicAndMatcher(entities, lib, language, nil)
}

// ConvertToEntityContextsWithLogicAndMatcher is like ConvertToEntityContextsWithLogic but accepts a matcher
func ConvertToEntityContextsWithLogicAndMatcher(entities any, lib *library.Library, language string, matcher LogicPatternMatcher) []*EntityContext {
	if lib == nil || language == "" {
		return ConvertToEntityContexts(entities)
	}
	return convertToEntityContextsInternal(entities, lib, language, matcher)
}

// convertToEntityContextsInternal is the internal implementation
func convertToEntityContextsInternal(entities any, lib *library.Library, language string, matcher LogicPatternMatcher) []*EntityContext {
	if entities == nil {
		return make([]*EntityContext, 0)
	}

	contexts := make([]*EntityContext, 0)

	// Use reflection to handle any type that has Name and Fields
	entVal := reflect.ValueOf(entities)

	// Check if it's a slice
	if entVal.Kind() != reflect.Slice {
		return contexts
	}

	// Iterate through slice
	for i := 0; i < entVal.Len(); i++ {
		item := entVal.Index(i).Interface()

		// Try to get Name and Fields using reflection
		itemVal := reflect.ValueOf(item).Elem()
		nameField := itemVal.FieldByName("Name")
		fieldsField := itemVal.FieldByName("Fields")

		if !nameField.IsValid() || !fieldsField.IsValid() {
			continue
		}

		name := nameField.String()
		ec := &EntityContext{
			Name:   name,
			Fields: make([]*FieldContext, 0),
		}

		// Convert fields, but skip auto-generated timestamp fields
		// since the template adds CreatedAt and UpdatedAt automatically
		fieldsVal := fieldsField
		if fieldsVal.Kind() == reflect.Slice {
			for j := 0; j < fieldsVal.Len(); j++ {
				fieldItem := fieldsVal.Index(j).Interface()
				fieldVal := reflect.ValueOf(fieldItem).Elem()

				fieldName := fieldVal.FieldByName("Name")
				fieldType := fieldVal.FieldByName("Type")

				if fieldName.IsValid() && fieldType.IsValid() {
					name := fieldName.String()
					// Skip auto-generated timestamp fields
					if strings.ToLower(name) == "createdat" || strings.ToLower(name) == "updatedat" {
						continue
					}
					goType := fieldTypeToGoType(fieldType.String())
					fc := &FieldContext{
						Name:      name,
						GoType:    goType,
						ZeroValue: zeroValueForType(goType),
						Rules:     make([]*LogicRuleContext, 0),
					}

					// Render logic rule snippets if library and language are provided
					if lib != nil && language != "" {
						rulesField := fieldVal.FieldByName("Rules")
						if rulesField.IsValid() && rulesField.Kind() == reflect.Slice {
							for j := 0; j < rulesField.Len(); j++ {
								ruleItem := rulesField.Index(j).Interface()
								ruleLRC := renderLogicRuleSnippet(ruleItem, lib, language, matcher, goType)
								if ruleLRC != nil {
									fc.Rules = append(fc.Rules, ruleLRC)
								}
							}
						}
					}

					ec.Fields = append(ec.Fields, fc)
				}
			}
		}

		contexts = append(contexts, ec)
	}

	return contexts
}

// ConvertToEndpointContexts converts endpoints to template contexts
func ConvertToEndpointContexts(endpoints any) []*EndpointContext {
	if endpoints == nil {
		return make([]*EndpointContext, 0)
	}

	contexts := make([]*EndpointContext, 0)

	// Use reflection to handle any type that has Name, Method, Path, Accepts, Returns
	epVal := reflect.ValueOf(endpoints)

	// Check if it's a slice
	if epVal.Kind() != reflect.Slice {
		return contexts
	}

	// Iterate through slice
	for i := 0; i < epVal.Len(); i++ {
		item := epVal.Index(i).Interface()

		// Try to get fields using reflection
		itemVal := reflect.ValueOf(item).Elem()

		nameVal := itemVal.FieldByName("Name")
		methodVal := itemVal.FieldByName("Method")
		pathVal := itemVal.FieldByName("Path")
		acceptsVal := itemVal.FieldByName("Accepts")
		returnsVal := itemVal.FieldByName("Returns")

		if !nameVal.IsValid() || !methodVal.IsValid() || !pathVal.IsValid() {
			continue
		}

		ec := &EndpointContext{
			Name:    nameVal.String(),
			Method:  methodVal.String(),
			Path:    pathVal.String(),
			Accepts: acceptsVal.String(),
			Returns: returnsVal.String(),
		}
		contexts = append(contexts, ec)
	}

	return contexts
}

// fieldTypeToGoType maps semantic field types to Go types
func fieldTypeToGoType(fieldType string) string {
	switch strings.ToLower(fieldType) {
	case "uuid", "id":
		return "string"
	case "string", "text":
		return "string"
	case "int", "integer":
		return "int"
	case "float", "decimal":
		return "float64"
	case "bool", "boolean":
		return "bool"
	case "date":
		return "*time.Time"
	case "timestamp", "datetime":
		return "time.Time"
	default:
		return "string" // default to string
	}
}

// RenderTemplate renders a template with given data
func RenderTemplate(templateStr string, data any) (string, error) {
	t, err := template.New("temp").Funcs(funcMap).Parse(templateStr)
	if err != nil {
		return "", fmt.Errorf("failed to parse template: %w", err)
	}

	var buf bytes.Buffer
	if err := t.Execute(&buf, data); err != nil {
		return "", fmt.Errorf("failed to execute template: %w", err)
	}

	return buf.String(), nil
}

// ===== TEMPLATES =====

// modelsTemplate generates Go struct definitions for entities
const modelsTemplate = `package main

import "time"

{{range .Entities}}
type {{.Name}} struct {
{{range .Fields}}	{{fieldName .Name}} {{.GoType}} ` + "`" + `json:"{{toLower .Name}}"` + "`" + `
{{end}}	CreatedAt time.Time ` + "`" + `json:"created_at"` + "`" + `
	UpdatedAt time.Time ` + "`" + `json:"updated_at"` + "`" + `
}

func (t *{{.Name}}) Validate() error {
	return Validate{{.Name}}(*t)
}
{{end}}`

// handlersTemplate generates REST endpoint handlers with dispatcher
const handlersTemplate = `package main

import (
	"encoding/json"
	"log"
	"net/http"
	"strings"
)

{{range .Endpoints}}
// Handle {{.Method}} {{.Path}}
func handle{{.Name}}(w http.ResponseWriter, r *http.Request) {
	log.Printf("{{.Method}} {{.Path}}")
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
}
{{end}}

// handleTasks is the main dispatcher for all requests (for backward compatibility)
func handleTasks(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimSuffix(r.URL.Path, "/")

	switch r.Method {
	case "GET":
		if path == "/" || path == "" {
			log.Printf("GET /")
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)
			json.NewEncoder(w).Encode([]map[string]interface{}{})
		} else {
			log.Printf("GET %s", path)
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)
			json.NewEncoder(w).Encode(map[string]string{"id": "task-id"})
		}
	case "POST":
		log.Printf("POST %s", path)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(map[string]string{"id": "new-id"})
	case "PATCH":
		log.Printf("PATCH %s", path)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]string{"id": "task-id"})
	case "DELETE":
		log.Printf("DELETE %s", path)
		w.WriteHeader(http.StatusNoContent)
	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

func setupRoutes() {
	http.HandleFunc("/tasks", handleTasks)
	http.HandleFunc("/tasks/", handleTasks)
	http.HandleFunc("/", handleTasks)
}`

// schemaTemplate generates SQL table definitions
const schemaTemplate = `{{range .Entities}}
CREATE TABLE IF NOT EXISTS {{toLower .Name}}s (
	id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
{{range .Fields}}	{{toLower .Name}} {{fieldTypeToSQL .GoType}},
{{end}}	created_at TIMESTAMP DEFAULT NOW(),
	updated_at TIMESTAMP DEFAULT NOW()
);

CREATE INDEX idx_{{toLower .Name}}s_created_at ON {{toLower .Name}}s(created_at);
{{end}}
`

// fieldTypeToSQL maps Go types to PostgreSQL types
func fieldTypeToSQL(goType string) string {
	switch goType {
	case "string":
		return "VARCHAR(255)"
	case "int":
		return "INTEGER"
	case "float64":
		return "DECIMAL(10,2)"
	case "bool":
		return "BOOLEAN"
	case "*time.Time", "time.Time":
		return "TIMESTAMP"
	default:
		return "VARCHAR(255)"
	}
}

// selectLogicPatternID chooses the best logic gate pattern for a rule
// Uses the matcher if available, otherwise falls back to simple heuristic
func selectLogicPatternID(matcher LogicPatternMatcher, ruleItem interface{}, expression string, hasElse bool, prefs interface{}) string {
	// If no matcher, use simple heuristic
	if matcher == nil {
		if hasElse {
			return "if_else"
		}
		return "simple_if"
	}

	// Call matcher.Match which returns *ScoredLogicPattern
	// We need to use reflection since we can't import engine package
	matchResult := matcher.Match(ruleItem, countConditions(expression), hasElse, prefs)
	if matchResult == nil {
		// Fallback to heuristic
		if hasElse {
			return "if_else"
		}
		return "simple_if"
	}

	// Extract patternID from the result using reflection
	// Result is *ScoredLogicPattern which has Pattern field
	resultVal := reflect.ValueOf(matchResult)
	if resultVal.Kind() == reflect.Ptr {
		resultVal = resultVal.Elem()
	}

	patternField := resultVal.FieldByName("Pattern")
	if patternField.IsValid() {
		patternVal := patternField
		if patternVal.Kind() == reflect.Ptr {
			patternVal = patternVal.Elem()
		}
		idField := patternVal.FieldByName("ID")
		if idField.IsValid() {
			return idField.String()
		}
	}

	// Fallback to heuristic if reflection fails
	if hasElse {
		return "if_else"
	}
	return "simple_if"
}

// countConditions estimates the number of conditions in an expression
// Simple heuristic: count logical operators
func countConditions(expression string) int {
	lower := strings.ToLower(expression)
	count := 1 // At least one condition

	// Count logical operators as indicators of multiple conditions
	count += strings.Count(lower, " and ")
	count += strings.Count(lower, " or ")
	count += strings.Count(lower, " && ")
	count += strings.Count(lower, " || ")

	return count
}

// renderLogicRuleSnippet renders a logic rule into language-specific code
// Uses reflection to extract rule data without importing engine package (avoids circular import)
func renderLogicRuleSnippet(ruleItem interface{}, lib *library.Library, language string, matcher LogicPatternMatcher, goType string) *LogicRuleContext {
	if lib == nil || ruleItem == nil {
		return nil
	}

	// Use reflection to extract rule fields
	ruleVal := reflect.ValueOf(ruleItem)
	if ruleVal.Kind() == reflect.Ptr {
		ruleVal = ruleVal.Elem()
	}

	// Extract rule fields using reflection
	kindField := ruleVal.FieldByName("Kind")
	exprField := ruleVal.FieldByName("Expression")
	trueValField := ruleVal.FieldByName("TrueValue")
	falseValField := ruleVal.FieldByName("FalseValue")
	fieldNameField := ruleVal.FieldByName("Field")

	if !exprField.IsValid() || !trueValField.IsValid() {
		return nil
	}

	kind := ""
	if kindField.IsValid() {
		kind = kindField.String()
	}

	expr := exprField.String()
	trueVal := trueValField.String()
	falseVal := ""
	if falseValField.IsValid() {
		falseVal = falseValField.String()
	}

	// Use LogicPatternMatcher if available, otherwise fall back to heuristic
	patternID := selectLogicPatternID(matcher, ruleItem, expr, falseVal != "", nil)

	// Load snippet template from library
	snippetID := fmt.Sprintf("%s_%s_logic", patternID, language)
	snippet := lib.GetSnippet(snippetID)
	if snippet == nil {
		// If logic pattern snippet not found, skip
		return nil
	}

	// Prepare data for template rendering
	ruleData := map[string]string{
		"Field":      fieldNameField.String(),
		"Expression": expr,
		"TrueValue":  trueVal,
		"FalseValue": falseVal,
		"GoType":     goType,
	}

	// Render snippet
	renderedCode, err := RenderTemplate(snippet.Content, ruleData)
	if err != nil {
		return nil
	}

	return &LogicRuleContext{
		Kind:       kind,
		PatternID:  patternID,
		Expression: expr,
		TrueValue:  trueVal,
		FalseValue: falseVal,
		Snippet:    renderedCode,
	}
}

// validatorsTemplate generates validation functions for entities
const validatorsTemplate = `package main

import (
	"fmt"
	"strings"
)

{{range .Entities}}
func Validate{{.Name}}(t {{.Name}}) error {
	{{- if gt (len .Fields) 0 }}
	{{- range .Fields }}
	{{- if eq (toLower .Name) "title" }}
	// Validate title
	if strings.TrimSpace(t.{{fieldName .Name}}) == "" {
		return fmt.Errorf("title is required")
	}
	if len(t.{{fieldName .Name}}) > 255 {
		return fmt.Errorf("title must be less than 255 characters")
	}
	{{- end }}
	{{- end }}
	{{- end }}
	return nil
}
{{end}}`
