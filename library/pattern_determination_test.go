package library

import (
	"testing"
)

// TestArchitecturePatternDetermination verifies that architectures correctly determine required patterns
func TestArchitecturePatternDetermination(t *testing.T) {
	lib := New()

	tests := []struct {
		name             string
		architectureID   string
		expectedPatterns []string
	}{
		{
			name:           "rest_simple architecture includes required patterns",
			architectureID: "rest_simple",
			expectedPatterns: []string{
				"postgres_schema",
				"validation",
				"error_handling",
				"rest_handlers",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			arch := lib.architectures[tt.architectureID]
			if arch == nil {
				t.Fatalf("Architecture %s not found", tt.architectureID)
			}

			// Verify all expected patterns exist in architecture
			for _, expectedPattern := range tt.expectedPatterns {
				found := false
				for _, pattern := range arch.Patterns {
					if pattern == expectedPattern {
						found = true
						break
					}
				}
				if !found {
					t.Errorf("Pattern %s not found in architecture %s", expectedPattern, tt.architectureID)
				}
			}

			// Verify all patterns referenced in architecture exist
			for _, patternID := range arch.Patterns {
				if lib.patterns[patternID] == nil {
					t.Errorf("Architecture references undefined pattern: %s", patternID)
				}
			}
		})
	}
}

// TestPatternDependencyResolution verifies that pattern dependencies are available
func TestPatternDependencyResolution(t *testing.T) {
	lib := New()

	tests := []struct {
		name             string
		patternID        string
		expectedDependencies []string
	}{
		{
			name:      "rest_handlers has required dependencies",
			patternID: "rest_handlers",
			expectedDependencies: []string{
				"postgres_schema",
				"validation",
				"error_handling",
			},
		},
		{
			name:      "postgres_schema has no dependencies",
			patternID: "postgres_schema",
			expectedDependencies: []string{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			pattern := lib.patterns[tt.patternID]
			if pattern == nil {
				t.Fatalf("Pattern %s not found", tt.patternID)
			}

			// Verify dependencies match
			if len(pattern.Dependencies) != len(tt.expectedDependencies) {
				t.Errorf("Pattern %s dependency count mismatch: got %d, want %d",
					tt.patternID, len(pattern.Dependencies), len(tt.expectedDependencies))
			}

			// Verify each dependency exists
			for _, dep := range pattern.Dependencies {
				if lib.patterns[dep] == nil {
					t.Errorf("Pattern %s references undefined dependency: %s", tt.patternID, dep)
				}
			}

			// Verify all expected dependencies are present
			for _, expected := range tt.expectedDependencies {
				found := false
				for _, dep := range pattern.Dependencies {
					if dep == expected {
						found = true
						break
					}
				}
				if !found {
					t.Errorf("Pattern %s missing dependency: %s", tt.patternID, expected)
				}
			}
		})
	}
}

// TestArchitectureToPatternMapping verifies we can resolve all patterns for an architecture
func TestArchitectureToPatternMapping(t *testing.T) {
	lib := New()

	arch := lib.architectures["rest_simple"]
	if arch == nil {
		t.Fatal("rest_simple architecture not found")
	}

	// Verify we can retrieve all patterns for this architecture
	for _, patternID := range arch.Patterns {
		pattern := lib.patterns[patternID]
		if pattern == nil {
			t.Errorf("Architecture references undefined pattern: %s", patternID)
			continue
		}

		// Verify all snippets exist
		for _, snippetID := range pattern.Snippets {
			snippet := lib.snippets[snippetID]
			if snippet == nil {
				t.Errorf("Pattern %s references undefined snippet: %s", patternID, snippetID)
			}
		}
	}
}

// TestLoadPatternsFromDisk verifies disk pattern loading
func TestLoadPatternsFromDisk(t *testing.T) {
	lib := New()

	// Load patterns from disk (patterns/ directory)
	err := lib.LoadFromDisk("../patterns")
	if err != nil {
		t.Fatalf("Failed to load patterns from disk: %v", err)
	}

	// Verify some patterns were loaded
	if len(lib.patterns) == 0 {
		t.Fatal("No patterns loaded from disk")
	}

	// Verify we have snippets for both Go and TypeScript
	hasGoSnippets := false
	hasTypeScriptSnippets := false

	for snippetID := range lib.snippets {
		snippet := lib.snippets[snippetID]
		if snippet.Language == "go" {
			hasGoSnippets = true
		}
		if snippet.Language == "typescript" {
			hasTypeScriptSnippets = true
		}
	}

	if !hasGoSnippets {
		t.Error("No Go snippets loaded from disk")
	}
	if !hasTypeScriptSnippets {
		t.Error("No TypeScript snippets loaded from disk")
	}
}

// TestGetSnippetForLanguage verifies language-specific snippet retrieval
func TestGetSnippetForLanguage(t *testing.T) {
	lib := NewWithDiskPatterns("../patterns")

	tests := []struct {
		name       string
		patternID  string
		language   string
		shouldFind bool
	}{
		{
			name:       "Get models snippet for Go",
			patternID:  "models",
			language:   "go",
			shouldFind: true,
		},
		{
			name:       "Get handlers snippet for TypeScript",
			patternID:  "handlers",
			language:   "typescript",
			shouldFind: true,
		},
		{
			name:       "Get schema snippet (same for all languages)",
			patternID:  "schema",
			language:   "go",
			shouldFind: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			snippet := lib.GetSnippetForLanguage(tt.patternID, tt.language)
			if tt.shouldFind {
				if snippet == nil {
					t.Errorf("Failed to get %s snippet for %s", tt.patternID, tt.language)
				} else if snippet.Content == "" {
					t.Errorf("%s snippet for %s has empty content", tt.patternID, tt.language)
				}
			}
		})
	}
}
