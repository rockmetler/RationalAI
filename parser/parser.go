package parser

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
)

// ParsedFile wraps the AST with metadata
// [Cited: go/parser pkg - https://pkg.go.dev/go/parser]
type ParsedFile struct {
	Path    string
	Content string
	FileSet *token.FileSet
	File    *ast.File
}

// ParseGoFile parses a single Go source file into an AST
func ParseGoFile(filepath string) (*ParsedFile, error) {
	content, err := os.ReadFile(filepath)
	if err != nil {
		return nil, err
	}

	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, filepath, content, parser.ParseComments)
	if err != nil {
		return nil, err
	}

	return &ParsedFile{
		Path:    filepath,
		Content: string(content),
		FileSet: fset,
		File:    file,
	}, nil
}

// ParseGoString parses Go source from a string (for tests)
func ParseGoString(src string) (*ParsedFile, error) {
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "", src, parser.ParseComments)
	if err != nil {
		return nil, err
	}

	return &ParsedFile{
		Path:    "<string>",
		Content: src,
		FileSet: fset,
		File:    file,
	}, nil
}

// GetFunctionCount returns number of functions in file
func (pf *ParsedFile) GetFunctionCount() int {
	count := 0
	for _, decl := range pf.File.Decls {
		if _, ok := decl.(*ast.FuncDecl); ok {
			count++
		}
	}
	return count
}

// GetImports returns list of imported packages
func (pf *ParsedFile) GetImports() []string {
	var imports []string
	for _, imp := range pf.File.Imports {
		imports = append(imports, imp.Path.Value)
	}
	return imports
}
