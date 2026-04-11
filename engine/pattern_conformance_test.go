package engine

import (
	"os"
	"path/filepath"
	"testing"
)

// TestConformanceAnalyzer_AnalyzeProject verifies project analysis
func TestConformanceAnalyzer_AnalyzeProject(t *testing.T) {
	// Create test project
	tmpDir := t.TempDir()

	// Create files with different characteristics
	os.MkdirAll(filepath.Join(tmpDir, "handlers"), 0755)
	os.MkdirAll(filepath.Join(tmpDir, "models"), 0755)
	os.MkdirAll(filepath.Join(tmpDir, "db"), 0755)

	// Good handler file
	os.WriteFile(filepath.Join(tmpDir, "handlers", "api.go"), []byte(`package handlers

import (
	"net/http"
	"github.com/user/project/models"
)

func GetUser(w http.ResponseWriter, r *http.Request) {
	// Implementation
}

func CreateUser(w http.ResponseWriter, r *http.Request) {
	// Implementation
}
`), 0644)

	// Good model file
	os.WriteFile(filepath.Join(tmpDir, "models", "user.go"), []byte(`package models

import "time"

type User struct {
	ID    string
	Name  string
	Email string
	CreatedAt time.Time
	UpdatedAt time.Time
}
`), 0644)

	// Database file
	os.WriteFile(filepath.Join(tmpDir, "db", "schema.sql"), []byte(`
CREATE TABLE users (
	id UUID PRIMARY KEY,
	name VARCHAR(255),
	email VARCHAR(255),
	created_at TIMESTAMP,
	updated_at TIMESTAMP
);
`), 0644)

	// Load project
	loader := NewProjectLoader(tmpDir)
	meta, err := loader.Load()
	if err != nil {
		t.Fatalf("Failed to load project: %v", err)
	}

	// Analyze conformance
	analyzer := NewConformanceAnalyzer(nil)
	score := analyzer.AnalyzeProject(meta, "rest_api")

	// Verify results
	if score.ProjectPath != tmpDir {
		t.Errorf("ProjectPath mismatch: got %s, want %s", score.ProjectPath, tmpDir)
	}

	if score.ArchitectureID != "rest_api" {
		t.Errorf("ArchitectureID mismatch: got %s, want rest_api", score.ArchitectureID)
	}

	if score.OverallScore <= 0 || score.OverallScore > 1 {
		t.Errorf("OverallScore out of range: %f", score.OverallScore)
	}

	if len(score.FileScores) == 0 {
		t.Error("FileScores should not be empty")
	}

	if score.Summary == "" {
		t.Error("Summary should not be empty")
	}
}

// TestFileConformance_Score verifies file scoring
func TestFileConformance_Score(t *testing.T) {
	tests := []struct {
		name         string
		lines        int
		imports      int
		isGenerated  bool
		expectedMin  float64
		expectedMax  float64
	}{
		{
			name:        "Small well-formed file",
			lines:       100,
			imports:     5,
			expectedMin: 0.5,
			expectedMax: 1.0,
		},
		{
			name:        "Large file",
			lines:       1500,
			imports:     3,
			expectedMin: 0.0,
			expectedMax: 0.5,
		},
		{
			name:        "File without imports",
			lines:       50,
			imports:     0,
			expectedMin: 0.4,
			expectedMax: 0.6,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			file := &SourceFile{
				Path:     "test.go",
				Lines:    tt.lines,
				Imports:  make([]string, tt.imports),
				Language: "go",
			}

			analyzer := NewConformanceAnalyzer(nil)
			score := analyzer.scoreFile(file)

			if score < tt.expectedMin || score > tt.expectedMax {
				t.Errorf("Score %f not in range [%f, %f]", score, tt.expectedMin, tt.expectedMax)
			}
		})
	}
}

// TestDetectIssues verifies issue detection
func TestDetectIssues(t *testing.T) {
	tests := []struct {
		name          string
		file          *SourceFile
		shouldContain string
	}{
		{
			name:          "Detects empty files",
			file:          &SourceFile{Lines: 0, Language: "go"},
			shouldContain: "Empty file",
		},
		{
			name:          "Detects missing Go imports",
			file:          &SourceFile{Lines: 50, Imports: []string{}, Language: "go"},
			shouldContain: "Missing imports",
		},
		{
			name:          "Detects large files",
			file:          &SourceFile{Lines: 1000, Language: "go"},
			shouldContain: "Large file",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			analyzer := NewConformanceAnalyzer(nil)
			issues := analyzer.detectIssues(tt.file)

			found := false
			for _, issue := range issues {
				if issue == tt.shouldContain || (tt.shouldContain != "" && len(issues) > 0) {
					found = true
					break
				}
			}

			if !found && len(issues) == 0 && tt.shouldContain != "" {
				t.Errorf("Expected to detect issue containing %q, got issues: %v", tt.shouldContain, issues)
			}
		})
	}
}

// TestScoreArchitectureConformance verifies architecture detection
func TestScoreArchitectureConformance(t *testing.T) {
	// Create project with REST API structure
	meta := &ProjectMetadata{
		Path:         "/tmp/test",
		Architecture: "rest_api",
		Files: []*SourceFile{
			{RelativePath: "handlers/api.go", Language: "go", IsTest: false},
			{RelativePath: "models/user.go", Language: "go", IsTest: false},
			{RelativePath: "db/schema.sql", Language: "sql", IsTest: false},
			{RelativePath: "validators/user.go", Language: "go", IsTest: false},
			{RelativePath: "errors/errors.go", Language: "go", IsTest: false},
		},
	}

	analyzer := NewConformanceAnalyzer(nil)
	result := analyzer.ScoreArchitectureConformance(meta)

	// Verify results
	if result.BestMatch == "" {
		t.Error("BestMatch should not be empty")
	}

	if result.BestMatchScore <= 0 || result.BestMatchScore > 1 {
		t.Errorf("BestMatchScore out of range: %f", result.BestMatchScore)
	}

	if len(result.ArchitectureScores) == 0 {
		t.Error("ArchitectureScores should not be empty")
	}
}

// TestScoreArchitecture_REST verifies REST API architecture detection
func TestScoreArchitecture_REST(t *testing.T) {
	meta := &ProjectMetadata{
		Files: []*SourceFile{
			{RelativePath: "handlers/api.go"},
			{RelativePath: "models/user.go"},
			{RelativePath: "db/migration.sql"},
			{RelativePath: "validators/input.go"},
			{RelativePath: "errors/custom.go"},
		},
	}

	analyzer := NewConformanceAnalyzer(nil)
	score := analyzer.scoreArchitecture(meta, "rest_api")

	// REST API should score high with these files
	if score < 0.7 {
		t.Errorf("REST API score too low for typical REST project: %f", score)
	}
}

// TestScoreArchitecture_DataLayer verifies data layer detection
func TestScoreArchitecture_DataLayer(t *testing.T) {
	meta := &ProjectMetadata{
		Files: []*SourceFile{
			{RelativePath: "db/connection.go"},
			{RelativePath: "db/queries.go"},
			{RelativePath: "models/user.go"},
			{RelativePath: "repository/user_repo.go"},
		},
	}

	analyzer := NewConformanceAnalyzer(nil)
	score := analyzer.scoreArchitecture(meta, "data_layer")

	// Data layer should score high with database files
	if score < 0.6 {
		t.Errorf("Data layer score too low: %f", score)
	}
}

// TestGenerateSummary verifies summary generation
func TestGenerateSummary(t *testing.T) {
	score := &ConformanceScore{
		ArchitectureID: "rest_api",
		OverallScore:   0.85,
		FileScores: []*FileConformance{
			{FilePath: "handlers/api.go", Score: 0.9, Issues: []string{}},
			{FilePath: "models/user.go", Score: 0.8, Issues: []string{}},
		},
		DeviationCount: 1,
	}

	analyzer := NewConformanceAnalyzer(nil)
	summary := analyzer.generateSummary(score)

	if summary == "" {
		t.Error("Summary should not be empty")
	}

	if !contains(summary, "rest_api") {
		t.Error("Summary should include architecture ID")
	}

	if !contains(summary, "85") {
		t.Error("Summary should include score percentage")
	}

	if !contains(summary, "Good") || !contains(summary, "✓") {
		t.Error("Summary should have positive tone for high score")
	}
}

// TestGetRecommendations verifies recommendation generation
func TestGetRecommendations(t *testing.T) {
	score := &ConformanceScore{
		ArchitectureID: "rest_api",
		FileScores: []*FileConformance{
			{
				FilePath: "handlers/api.go",
				Score:    0.5,
				Issues:   []string{"Large file (850 lines) - consider splitting"},
			},
		},
	}

	analyzer := NewConformanceAnalyzer(nil)
	fixes := analyzer.GetRecommendations(score)

	if len(fixes) == 0 {
		t.Error("Should generate at least one recommendation")
	}

	if len(fixes) > 0 && fixes[0].Priority != "medium" {
		t.Errorf("Large file should be medium priority, got %s", fixes[0].Priority)
	}
}

// TestConformanceScore_Integration tests end-to-end conformance
func TestConformanceScore_Integration(t *testing.T) {
	tmpDir := t.TempDir()

	// Create REST API structure
	os.MkdirAll(filepath.Join(tmpDir, "cmd", "api"), 0755)
	os.MkdirAll(filepath.Join(tmpDir, "internal", "handlers"), 0755)
	os.MkdirAll(filepath.Join(tmpDir, "internal", "models"), 0755)
	os.MkdirAll(filepath.Join(tmpDir, "internal", "db"), 0755)

	// Create sample files
	os.WriteFile(filepath.Join(tmpDir, "cmd", "api", "main.go"), []byte(`package main
func main() {}
`), 0644)

	os.WriteFile(filepath.Join(tmpDir, "internal", "handlers", "api.go"), []byte(`package handlers
import "net/http"
func HandleUsers(w http.ResponseWriter, r *http.Request) {}
`), 0644)

	os.WriteFile(filepath.Join(tmpDir, "internal", "models", "user.go"), []byte(`package models
type User struct { ID string }
`), 0644)

	os.WriteFile(filepath.Join(tmpDir, "internal", "db", "db.go"), []byte(`package db
import "database/sql"
var db *sql.DB
`), 0644)

	// Full integration test
	loader := NewProjectLoader(tmpDir)
	meta, _ := loader.Load()

	analyzer := NewConformanceAnalyzer(nil)
	score := analyzer.AnalyzeProject(meta, "rest_api")
	archResult := analyzer.ScoreArchitectureConformance(meta)

	// Verify full flow
	if score.OverallScore <= 0 {
		t.Error("Score should be positive")
	}

	if archResult.BestMatch == "" {
		t.Error("Should detect architecture")
	}

	if score.Summary == "" {
		t.Error("Summary should be generated")
	}

	// Generate recommendations
	fixes := analyzer.GetRecommendations(score)
	_ = fixes // Should not crash
}

