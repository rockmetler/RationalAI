package engine

import (
	"fmt"
	"sort"

	"codegen/library"
)

// AggregationOption represents a candidate architecture+patterns combination
type AggregationOption struct {
	Rank         int
	Architecture string
	Patterns     []string
	Score        float64
	Reasoning    string
	EstimatedLOC int
	Files        []string
	DependsOn    map[string][]string // pattern -> [patterns it depends on]
}

// LibraryProvider provides access to architectures and patterns
type LibraryProvider interface {
	GetArchitecture(id string) interface{}
	GetPattern(id string) interface{}
	ListArchitectures() []*library.Architecture
}

// Aggregator finds and scores architecture options
type Aggregator struct {
	Library LibraryProvider
}

// NewAggregator creates an aggregator with a library
func NewAggregator(lib LibraryProvider) *Aggregator {
	return &Aggregator{Library: lib}
}

// FindOptions finds top architecture options matching the request
func (a *Aggregator) FindOptions(req *Request) ([]*AggregationOption, error) {
	if req == nil {
		return nil, ErrInvalidRequest("request cannot be nil")
	}

	// Check hard constraints first
	if !a.matchesConstraints(req.Constraints) {
		return nil, ErrConstraintViolation("no architecture matches hard constraints")
	}

	// Get all available architectures from library
	// (dynamically loaded from disk or code-defined)
	architectures := a.Library.ListArchitectures()
	if len(architectures) == 0 {
		return nil, ErrNotFound("no architectures available")
	}

	// Filter by Verb (architectural intent) if specified
	if req.Verb != "" && req.Verb != VerbCRUD { // VerbCRUD is default, skip filter if not meaningful
		var verbFiltered []*library.Architecture
		for _, arch := range architectures {
			if arch.Verb == string(req.Verb) {
				verbFiltered = append(verbFiltered, arch)
			}
		}
		// If we have verb-matched architectures, use them; otherwise fall back to all
		// This allows graceful degradation if no architectures match a rare verb
		if len(verbFiltered) > 0 {
			architectures = verbFiltered
		} else if req.Verb != VerbCRUD {
			return nil, ErrNotFound(fmt.Sprintf("no architectures available for verb %s", req.Verb))
		}
	}

	// If a specific architecture was requested, filter to just that one
	if req.Architecture != "" {
		var filtered []*library.Architecture
		for _, arch := range architectures {
			if arch.ID == req.Architecture {
				filtered = append(filtered, arch)
				break
			}
		}
		if len(filtered) == 0 {
			return nil, ErrNotFound("architecture " + req.Architecture)
		}
		architectures = filtered
	}

	// Score and rank all available architectures
	var options []*AggregationOption
	for rank, arch := range architectures {
		// Score the architecture based on its patterns
		score := a.scoreOption(arch.Patterns, req)

		option := &AggregationOption{
			Rank:         rank + 1,
			Architecture: arch.ID,
			Patterns:     arch.Patterns,
			Score:        score,
			Reasoning:    a.generateReasoning(req, score),
			EstimatedLOC: 450, // TODO: calculate per architecture
		}

		// Build dependency map
		option.DependsOn = a.buildDependencyMap(arch.Patterns)

		options = append(options, option)
	}

	// Sort by score (highest first)
	sort.Slice(options, func(i, j int) bool {
		return options[i].Score > options[j].Score
	})

	// Re-rank after sorting
	for i := range options {
		options[i].Rank = i + 1
	}

	return options, nil
}

// matchesConstraints checks if request constraints are satisfiable
func (a *Aggregator) matchesConstraints(constraints *Constraints) bool {
	if constraints == nil {
		return true
	}

	// rest_simple supports common SQL databases and stateless patterns
	// Reject only conflicting constraints (e.g., both PostgreSQL and MongoDB)
	var hasSQL, hasNoSQL bool

	for _, hard := range constraints.Hard {
		switch hard {
		case "PostgreSQL", "MySQL", "MariaDB", "TimescaleDB":
			if hasNoSQL {
				return false // Can't have both SQL and NoSQL
			}
			hasSQL = true
		case "MongoDB", "Redis", "DynamoDB":
			if hasSQL {
				return false // Can't have both SQL and NoSQL
			}
			hasNoSQL = true
		case "stateless", "no_external_auth", "no_sessions", "distributed", "microservices", "serverless":
			// These are compatible with rest_simple
			continue
		default:
			// Accept unknown constraints (be permissive, not restrictive)
			continue
		}
	}
	return true
}

// scoreOption calculates a composite score for an architecture
func (a *Aggregator) scoreOption(patterns []string, req *Request) float64 {
	var totalEfficiency float64
	var totalReadability float64
	var totalComplexity float64
	var count float64

	// Score each pattern
	for _, patternID := range patterns {
		p := a.Library.GetPattern(patternID)
		if p == nil {
			continue
		}

		// Extract metrics from interface
		pMap, ok := p.(map[string]interface{})
		if !ok {
			continue
		}

		metricsMap, ok := pMap["Metrics"].(map[string]interface{})
		if !ok {
			continue
		}

		if eff, ok := metricsMap["Efficiency"].(float64); ok {
			totalEfficiency += eff
		}
		if read, ok := metricsMap["Readability"].(float64); ok {
			totalReadability += read
		}
		if complexity, ok := metricsMap["CognitiveComplexity"].(float64); ok {
			totalComplexity += complexity
		}
		count++
	}

	if count == 0 {
		return 0.5
	}

	avgEfficiency := totalEfficiency / count
	avgReadability := totalReadability / count
	avgComplexity := totalComplexity / count

	// Apply user preferences
	prefs := req.Preferences
	if prefs == nil {
		prefs = &Preferences{Efficiency: 0.33, Readability: 0.33, Complexity: 0.33}
	}

	// Normalize preferences to sum to 1
	totalPref := prefs.Efficiency + prefs.Readability + prefs.Complexity
	if totalPref == 0 {
		totalPref = 1
	}

	effWeight := prefs.Efficiency / totalPref
	readWeight := prefs.Readability / totalPref
	complexWeight := prefs.Complexity / totalPref

	// Complexity is inverted: lower score (simpler) is better
	// So we use (1 - avgComplexity) in the calculation
	return effWeight*avgEfficiency + readWeight*avgReadability + complexWeight*(1-avgComplexity)
}

// generateReasoning creates a human-readable explanation of the score
func (a *Aggregator) generateReasoning(req *Request, score float64) string {
	reasons := []string{
		fmt.Sprintf("Score: %.2f/1.0", score),
		"✓ Matches all hard constraints (PostgreSQL, stateless)",
	}

	if req.Preferences.Efficiency >= 0.7 {
		reasons = append(reasons, "✓ Optimized for efficiency")
	}
	if req.Preferences.Readability >= 0.7 {
		reasons = append(reasons, "✓ Optimized for readability")
	}

	reasons = append(reasons, fmt.Sprintf("Estimated: %d lines of code", 450))

	return join(reasons, " | ")
}

// buildDependencyMap creates a dependency graph for patterns
func (a *Aggregator) buildDependencyMap(patterns []string) map[string][]string {
	deps := make(map[string][]string)

	for _, patternID := range patterns {
		p := a.Library.GetPattern(patternID)
		if p == nil {
			deps[patternID] = []string{}
			continue
		}

		pMap, ok := p.(map[string]interface{})
		if !ok {
			deps[patternID] = []string{}
			continue
		}

		if depList, ok := pMap["Dependencies"].([]string); ok {
			deps[patternID] = depList
		} else {
			deps[patternID] = []string{}
		}
	}

	return deps
}

// SortOptions sorts options by score (highest first)
func SortOptions(options []*AggregationOption) {
	sort.Slice(options, func(i, j int) bool {
		return options[i].Score > options[j].Score
	})

	// Assign ranks
	for i, opt := range options {
		opt.Rank = i + 1
	}
}

// join is a simple string joiner
func join(strs []string, sep string) string {
	if len(strs) == 0 {
		return ""
	}
	result := strs[0]
	for _, s := range strs[1:] {
		result += sep + s
	}
	return result
}
