package engine

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestProjectLoaderBasic verifies basic project loading
func TestProjectLoaderBasic(t *testing.T) {
	// Create temporary project structure
	tmpDir := t.TempDir()

	// Create some test files
	goDir := filepath.Join(tmpDir, "cmd")
	os.MkdirAll(goDir, 0755)

	// Go file
	goFile := filepath.Join(goDir, "main.go")
	os.WriteFile(goFile, []byte(`package main

import (
	"fmt"
	"os"
)

func main() {
	fmt.Println("Hello")
}
`), 0644)

	// Test file
	testFile := filepath.Join(goDir, "main_test.go")
	os.WriteFile(testFile, []byte(`package main

import "testing"

func TestMain(t *testing.T) {
	// test
}
`), 0644)

	// Load project
	loader := NewProjectLoader(tmpDir)
	meta, err := loader.Load()

	if err != nil {
		t.Fatalf("Failed to load project: %v", err)
	}

	// Verify metadata
	if meta.Name != filepath.Base(tmpDir) {
		t.Errorf("Project name mismatch: got %s, want %s", meta.Name, filepath.Base(tmpDir))
	}

	if len(meta.Files) != 2 {
		t.Errorf("Expected 2 files, got %d", len(meta.Files))
	}

	if meta.Stats.TotalFiles != 2 {
		t.Errorf("Total files mismatch: got %d, want 2", meta.Stats.TotalFiles)
	}

	if meta.Stats.SourceFiles != 1 {
		t.Errorf("Source files mismatch: got %d, want 1", meta.Stats.SourceFiles)
	}

	if meta.Stats.TestFiles != 1 {
		t.Errorf("Test files mismatch: got %d, want 1", meta.Stats.TestFiles)
	}
}

// TestLanguageDetection verifies language detection
func TestLanguageDetection(t *testing.T) {
	tests := []struct {
		filename string
		expected string
	}{
		{"main.go", "go"},
		{"handler.go", "go"},
		{"index.ts", "typescript"},
		{"component.tsx", "typescript"},
		{"app.js", "javascript"},
		{"model.py", "python"},
		{"lib.rs", "rust"},
		{"Main.java", "java"},
		{"unknown.xyz", ""},
	}

	for _, tt := range tests {
		got := detectLanguage(tt.filename)
		if got != tt.expected {
			t.Errorf("detectLanguage(%s) = %s, want %s", tt.filename, got, tt.expected)
		}
	}
}

// TestTestFileDetection verifies test file detection
func TestTestFileDetection(t *testing.T) {
	tests := []struct {
		path     string
		expected bool
	}{
		{"main_test.go", true},
		{"main.go", false},
		{"app.test.ts", true},
		{"app.ts", false},
		{"handler.spec.js", true},
		{"handler.js", false},
		{"/test/main.go", true},
		{"/src/main.go", false},
		{"/__tests__/app.ts", true},
	}

	for _, tt := range tests {
		got := isTestFile(tt.path)
		if got != tt.expected {
			t.Errorf("isTestFile(%s) = %v, want %v", tt.path, got, tt.expected)
		}
	}
}

// TestGoImportExtraction verifies Go import parsing
func TestGoImportExtraction(t *testing.T) {
	content := `package main

import (
	"fmt"
	"os"
	"github.com/some/lib"
)

import "log"

func main() {
	fmt.Println("test")
}
`

	sf := &SourceFile{
		Language: "go",
		Imports:  make([]string, 0),
	}
	sf.extractGoImports(content)

	// Just verify we got some imports (at least 3)
	if len(sf.Imports) < 3 {
		t.Errorf("Expected at least 3 imports, got %d: %v", len(sf.Imports), sf.Imports)
	}
}

// TestTypeScriptImportExtraction verifies TypeScript import parsing
func TestTypeScriptImportExtraction(t *testing.T) {
	content := `import { Component } from 'react';
import express from 'express';
import { Router } from './router';
import * as fs from 'fs';
`

	sf := &SourceFile{
		Language:  "typescript",
		Imports:   make([]string, 0),
		Functions: make([]string, 0),
		Types:     make([]string, 0),
	}
	sf.extractTypeScriptImports(content)

	if len(sf.Imports) != 4 {
		t.Errorf("Import count: got %d, want 4. Imports: %v", len(sf.Imports), sf.Imports)
	}
}

// TestIgnoredDirectories verifies that ignored directories are skipped
func TestIgnoredDirectories(t *testing.T) {
	tmpDir := t.TempDir()

	// Create directories that should be ignored
	os.MkdirAll(filepath.Join(tmpDir, "node_modules", "lib"), 0755)
	os.MkdirAll(filepath.Join(tmpDir, ".git"), 0755)
	os.MkdirAll(filepath.Join(tmpDir, "src"), 0755)

	// Add files in ignored directories
	os.WriteFile(filepath.Join(tmpDir, "node_modules", "lib", "index.ts"), []byte("// lib"), 0644)
	os.WriteFile(filepath.Join(tmpDir, ".git", "config"), []byte("git"), 0644)

	// Add file in src directory
	os.WriteFile(filepath.Join(tmpDir, "src", "main.ts"), []byte("// main"), 0644)

	loader := NewProjectLoader(tmpDir)
	meta, err := loader.Load()

	if err != nil {
		t.Fatalf("Failed to load project: %v", err)
	}

	// Should only have 1 file (from src), not files from node_modules or .git
	if meta.Stats.TotalFiles != 1 {
		t.Errorf("Expected 1 file, got %d", meta.Stats.TotalFiles)
	}

	// Verify the file is from src
	if !strings.Contains(meta.Files[0].RelativePath, "src") {
		t.Errorf("Expected file from src, got %s", meta.Files[0].RelativePath)
	}
}

// TestGeneratedCodeDetection verifies detection of generated code
func TestGeneratedCodeDetection(t *testing.T) {
	tests := []struct {
		name    string
		content string
		want    bool
	}{
		{
			name:    "Code with DO NOT EDIT",
			content: "// DO NOT EDIT\ncode here",
			want:    true,
		},
		{
			name:    "Code with auto-generated",
			content: "// auto-generated by tool\ncode here",
			want:    true,
		},
		{
			name:    "Normal code",
			content: "// This is normal code\ncode here",
			want:    false,
		},
	}

	for _, tt := range tests {
		tmpDir := t.TempDir()
		filepath := filepath.Join(tmpDir, "test.go")
		os.WriteFile(filepath, []byte(tt.content), 0644)

		loader := NewProjectLoader(tmpDir)
		meta, _ := loader.Load()

		if len(meta.Files) > 0 {
			if meta.Files[0].IsGenerated != tt.want {
				t.Errorf("%s: IsGenerated = %v, want %v", tt.name, meta.Files[0].IsGenerated, tt.want)
			}
		}
	}
}

// TestProjectSummary verifies summary generation
func TestProjectSummary(t *testing.T) {
	meta := &ProjectMetadata{
		Name:         "test-project",
		Path:         "/tmp/test",
		Architecture: "rest_api",
		Stats: &ProjectStats{
			TotalFiles:     10,
			SourceFiles:    8,
			TestFiles:      2,
			TotalLines:     1000,
			Languages:      []string{"go", "sql"},
			LargestFile:    "main.go",
			LargestFileSize: 5000,
			AverageFileSize: 500,
		},
	}

	summary := meta.Summary()

	if !strings.Contains(summary, "test-project") {
		t.Errorf("Summary missing project name")
	}
	if !strings.Contains(summary, "rest_api") {
		t.Errorf("Summary missing architecture")
	}
	if !strings.Contains(summary, "10") {
		t.Errorf("Summary missing file count")
	}
}
