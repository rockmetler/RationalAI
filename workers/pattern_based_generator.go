package workers

import (
	"fmt"
	"strings"
	"text/template"

	"codegen/library"
)

// PatternBasedGenerator generates code using loaded pattern libraries
type PatternBasedGenerator struct {
	lib      *library.Library
	language string
}

// NewPatternBasedGenerator creates a generator that uses pattern libraries
func NewPatternBasedGenerator(lib *library.Library, language string) *PatternBasedGenerator {
	return &PatternBasedGenerator{
		lib:      lib,
		language: language,
	}
}

// GenerateFromPattern generates code from a pattern template
func (pg *PatternBasedGenerator) GenerateFromPattern(patternID string, data any) (string, error) {
	if pg.lib == nil {
		return "", fmt.Errorf("pattern library not initialized")
	}

	// Get snippet for this language
	snippet := pg.lib.GetSnippetForLanguage(patternID, pg.language)
	if snippet == nil {
		return "", fmt.Errorf("pattern %s not found for language %s", patternID, pg.language)
	}

	// Parse and execute template with function map
	tmpl, err := template.New(patternID).Funcs(FuncMap).Parse(snippet.Content)
	if err != nil {
		return "", fmt.Errorf("failed to parse pattern template: %w", err)
	}

	buf := &strings.Builder{}
	if err := tmpl.Execute(buf, data); err != nil {
		return "", fmt.Errorf("failed to execute pattern template: %w", err)
	}

	return buf.String(), nil
}

// GenerateModelsFromPattern generates models from pattern library
func (pg *PatternBasedGenerator) GenerateModelsFromPattern(entities any) (string, error) {
	// Convert entities to EntityContext for template rendering
	// Include logic rule rendering if library is available
	entityContexts := ConvertToEntityContextsWithLogic(entities, pg.lib, pg.language)
	return pg.GenerateFromPattern("models", map[string]any{
		"Entities": entityContexts,
	})
}

// GenerateHandlersFromPattern generates handlers from pattern library
func (pg *PatternBasedGenerator) GenerateHandlersFromPattern(endpoints any) (string, error) {
	// Convert endpoints to EndpointContext for template rendering
	endpointContexts := ConvertToEndpointContexts(endpoints)
	return pg.GenerateFromPattern("handlers", map[string]any{
		"Endpoints": endpointContexts,
	})
}

// GenerateSchemaFromPattern generates database schema from pattern library
func (pg *PatternBasedGenerator) GenerateSchemaFromPattern(entities any) (string, error) {
	// Convert entities to EntityContext for template rendering
	// Include logic rule rendering if library is available
	entityContexts := ConvertToEntityContextsWithLogic(entities, pg.lib, pg.language)
	return pg.GenerateFromPattern("schema", map[string]any{
		"Entities": entityContexts,
	})
}

// GenerateValidatorsFromPattern generates validators from pattern library
func (pg *PatternBasedGenerator) GenerateValidatorsFromPattern(entities any) (string, error) {
	// Convert entities to EntityContext for template rendering
	// Include logic rule rendering if library is available
	entityContexts := ConvertToEntityContextsWithLogic(entities, pg.lib, pg.language)
	return pg.GenerateFromPattern("validators", map[string]any{
		"Entities": entityContexts,
	})
}

// BuildContext produces the correct template data for a given pattern ID
// Used by generateFile in orchestrator to avoid duplicating per-pattern logic
func (pg *PatternBasedGenerator) BuildContext(entities any, endpoints any, patternID string) map[string]any {
	switch patternID {
	case "models", "schema", "validators":
		return map[string]any{
			"Entities": ConvertToEntityContextsWithLogic(entities, pg.lib, pg.language),
		}
	case "handlers":
		return map[string]any{
			"Endpoints": ConvertToEndpointContexts(endpoints),
		}
	default:
		return map[string]any{}
	}
}
