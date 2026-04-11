package engine

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestSuggestionApplier_DryRun verifies dry-run mode
func TestSuggestionApplier_DryRun(t *testing.T) {
	tmpDir := t.TempDir()

	// Create test file
	testFile := filepath.Join(tmpDir, "test.go")
	originalContent := "package main\nfunc main() {}"
	os.WriteFile(testFile, []byte(originalContent), 0644)

	// Create applier in dry-run mode
	applier := NewSuggestionApplier(true) // dryRun = true

	// Create suggestion
	suggestion := &RefactoringSuggestion{
		ID:            "test-1",
		FilePath:      "test.go",
		SuggestedCode: "package main\nfunc main() { println(\"hello\") }",
	}

	// Apply suggestion
	result := applier.ApplySuggestions(tmpDir, []*RefactoringSuggestion{suggestion})

	// Verify dry-run didn't modify file
	content, _ := os.ReadFile(testFile)
	if string(content) != originalContent {
		t.Error("Dry-run should not modify files")
	}

	// But should show what would happen
	if result.SuccessCount != 1 {
		t.Error("Dry-run should report success")
	}
}

// TestSuggestionApplier_ActualApply verifies file modification
func TestSuggestionApplier_ActualApply(t *testing.T) {
	tmpDir := t.TempDir()

	// Create test file
	testFile := filepath.Join(tmpDir, "test.go")
	originalContent := "package main\nfunc main() {}"
	os.WriteFile(testFile, []byte(originalContent), 0644)

	// Create applier in apply mode
	applier := NewSuggestionApplier(false) // dryRun = false

	// Create suggestion
	newContent := "package main\nfunc main() { println(\"hello\") }"
	suggestion := &RefactoringSuggestion{
		ID:            "test-1",
		FilePath:      "test.go",
		SuggestedCode: newContent,
	}

	// Apply suggestion
	result := applier.ApplySuggestions(tmpDir, []*RefactoringSuggestion{suggestion})

	// Verify file was modified
	content, _ := os.ReadFile(testFile)
	if string(content) != newContent {
		t.Errorf("File should be modified. Got: %s, Want: %s", string(content), newContent)
	}

	if result.SuccessCount != 1 {
		t.Error("Should report 1 successful application")
	}
}

// TestAppliedSuggestion_Success verifies successful application
func TestAppliedSuggestion_Success(t *testing.T) {
	tmpDir := t.TempDir()
	testFile := filepath.Join(tmpDir, "test.go")
	os.WriteFile(testFile, []byte("old"), 0644)

	applier := NewSuggestionApplier(true)
	suggestion := &RefactoringSuggestion{
		ID:            "test",
		FilePath:      "test.go",
		SuggestedCode: "new",
	}

	applied := applier.applySuggestion(tmpDir, suggestion)

	if !applied.Success {
		t.Error("Should succeed for valid file")
	}

	if applied.OldContent != "old" {
		t.Errorf("OldContent mismatch: got %s", applied.OldContent)
	}

	if applied.Error != "" {
		t.Errorf("Should have no error: %s", applied.Error)
	}
}

// TestAppliedSuggestion_FileNotFound verifies error handling
func TestAppliedSuggestion_FileNotFound(t *testing.T) {
	applier := NewSuggestionApplier(true)
	suggestion := &RefactoringSuggestion{
		ID:       "test",
		FilePath: "nonexistent.go",
	}

	applied := applier.applySuggestion("/tmp", suggestion)

	if applied.Success {
		t.Error("Should fail for nonexistent file")
	}

	if !strings.Contains(applied.Error, "Failed") {
		t.Error("Should have error message")
	}
}

// TestApplicationResult_Summary verifies result summary
func TestApplicationResult_Summary(t *testing.T) {
	result := &ApplicationResult{
		Applied: []*AppliedSuggestion{
			{FilePath: "test.go", Success: true},
		},
		Failed: []*AppliedSuggestion{
			{FilePath: "bad.go", Error: "read failed"},
		},
		SuccessCount: 1,
		FailureCount: 1,
	}

	applier := NewSuggestionApplier(true)
	summary := applier.generateSummary(result)

	if !strings.Contains(summary, "Applied 1/2") {
		t.Error("Summary should show 1/2 applied")
	}

	if !strings.Contains(summary, "test.go") {
		t.Error("Summary should list successful file")
	}

	if !strings.Contains(summary, "bad.go") {
		t.Error("Summary should list failed file")
	}
}

// TestGenerateDiff verifies diff generation
func TestGenerateDiff(t *testing.T) {
	applier := NewSuggestionApplier(true)

	oldContent := "line 1\nline 2\nline 3"
	newContent := "line 1\nLINE 2\nline 3"

	diff := applier.generateDiff(oldContent, newContent)

	if diff == "" {
		t.Error("Diff should not be empty for different content")
	}

	if !strings.Contains(diff, "line 2") && !strings.Contains(diff, "LINE 2") {
		t.Error("Diff should show changed lines")
	}
}

// TestReviewSuggestion verifies review without applying
func TestReviewSuggestion(t *testing.T) {
	tmpDir := t.TempDir()
	testFile := filepath.Join(tmpDir, "test.go")
	originalContent := "original"
	os.WriteFile(testFile, []byte(originalContent), 0644)

	applier := NewSuggestionApplier(false) // Not dry-run
	suggestion := &RefactoringSuggestion{
		ID:            "test",
		FilePath:      "test.go",
		SuggestedCode: "modified",
	}

	applied := applier.ReviewSuggestion(tmpDir, suggestion)

	// Verify file unchanged after review
	content, _ := os.ReadFile(testFile)
	if string(content) != originalContent {
		t.Error("Review should not modify file")
	}

	// But should show what would happen
	if applied.OldContent != originalContent {
		t.Error("Review should show old content")
	}

	if applied.NewContent != "modified" {
		t.Error("Review should show suggested content")
	}

	if applied.Diff == "" {
		t.Error("Review should generate diff")
	}
}

// TestUndoApplications verifies undo functionality
func TestUndoApplications(t *testing.T) {
	applier := NewSuggestionApplier(true)
	result := &ApplicationResult{
		Applied: make([]*AppliedSuggestion, 0),
	}

	undoResult := applier.UndoApplications("/tmp", result)

	if !strings.Contains(undoResult.Summary, "no changes") {
		t.Error("Dry-run undo should mention no changes made")
	}
}

// TestApplySuggestions_Multiple verifies batch application
func TestApplySuggestions_Multiple(t *testing.T) {
	tmpDir := t.TempDir()

	// Create multiple test files
	file1 := filepath.Join(tmpDir, "file1.go")
	file2 := filepath.Join(tmpDir, "file2.go")
	os.WriteFile(file1, []byte("old1"), 0644)
	os.WriteFile(file2, []byte("old2"), 0644)

	applier := NewSuggestionApplier(false)

	suggestions := []*RefactoringSuggestion{
		{ID: "1", FilePath: "file1.go", SuggestedCode: "new1"},
		{ID: "2", FilePath: "file2.go", SuggestedCode: "new2"},
	}

	result := applier.ApplySuggestions(tmpDir, suggestions)

	if result.SuccessCount != 2 {
		t.Errorf("Should apply 2 suggestions, got %d", result.SuccessCount)
	}

	// Verify both files changed
	content1, _ := os.ReadFile(file1)
	content2, _ := os.ReadFile(file2)

	if string(content1) != "new1" || string(content2) != "new2" {
		t.Error("Both files should be modified")
	}
}

// TestApplicationIntegration tests end-to-end application flow
func TestApplicationIntegration(t *testing.T) {
	tmpDir := t.TempDir()

	// Create project structure
	os.MkdirAll(filepath.Join(tmpDir, "handlers"), 0755)

	testFile := filepath.Join(tmpDir, "handlers", "api.go")
	os.WriteFile(testFile, []byte("package handlers\n// old"), 0644)

	// Create suggestions
	suggestions := []*RefactoringSuggestion{
		{
			ID:            "patch-1",
			FilePath:      "handlers/api.go",
			Type:          "style",
			Title:         "Update handler",
			SuggestedCode: "package handlers\n// new",
			Impact:        "medium",
			Confidence:    0.85,
		},
	}

	// Review first
	applier := NewSuggestionApplier(true)
	review := applier.ReviewSuggestion(tmpDir, suggestions[0])

	if !review.Success {
		t.Fatalf("Review failed: %s", review.Error)
	}

	if review.Diff == "" {
		t.Error("Review should generate diff")
	}

	// Then apply (dry-run)
	dryRunResult := applier.ApplySuggestions(tmpDir, suggestions)

	if dryRunResult.SuccessCount != 1 {
		t.Error("Dry-run should succeed")
	}

	// Verify file unchanged after dry-run
	content, _ := os.ReadFile(testFile)
	if !strings.Contains(string(content), "old") {
		t.Error("Dry-run should not modify file")
	}

	// Apply for real
	applierReal := NewSuggestionApplier(false)
	realResult := applierReal.ApplySuggestions(tmpDir, suggestions)

	if realResult.SuccessCount != 1 {
		t.Error("Real apply should succeed")
	}

	// Verify file changed
	content, _ = os.ReadFile(testFile)
	if !strings.Contains(string(content), "new") {
		t.Error("Real apply should modify file")
	}
}
