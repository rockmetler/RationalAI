package library

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// LoadFromDisk loads patterns from the patterns/ directory structure
// Expects layout: patterns/{language}/{pattern-name}.{extension}
func (l *Library) LoadFromDisk(patternsDir string) error {
	// Check if patterns directory exists
	if _, err := os.Stat(patternsDir); os.IsNotExist(err) {
		// If patterns directory doesn't exist, patterns will remain empty
		// This is acceptable for backward compatibility
		return nil
	}

	// Walk through patterns/{language}/
	languages, err := os.ReadDir(patternsDir)
	if err != nil {
		return fmt.Errorf("failed to read patterns directory: %w", err)
	}

	for _, langDir := range languages {
		if !langDir.IsDir() {
			continue
		}

		language := langDir.Name()
		langPath := filepath.Join(patternsDir, language)

		// Load all pattern files in this language directory
		files, err := os.ReadDir(langPath)
		if err != nil {
			return fmt.Errorf("failed to read language directory %s: %w", language, err)
		}

		for _, file := range files {
			if file.IsDir() {
				continue
			}

			filename := file.Name()
			filePath := filepath.Join(langPath, filename)

			// Skip non-template files (patterns should be .tmpl or other recognized formats)
			if !strings.HasSuffix(filename, ".tmpl") &&
			   !strings.HasSuffix(filename, ".sql") {
				continue
			}

			// Extract pattern name from filename (remove .tmpl or .ext)
			// Check longer extensions first to handle .go.tmpl, .ts.tmpl, .json.tmpl, etc.
			patternName := filename
			for _, ext := range []string{".go.tmpl", ".ts.tmpl", ".py.tmpl", ".cs.tmpl", ".json.tmpl", ".csproj.tmpl", ".sql", ".txt", ".csproj", ".mod", ".tmpl"} {
				if strings.HasSuffix(patternName, ext) {
					patternName = strings.TrimSuffix(patternName, ext)
					break
				}
			}

			// Read file content
			content, err := os.ReadFile(filePath)
			if err != nil {
				return fmt.Errorf("failed to read pattern file %s: %w", filePath, err)
			}

			// Create or update snippet
			snippetID := fmt.Sprintf("%s_%s", patternName, language)
			l.snippets[snippetID] = &Snippet{
				ID:       snippetID,
				Language: language,
				Content:  string(content),
			}

			// Create pattern if it doesn't exist yet
			if l.patterns[patternName] == nil {
				// Compute complexity from template content
				complexity := computeTemplateComplexity(string(content))
				l.patterns[patternName] = &Pattern{
					ID:           patternName,
					Name:         strings.Title(strings.ReplaceAll(patternName, "_", " ")),
					Description:  fmt.Sprintf("%s pattern for %s", patternName, language),
					Snippets:     make([]string, 0),
					Dependencies: []string{},
					Metrics: PatternMetrics{
						Efficiency:          0.85,
						Readability:         0.85,
						CognitiveComplexity: complexity,
					},
				}
			}

			// Add snippet to pattern if not already there
			pattern := l.patterns[patternName]
			if !contains(pattern.Snippets, snippetID) {
				pattern.Snippets = append(pattern.Snippets, snippetID)
			}
		}

		// Also load logic gate patterns from patterns/{language}/logic/ subdirectory
		logicPath := filepath.Join(langPath, "logic")
		logicFiles, err := os.ReadDir(logicPath)
		if err == nil {
			// logic directory exists, load snippets
			for _, file := range logicFiles {
				if file.IsDir() {
					continue
				}

				filename := file.Name()
				filePath := filepath.Join(logicPath, filename)

				// Skip non-template files
				if !strings.HasSuffix(filename, ".tmpl") {
					continue
				}

				// Extract pattern name from filename (remove extension)
				patternName := filename
				for _, ext := range []string{".go.tmpl", ".ts.tmpl", ".py.tmpl", ".cs.tmpl", ".json.tmpl", ".tmpl"} {
					if strings.HasSuffix(patternName, ext) {
						patternName = strings.TrimSuffix(patternName, ext)
						break
					}
				}

				// Read file content
				content, err := os.ReadFile(filePath)
				if err != nil {
					return fmt.Errorf("failed to read logic pattern file %s: %w", filePath, err)
				}

				// Create snippet with "_logic" suffix in ID
				snippetID := fmt.Sprintf("%s_%s_logic", patternName, language)
				l.snippets[snippetID] = &Snippet{
					ID:       snippetID,
					Language: language,
					Content:  string(content),
				}

				// Create or update pattern entry for logic gate patterns
				logicPatternID := patternName + "_logic"
				if l.patterns[logicPatternID] == nil {
					l.patterns[logicPatternID] = &Pattern{
						ID:           logicPatternID,
						Name:         strings.Title(strings.ReplaceAll(patternName, "_", " ")) + " (Logic Gate)",
						Description:  fmt.Sprintf("%s logic gate pattern for %s", patternName, language),
						Snippets:     make([]string, 0),
						Dependencies: []string{},
						Metrics: PatternMetrics{
							Efficiency:  0.85,
							Readability: 0.85,
						},
					}
				}

				// Add snippet to pattern if not already there
				pattern := l.patterns[logicPatternID]
				if !contains(pattern.Snippets, snippetID) {
					pattern.Snippets = append(pattern.Snippets, snippetID)
				}
			}
		}
		// If logic directory doesn't exist, that's okay - logic patterns are optional
	}

	// Pass 3: load architectures from architectures.yaml
	archFile := filepath.Join(patternsDir, "architectures.yaml")
	if data, err := os.ReadFile(archFile); err == nil {
		l.loadArchitecturesFromYAML(data)
	}
	// If architectures.yaml doesn't exist, that's okay - built-in architectures are available

	return nil
}

// GetSnippetForLanguage retrieves a snippet for a specific pattern and language
func (l *Library) GetSnippetForLanguage(patternID, language string) *Snippet {
	snippetID := fmt.Sprintf("%s_%s", patternID, language)
	return l.GetSnippet(snippetID)
}

// loadArchitecturesFromYAML parses architectures.yaml and registers them
// YAML format:
// architectures:
//   - id: rest_simple
//     name: Simple REST API
//     verb: CRUD
//     description: ...
//     patterns: [postgres_schema, validation, ...]
func (l *Library) loadArchitecturesFromYAML(data []byte) error {
	// Parse as JSON (YAML is a superset of JSON)
	var config struct {
		Architectures []struct {
			ID          string   `json:"id"`
			Name        string   `json:"name"`
			Verb        string   `json:"verb"`
			Description string   `json:"description"`
			Patterns    []string `json:"patterns"`
		} `json:"architectures"`
	}

	// Try JSON parsing
	if err := json.Unmarshal(data, &config); err == nil {
		// Successfully parsed as JSON
		for _, arch := range config.Architectures {
			l.architectures[arch.ID] = &Architecture{
				ID:          arch.ID,
				Name:        arch.Name,
				Verb:        arch.Verb,
				Description: arch.Description,
				Patterns:    arch.Patterns,
			}
		}
		return nil
	}

	// Try YAML parsing via manual key-value extraction (simple YAML subset)
	// Parse simple key: value YAML without full parser dependency
	return l.loadArchitecturesFromSimpleYAML(string(data))
}

// loadArchitecturesFromSimpleYAML parses a simple subset of YAML
// This handles the basic structure without requiring an external YAML parser
func (l *Library) loadArchitecturesFromSimpleYAML(content string) error {
	lines := strings.Split(content, "\n")
	var currentArch *Architecture
	var inPatterns bool

	for _, line := range lines {
		line = strings.TrimSpace(line)

		// Skip empty lines and comments
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		// Detect architecture block
		if strings.HasPrefix(line, "- id:") {
			// Save previous if exists
			if currentArch != nil && currentArch.ID != "" {
				l.architectures[currentArch.ID] = currentArch
			}
			// Start new architecture
			currentArch = &Architecture{}
			inPatterns = false
			id := strings.TrimPrefix(line, "- id:")
			currentArch.ID = strings.TrimSpace(id)
			continue
		}

		if currentArch == nil {
			continue
		}

		// Parse fields
		if strings.HasPrefix(line, "name:") {
			currentArch.Name = strings.TrimSpace(strings.TrimPrefix(line, "name:"))
		} else if strings.HasPrefix(line, "verb:") {
			currentArch.Verb = strings.TrimSpace(strings.TrimPrefix(line, "verb:"))
		} else if strings.HasPrefix(line, "description:") {
			currentArch.Description = strings.TrimSpace(strings.TrimPrefix(line, "description:"))
		} else if strings.HasPrefix(line, "patterns:") {
			inPatterns = true
		} else if inPatterns && strings.HasPrefix(line, "- ") {
			pattern := strings.TrimPrefix(line, "- ")
			currentArch.Patterns = append(currentArch.Patterns, strings.TrimSpace(pattern))
		} else if inPatterns && !strings.HasPrefix(line, "-") && !strings.HasPrefix(line, " ") {
			// End of patterns block
			inPatterns = false
		}
	}

	// Save last architecture
	if currentArch != nil && currentArch.ID != "" {
		l.architectures[currentArch.ID] = currentArch
	}

	return nil
}

// computeTemplateComplexity analyzes template structure and returns complexity score 0-1
// Lower is simpler. Counts conditionals, loops, and nesting depth.
func computeTemplateComplexity(content string) float64 {
	lower := strings.ToLower(content)

	// Count complexity tokens
	ifCount := strings.Count(lower, "{{if")
	elseCount := strings.Count(lower, "{{else")
	rangeCount := strings.Count(lower, "{{range")
	withCount := strings.Count(lower, "{{with")

	// Detect nesting (rough heuristic: look for patterns like {{if...{{if)
	nestingBonus := 0
	lines := strings.Split(content, "\n")
	for i, line := range lines {
		if strings.Contains(strings.ToLower(line), "{{if") || strings.Contains(strings.ToLower(line), "{{range") {
			// Check if next non-empty lines are also conditional
			for j := i + 1; j < i+5 && j < len(lines); j++ {
				if strings.TrimSpace(lines[j]) == "" {
					continue
				}
				if strings.Contains(strings.ToLower(lines[j]), "{{if") ||
					strings.Contains(strings.ToLower(lines[j]), "{{range") {
					nestingBonus += 2
				}
				break
			}
		}
	}

	// Total complexity score
	// Base: count of control structures
	// Bonus: nesting
	totalTokens := float64(ifCount + elseCount + rangeCount + withCount + nestingBonus)

	// Normalize to 0-1 range (empirically, complex templates have 10-40 tokens)
	// Simple templates have 0-2 tokens
	complexity := totalTokens / 40.0

	// Clamp to 0-1
	if complexity > 1.0 {
		complexity = 1.0
	}
	if complexity < 0.0 {
		complexity = 0.0
	}

	return complexity
}

// helper function
func contains(slice []string, item string) bool {
	for _, s := range slice {
		if s == item {
			return true
		}
	}
	return false
}
