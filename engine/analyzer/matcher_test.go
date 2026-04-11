package analyzer

import (
	"testing"

	"codegen/library"
)

// TestSnippetMatching_DBModels_ExactMatch
// Test 1: Can we match generated code back to its snippet?
func TestSnippetMatching_DBModels_ExactMatch(t *testing.T) {
	lib := library.New()
	analyzer := NewAnalyzer(lib)

	// For now, hardcode what we expect from db_models snippet
	// Real test will use workers.GenerateModels()
	generatedCode := `package main

type Task struct {
	Id     string ` + "`json:\"id\"`" + `
	Title  string ` + "`json:\"title\"`" + `
	Status string ` + "`json:\"status\"`" + `
}
`

	// 2. Try to match this code back to a snippet
	matches, err := analyzer.MatchSnippets(generatedCode, "models.go")
	if err != nil {
		t.Fatalf("MatchSnippets failed: %v", err)
	}

	// 3. Assert: best match should be db_models with high confidence
	if len(matches) == 0 {
		t.Fatal("Expected matches, got none")
	}

	bestMatch := matches[0]
	if bestMatch.SnippetID != "db_models" {
		t.Errorf("Expected db_models snippet, got %s", bestMatch.SnippetID)
	}

	if bestMatch.Confidence < 0.90 {
		t.Errorf("Expected high confidence (>0.90), got %.2f", bestMatch.Confidence)
	}

	// 4. Assert: can extract parameters
	if bestMatch.Parameters["EntityName"] != "Task" {
		t.Errorf("Expected EntityName=Task, got %v", bestMatch.Parameters["EntityName"])
	}

	t.Logf("✓ Matched db_models with confidence %.2f", bestMatch.Confidence)
}

// TestSnippetMatching_WithUserFormatting
// Test 2: Match code that's been reformatted by user (different spacing, comments)
func TestSnippetMatching_WithUserFormatting(t *testing.T) {
	lib := library.New()
	analyzer := NewAnalyzer(lib)

	// Same code but with user formatting
	userFormattedCode := `package main

// Task represents a task in the system
type Task struct {
	// Unique identifier
	Id string ` + "`json:\"id\"`" + `

	// Task title
	Title string ` + "`json:\"title\"`" + `

	// Current status: todo, in_progress, done
	Status string ` + "`json:\"status\"`" + `
}
`

	matches, err := analyzer.MatchSnippets(userFormattedCode, "models.go")
	if err != nil {
		t.Fatalf("MatchSnippets failed: %v", err)
	}

	if len(matches) == 0 {
		t.Fatal("Expected matches despite user formatting, got none")
	}

	bestMatch := matches[0]
	if bestMatch.SnippetID != "db_models" {
		t.Errorf("Expected db_models snippet, got %s", bestMatch.SnippetID)
	}

	if bestMatch.Confidence < 0.80 {
		t.Errorf("Expected decent confidence (>0.80) despite formatting, got %.2f", bestMatch.Confidence)
	}

	t.Logf("✓ Matched db_models with formatting variations: confidence %.2f", bestMatch.Confidence)
}

// TestSnippetMatching_WithUserEdits
// Test 3: Match code where user has added a custom field
func TestSnippetMatching_WithUserEdits(t *testing.T) {
	lib := library.New()
	analyzer := NewAnalyzer(lib)

	// User added Priority field
	userEditedCode := `package main

type Task struct {
	Id       string ` + "`json:\"id\"`" + `
	Title    string ` + "`json:\"title\"`" + `
	Status   string ` + "`json:\"status\"`" + `
	Priority int    ` + "`json:\"priority\"`" + ` // User added this
}
`

	matches, err := analyzer.MatchSnippets(userEditedCode, "models.go")
	if err != nil {
		t.Fatalf("MatchSnippets failed: %v", err)
	}

	if len(matches) == 0 {
		t.Fatal("Expected matches despite user edits, got none")
	}

	bestMatch := matches[0]
	if bestMatch.SnippetID != "db_models" {
		t.Errorf("Expected db_models snippet, got %s", bestMatch.SnippetID)
	}

	// Lower confidence but should still match
	if bestMatch.Confidence < 0.70 {
		t.Errorf("Expected moderate confidence (>0.70) despite user edits, got %.2f", bestMatch.Confidence)
	}

	t.Logf("✓ Matched db_models with user edits: confidence %.2f", bestMatch.Confidence)
}

// TestSnippetMatching_RestHandler_Exact
// Test 4: Match REST handler snippet
func TestSnippetMatching_RestHandler_Exact(t *testing.T) {
	lib := library.New()
	analyzer := NewAnalyzer(lib)

	// Snippet: rest_handler (generates HTTP handlers)
	handlerCode := `package main

import (
	"encoding/json"
	"net/http"
	"log"
)

func handleGetTasks(w http.ResponseWriter, r *http.Request) {
	if r.Method != "GET" {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	log.Printf("%s %s", r.Method, r.URL.Path)
	w.Header().Set("Content-Type", "application/json")

	// TODO: implement GET /tasks
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
}

func handleCreateTask(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	log.Printf("%s %s", r.Method, r.URL.Path)
	w.Header().Set("Content-Type", "application/json")

	// TODO: implement POST /tasks
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
}
`

	matches, err := analyzer.MatchSnippets(handlerCode, "handlers.go")
	if err != nil {
		t.Fatalf("MatchSnippets failed: %v", err)
	}

	if len(matches) == 0 {
		t.Fatal("Expected matches for rest_handler, got none")
	}

	bestMatch := matches[0]
	if bestMatch.SnippetID != "rest_handler" {
		t.Errorf("Expected rest_handler snippet, got %s", bestMatch.SnippetID)
	}

	if bestMatch.Confidence < 0.90 {
		t.Errorf("Expected high confidence (>0.90), got %.2f", bestMatch.Confidence)
	}

	t.Logf("✓ Matched rest_handler with confidence %.2f", bestMatch.Confidence)
}

// TestSnippetMatching_NoFalsePositives
// Test 5: Don't match unrelated code
func TestSnippetMatching_NoFalsePositives(t *testing.T) {
	lib := library.New()
	analyzer := NewAnalyzer(lib)

	// Completely unrelated code
	unrelatedCode := `package main

import "fmt"

func main() {
	fmt.Println("Hello, World!")
}
`

	matches, err := analyzer.MatchSnippets(unrelatedCode, "main.go")
	if err != nil {
		t.Fatalf("MatchSnippets failed: %v", err)
	}

	// Should either have no matches or very low confidence
	if len(matches) > 0 && matches[0].Confidence > 0.50 {
		t.Errorf("Expected no high-confidence match for unrelated code, got %s with %.2f", matches[0].SnippetID, matches[0].Confidence)
	}

	t.Logf("✓ No false positive matches for unrelated code")
}

// TestTemplateAnalysis
// Understand what each snippet template actually outputs
func TestTemplateAnalysis(t *testing.T) {
	lib := library.New()
	analyzer := NewAnalyzer(lib)

	snippets := []string{"db_models", "rest_handler", "validators", "errors"}

	for _, snippetID := range snippets {
		snippet := lib.GetSnippet(snippetID)
		if snippet == nil {
			t.Skipf("Snippet %s not found in library", snippetID)
		}

		structure, err := analyzer.AnalyzeTemplateStructure(snippet)
		if err != nil {
			t.Errorf("Failed to analyze %s: %v", snippetID, err)
			continue
		}

		t.Logf("Snippet %s: expects_structs=%v, expects_functions=%v, template_fields=%v",
			structure.SnippetID, structure.ExpectsStructs, structure.ExpectsFunctions, structure.TemplateFields)
	}
}

// BenchmarkSnippetMatching
// How fast is matching? (informational)
func BenchmarkSnippetMatching(b *testing.B) {
	lib := library.New()
	analyzer := NewAnalyzer(lib)

	generatedCode := `package main

type Task struct {
	Id     string ` + "`json:\"id\"`" + `
	Title  string ` + "`json:\"title\"`" + `
	Status string ` + "`json:\"status\"`" + `
}
`

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = analyzer.MatchSnippets(generatedCode, "models.go")
	}
}
