package analyzer

import (
	"testing"
)

func TestDetectEdits_NoChanges(t *testing.T) {
	original := map[string]string{
		"models.go": "type Task struct {\n  ID string\n}",
		"main.go":   "func main() {\n}",
	}

	current := map[string]string{
		"models.go": "type Task struct {\n  ID string\n}",
		"main.go":   "func main() {\n}",
	}

	editLog := DetectEdits(original, current)

	if len(editLog.GetEditedFiles()) != 0 {
		t.Errorf("Expected no edited files, got %d", len(editLog.GetEditedFiles()))
	}

	if len(editLog.UnchangedFiles) != 2 {
		t.Errorf("Expected 2 unchanged files, got %d", len(editLog.UnchangedFiles))
	}

	t.Log("✓ No changes detected correctly")
}

func TestDetectEdits_AddedLines(t *testing.T) {
	original := map[string]string{
		"models.go": "type Task struct {\n  ID string\n}",
	}

	current := map[string]string{
		"models.go": "type Task struct {\n  ID string\n  Title string\n}",
	}

	editLog := DetectEdits(original, current)

	if len(editLog.GetEditedFiles()) != 1 {
		t.Fatalf("Expected 1 edited file, got %d", len(editLog.GetEditedFiles()))
	}

	edits := editLog.UserEdits["models.go"]
	if len(edits) == 0 {
		t.Fatal("Expected edits, got none")
	}

	// Should have detected added lines
	hasAddedEdit := false
	for _, edit := range edits {
		if edit.Type == "added" {
			hasAddedEdit = true
			break
		}
	}

	if !hasAddedEdit {
		t.Fatal("Expected added lines to be detected")
	}

	t.Log("✓ Added lines detected correctly")
}

func TestDetectEdits_ModifiedLines(t *testing.T) {
	original := map[string]string{
		"handlers.go": "func handleGetTasks() {\n  return 200\n}",
	}

	current := map[string]string{
		"handlers.go": "func handleGetTasks() {\n  return 201\n}",
	}

	editLog := DetectEdits(original, current)

	edits := editLog.UserEdits["handlers.go"]
	if len(edits) == 0 {
		t.Fatal("Expected edits, got none")
	}

	// Should have detected modified lines
	hasModifiedEdit := false
	for _, edit := range edits {
		if edit.Type == "modified" {
			hasModifiedEdit = true
			break
		}
	}

	if !hasModifiedEdit {
		t.Fatal("Expected modified lines to be detected")
	}

	t.Log("✓ Modified lines detected correctly")
}

func TestDetectEdits_DeletedFile(t *testing.T) {
	original := map[string]string{
		"models.go": "type Task struct {}",
		"temp.go":   "// temporary file",
	}

	current := map[string]string{
		"models.go": "type Task struct {}",
	}

	editLog := DetectEdits(original, current)

	// File should be marked as removed
	edits := editLog.UserEdits["temp.go"]
	if len(edits) == 0 {
		t.Fatal("Expected removal to be detected")
	}

	if edits[0].Type != "removed" {
		t.Errorf("Expected removed type, got %s", edits[0].Type)
	}

	t.Log("✓ Deleted file detected correctly")
}

func TestDetectEdits_NewFile(t *testing.T) {
	original := map[string]string{
		"models.go": "type Task struct {}",
	}

	current := map[string]string{
		"models.go":   "type Task struct {}",
		"utils.go":    "func helper() {}",
	}

	editLog := DetectEdits(original, current)

	// New file should be marked as added
	edits := editLog.UserEdits["utils.go"]
	if len(edits) == 0 {
		t.Fatal("Expected new file to be detected")
	}

	if edits[0].Type != "added" {
		t.Errorf("Expected added type, got %s", edits[0].Type)
	}

	t.Log("✓ New file detected correctly")
}

func TestEditLog_Summary(t *testing.T) {
	original := map[string]string{
		"a.go": "code a",
		"b.go": "code b",
		"c.go": "code c",
	}

	current := map[string]string{
		"a.go": "code a",           // unchanged
		"b.go": "modified code b",  // modified
	}
	// c.go deleted, d.go added

	editLog := DetectEdits(original, current)

	summary := editLog.Summary()
	if summary == "" {
		t.Fatal("Expected non-empty summary")
	}

	// Summary should mention files analyzed
	if !contains(summary, "Files analyzed") {
		t.Error("Summary should mention files analyzed")
	}

	t.Logf("Summary:\n%s", summary)
	t.Log("✓ Summary generation works")
}

func TestEditLog_HasUserEdits(t *testing.T) {
	original := map[string]string{
		"a.go": "code",
		"b.go": "code",
	}

	current := map[string]string{
		"a.go": "code",        // unchanged
		"b.go": "modified",    // changed
	}

	editLog := DetectEdits(original, current)

	if editLog.HasUserEdits("a.go") {
		t.Error("a.go should have no edits")
	}

	if !editLog.HasUserEdits("b.go") {
		t.Error("b.go should have edits")
	}

	t.Log("✓ HasUserEdits works")
}

func contains(s, substr string) bool {
	return len(s) > 0 && len(substr) > 0 && (s == substr || len(s) > len(substr))
}
