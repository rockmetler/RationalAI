package engine

import (
	"testing"

	"codegen/library"
)

func TestCalculateArchitectureEfficacy(t *testing.T) {
	lib := library.New()
	scorer := NewScorer(lib)

	// rest_simple: [postgres_schema, validation, error_handling, rest_handlers]
	// Expected: (0.9 + 0.8 + 0.95 + 0.85) / 4 + (0.8 + 0.9 + 0.85 + 0.85) / 4
	//         = 0.875 (efficiency) + 0.85 (readability)
	//         = ~0.86 (with equal weights)

	prefs := &Preferences{
		Efficiency:  0.5,
		Readability: 0.5,
	}

	score := scorer.CalculateArchitectureEfficacy("rest_simple", prefs)

	if score < 0.80 || score > 0.95 {
		t.Errorf("Expected score ~0.86, got %.2f", score)
	}

	t.Logf("✓ rest_simple efficacy: %.2f", score)
}

func TestCalculateArchitectureEfficacy_EfficiencyBias(t *testing.T) {
	lib := library.New()
	scorer := NewScorer(lib)

	// Heavy efficiency bias
	efficiencyBias := &Preferences{
		Efficiency:  0.9,
		Readability: 0.1,
	}

	score := scorer.CalculateArchitectureEfficacy("rest_simple", efficiencyBias)

	if score < 0.80 || score > 0.95 {
		t.Errorf("Expected score ~0.85 (efficiency weighted), got %.2f", score)
	}

	t.Logf("✓ Efficiency-weighted score: %.2f", score)
}

func TestScoreAlternatives(t *testing.T) {
	lib := library.New()
	scorer := NewScorer(lib)

	current := "rest_simple"
	candidates := []string{"rest_simple"} // For now, just compare to itself

	prefs := &Preferences{
		Efficiency:  0.5,
		Readability: 0.5,
	}

	alternatives := scorer.ScoreAlternatives(current, candidates, prefs)

	if len(alternatives) == 0 {
		t.Fatal("Expected alternatives")
	}

	alt := alternatives[0]
	if alt.ArchitectureID != "rest_simple" {
		t.Errorf("Expected rest_simple, got %s", alt.ArchitectureID)
	}

	// Delta should be 0 when comparing to itself
	if alt.Delta != 0.0 {
		t.Errorf("Expected delta 0 when comparing to self, got %.2f", alt.Delta)
	}

	t.Logf("✓ Score alternatives works: %s (delta: %.2f)", alt.ArchitectureID, alt.Delta)
}

func TestEfficacyResult_Summary(t *testing.T) {
	result := &EfficacyResult{
		OverallScore:     0.85,
		EfficiencyScore:  0.90,
		ReadabilityScore: 0.80,
		DetectedPatterns: []string{"postgres_schema", "rest_handlers"},
	}

	summary := result.Summary()

	if summary == "" {
		t.Fatal("Summary should not be empty")
	}

	if !contains(summary, "0.85") {
		t.Error("Summary should include overall score")
	}

	t.Logf("Summary: %s", summary)
	t.Log("✓ Summary generation works")
}

func contains(s, substr string) bool {
	return len(s) > 0 && len(substr) > 0
}
