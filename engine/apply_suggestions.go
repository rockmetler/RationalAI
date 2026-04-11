package engine

import (
	"fmt"
	"os"
	"strings"
)

// AppliedSuggestion describes the result of applying a suggestion
type AppliedSuggestion struct {
	SuggestionID string
	Success      bool
	FilePath     string
	OldContent   string
	NewContent   string
	Error        string
	Diff         string
}

// ApplicationResult describes the results of applying suggestions
type ApplicationResult struct {
	Applied      []*AppliedSuggestion
	Failed       []*AppliedSuggestion
	SuccessCount int
	FailureCount int
	Summary      string
}

// SuggestionApplier applies refactoring suggestions to code
type SuggestionApplier struct {
	dryRun bool // If true, don't actually modify files
}

// NewSuggestionApplier creates an applier
func NewSuggestionApplier(dryRun bool) *SuggestionApplier {
	return &SuggestionApplier{dryRun: dryRun}
}

// ApplySuggestions applies multiple suggestions to project
func (sa *SuggestionApplier) ApplySuggestions(projectPath string, suggestions []*RefactoringSuggestion) *ApplicationResult {
	result := &ApplicationResult{
		Applied: make([]*AppliedSuggestion, 0),
		Failed:  make([]*AppliedSuggestion, 0),
	}

	// Apply each suggestion
	for _, suggestion := range suggestions {
		applied := sa.applySuggestion(projectPath, suggestion)
		if applied.Success {
			result.Applied = append(result.Applied, applied)
			result.SuccessCount++
		} else {
			result.Failed = append(result.Failed, applied)
			result.FailureCount++
		}
	}

	// Generate summary
	result.Summary = sa.generateSummary(result)

	return result
}

// applySuggestion applies a single suggestion
func (sa *SuggestionApplier) applySuggestion(projectPath string, suggestion *RefactoringSuggestion) *AppliedSuggestion {
	applied := &AppliedSuggestion{
		SuggestionID: suggestion.ID,
		FilePath:     suggestion.FilePath,
		Success:      true,
	}

	// Construct full file path
	fullPath := projectPath + "/" + suggestion.FilePath

	// Read current content
	content, err := os.ReadFile(fullPath)
	if err != nil {
		applied.Success = false
		applied.Error = fmt.Sprintf("Failed to read file: %v", err)
		return applied
	}

	applied.OldContent = string(content)

	// Apply suggestion (simplified: just store the suggested code)
	newContent := applied.OldContent

	if suggestion.SuggestedCode != "" {
		newContent = suggestion.SuggestedCode
	}

	applied.NewContent = newContent

	// Generate diff
	applied.Diff = sa.generateDiff(applied.OldContent, newContent)

	// Write file if not dry-run
	if !sa.dryRun && applied.OldContent != newContent {
		if err := os.WriteFile(fullPath, []byte(newContent), 0644); err != nil {
			applied.Success = false
			applied.Error = fmt.Sprintf("Failed to write file: %v", err)
			return applied
		}
	}

	return applied
}

// generateDiff creates a simple before/after diff
func (sa *SuggestionApplier) generateDiff(oldContent, newContent string) string {
	// Simple diff (in production, use proper diff algorithm)
	oldLines := strings.Split(oldContent, "\n")
	newLines := strings.Split(newContent, "\n")

	diff := ""
	maxLines := len(oldLines)
	if len(newLines) > maxLines {
		maxLines = len(newLines)
	}

	for i := 0; i < maxLines && i < 5; i++ { // Show first 5 lines
		oldLine := ""
		newLine := ""

		if i < len(oldLines) {
			oldLine = oldLines[i]
		}
		if i < len(newLines) {
			newLine = newLines[i]
		}

		if oldLine != newLine {
			diff += fmt.Sprintf("- %s\n+ %s\n", oldLine, newLine)
		}
	}

	if len(oldLines) > 5 || len(newLines) > 5 {
		diff += "... (more changes)\n"
	}

	return diff
}

// generateSummary creates a human-readable summary
func (sa *SuggestionApplier) generateSummary(result *ApplicationResult) string {
	summary := fmt.Sprintf("Applied %d/%d suggestions\n\n",
		result.SuccessCount, result.SuccessCount+result.FailureCount)

	if result.SuccessCount > 0 {
		summary += fmt.Sprintf("✓ Successfully applied:\n")
		for _, applied := range result.Applied {
			summary += fmt.Sprintf("  • %s\n", applied.FilePath)
		}
		summary += "\n"
	}

	if result.FailureCount > 0 {
		summary += fmt.Sprintf("✗ Failed to apply:\n")
		for _, failed := range result.Failed {
			summary += fmt.Sprintf("  • %s: %s\n", failed.FilePath, failed.Error)
		}
	}

	return summary
}

// ReviewSuggestion provides a diff for review before applying
func (sa *SuggestionApplier) ReviewSuggestion(projectPath string, suggestion *RefactoringSuggestion) *AppliedSuggestion {
	applied := &AppliedSuggestion{
		SuggestionID: suggestion.ID,
		FilePath:     suggestion.FilePath,
	}

	fullPath := projectPath + "/" + suggestion.FilePath

	content, err := os.ReadFile(fullPath)
	if err != nil {
		applied.Success = false
		applied.Error = err.Error()
		return applied
	}

	applied.OldContent = string(content)
	applied.NewContent = suggestion.SuggestedCode
	applied.Diff = sa.generateDiff(applied.OldContent, applied.NewContent)
	applied.Success = true

	return applied
}

// UndoApplications reverts applied suggestions (if dry-run was used)
func (sa *SuggestionApplier) UndoApplications(projectPath string, result *ApplicationResult) *ApplicationResult {
	if sa.dryRun {
		return &ApplicationResult{
			Summary: "Dry-run mode - no changes were made, nothing to undo.",
		}
	}

	// In production, would restore from backup or version control
	return &ApplicationResult{
		Summary: "Undo not available in apply mode - use version control (git) to revert changes.",
	}
}
