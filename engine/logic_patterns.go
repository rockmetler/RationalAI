package engine

// LogicPatternRegistry holds all registered logic gate patterns
type LogicPatternRegistry struct {
	patterns map[string]*LogicGatePattern
}

// NewLogicPatternRegistry creates a registry with all built-in patterns
func NewLogicPatternRegistry() *LogicPatternRegistry {
	registry := &LogicPatternRegistry{
		patterns: make(map[string]*LogicGatePattern),
	}

	// Register 6 built-in logic gate patterns
	registry.registerPattern(&LogicGatePattern{
		ID:          "simple_if",
		Description: "Single condition with no else branch",
		MinConds:    1,
		MaxConds:    1,
		HasElse:     false,
		Metrics: LogicMetrics{
			Efficiency:          0.95,
			Readability:         0.95,
			CognitiveComplexity: 0.1,
		},
	})

	registry.registerPattern(&LogicGatePattern{
		ID:          "if_else",
		Description: "Single condition with else branch",
		MinConds:    1,
		MaxConds:    1,
		HasElse:     true,
		Metrics: LogicMetrics{
			Efficiency:          0.90,
			Readability:         0.90,
			CognitiveComplexity: 0.2,
		},
	})

	registry.registerPattern(&LogicGatePattern{
		ID:          "ternary",
		Description: "Inline conditional expression (a ? b : c)",
		MinConds:    1,
		MaxConds:    1,
		HasElse:     true,
		Metrics: LogicMetrics{
			Efficiency:          0.95,
			Readability:         0.75,
			CognitiveComplexity: 0.1,
		},
	})

	registry.registerPattern(&LogicGatePattern{
		ID:          "early_return",
		Description: "Guard clause / early return on condition",
		MinConds:    1,
		MaxConds:    1,
		HasElse:     false,
		Metrics: LogicMetrics{
			Efficiency:          0.90,
			Readability:         0.95,
			CognitiveComplexity: 0.15,
		},
	})

	registry.registerPattern(&LogicGatePattern{
		ID:          "switch_case",
		Description: "Multiple discrete value conditions",
		MinConds:    2,
		MaxConds:    -1, // unlimited
		HasElse:     true,
		Metrics: LogicMetrics{
			Efficiency:          0.85,
			Readability:         0.90,
			CognitiveComplexity: 0.3,
		},
	})

	registry.registerPattern(&LogicGatePattern{
		ID:          "delegate",
		Description: "Delegate to method or strategy pattern",
		MinConds:    1,
		MaxConds:    -1, // unlimited
		HasElse:     false,
		Metrics: LogicMetrics{
			Efficiency:          0.80,
			Readability:         0.85,
			CognitiveComplexity: 0.25,
		},
	})

	return registry
}

// registerPattern adds a pattern to the registry
func (r *LogicPatternRegistry) registerPattern(pattern *LogicGatePattern) {
	r.patterns[pattern.ID] = pattern
}

// GetPattern returns a pattern by ID
func (r *LogicPatternRegistry) GetPattern(id string) *LogicGatePattern {
	return r.patterns[id]
}

// GetAll returns all registered patterns
func (r *LogicPatternRegistry) GetAll() map[string]*LogicGatePattern {
	return r.patterns
}

// GetMatcher creates a LogicPatternMatcher from this registry
func (r *LogicPatternRegistry) GetMatcher() *LogicPatternMatcher {
	return NewLogicPatternMatcher(r.patterns)
}

// GetPatternsByConditions returns patterns that can handle the given number of conditions
func (r *LogicPatternRegistry) GetPatternsByConditions(numConditions int) []*LogicGatePattern {
	var result []*LogicGatePattern

	for _, pattern := range r.patterns {
		if numConditions >= pattern.MinConds && (pattern.MaxConds == -1 || numConditions <= pattern.MaxConds) {
			result = append(result, pattern)
		}
	}

	return result
}
