package parser

import (
	"go/ast"
	"testing"
)

func TestParseGoString_ValidCode(t *testing.T) {
	src := `package main

func Add(a, b int) int {
	return a + b
}
`
	pf, err := ParseGoString(src)
	if err != nil {
		t.Fatalf("ParseGoString failed: %v", err)
	}

	if pf.File.Name.Name != "main" {
		t.Errorf("expected package 'main', got %q", pf.File.Name.Name)
	}

	if len(pf.File.Decls) != 1 {
		t.Errorf("expected 1 declaration, got %d", len(pf.File.Decls))
	}

	funcDecl, ok := pf.File.Decls[0].(*ast.FuncDecl)
	if !ok {
		t.Fatalf("expected FuncDecl, got %T", pf.File.Decls[0])
	}

	if funcDecl.Name.Name != "Add" {
		t.Errorf("expected function 'Add', got %q", funcDecl.Name.Name)
	}
}

func TestParseGoString_InvalidCode(t *testing.T) {
	src := `package main

func incomplete(
`
	_, err := ParseGoString(src)
	if err == nil {
		t.Error("expected parse error, got nil")
	}
}

func TestParseGoString_MultipleDeclarations(t *testing.T) {
	src := `package myapp

import "fmt"

const Timeout = 30

func Init() error {
	return nil
}

func Run() {
	fmt.Println("running")
}
`
	pf, err := ParseGoString(src)
	if err != nil {
		t.Fatalf("ParseGoString failed: %v", err)
	}

	if pf.File.Name.Name != "myapp" {
		t.Errorf("expected package 'myapp', got %q", pf.File.Name.Name)
	}

	if len(pf.File.Imports) != 1 {
		t.Errorf("expected 1 import, got %d", len(pf.File.Imports))
	}

	funcCount := pf.GetFunctionCount()
	if funcCount != 2 {
		t.Errorf("expected 2 functions, got %d", funcCount)
	}
}

func TestGetFunctionCount(t *testing.T) {
	src := `package main

func A() {}
func B() {}
func (r *Receiver) C() {}
`
	pf, err := ParseGoString(src)
	if err != nil {
		t.Fatalf("parse failed: %v", err)
	}

	count := pf.GetFunctionCount()
	if count != 3 {
		t.Errorf("expected 3 functions, got %d", count)
	}
}

func TestGetImports(t *testing.T) {
	src := `package main

import (
	"fmt"
	"os"
	"io/ioutil"
)
`
	pf, err := ParseGoString(src)
	if err != nil {
		t.Fatalf("parse failed: %v", err)
	}

	imports := pf.GetImports()
	if len(imports) != 3 {
		t.Errorf("expected 3 imports, got %d", len(imports))
	}

	if imports[0] != `"fmt"` {
		t.Errorf("expected first import to be 'fmt', got %q", imports[0])
	}
}

func TestParseGoString_WithComments(t *testing.T) {
	src := `package main

// Add adds two numbers
// It returns the sum
func Add(a, b int) int {
	return a + b // sum
}
`
	pf, err := ParseGoString(src)
	if err != nil {
		t.Fatalf("parse failed: %v", err)
	}

	if len(pf.File.Comments) == 0 {
		t.Error("expected comments to be parsed, got none")
	}
}
