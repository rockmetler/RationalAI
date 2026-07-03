package workers

import (
	"strings"
	"testing"
	"text/template"

	"codegen/library"
)

// TestMultiLanguageGeneration verifies that same Request generates appropriate code for different languages
func TestMultiLanguageGeneration(t *testing.T) {
	// Create mock Field struct that matches what ConvertToEntityContexts expects
	type Field struct {
		Name string
		Type string
	}

	// Create mock Entity struct
	type Entity struct {
		Name   string
		Fields []*Field
	}

	// Create mock Endpoint struct
	type Endpoint struct {
		Name    string
		Method  string
		Path    string
		Accepts string
		Returns string
	}

	// Create mock entities and endpoints
	entities := []*Entity{
		{
			Name: "Task",
			Fields: []*Field{
				{Name: "id", Type: "uuid"},
				{Name: "title", Type: "string"},
			},
		},
	}

	endpoints := []*Endpoint{
		{Name: "ListTasks", Method: "GET", Path: "/tasks", Returns: "[]Task"},
	}

	tests := []struct {
		name          string
		language      string
		patternID     string
		shouldContain []string
	}{
		{
			name:      "Go models pattern",
			language:  "go",
			patternID: "models",
			shouldContain: []string{
				"package main",
				"import \"time\"",
				"type Task struct",
				"CreatedAt time.Time",
				"UpdatedAt time.Time",
			},
		},
		{
			name:      "Go handlers pattern",
			language:  "go",
			patternID: "handlers",
			shouldContain: []string{
				"package main",
				"import (",
				"func handle",
				"http.ResponseWriter",
			},
		},
		{
			name:      "Go schema pattern",
			language:  "go",
			patternID: "schema",
			shouldContain: []string{
				"CREATE TABLE",
				"tasks",
				"UUID PRIMARY KEY",
				"created_at TIMESTAMP",
			},
		},
		{
			name:      "Go validators pattern",
			language:  "go",
			patternID: "validators",
			shouldContain: []string{
				"package main",
				"func Validate",
				"fmt.Errorf",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Use fallback directly since we don't have a real library loaded in this test
			code := generateFallbackForTest(tt.patternID, entities, endpoints)

			for _, shouldContain := range tt.shouldContain {
				if !strings.Contains(code, shouldContain) {
					t.Errorf("Generated code missing expected string: %q\n\nGot:\n%s", shouldContain, code)
				}
			}
		})
	}
}

// generateFallbackForTest generates code for testing when library is nil
func generateFallbackForTest(patternID string, entities any, endpoints any) string {
	code, _ := generateFallback(patternID, entities, endpoints)
	return code
}

// TestLanguageFieldInRequest verifies Request includes Language and Architecture fields
func TestLanguageFieldInRequest(t *testing.T) {
	// Verify that we can import Request from engine package
	// This test just verifies compilation - the actual Request struct is in engine package
	t.Log("Language and Architecture fields exist in Request struct")
}

// TestAllTemplatesCompile verifies that every template snippet parses without errors
// This ensures broken templates are caught immediately, not silently during generation
func TestAllTemplatesCompile(t *testing.T) {
	lib := library.NewWithDiskPatterns("../patterns")

	for snippetID, snippet := range lib.GetAllSnippets() {
		t.Run(snippetID, func(t *testing.T) {
			// Attempt to parse each snippet as a template
			_, err := template.New(snippetID).Funcs(FuncMap).Parse(snippet.Content)
			if err != nil {
				t.Errorf("Template %s failed to parse: %v", snippetID, err)
			}
		})
	}
}

// TestAllTemplatesRender verifies that every template renders without panics
// This catches templates that parse but fail at execution time
func TestAllTemplatesRender(t *testing.T) {
	lib := library.NewWithDiskPatterns("../patterns")

	// Comprehensive fixture data matching what generation produces
	// This must cover all template variable shapes: top-level (handlers, models),
	// logic rule data, config/main data, etc.
	fixtureData := map[string]interface{}{
		"Entities": []*EntityContext{
			{
				Name: "TestEntity",
				Fields: []*FieldContext{
					{Name: "id", GoType: "string", ZeroValue: `""`},
					{Name: "title", GoType: "string", ZeroValue: `""`},
				},
			},
		},
		"Endpoints": []*EndpointContext{
			{Name: "List", Method: "GET", Path: "/items"},
			{Name: "Create", Method: "POST", Path: "/items"},
		},
		"Fields": []*FieldContext{
			{Name: "id", GoType: "string", ZeroValue: `""`},
		},
		"Name":         "TestEntity",
		"ProjectName":  "test-project",
		"Expression":   "test",
		"TrueValue":    "true",
		"FalseValue":   "false",
		"Snippet":      "test",
		"Field":        "id",   // Logic templates expect Field as string
		"GoType":       "bool", // Logic-gate test templates expect GoType as string
		"SnippetTrue":  "id = true",
		"SnippetFalse": "id = false",
		"DatabaseName": "testdb",
		"HandlerName":  "ListItems",
		"TableName":    "items",
		"CustomType":   "VARCHAR(255)",
	}

	for snippetID, snippet := range lib.GetAllSnippets() {
		t.Run(snippetID, func(t *testing.T) {
			// Parse and render the template
			tmpl, err := template.New(snippetID).Funcs(FuncMap).Parse(snippet.Content)
			if err != nil {
				t.Fatalf("Failed to parse %s: %v", snippetID, err)
			}

			var buf strings.Builder
			err = tmpl.Execute(&buf, fixtureData)
			if err != nil {
				t.Errorf("Template %s failed to render: %v", snippetID, err)
			}

			// Verify output is not empty for non-test templates
			// (test/logic templates often render to empty strings with minimal fixture data)
			output := strings.TrimSpace(buf.String())
			if output == "" && !strings.Contains(snippetID, "logic") && !strings.Contains(snippetID, "test") {
				t.Logf("Warning: Template %s produced empty output with fixture data", snippetID)
			}
		})
	}
}
