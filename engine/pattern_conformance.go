package engine

import (
	"fmt"
	"strings"
)

// ConformanceAnalyzer scores how well code conforms to team patterns
type ConformanceAnalyzer struct {
	library PatternLibrary
}

// PatternLibrary interface for accessing patterns
type PatternLibrary interface {
	GetPattern(id string) interface{}
	GetSnippetForLanguage(patternID, language string) interface{}
}

// ConformanceScore describes pattern conformance for a project
type ConformanceScore struct {
	ProjectPath       string
	ArchitectureID    string
	OverallScore      float64 // 0-1
	FileScores        []*FileConformance
	DeviationCount    int
	RecommendedFixes  []*ConformanceFix
	Summary           string
}

// FileConformance describes pattern conformance for a single file
type FileConformance struct {
	FilePath           string
	Language           string
	Score              float64 // 0-1
	MatchedPatterns    []*PatternMatch
	UnmatchedSections []string
	Issues             []string
}

// PatternMatch describes a match between code and a pattern
type PatternMatch struct {
	PatternID  string
	Confidence float64 // 0-1
	Location   string  // Line number or section
	Content    string  // Matched code snippet
}

// ConformanceFix suggests a specific fix for deviation
type ConformanceFix struct {
	FileID       string
	PatternID    string
	Location     string
	CurrentCode  string
	SuggestedCode string
	Reason       string
	Priority     string // "high", "medium", "low"
	Confidence   float64
}

// NewConformanceAnalyzer creates a conformance analyzer
func NewConformanceAnalyzer(lib PatternLibrary) *ConformanceAnalyzer {
	return &ConformanceAnalyzer{
		library: lib,
	}
}

// AnalyzeProject scores how well a project conforms to an architecture
func (ca *ConformanceAnalyzer) AnalyzeProject(meta *ProjectMetadata, architectureID string) *ConformanceScore {
	score := &ConformanceScore{
		ProjectPath:      meta.Path,
		ArchitectureID:   architectureID,
		FileScores:       make([]*FileConformance, 0),
		RecommendedFixes: make([]*ConformanceFix, 0),
	}

	// Analyze each source file
	for _, file := range meta.Files {
		if file.IsTest || file.IsGenerated {
			continue // Skip test and generated files
		}

		fc := ca.analyzeFile(file, architectureID)
		score.FileScores = append(score.FileScores, fc)

		// Count deviations
		score.DeviationCount += len(fc.Issues)
	}

	// Calculate overall score
	if len(score.FileScores) > 0 {
		var totalScore float64
		for _, fc := range score.FileScores {
			totalScore += fc.Score
		}
		score.OverallScore = totalScore / float64(len(score.FileScores))
	}

	// Generate summary
	score.Summary = ca.generateSummary(score)

	return score
}

// analyzeFile scores a single file against patterns
func (ca *ConformanceAnalyzer) analyzeFile(file *SourceFile, architectureID string) *FileConformance {
	fc := &FileConformance{
		FilePath:        file.RelativePath,
		Language:        file.Language,
		MatchedPatterns: make([]*PatternMatch, 0),
		Issues:          make([]string, 0),
	}

	// Score based on file type and structure
	score := ca.scoreFile(file)
	fc.Score = score

	// Detect common pattern deviations
	fc.Issues = ca.detectIssues(file)

	return fc
}

// scoreFile calculates pattern conformance score for a file
func (ca *ConformanceAnalyzer) scoreFile(file *SourceFile) float64 {
	score := 0.5 // Start at 50%

	// Bonus for having imports (suggests structure)
	if len(file.Imports) > 0 {
		score += 0.1
	}

	// Bonus for reasonable file size (not too large)
	if file.Lines > 0 && file.Lines < 500 {
		score += 0.1
	}

	// Penalty for very large files
	if file.Lines > 1000 {
		score -= 0.1
	}

	// Clamp to 0-1
	if score < 0 {
		score = 0
	}
	if score > 1 {
		score = 1
	}

	return score
}

// detectIssues identifies common pattern deviations
func (ca *ConformanceAnalyzer) detectIssues(file *SourceFile) []string {
	issues := make([]string, 0)

	// Check for empty files
	if file.Lines == 0 {
		issues = append(issues, "Empty file")
	}

	// Check for missing imports
	if file.Language == "go" && len(file.Imports) == 0 {
		issues = append(issues, "Missing imports (suspicious for Go file)")
	}

	// Check for very large files (should be split)
	if file.Lines > 500 {
		issues = append(issues, fmt.Sprintf("Large file (%d lines) - consider splitting", file.Lines))
	}

	// Language-specific checks
	switch file.Language {
	case "go":
		if !strings.Contains(file.RelativePath, ".go") {
			issues = append(issues, "Go file missing .go extension")
		}
	case "typescript":
		if !strings.Contains(file.RelativePath, ".ts") && !strings.Contains(file.RelativePath, ".tsx") {
			issues = append(issues, "TypeScript file missing .ts/.tsx extension")
		}
	}

	return issues
}

// generateSummary creates a human-readable summary
func (ca *ConformanceAnalyzer) generateSummary(score *ConformanceScore) string {
	percentage := int(score.OverallScore * 100)

	summary := fmt.Sprintf(`Pattern Conformance Report
Architecture: %s
Overall Score: %d%%
Files Analyzed: %d
Issues Found: %d

`, score.ArchitectureID, percentage, len(score.FileScores), score.DeviationCount)

	// List files by score
	summary += "File Breakdown:\n"
	for _, fc := range score.FileScores {
		pct := int(fc.Score * 100)
		status := "✓"
		if pct < 70 {
			status = "⚠"
		}
		summary += fmt.Sprintf("  %s %s: %d%% (%d issues)\n", status, fc.FilePath, pct, len(fc.Issues))
	}

	if percentage >= 80 {
		summary += "\n✓ Good! Project mostly follows patterns.\n"
	} else if percentage >= 60 {
		summary += "\n⚠ Fair. Some patterns not followed. See recommendations below.\n"
	} else {
		summary += "\n✗ Poor. Major pattern deviations. Refactoring recommended.\n"
	}

	return summary
}

// ScoreArchitectureConformance scores conformance to a specific architecture
func (ca *ConformanceAnalyzer) ScoreArchitectureConformance(meta *ProjectMetadata) *ArchitectureConformanceResult {
	result := &ArchitectureConformanceResult{
		ProjectPath:      meta.Path,
		DetectedArchitecture: meta.Architecture,
		ArchitectureScores: make(map[string]float64),
	}

	// Score against common architectures
	architectures := []string{"rest_api", "web_service", "data_layer", "library"}

	for _, arch := range architectures {
		score := ca.scoreArchitecture(meta, arch)
		result.ArchitectureScores[arch] = score
	}

	// Find best match
	bestScore := 0.0
	bestArch := ""
	for arch, score := range result.ArchitectureScores {
		if score > bestScore {
			bestScore = score
			bestArch = arch
		}
	}

	result.BestMatch = bestArch
	result.BestMatchScore = bestScore

	return result
}

// scoreArchitecture scores how well project matches an architecture
func (ca *ConformanceAnalyzer) scoreArchitecture(meta *ProjectMetadata, archID string) float64 {
	score := 0.0

	// Check for architecture-specific patterns in file structure
	hasHandlers := false
	hasModels := false
	hasDatabase := false
	hasValidators := false
	hasErrors := false

	for _, f := range meta.Files {
		path := strings.ToLower(f.RelativePath)
		if strings.Contains(path, "handler") || strings.Contains(path, "controller") {
			hasHandlers = true
		}
		if strings.Contains(path, "model") || strings.Contains(path, "entity") {
			hasModels = true
		}
		if strings.Contains(path, "db") || strings.Contains(path, "database") {
			hasDatabase = true
		}
		if strings.Contains(path, "validat") {
			hasValidators = true
		}
		if strings.Contains(path, "error") {
			hasErrors = true
		}
	}

	// Score based on architecture type
	switch archID {
	case "rest_api":
		if hasHandlers {
			score += 0.25
		}
		if hasModels {
			score += 0.25
		}
		if hasDatabase {
			score += 0.2
		}
		if hasValidators {
			score += 0.15
		}
		if hasErrors {
			score += 0.15
		}
	case "web_service":
		if hasHandlers {
			score += 0.3
		}
		if hasModels {
			score += 0.35
		}
		if hasValidators {
			score += 0.2
		}
		if hasErrors {
			score += 0.15
		}
	case "data_layer":
		if hasDatabase {
			score += 0.4
		}
		if hasModels {
			score += 0.3
		}
		if hasValidators {
			score += 0.15
		}
		if hasErrors {
			score += 0.15
		}
	case "library":
		// Libraries can have anything
		if hasModels || hasHandlers || hasDatabase {
			score += 0.5
		} else {
			score += 0.3 // Still a library even if minimal
		}
	}

	return score
}

// ArchitectureConformanceResult describes architecture matching scores
type ArchitectureConformanceResult struct {
	ProjectPath          string
	DetectedArchitecture string
	ArchitectureScores   map[string]float64
	BestMatch            string
	BestMatchScore       float64
}

// GetRecommendations returns actionable fixes for low conformance
func (ca *ConformanceAnalyzer) GetRecommendations(score *ConformanceScore) []*ConformanceFix {
	fixes := make([]*ConformanceFix, 0)

	// For each file with issues, generate recommendations
	for _, fc := range score.FileScores {
		for _, issue := range fc.Issues {
			fix := ca.generateFixForIssue(fc.FilePath, issue)
			if fix != nil {
				fixes = append(fixes, fix)
			}
		}
	}

	return fixes
}

// generateFixForIssue suggests a fix for a specific issue
func (ca *ConformanceAnalyzer) generateFixForIssue(filePath, issue string) *ConformanceFix {
	if strings.Contains(issue, "Large file") {
		return &ConformanceFix{
			FileID:     filePath,
			Location:   "entire file",
			Reason:     "Large files are hard to maintain",
			Priority:   "medium",
			Confidence: 0.8,
		}
	}

	if strings.Contains(issue, "Missing imports") {
		return &ConformanceFix{
			FileID:     filePath,
			Location:   "top of file",
			Reason:     "Go files should have explicit imports",
			Priority:   "high",
			Confidence: 0.9,
		}
	}

	return nil
}
