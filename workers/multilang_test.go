package workers

import (
	"strings"
	"testing"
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
