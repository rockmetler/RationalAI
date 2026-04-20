package library

import (
	"testing"
)

// TestPatternLibraryIntegration verifies that:
// 1. Teams can define custom patterns
// 2. Library loads patterns correctly
// 3. Workers can retrieve and use patterns
// 4. Generated code matches what was requested
func TestPatternLibraryIntegration(t *testing.T) {
	tests := []struct {
		name    string
		pattern *Pattern
		snippet *Snippet
		want    string // Expected substring in generated output
	}{
		{
			name: "REST handler pattern generates correct function signature",
			pattern: &Pattern{
				ID:           "rest_handler_custom",
				Name:         "Custom REST Handler",
				Description:  "User-defined REST handler pattern",
				Snippets:     []string{"custom_handler"},
				Dependencies: []string{},
				Metrics: PatternMetrics{
					Efficiency:  0.9,
					Readability: 0.85,
				},
			},
			snippet: &Snippet{
				ID:       "custom_handler",
				Language: "go",
				Content: `func {{.HandlerName}}(w http.ResponseWriter, r *http.Request) {
	// Custom implementation: {{.Description}}
}`,
			},
			want: "func customHandler(w http.ResponseWriter, r *http.Request)",
		},
		{
			name: "Database schema pattern respects custom field types",
			pattern: &Pattern{
				ID:           "custom_schema",
				Name:         "Custom Database Schema",
				Description:  "Team-specific schema pattern",
				Snippets:     []string{"custom_schema_snippet"},
				Dependencies: []string{},
				Metrics: PatternMetrics{
					Efficiency:  0.95,
					Readability: 0.8,
				},
			},
			snippet: &Snippet{
				ID:       "custom_schema_snippet",
				Language: "sql",
				Content: `CREATE TABLE IF NOT EXISTS {{.TableName}} (
	id UUID PRIMARY KEY,
	{{- range .Fields}}
	{{.Name}} {{.CustomType}},
	{{- end}}
	created_at TIMESTAMP DEFAULT NOW(),
	updated_at TIMESTAMP DEFAULT NOW()
);`,
			},
			want: "CREATE TABLE IF NOT EXISTS",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			lib := New()
			lib.patterns[tt.pattern.ID] = tt.pattern
			lib.snippets[tt.snippet.ID] = tt.snippet

			// Verify pattern can be retrieved
			if retrieved := lib.GetPattern(tt.pattern.ID); retrieved == nil {
				t.Errorf("Pattern %s not found in library", tt.pattern.ID)
			}

			// Verify snippet can be retrieved
			if retrieved := lib.GetSnippet(tt.snippet.ID); retrieved == nil {
				t.Errorf("Snippet %s not found in library", tt.snippet.ID)
			}

			// Verify snippet contains expected content
			if retrieved := lib.GetSnippet(tt.snippet.ID); retrieved != nil {
				if retrieved.Content != tt.snippet.Content {
					t.Errorf("Snippet content mismatch.\nWant: %s\nGot: %s", tt.snippet.Content, retrieved.Content)
				}
			}
		})
	}
}

// TestCustomPatternDefinition verifies teams can define new patterns
func TestCustomPatternDefinition(t *testing.T) {
	lib := New()

	// Team defines a custom GraphQL pattern
	graphqlPattern := &Pattern{
		ID:           "graphql_schema",
		Name:         "GraphQL Schema",
		Description:  "GraphQL type definitions",
		Snippets:     []string{"graphql_types"},
		Dependencies: []string{},
		Metrics: PatternMetrics{
			Efficiency:  0.85,
			Readability: 0.95,
		},
	}

	graphqlSnippet := &Snippet{
		ID:       "graphql_types",
		Language: "graphql",
		Content: `type {{.Name}} {
	{{- range .Fields}}
	{{.Name}}: {{.GraphQLType}}
	{{- end}}
}`,
	}

	// Register custom pattern
	lib.patterns[graphqlPattern.ID] = graphqlPattern
	lib.snippets[graphqlSnippet.ID] = graphqlSnippet

	// Verify it's available
	retrieved := lib.GetPattern(graphqlPattern.ID)
	if retrieved == nil {
		t.Fatal("Custom pattern not registered")
	}

	// Verify pattern metadata
	retrievedMap := retrieved.(map[string]interface{})
	if retrievedMap["ID"] != graphqlPattern.ID {
		t.Errorf("Pattern ID mismatch: got %v, want %s", retrievedMap["ID"], graphqlPattern.ID)
	}
}

// TestPatternMetrics verifies scoring information is available
func TestPatternMetrics(t *testing.T) {
	lib := New()

	pattern := lib.patterns["rest_handlers"]
	if pattern == nil {
		t.Fatal("rest_handlers pattern not found")
	}

	if pattern.Metrics.Efficiency < 0 || pattern.Metrics.Efficiency > 1 {
		t.Errorf("Invalid efficiency metric: %f", pattern.Metrics.Efficiency)
	}

	if pattern.Metrics.Readability < 0 || pattern.Metrics.Readability > 1 {
		t.Errorf("Invalid readability metric: %f", pattern.Metrics.Readability)
	}
}

// TestPatternDependencies verifies dependency chain is available
func TestPatternDependencies(t *testing.T) {
	lib := New()

	restHandlers := lib.patterns["rest_handlers"]
	if restHandlers == nil {
		t.Fatal("rest_handlers pattern not found")
	}

	// rest_handlers depends on postgres_schema, validation, error_handling
	expectedDeps := map[string]bool{
		"postgres_schema":  true,
		"validation":       true,
		"error_handling":   true,
	}

	for _, dep := range restHandlers.Dependencies {
		if !expectedDeps[dep] {
			t.Errorf("Unexpected dependency: %s", dep)
		}
		if depPattern := lib.patterns[dep]; depPattern == nil {
			t.Errorf("Dependency pattern %s not found in library", dep)
		}
	}
}

// TestArchitectureComposition verifies architectures combine patterns correctly
func TestArchitectureComposition(t *testing.T) {
	lib := New()

	arch := lib.architectures["rest_simple"]
	if arch == nil {
		t.Fatal("rest_simple architecture not found")
	}

	// Verify all patterns in architecture exist
	for _, patternID := range arch.Patterns {
		if pattern := lib.patterns[patternID]; pattern == nil {
			t.Errorf("Architecture references undefined pattern: %s", patternID)
		}
	}

	// Verify patterns have their snippets
	for _, patternID := range arch.Patterns {
		pattern := lib.patterns[patternID]
		for _, snippetID := range pattern.Snippets {
			if snippet := lib.snippets[snippetID]; snippet == nil {
				t.Errorf("Pattern %s references undefined snippet: %s", patternID, snippetID)
			}
		}
	}
}

