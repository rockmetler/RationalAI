package library

import (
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
				l.patterns[patternName] = &Pattern{
					ID:           patternName,
					Name:         strings.Title(strings.ReplaceAll(patternName, "_", " ")),
					Description:  fmt.Sprintf("%s pattern for %s", patternName, language),
					Snippets:     make([]string, 0),
					Dependencies: []string{},
					Metrics: PatternMetrics{
						Efficiency:  0.85,
						Readability: 0.85,
					},
				}
			}

			// Add snippet to pattern if not already there
			pattern := l.patterns[patternName]
			if !contains(pattern.Snippets, snippetID) {
				pattern.Snippets = append(pattern.Snippets, snippetID)
			}
		}
	}

	return nil
}

// GetSnippetForLanguage retrieves a snippet for a specific pattern and language
func (l *Library) GetSnippetForLanguage(patternID, language string) *Snippet {
	snippetID := fmt.Sprintf("%s_%s", patternID, language)
	return l.GetSnippet(snippetID)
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
