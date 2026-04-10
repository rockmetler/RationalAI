package extractor

import (
	"fmt"
	"go/ast"
)

// Pattern represents a discovered code pattern
// [Cited: AST-based pattern extraction - arxiv.org/abs/2312.00413]
type Pattern struct {
	Name        string
	Kind        string            // "function", "interface", "error_handler", etc.
	Description string
	Source      string            // where this pattern came from

	// Structural attributes
	FunctionName   string
	HasErrorReturn bool
	HasErrorCheck  bool
	ReturnCount    int

	// Example code
	ExampleCode string

	// Metrics
	Frequency int
}

type Extractor struct {
	patterns map[string]*Pattern
}

func New() *Extractor {
	return &Extractor{
		patterns: make(map[string]*Pattern),
	}
}

// ExtractFunctionPatterns finds all function patterns
// [Cited: ast.Inspect pattern - eli.thegreenplace.net/2021/rewriting-go-source-code-with-ast-tooling/]
func (e *Extractor) ExtractFunctionPatterns(file *ast.File) []*Pattern {
	var patterns []*Pattern

	ast.Inspect(file, func(n ast.Node) bool {
		funcDecl, ok := n.(*ast.FuncDecl)
		if !ok {
			return true
		}

		pattern := &Pattern{
			Name:         fmt.Sprintf("%s_func", funcDecl.Name.Name),
			Kind:         "function",
			FunctionName: funcDecl.Name.Name,
			Frequency:    1,
		}

		// Check if function returns error
		if funcDecl.Type.Results != nil && funcDecl.Type.Results.NumFields() > 0 {
			lastResult := funcDecl.Type.Results.List[funcDecl.Type.Results.NumFields()-1]
			if ident, ok := lastResult.Type.(*ast.Ident); ok && ident.Name == "error" {
				pattern.HasErrorReturn = true
				pattern.Kind = "error_handler"
			}
			pattern.ReturnCount = funcDecl.Type.Results.NumFields()
		}

		// Check if function body has error check
		if funcDecl.Body != nil && e.hasErrorCheck(funcDecl.Body) {
			pattern.HasErrorCheck = true
			pattern.Kind = "error_handler"
			pattern.Description = "Function that checks and returns errors"
		}

		patterns = append(patterns, pattern)
		return true
	})

	return patterns
}

// hasErrorCheck checks if a block contains "if err != nil" pattern
func (e *Extractor) hasErrorCheck(block *ast.BlockStmt) bool {
	found := false
	ast.Inspect(block, func(n ast.Node) bool {
		ifStmt, ok := n.(*ast.IfStmt)
		if !ok {
			return true
		}

		// Look for binary expr with != operator
		binExpr, ok := ifStmt.Cond.(*ast.BinaryExpr)
		if ok && binExpr.Op.String() == "!=" {
			// Check if left side is "err" identifier
			if ident, ok := binExpr.X.(*ast.Ident); ok && ident.Name == "err" {
				found = true
				return false
			}
		}
		return true
	})

	return found
}

// ExtractInterfacePatterns finds all interface definitions
func (e *Extractor) ExtractInterfacePatterns(file *ast.File) []*Pattern {
	var patterns []*Pattern

	ast.Inspect(file, func(n ast.Node) bool {
		typeSpec, ok := n.(*ast.TypeSpec)
		if !ok {
			return true
		}

		iface, ok := typeSpec.Type.(*ast.InterfaceType)
		if !ok {
			return true
		}

		pattern := &Pattern{
			Name:        fmt.Sprintf("%s_interface", typeSpec.Name.Name),
			Kind:        "interface",
			FunctionName: typeSpec.Name.Name,
			Description: fmt.Sprintf("Interface with %d methods", iface.Methods.NumFields()),
			Frequency:   1,
		}

		patterns = append(patterns, pattern)
		return true
	})

	return patterns
}

// GetAllPatterns returns all discovered patterns
func (e *Extractor) GetAllPatterns() []*Pattern {
	var patterns []*Pattern
	for _, p := range e.patterns {
		patterns = append(patterns, p)
	}
	return patterns
}

// AddPattern stores a discovered pattern
func (e *Extractor) AddPattern(pattern *Pattern) {
	if pattern.Name != "" {
		e.patterns[pattern.Name] = pattern
	}
}
