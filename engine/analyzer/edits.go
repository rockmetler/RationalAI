package analyzer

import (
	"fmt"
	"strings"
)

// EditLog tracks what a user changed in generated code
type EditLog struct {
	// Original generated code (from git or .rational/)
	Original map[string]string

	// Current code (possibly edited by user)
	Current map[string]string

	// Changes detected for each file
	UserEdits map[string][]*Edit

	// Files that weren't modified
	UnchangedFiles []string
}

// Edit represents a change in a file
type Edit struct {
	Type    string // "added", "modified", "removed"
	Lines   []int  // Line numbers affected
	Content string // The changed content (for debugging)
}

// DetectEdits compares original generated code with current code
// Returns an EditLog showing what user changed
func DetectEdits(original map[string]string, current map[string]string) *EditLog {
	editLog := &EditLog{
		Original:       original,
		Current:        current,
		UserEdits:      make(map[string][]*Edit),
		UnchangedFiles: make([]string, 0),
	}

	// Compare each file
	for filename, origCode := range original {
		currCode, exists := current[filename]
		if !exists {
			// File was deleted
			editLog.UserEdits[filename] = []*Edit{
				{
					Type: "removed",
					Lines: []int{},
				},
			}
			continue
		}

		if origCode == currCode {
			// No changes
			editLog.UnchangedFiles = append(editLog.UnchangedFiles, filename)
			editLog.UserEdits[filename] = []*Edit{}
			continue
		}

		// File was edited - compute diff
		edits := computeLineDiff(origCode, currCode, filename)
		editLog.UserEdits[filename] = edits
	}

	// Check for new files (in current but not in original)
	for filename, currCode := range current {
		if _, exists := original[filename]; !exists {
			// New file added by user (or generated separately)
			editLog.UserEdits[filename] = []*Edit{
				{
					Type: "added",
					Lines: []int{},
					Content: currCode,
				},
			}
		}
	}

	return editLog
}

// computeLineDiff computes line-by-line differences
// Simple diff algorithm: identify added, removed, modified lines
func computeLineDiff(orig, curr string, filename string) []*Edit {
	origLines := strings.Split(orig, "\n")
	currLines := strings.Split(curr, "\n")

	edits := make([]*Edit, 0)

	// Simple line-by-line diff (not full diff algorithm)
	// For now, just track which lines differ
	// In production, would use a real diff library

	maxLines := len(origLines)
	if len(currLines) > maxLines {
		maxLines = len(currLines)
	}

	modifiedLines := make([]int, 0)
	addedLines := make([]int, 0)
	removedLines := make([]int, 0)

	for i := 0; i < maxLines; i++ {
		origLine := ""
		if i < len(origLines) {
			origLine = origLines[i]
		}

		currLine := ""
		if i < len(currLines) {
			currLine = currLines[i]
		}

		if origLine != currLine {
			if i >= len(origLines) {
				// Added line
				addedLines = append(addedLines, i+1)
			} else if i >= len(currLines) {
				// Removed line
				removedLines = append(removedLines, i+1)
			} else {
				// Modified line
				modifiedLines = append(modifiedLines, i+1)
			}
		}
	}

	// Create Edit records
	if len(addedLines) > 0 {
		edits = append(edits, &Edit{
			Type:  "added",
			Lines: addedLines,
		})
	}

	if len(modifiedLines) > 0 {
		edits = append(edits, &Edit{
			Type:  "modified",
			Lines: modifiedLines,
		})
	}

	if len(removedLines) > 0 {
		edits = append(edits, &Edit{
			Type:  "removed",
			Lines: removedLines,
		})
	}

	return edits
}

// HasUserEdits checks if a file has user modifications
func (e *EditLog) HasUserEdits(filename string) bool {
	edits, exists := e.UserEdits[filename]
	if !exists {
		return false
	}
	return len(edits) > 0
}

// GetEditedFiles returns list of files with user changes
func (e *EditLog) GetEditedFiles() []string {
	edited := make([]string, 0)
	for filename, edits := range e.UserEdits {
		if len(edits) > 0 {
			edited = append(edited, filename)
		}
	}
	return edited
}

// Summary returns a human-readable summary of changes
func (e *EditLog) Summary() string {
	var sb strings.Builder

	sb.WriteString(fmt.Sprintf("Files analyzed: %d\n", len(e.Original)+len(e.Current)))
	sb.WriteString(fmt.Sprintf("Unchanged: %d\n", len(e.UnchangedFiles)))
	sb.WriteString(fmt.Sprintf("Modified: %d\n", len(e.GetEditedFiles())))

	for _, filename := range e.GetEditedFiles() {
		edits := e.UserEdits[filename]
		sb.WriteString(fmt.Sprintf("  %s: %d changes\n", filename, len(edits)))
		for _, edit := range edits {
			sb.WriteString(fmt.Sprintf("    - %s lines: %v\n", edit.Type, edit.Lines))
		}
	}

	return sb.String()
}
