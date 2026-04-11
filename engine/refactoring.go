package engine

import (
	"fmt"
	"strings"
)

// RefactoringSuggestion represents a specific code change recommendation
type RefactoringSuggestion struct {
	ID              string
	Type            string // "pattern", "style", "performance", "security"
	FilePath        string
	LineNumber      int
	Title           string
	Description     string
	CurrentCode     string
	SuggestedCode   string
	Reason          string
	Impact          string  // "high", "medium", "low"
	Confidence      float64 // 0-1
	ApproximateDiff string  // Before/after diff
}

// RefactoringSuggestionEngine generates refactoring recommendations
type RefactoringSuggestionEngine struct {
	conformanceAnalyzer *ConformanceAnalyzer
	linterViolations    []Violation // From external linters
}

// Violation represents a code violation from a linter
type Violation struct {
	FilePath    string
	Line        int
	Column      int
	Message     string
	RuleID      string
	Severity    string // "error", "warning", "info"
	FixSuggested string
}

// NewRefactoringSuggestionEngine creates the suggestion engine
func NewRefactoringSuggestionEngine(conformanceAnalyzer *ConformanceAnalyzer) *RefactoringSuggestionEngine {
	return &RefactoringSuggestionEngine{
		conformanceAnalyzer: conformanceAnalyzer,
		linterViolations:    make([]Violation, 0),
	}
}

// GenerateSuggestions generates refactoring recommendations for a project
func (rse *RefactoringSuggestionEngine) GenerateSuggestions(meta *ProjectMetadata, architectureID string) []*RefactoringSuggestion {
	suggestions := make([]*RefactoringSuggestion, 0)

	// Analyze project against patterns
	conformanceScore := rse.conformanceAnalyzer.AnalyzeProject(meta, architectureID)

	// Generate suggestions from pattern deviations
	patternSuggestions := rse.generatePatternSuggestions(conformanceScore)
	suggestions = append(suggestions, patternSuggestions...)

	// Generate suggestions from detected issues
	issueSuggestions := rse.generateIssueSuggestions(conformanceScore)
	suggestions = append(suggestions, issueSuggestions...)

	// Sort by impact and confidence
	rse.sortSuggestions(suggestions)

	return suggestions
}

// generatePatternSuggestions creates suggestions from pattern deviations
func (rse *RefactoringSuggestionEngine) generatePatternSuggestions(score *ConformanceScore) []*RefactoringSuggestion {
	suggestions := make([]*RefactoringSuggestion, 0)

	// For each file with low conformance, generate suggestions
	for i, fc := range score.FileScores {
		if fc.Score < 0.7 { // Below 70% conformance
			suggestion := &RefactoringSuggestion{
				ID:          fmt.Sprintf("pattern-%d", i),
				Type:        "pattern",
				FilePath:    fc.FilePath,
				Title:       "File doesn't match patterns",
				Description: fmt.Sprintf("File has low pattern conformance (%d%%)", int(fc.Score*100)),
				Reason:      "Code should follow team patterns for consistency",
				Impact:      "medium",
				Confidence:  fc.Score,
			}
			suggestions = append(suggestions, suggestion)
		}
	}

	return suggestions
}

// generateIssueSuggestions creates suggestions from detected issues
func (rse *RefactoringSuggestionEngine) generateIssueSuggestions(score *ConformanceScore) []*RefactoringSuggestion {
	suggestions := make([]*RefactoringSuggestion, 0)

	for i, fc := range score.FileScores {
		for j, issue := range fc.Issues {
			suggestion := rse.generateIssueRefactoring(fc.FilePath, issue, i*100+j)
			if suggestion != nil {
				suggestions = append(suggestions, suggestion)
			}
		}
	}

	return suggestions
}

// generateIssueRefactoring creates a refactoring for a specific issue
func (rse *RefactoringSuggestionEngine) generateIssueRefactoring(filePath, issue string, index int) *RefactoringSuggestion {
	if strings.Contains(issue, "Large file") {
		lines := extractNumber(issue)
		return &RefactoringSuggestion{
			ID:          fmt.Sprintf("size-%d", index),
			Type:        "style",
			FilePath:    filePath,
			Title:       "Split large file",
			Description: fmt.Sprintf("File has %s lines - consider splitting into smaller modules", lines),
			Reason:      "Large files are harder to maintain and test",
			Impact:      "medium",
			Confidence:  0.85,
			ApproximateDiff: "# Suggested refactoring:\n" +
				"1. Extract related functions to separate files\n" +
				"2. Create handler, model, and utility files\n" +
				"3. Keep file size < 500 lines",
		}
	}

	if strings.Contains(issue, "Missing imports") {
		return &RefactoringSuggestion{
			ID:          fmt.Sprintf("imports-%d", index),
			Type:        "style",
			FilePath:    filePath,
			Title:       "Add missing imports",
			Description: "Go file should explicitly import dependencies",
			Reason:      "Explicit imports improve code clarity",
			Impact:      "high",
			Confidence:  0.95,
			SuggestedCode: "import (\n" +
				"    \"net/http\"\n" +
				"    \"database/sql\"\n" +
				")",
			ApproximateDiff: "Add import block at top of file",
		}
	}

	if strings.Contains(issue, "Empty file") {
		return &RefactoringSuggestion{
			ID:          fmt.Sprintf("empty-%d", index),
			Type:        "style",
			FilePath:    filePath,
			Title:       "Remove empty file",
			Description: "File appears to be empty or unused",
			Reason:      "Empty files create confusion and clutter",
			Impact:      "low",
			Confidence:  0.9,
			ApproximateDiff: "Delete this file",
		}
	}

	return nil
}

// sortSuggestions sorts suggestions by impact and confidence
func (rse *RefactoringSuggestionEngine) sortSuggestions(suggestions []*RefactoringSuggestion) {
	// Simple bubble sort (in production, use proper sorting)
	for i := 0; i < len(suggestions); i++ {
		for j := i + 1; j < len(suggestions); j++ {
			if rse.shouldSwap(suggestions[i], suggestions[j]) {
				suggestions[i], suggestions[j] = suggestions[j], suggestions[i]
			}
		}
	}
}

// shouldSwap determines if two suggestions should be swapped (higher impact first)
func (rse *RefactoringSuggestionEngine) shouldSwap(a, b *RefactoringSuggestion) bool {
	impactScore := map[string]int{"high": 3, "medium": 2, "low": 1}

	aScore := impactScore[a.Impact]*100 + int(a.Confidence*100)
	bScore := impactScore[b.Impact]*100 + int(b.Confidence*100)

	return aScore < bScore
}

// FilterBySeverity filters suggestions by minimum impact level
func FilterBySeverity(suggestions []*RefactoringSuggestion, minImpact string) []*RefactoringSuggestion {
	impactLevel := map[string]int{"high": 3, "medium": 2, "low": 1}
	minLevel := impactLevel[minImpact]

	filtered := make([]*RefactoringSuggestion, 0)
	for _, s := range suggestions {
		if impactLevel[s.Impact] >= minLevel {
			filtered = append(filtered, s)
		}
	}
	return filtered
}

// FilterByConfidence filters suggestions by minimum confidence
func FilterByConfidence(suggestions []*RefactoringSuggestion, minConfidence float64) []*RefactoringSuggestion {
	filtered := make([]*RefactoringSuggestion, 0)
	for _, s := range suggestions {
		if s.Confidence >= minConfidence {
			filtered = append(filtered, s)
		}
	}
	return filtered
}

// SuggestionsReport generates a human-readable report
func (rse *RefactoringSuggestionEngine) GenerateReport(suggestions []*RefactoringSuggestion) string {
	if len(suggestions) == 0 {
		return "✓ No refactoring suggestions - code looks good!\n"
	}

	report := fmt.Sprintf("Found %d refactoring suggestions:\n\n", len(suggestions))

	// Group by impact
	high := FilterBySeverity(suggestions, "high")
	medium := FilterBySeverity(suggestions, "medium")
	medium = FilterBySeverity(medium, "low") // Get medium only
	low := FilterBySeverity(suggestions, "low")
	low = removeHighAndMedium(low, high, medium) // Get low only

	if len(high) > 0 {
		report += fmt.Sprintf("HIGH IMPACT (%d):\n", len(high))
		for _, s := range high {
			report += fmt.Sprintf("  • %s (%d%% confidence)\n    %s\n\n",
				s.Title, int(s.Confidence*100), s.Description)
		}
	}

	if len(medium) > 0 {
		report += fmt.Sprintf("MEDIUM IMPACT (%d):\n", len(medium))
		for _, s := range medium {
			report += fmt.Sprintf("  • %s (%d%% confidence)\n",
				s.Title, int(s.Confidence*100))
		}
		report += "\n"
	}

	if len(low) > 0 {
		report += fmt.Sprintf("LOW IMPACT (%d):\n", len(low))
		for _, s := range low {
			report += fmt.Sprintf("  • %s\n", s.Title)
		}
		report += "\n"
	}

	return report
}

// Helper to extract numbers from strings like "1500 lines"
func extractNumber(s string) string {
	parts := strings.Fields(s)
	if len(parts) > 0 {
		return parts[0]
	}
	return "unknown"
}

// Helper to filter low impact items
func removeHighAndMedium(low, high, medium []*RefactoringSuggestion) []*RefactoringSuggestion {
	filtered := make([]*RefactoringSuggestion, 0)
	for _, l := range low {
		isHigh := false
		isMed := false
		for _, h := range high {
			if h.ID == l.ID {
				isHigh = true
				break
			}
		}
		for _, m := range medium {
			if m.ID == l.ID {
				isMed = true
				break
			}
		}
		if !isHigh && !isMed {
			filtered = append(filtered, l)
		}
	}
	return filtered
}
