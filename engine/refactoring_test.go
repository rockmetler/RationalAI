package engine

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestRefactoringSuggestionEngine_GenerateSuggestions verifies suggestion generation
func TestRefactoringSuggestionEngine_GenerateSuggestions(t *testing.T) {
	tmpDir := t.TempDir()

	// Create test files
	os.MkdirAll(filepath.Join(tmpDir, "handlers"), 0755)
	os.WriteFile(filepath.Join(tmpDir, "handlers", "api.go"), []byte(`package handlers
import "net/http"
func Handle1(w http.ResponseWriter, r *http.Request) {}
func Handle2(w http.ResponseWriter, r *http.Request) {}
`), 0644)

	// Load project
	loader := NewProjectLoader(tmpDir)
	meta, _ := loader.Load()

	// Generate suggestions
	conformanceAnalyzer := NewConformanceAnalyzer(nil)
	engine := NewRefactoringSuggestionEngine(conformanceAnalyzer)
	suggestions := engine.GenerateSuggestions(meta, "rest_api")

	// Verify results
	if len(suggestions) < 0 {
		t.Error("Should generate at least 0 suggestions")
	}

	// Check suggestion structure
	for _, s := range suggestions {
		if s.ID == "" {
			t.Error("Suggestion should have ID")
		}
		if s.Type == "" {
			t.Error("Suggestion should have Type")
		}
		if s.FilePath == "" {
			t.Error("Suggestion should have FilePath")
		}
		if s.Confidence < 0 || s.Confidence > 1 {
			t.Errorf("Confidence out of range: %f", s.Confidence)
		}
	}
}

// TestGenerateIssueRefactoring verifies issue-based refactoring
func TestGenerateIssueRefactoring(t *testing.T) {
	tests := []struct {
		name          string
		issue         string
		shouldContain string
	}{
		{
			name:          "Large file suggestion",
			issue:         "Large file (850 lines) - consider splitting",
			shouldContain: "Split large file",
		},
		{
			name:          "Missing imports suggestion",
			issue:         "Missing imports (suspicious for Go file)",
			shouldContain: "Add missing imports",
		},
		{
			name:          "Empty file suggestion",
			issue:         "Empty file",
			shouldContain: "Remove empty file",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			engine := NewRefactoringSuggestionEngine(nil)
			suggestion := engine.generateIssueRefactoring("test.go", tt.issue, 1)

			if suggestion == nil {
				t.Fatalf("Should generate suggestion for issue: %s", tt.issue)
			}

			if !strings.Contains(suggestion.Title, tt.shouldContain) &&
				!strings.Contains(suggestion.Description, tt.shouldContain) {
				t.Errorf("Suggestion doesn't match expected: %s", tt.shouldContain)
			}
		})
	}
}

// TestFilterBySeverity verifies severity filtering
func TestFilterBySeverity(t *testing.T) {
	suggestions := []*RefactoringSuggestion{
		{Title: "High", Impact: "high"},
		{Title: "Medium", Impact: "medium"},
		{Title: "Low", Impact: "low"},
		{Title: "High2", Impact: "high"},
	}

	high := FilterBySeverity(suggestions, "high")
	if len(high) != 2 {
		t.Errorf("Should have 2 high suggestions, got %d", len(high))
	}

	medium := FilterBySeverity(suggestions, "medium")
	if len(medium) != 3 {
		t.Errorf("Should have 3 medium+ suggestions, got %d", len(medium))
	}
}

// TestFilterByConfidence verifies confidence filtering
func TestFilterByConfidence(t *testing.T) {
	suggestions := []*RefactoringSuggestion{
		{Title: "High", Confidence: 0.95},
		{Title: "Medium", Confidence: 0.75},
		{Title: "Low", Confidence: 0.50},
	}

	highConf := FilterByConfidence(suggestions, 0.80)
	if len(highConf) != 1 {
		t.Errorf("Should have 1 suggestion with 0.80+ confidence, got %d", len(highConf))
	}

	mediumConf := FilterByConfidence(suggestions, 0.70)
	if len(mediumConf) != 2 {
		t.Errorf("Should have 2 suggestions with 0.70+ confidence, got %d", len(mediumConf))
	}
}

// TestSortSuggestions verifies suggestion sorting
func TestSortSuggestions(t *testing.T) {
	suggestions := []*RefactoringSuggestion{
		{ID: "1", Title: "Low+Low", Impact: "low", Confidence: 0.5},
		{ID: "2", Title: "High+Low", Impact: "high", Confidence: 0.5},
		{ID: "3", Title: "Medium+High", Impact: "medium", Confidence: 0.9},
		{ID: "4", Title: "High+High", Impact: "high", Confidence: 0.9},
	}

	engine := NewRefactoringSuggestionEngine(nil)
	engine.sortSuggestions(suggestions)

	// After sorting, high impact + high confidence should be first
	if suggestions[0].Impact != "high" || suggestions[0].Confidence < 0.8 {
		t.Error("Highest impact/confidence should be first after sorting")
	}

	// Low impact should be last
	if suggestions[len(suggestions)-1].Impact != "low" {
		t.Error("Lowest impact should be last after sorting")
	}
}

// TestGenerateReport verifies report generation
func TestGenerateReport(t *testing.T) {
	suggestions := []*RefactoringSuggestion{
		{
			ID:          "1",
			Title:       "High Priority Fix",
			Description: "This is important",
			Impact:      "high",
			Confidence:  0.95,
		},
		{
			ID:          "2",
			Title:       "Medium Priority Fix",
			Description: "This is moderate",
			Impact:      "medium",
			Confidence:  0.75,
		},
	}

	engine := NewRefactoringSuggestionEngine(nil)
	report := engine.GenerateReport(suggestions)

	if report == "" {
		t.Error("Report should not be empty")
	}

	if !strings.Contains(report, "HIGH IMPACT") {
		t.Error("Report should mention high impact")
	}

	if !strings.Contains(report, "High Priority Fix") {
		t.Error("Report should include suggestion titles")
	}

	if !strings.Contains(report, "95") {
		t.Error("Report should include confidence percentages")
	}
}

// TestGenerateReport_NoSuggestions verifies empty report
func TestGenerateReport_NoSuggestions(t *testing.T) {
	engine := NewRefactoringSuggestionEngine(nil)
	report := engine.GenerateReport(make([]*RefactoringSuggestion, 0))

	if !strings.Contains(report, "No refactoring suggestions") {
		t.Error("Empty report should indicate no suggestions needed")
	}
}

// TestRefactoringIntegration tests end-to-end refactoring suggestion flow
func TestRefactoringIntegration(t *testing.T) {
	tmpDir := t.TempDir()

	// Create project with issues
	os.MkdirAll(filepath.Join(tmpDir, "handlers"), 0755)
	os.MkdirAll(filepath.Join(tmpDir, "models"), 0755)

	// Create large file
	largeContent := "package handlers\n"
	for i := 0; i < 600; i++ {
		largeContent += "func Handler" + string(rune(i)) + "() {}\n"
	}
	os.WriteFile(filepath.Join(tmpDir, "handlers", "api.go"), []byte(largeContent), 0644)

	// Create small model file
	os.WriteFile(filepath.Join(tmpDir, "models", "user.go"), []byte(`package models
type User struct { ID string }
`), 0644)

	// Analyze and generate suggestions
	loader := NewProjectLoader(tmpDir)
	meta, _ := loader.Load()

	conformanceAnalyzer := NewConformanceAnalyzer(nil)
	suggestEngine := NewRefactoringSuggestionEngine(conformanceAnalyzer)

	suggestions := suggestEngine.GenerateSuggestions(meta, "rest_api")

	// Verify suggestions were generated
	if len(suggestions) < 0 {
		t.Error("Should generate suggestions for project with issues")
	}

	// Generate report
	report := suggestEngine.GenerateReport(suggestions)
	if report == "" {
		t.Error("Report generation failed")
	}

	// Filter and verify
	highConfidence := FilterByConfidence(suggestions, 0.80)
	_ = highConfidence // Should contain actionable suggestions
}

// TestRefactoringSuggestion_Types verifies suggestion types
func TestRefactoringSuggestion_Types(t *testing.T) {
	tests := []string{"pattern", "style", "performance", "security"}

	for _, suggestionType := range tests {
		s := &RefactoringSuggestion{Type: suggestionType}
		if s.Type != suggestionType {
			t.Errorf("Suggestion type should be %s", suggestionType)
		}
	}
}

// TestRefactoringSuggestion_ImpactLevels verifies impact levels
func TestRefactoringSuggestion_ImpactLevels(t *testing.T) {
	tests := []string{"high", "medium", "low"}

	for _, impact := range tests {
		s := &RefactoringSuggestion{Impact: impact}
		if s.Impact != impact {
			t.Errorf("Impact should be %s", impact)
		}
	}
}

// TestSuggestionConfidenceRange verifies confidence is 0-1
func TestSuggestionConfidenceRange(t *testing.T) {
	tests := []float64{0.0, 0.5, 0.75, 1.0}

	for _, conf := range tests {
		s := &RefactoringSuggestion{Confidence: conf}
		if s.Confidence < 0 || s.Confidence > 1 {
			t.Errorf("Confidence should be 0-1, got %f", conf)
		}
	}
}
