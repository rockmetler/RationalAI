package analyzer

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"regexp"
	"strings"

	"codegen/library"
)

// Analyzer reverses code back to Request using library snippets as grammar
type Analyzer struct {
	Library *library.Library
}

// NewAnalyzer creates a new code analyzer
func NewAnalyzer(lib *library.Library) *Analyzer {
	return &Analyzer{Library: lib}
}

// SnippetMatch represents a code block matched to a snippet
type SnippetMatch struct {
	SnippetID  string
	Confidence float64                 // 0-1, how confident is the match
	Parameters map[string]interface{}  // extracted {{.Field}} values
	Filename   string                  // which file this came from
}

// MatchSnippets identifies which snippet produced a code block
// Returns ranked list of matches (highest confidence first)
func (a *Analyzer) MatchSnippets(code string, filename string) ([]*SnippetMatch, error) {
	// Parse the code as Go
	fset := token.NewFileSet()
	astFile, err := parser.ParseFile(fset, filename, code, parser.ParseComments)
	if err != nil {
		return nil, fmt.Errorf("failed to parse code: %w", err)
	}

	// Extract structure from code
	codeStruct := a.extractCodeStructure(astFile)

	// Try to match against each snippet in the library
	var matches []*SnippetMatch

	// Iterate through all snippets in library
	// For db_models, rest_handler, validators, errors, etc.
	snippetIDs := []string{"db_models", "rest_handler", "validators", "errors", "db_connection", "rest_router", "rest_main"}

	for _, snippetID := range snippetIDs {
		snippet := a.Library.GetSnippet(snippetID)
		if snippet == nil {
			continue
		}

		// Analyze what this snippet template is expected to produce
		templateStruct, err := a.AnalyzeTemplateStructure(snippet)
		if err != nil {
			continue
		}

		// Score how well the code matches this template
		confidence := a.computeConfidence(codeStruct, templateStruct, code, snippet)

		// Only include matches with meaningful confidence
		if confidence > 0.5 {
			// Try to extract parameters if confident enough
			params := make(map[string]interface{})
			if confidence > 0.65 {
				params, _ = a.extractParameters(code, snippet, codeStruct)
			}

			matches = append(matches, &SnippetMatch{
				SnippetID:  snippetID,
				Confidence: confidence,
				Parameters: params,
				Filename:   filename,
			})
		}
	}

	// Sort by confidence (highest first)
	sortMatchesByConfidence(matches)

	return matches, nil
}

// CodeStructure represents the structure of parsed Go code
type CodeStructure struct {
	// Type definitions found (struct names)
	TypeDefs []string

	// Functions found (function names)
	Functions []string

	// Imports found (package names)
	Imports []string

	// Field count in each type
	FieldCounts map[string]int

	// Field names in each type (for comparison)
	FieldNames map[string][]string

	// Whether code has specific patterns
	HasRanges    bool
	HasConditionals bool
	HasPackageMain bool
}

// extractCodeStructure analyzes the AST to get high-level structure
func (a *Analyzer) extractCodeStructure(astFile *ast.File) *CodeStructure {
	cs := &CodeStructure{
		TypeDefs:       []string{},
		Functions:      []string{},
		Imports:        []string{},
		FieldCounts:    make(map[string]int),
		FieldNames:     make(map[string][]string),
		HasPackageMain: astFile.Name.Name == "main",
	}

	// Walk the AST and collect structures
	for _, decl := range astFile.Decls {
		switch d := decl.(type) {
		case *ast.GenDecl:
			// Type declarations, imports, etc.
			for _, spec := range d.Specs {
				switch s := spec.(type) {
				case *ast.TypeSpec:
					// Type definition
					cs.TypeDefs = append(cs.TypeDefs, s.Name.Name)

					// If it's a struct, count fields
					if st, ok := s.Type.(*ast.StructType); ok {
						fieldCount := 0
						fieldNames := []string{}
						if st.Fields != nil {
							fieldCount = len(st.Fields.List)
							for _, field := range st.Fields.List {
								if len(field.Names) > 0 {
									fieldNames = append(fieldNames, field.Names[0].Name)
								}
							}
						}
						cs.FieldCounts[s.Name.Name] = fieldCount
						cs.FieldNames[s.Name.Name] = fieldNames
					}

				case *ast.ImportSpec:
					// Import statement
					path := strings.Trim(s.Path.Value, "\"")
					cs.Imports = append(cs.Imports, path)
				}
			}

		case *ast.FuncDecl:
			// Function declaration
			cs.Functions = append(cs.Functions, d.Name.Name)
		}
	}

	return cs
}

// TemplateStructure represents what a template is expected to produce
type TemplateStructure struct {
	SnippetID string
	// Expected patterns in template
	ExpectsStructs    bool
	ExpectsFunctions  bool
	ExpectsRanges     bool
	ExpectsConditionals bool
	// Template fields referenced
	TemplateFields []string
}

// AnalyzeTemplateStructure examines a template to understand its output
func (a *Analyzer) AnalyzeTemplateStructure(snippet *library.Snippet) (*TemplateStructure, error) {
	ts := &TemplateStructure{
		SnippetID:      snippet.ID,
		TemplateFields: []string{},
	}

	content := snippet.Content

	// Look for patterns in the template
	if strings.Contains(content, "type ") && strings.Contains(content, "struct") {
		ts.ExpectsStructs = true
	}

	if strings.Contains(content, "func ") {
		ts.ExpectsFunctions = true
	}

	if strings.Contains(content, "{{range") {
		ts.ExpectsRanges = true
	}

	if strings.Contains(content, "{{if") {
		ts.ExpectsConditionals = true
	}

	// Extract template field references {{.FieldName}}
	re := regexp.MustCompile(`{{\s*\.(\w+)`)
	matches := re.FindAllStringSubmatch(content, -1)
	for _, match := range matches {
		if len(match) > 1 {
			ts.TemplateFields = append(ts.TemplateFields, match[1])
		}
	}

	return ts, nil
}

// computeConfidence scores how well code matches a template
func (a *Analyzer) computeConfidence(code *CodeStructure, template *TemplateStructure, codeText string, snippet *library.Snippet) float64 {
	score := 0.0

	// Snippet-specific matching logic (most reliable)
	// Only assign high confidence for specific, unambiguous patterns

	switch snippet.ID {
	case "db_models":
		// Expects: struct definitions with json tags
		if len(code.TypeDefs) > 0 && strings.Contains(codeText, "json:") {
			score = 0.95 // High confidence for exact match
		} else if len(code.TypeDefs) > 0 && strings.Contains(codeText, "type ") {
			score = 0.75 // Still likely if structs exist
		}

	case "rest_handler":
		// Expects: handler functions, http.ResponseWriter parameter
		if strings.Contains(codeText, "http.ResponseWriter") && strings.Contains(codeText, "func handle") {
			score = 0.95
		} else if strings.Contains(codeText, "http.ResponseWriter") {
			score = 0.90
		}

	case "validators":
		// Expects: Validate functions with specific pattern
		if strings.Contains(codeText, "func Validate") && len(code.Functions) > 0 {
			score = 0.95
		}

	case "errors":
		// Expects: AppError type definition
		if strings.Contains(codeText, "type AppError") && strings.Contains(codeText, "AppError struct") {
			score = 0.95
		}

	case "db_connection":
		// Expects: sql.DB and init function
		if strings.Contains(codeText, "var db *sql.DB") && strings.Contains(codeText, "sql.Open") {
			score = 0.95
		}

	case "rest_router":
		// Expects: setupRoutes function with specific pattern
		if strings.Contains(codeText, "func setupRoutes") && strings.Contains(codeText, "http.HandleFunc") {
			score = 0.95
		}

	case "rest_main":
		// Expects: main function with REST API specific patterns
		if code.HasPackageMain &&
			(strings.Contains(codeText, "setupRoutes()") && strings.Contains(codeText, "ListenAndServe")) {
			score = 0.95
		} else if code.HasPackageMain && strings.Contains(codeText, "http.ListenAndServe") {
			score = 0.85
		}
	}

	// Check for user edits: extra fields reduce confidence slightly
	expectedFieldCount := 3 // baseline for generated code
	for _, count := range code.FieldCounts {
		if count > expectedFieldCount+2 {
			score *= 0.95 // Slight penalty for extra fields (user edits)
		}
	}

	return score
}

// ExtractParameters reverses template substitution to extract values
func (a *Analyzer) extractParameters(code string, snippet *library.Snippet, cs *CodeStructure) (map[string]interface{}, error) {
	params := make(map[string]interface{})

	switch snippet.ID {
	case "db_models":
		// Extract entity names and fields
		if len(cs.TypeDefs) > 0 {
			// Assume first type is the main entity
			entityName := cs.TypeDefs[0]
			params["EntityName"] = entityName

			// Extract fields
			if fields, ok := cs.FieldNames[entityName]; ok {
				fieldStructs := make([]map[string]string, len(fields))
				for i, fieldName := range fields {
					fieldStructs[i] = map[string]string{
						"Name":   fieldName,
						"GoType": "string", // Would need to parse type from code
					}
				}
				params["Fields"] = fieldStructs
			}
		}

	case "rest_handler":
		// Extract handler function names
		params["Endpoints"] = cs.Functions

	case "validators":
		// Extract entity names being validated
		validateFuncs := []string{}
		for _, fn := range cs.Functions {
			if strings.Contains(fn, "Validate") {
				validateFuncs = append(validateFuncs, fn)
			}
		}
		params["ValidatorFunctions"] = validateFuncs
	}

	return params, nil
}

// Helper to sort matches by confidence
func sortMatchesByConfidence(matches []*SnippetMatch) {
	// Simple bubble sort for small slice
	for i := 0; i < len(matches); i++ {
		for j := i + 1; j < len(matches); j++ {
			if matches[j].Confidence > matches[i].Confidence {
				matches[i], matches[j] = matches[j], matches[i]
			}
		}
	}
}
