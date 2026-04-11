package engine

import (
	"fmt"
	"math"

	"codegen/library"
)

// Scorer calculates architecture efficacy based on detected patterns
type Scorer struct {
	Library *library.Library
}

// NewScorer creates a new architecture scorer
func NewScorer(lib *library.Library) *Scorer {
	return &Scorer{Library: lib}
}

// EfficacyResult holds the calculated efficacy and breakdown
type EfficacyResult struct {
	OverallScore float64                // 0-1, weighted average
	EfficiencyScore float64             // 0-1, speed/throughput
	ReadabilityScore float64            // 0-1, code clarity
	PatternScores map[string]float64   // pattern -> score
	DetectedPatterns []string          // patterns identified
	UserWeights *Preferences            // how user weighted efficiency vs readability
}

// SnippetMatchRef is a reference to a matched snippet (from analyzer package)
type SnippetMatchRef struct {
	SnippetID  string
	Confidence float64
}

// CalculateEfficacy scores the current architecture from detected patterns
func (s *Scorer) CalculateEfficacy(matches []*SnippetMatchRef, prefs *Preferences) *EfficacyResult {
	result := &EfficacyResult{
		PatternScores:    make(map[string]float64),
		DetectedPatterns: []string{},
		UserWeights:      prefs,
	}

	if len(matches) == 0 {
		return result // No patterns detected
	}

	// Infer patterns from matched snippets
	// Map snippet → pattern (this is a best guess)
	patternScores := make(map[string]float64)
	patternCounts := make(map[string]int)

	for _, match := range matches {
		pattern := s.inferPatternFromSnippet(match.SnippetID)
		if pattern == "" {
			continue
		}

		// Get pattern metrics from library
		patternObj := s.getPattern(pattern)
		if patternObj == nil {
			continue
		}

		// Accumulate pattern scores
		patternScores[pattern] += patternObj.Metrics.Efficiency + patternObj.Metrics.Readability
		patternCounts[pattern]++
		result.DetectedPatterns = append(result.DetectedPatterns, pattern)
	}

	// Calculate average scores by pattern
	efficiencyTotal := 0.0
	readabilityTotal := 0.0
	patternCount := 0

	for pattern, score := range patternScores {
		count := patternCounts[pattern]
		avg := score / float64(count*2) // 2 metrics per pattern

		result.PatternScores[pattern] = avg

		// Sum for overall calculation
		patternObj := s.getPattern(pattern)
		if patternObj != nil {
			efficiencyTotal += patternObj.Metrics.Efficiency
			readabilityTotal += patternObj.Metrics.Readability
			patternCount++
		}
	}

	// Calculate weighted averages
	if patternCount > 0 {
		result.EfficiencyScore = efficiencyTotal / float64(patternCount)
		result.ReadabilityScore = readabilityTotal / float64(patternCount)
	}

	// Combine with user preferences
	result.OverallScore = s.weightScores(
		result.EfficiencyScore,
		result.ReadabilityScore,
		prefs,
	)

	return result
}

// CalculateArchitectureEfficacy scores a complete architecture
func (s *Scorer) CalculateArchitectureEfficacy(archID string, prefs *Preferences) float64 {
	// Get architecture from library
	arch := s.Library.GetArchitecture(archID)
	if arch == nil {
		return 0.0
	}

	// Convert to map to access patterns
	archMap, ok := arch.(map[string]interface{})
	if !ok {
		return 0.0
	}

	patterns, ok := archMap["Patterns"].([]string)
	if !ok {
		return 0.0
	}

	// Score all patterns in architecture
	efficiencyTotal := 0.0
	readabilityTotal := 0.0

	for _, patternID := range patterns {
		pattern := s.getPattern(patternID)
		if pattern == nil {
			continue
		}

		efficiencyTotal += pattern.Metrics.Efficiency
		readabilityTotal += pattern.Metrics.Readability
	}

	if len(patterns) == 0 {
		return 0.0
	}

	efficiencyAvg := efficiencyTotal / float64(len(patterns))
	readabilityAvg := readabilityTotal / float64(len(patterns))

	return s.weightScores(efficiencyAvg, readabilityAvg, prefs)
}

// ScoreAlternatives compares multiple architectures and ranks them
func (s *Scorer) ScoreAlternatives(current string, candidates []string, prefs *Preferences) []*AlternativeScore {
	currentScore := s.CalculateArchitectureEfficacy(current, prefs)

	alternatives := make([]*AlternativeScore, len(candidates))

	for i, archID := range candidates {
		score := s.CalculateArchitectureEfficacy(archID, prefs)
		delta := score - currentScore

		alternatives[i] = &AlternativeScore{
			ArchitectureID: archID,
			Score:          score,
			Delta:          delta,
			BetterThanCurrent: delta > 0.0,
			Improvement:    fmt.Sprintf("%.2f", delta),
		}
	}

	// Sort by delta (best improvements first)
	sortAlternativesByDelta(alternatives)

	return alternatives
}

// AlternativeScore represents a candidate architecture's score
type AlternativeScore struct {
	ArchitectureID string
	Score          float64
	Delta          float64 // vs current
	BetterThanCurrent bool
	Improvement    string // human-readable delta
}

// Helper methods

func (s *Scorer) inferPatternFromSnippet(snippetID string) string {
	// Map snippets to patterns
	snippetToPattern := map[string]string{
		"db_connection": "postgres_schema",
		"db_models":     "postgres_schema",
		"rest_handler":  "rest_handlers",
		"rest_router":   "rest_handlers",
		"rest_main":     "rest_handlers",
		"validators":    "validation",
		"errors":        "error_handling",
	}

	if pattern, ok := snippetToPattern[snippetID]; ok {
		return pattern
	}
	return ""
}

func (s *Scorer) getPattern(patternID string) *library.Pattern {
	// This is a hack - we don't have direct pattern access from library interface
	// For now, hardcode known patterns
	patterns := map[string]*library.Pattern{
		"postgres_schema": {
			ID:   "postgres_schema",
			Name: "PostgreSQL Schema",
			Metrics: library.PatternMetrics{
				Efficiency:  0.9,
				Readability: 0.8,
			},
		},
		"rest_handlers": {
			ID:   "rest_handlers",
			Name: "REST Handlers",
			Metrics: library.PatternMetrics{
				Efficiency:  0.85,
				Readability: 0.85,
			},
		},
		"validation": {
			ID:   "validation",
			Name: "Input Validation",
			Metrics: library.PatternMetrics{
				Efficiency:  0.8,
				Readability: 0.9,
			},
		},
		"error_handling": {
			ID:   "error_handling",
			Name: "Error Handling",
			Metrics: library.PatternMetrics{
				Efficiency:  0.95,
				Readability: 0.85,
			},
		},
	}

	return patterns[patternID]
}

func (s *Scorer) weightScores(efficiency, readability float64, prefs *Preferences) float64 {
	if prefs == nil {
		// Default 50/50 if no preferences
		return (efficiency + readability) / 2.0
	}

	// Normalize preferences (should sum to ~1.0)
	totalWeight := prefs.Efficiency + prefs.Readability
	if totalWeight == 0 {
		totalWeight = 1.0
	}

	effWeight := prefs.Efficiency / totalWeight
	readWeight := prefs.Readability / totalWeight

	// Weighted average
	score := (efficiency * effWeight) + (readability * readWeight)

	// Clamp to 0-1
	return math.Max(0.0, math.Min(1.0, score))
}

// Sort alternatives by delta (highest improvement first)
func sortAlternativesByDelta(alts []*AlternativeScore) {
	for i := 0; i < len(alts); i++ {
		for j := i + 1; j < len(alts); j++ {
			if alts[j].Delta > alts[i].Delta {
				alts[i], alts[j] = alts[j], alts[i]
			}
		}
	}
}

// Summary returns a human-readable efficacy summary
func (r *EfficacyResult) Summary() string {
	return fmt.Sprintf(
		"Architecture Efficacy: %.2f (Efficiency: %.2f, Readability: %.2f)\nPatterns: %v",
		r.OverallScore, r.EfficiencyScore, r.ReadabilityScore, r.DetectedPatterns,
	)
}
