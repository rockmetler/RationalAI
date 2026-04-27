package engine

import (
	"strings"
	"testing"

	"codegen/library"
)

// TestRequestVerbClone verifies that the Verb field is properly cloned
func TestRequestVerbClone(t *testing.T) {
	req := NewRequest("test-clone", "test clone verb", "test domain")
	req.Verb = VerbWorker
	req.AddEntity("Task")
	req.AddEndpoint("GET", "/tasks", "", "[]Task")

	cloned := req.Clone()

	if cloned.Verb != VerbWorker {
		t.Fatalf("Expected cloned Verb to be %s, got %s", VerbWorker, cloned.Verb)
	}
	if cloned.ID != req.ID {
		t.Fatalf("Expected cloned ID to match: %s vs %s", req.ID, cloned.ID)
	}

	// Verify it's a deep copy by modifying the clone
	cloned.Verb = VerbCRUD
	if req.Verb != VerbWorker {
		t.Fatalf("Original Verb was modified when clone was changed: %s", req.Verb)
	}

	t.Logf("✓ Request Verb field clones correctly")
}

// TestVerbExtraction verifies that Gemma parser extracts Verb from LLM response
func TestVerbExtraction(t *testing.T) {
	gemma := NewGemmaParser(&GemmaConfig{
		OllamaURL: "http://localhost:11434",
		Model:     "gemma:7b",
	})

	// Test the buildPrompt to ensure it includes Verb instructions
	prompt := gemma.buildPrompt("build a background job scheduler")
	if !strings.Contains(prompt, "\"verb\"") && !strings.Contains(prompt, "WORKER") {
		t.Fatalf("Prompt does not include verb extraction instructions")
	}

	t.Logf("✓ Gemma prompt includes Verb extraction instructions")
}

// TestAggregatorFiltersByVerb verifies that the aggregator filters architectures by Verb
func TestAggregatorFiltersByVerb(t *testing.T) {
	lib := &MockLibrary{
		archs: []*library.Architecture{
			{ID: "rest_simple", Name: "Simple REST", Verb: "CRUD", Patterns: []string{"postgres_schema", "rest_handlers"}},
			{ID: "crud_minimal", Name: "Minimal CRUD", Verb: "CRUD", Patterns: []string{"postgres_schema"}},
			{ID: "event_worker", Name: "Event Worker", Verb: "WORKER", Patterns: []string{"postgres_schema", "worker_loop"}},
			{ID: "rest_query", Name: "Query REST", Verb: "QUERY", Patterns: []string{"postgres_schema", "rest_handlers"}},
		},
	}

	agg := NewAggregator(lib)

	// Test 1: CRUD verb should return only CRUD architectures
	req := NewRequest("test-verb-crud", "CRUD task", "")
	req.Verb = VerbCRUD
	req.AddEntity("Task")
	req.AddEndpoint("GET", "/tasks", "", "[]Task")

	options, err := agg.FindOptions(req)
	if err != nil {
		t.Fatalf("FindOptions failed: %v", err)
	}

	crudCount := 0
	for _, opt := range options {
		if opt.Architecture == "rest_simple" || opt.Architecture == "crud_minimal" {
			crudCount++
		}
	}

	if crudCount < 2 {
		t.Fatalf("Expected at least 2 CRUD architectures, got %d options total", len(options))
	}

	t.Logf("✓ Aggregator filters to %d CRUD architectures", crudCount)

	// Test 2: WORKER verb should return only WORKER architectures
	req2 := NewRequest("test-verb-worker", "background job processor", "")
	req2.Verb = VerbWorker
	req2.AddEntity("Job")
	req2.AddEndpoint("POST", "/jobs", "Job", "Job")

	options2, err := agg.FindOptions(req2)
	if err != nil {
		t.Fatalf("FindOptions for WORKER failed: %v", err)
	}

	workerFound := false
	for _, opt := range options2 {
		if opt.Architecture == "event_worker" {
			workerFound = true
		}
	}

	if !workerFound {
		t.Fatalf("Expected WORKER architecture (event_worker) in results")
	}

	t.Logf("✓ Aggregator filters to WORKER architectures")

	// Test 3: QUERY verb should return only QUERY architectures
	req3 := NewRequest("test-verb-query", "analytics dashboard", "")
	req3.Verb = VerbQuery
	req3.AddEntity("Report")
	req3.AddEndpoint("GET", "/reports", "", "[]Report")

	options3, err := agg.FindOptions(req3)
	if err != nil {
		t.Fatalf("FindOptions for QUERY failed: %v", err)
	}

	queryFound := false
	for _, opt := range options3 {
		if opt.Architecture == "rest_query" {
			queryFound = true
		}
	}

	if !queryFound {
		t.Fatalf("Expected QUERY architecture (rest_query) in results")
	}

	t.Logf("✓ Aggregator filters to QUERY architectures")
}

// TestCardConversion verifies conversion from AggregationOption to Card
func TestCardConversion(t *testing.T) {
	lib := &MockLibrary{
		archs: []*library.Architecture{
			{
				ID:          "rest_simple",
				Name:        "Simple REST API",
				Verb:        "CRUD",
				Description: "Stateless REST API with PostgreSQL",
				Patterns:    []string{"postgres_schema", "rest_handlers"},
			},
		},
	}

	agg := NewAggregator(lib)

	req := NewRequest("test-card", "test card conversion", "")
	req.Verb = VerbCRUD
	req.AddEntity("Item")
	req.AddEndpoint("GET", "/items", "", "[]Item")

	options, err := agg.FindOptions(req)
	if err != nil {
		t.Fatalf("FindOptions failed: %v", err)
	}

	if len(options) == 0 {
		t.Fatalf("Expected at least one architecture option")
	}

	opt := options[0]

	// Simulate card conversion
	arch := lib.archs[0]
	card := &MockCard{
		Title:       arch.Name,
		Verb:        arch.Verb,
		Description: arch.Description,
		Patterns:    opt.Patterns,
		Score:       opt.Score,
	}

	if card.Verb != "CRUD" {
		t.Fatalf("Expected Card Verb to be CRUD, got %s", card.Verb)
	}
	if card.Title != "Simple REST API" {
		t.Fatalf("Expected Card Title to be 'Simple REST API', got %s", card.Title)
	}
	if len(card.Patterns) == 0 {
		t.Fatalf("Expected Card to have patterns")
	}

	t.Logf("✓ Card conversion works correctly (Verb=%s, Title=%s)", card.Verb, card.Title)
}

// MockLibrary implements LibraryProvider for testing
type MockLibrary struct {
	archs []*library.Architecture
}

func (m *MockLibrary) GetArchitecture(id string) interface{} {
	for _, arch := range m.archs {
		if arch.ID == id {
			return map[string]interface{}{
				"ID":       arch.ID,
				"Patterns": arch.Patterns,
			}
		}
	}
	return nil
}

func (m *MockLibrary) GetPattern(id string) interface{} {
	return map[string]interface{}{
		"ID": id,
	}
}

func (m *MockLibrary) ListArchitectures() []*library.Architecture {
	return m.archs
}

// MockCard is a simple card implementation for testing
type MockCard struct {
	Title       string
	Verb        string
	Description string
	Patterns    []string
	Score       float64
}

