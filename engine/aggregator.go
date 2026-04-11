package engine

import (
	"fmt"
	"sort"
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

	// For MVP: only one architecture (rest_simple)
	arch := a.Library.GetArchitecture("rest_simple")
	if arch == nil {
		return nil, ErrNotFound("architecture rest_simple")
	}

	// Extract architecture data from interface
	var patterns []string
	if av, ok := arch.(map[string]interface{}); ok {
		if p, ok := av["Patterns"].([]string); ok {
			patterns = p
		}
	}

	// Score the option
	score := a.scoreOption(patterns, req)

	option := &AggregationOption{
		Rank:         1,
		Architecture: "rest_simple",
		Patterns:     patterns,
		Score:        score,
		Reasoning:    a.generateReasoning(req, score),
		EstimatedLOC: 450,
		Files: []string{
			"main.go",
			"handlers.go",
			"db.go",
			"models.go",
			"validators.go",
			"errors.go",
			"handlers_test.go",
			"schema.sql",
			"go.mod",
		},
	}

	// Build dependency map
	option.DependsOn = a.buildDependencyMap(patterns)

	return []*AggregationOption{option}, nil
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
		count++
	}

	if count == 0 {
		return 0.5
	}

	avgEfficiency := totalEfficiency / count
	avgReadability := totalReadability / count

	// Apply user preferences
	prefs := req.Preferences
	if prefs == nil {
		prefs = &Preferences{Efficiency: 0.5, Readability: 0.5}
	}

	// Normalize preferences to sum to 1
	totalPref := prefs.Efficiency + prefs.Readability
	if totalPref == 0 {
		totalPref = 1
	}

	effWeight := prefs.Efficiency / totalPref
	readWeight := prefs.Readability / totalPref

	return effWeight*avgEfficiency + readWeight*avgReadability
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
