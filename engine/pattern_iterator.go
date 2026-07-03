package engine

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// PatternRequest holds the parameters for pattern generation.
type PatternRequest struct {
	Language      string // "go", "csharp", "python", "typescript"
	PatternName   string // e.g., "strategy", "observer"
	Description   string // user description of what the pattern does
	MaxIterations int    // max number of Gemma attempts (default 30)
	IsLogicGate   bool   // true routes output to patterns/{lang}/logic/ and enables the test gate
}

// IterationError records a single validation failure during iteration.
type IterationError struct {
	Iteration  int    // which iteration (1-indexed)
	Stage      string // "template_syntax", "template_render", "compile", "test", or "lint"
	Summary    string
	FullOutput string
}

// PatternIterationResult is the final outcome of pattern generation.
type PatternIterationResult struct {
	Success      bool
	Iterations   int
	FinalContent string
	Errors       []IterationError
}

// PatternIterator orchestrates Gemma-powered pattern generation with iterative validation.
type PatternIterator struct {
	llm            LLMClient // Gemma or other LLM backend
	patternsDir    string    // root patterns/ directory
	progressWriter io.Writer // optional progress output (nil = silent)
}

// NewPatternIterator creates a pattern iterator.
func NewPatternIterator(llm LLMClient, patternsDir string) *PatternIterator {
	return &PatternIterator{
		llm:         llm,
		patternsDir: patternsDir,
	}
}

// SetProgressWriter sets an optional output for iteration progress.
func (pi *PatternIterator) SetProgressWriter(w io.Writer) {
	pi.progressWriter = w
}

// Generate orchestrates the main pattern generation loop.
func (pi *PatternIterator) Generate(req PatternRequest) (*PatternIterationResult, error) {
	result := &PatternIterationResult{
		Success: false,
		Errors:  []IterationError{},
	}

	if req.MaxIterations <= 0 {
		req.MaxIterations = 30
	}

	ext := pi.deriveExtension(req.Language)

	var content string
	var lastErr IterationError

	for i := 1; i <= req.MaxIterations; i++ {
		result.Iterations = i

		pi.emitProgress("Iteration %d/%d — generating pattern\n", i, req.MaxIterations)

		var prompt string
		if i == 1 {
			example := pi.findExamplePattern(req.Language)
			prompt = pi.buildInitialPrompt(req, example)
		} else {
			prompt = pi.buildRetryPrompt(req, content, lastErr)
		}

		// Call Gemma
		raw, err := pi.llm.Generate(prompt)
		if err != nil {
			return result, fmt.Errorf("LLM generation failed at iteration %d: %w", i, err)
		}

		content = stripMarkdownCodeBlocks(raw)

		// Logic-gate patterns are bare statement fragments (no package clause
		// or enclosing function), so they need a minimal valid-Go shell before
		// the template/compile gates -- which expect a complete file -- can
		// run. The pattern file written to disk keeps the original fragment.
		validationContent := content
		if req.IsLogicGate {
			validationContent = wrapLogicGateForValidation(content)
		}

		// Validate: template syntax
		pi.emitProgress("Iteration %d/%d — validating template syntax\n", i, req.MaxIterations)
		vr := validateTemplate(validationContent)
		if !vr.Passed {
			lastErr = IterationError{i, vr.Stage, vr.Summary, vr.FullOutput}
			result.Errors = append(result.Errors, lastErr)
			pi.emitProgress("  ✗ Template syntax failed: %s\n", vr.Summary)
			continue
		}

		// Validate: compile
		tmpDir, err := os.MkdirTemp("", "rational-pattern-*")
		if err != nil {
			return result, fmt.Errorf("failed to create temp dir: %w", err)
		}
		defer os.RemoveAll(tmpDir)

		pi.emitProgress("Iteration %d/%d — validating compilation\n", i, req.MaxIterations)
		vr = validateCompile(validationContent, req.Language, ext, tmpDir)
		if !vr.Passed {
			lastErr = IterationError{i, vr.Stage, vr.Summary, vr.FullOutput}
			result.Errors = append(result.Errors, lastErr)
			pi.emitProgress("  ✗ Compilation failed: %s\n", vr.Summary)
			continue
		}

		// Validate: logic-gate test (no-op for non-logic-gate patterns or non-Go languages)
		pi.emitProgress("Iteration %d/%d — validating logic-gate test\n", i, req.MaxIterations)
		vr = validateLogicGateTest(req, content, ext, tmpDir, pi.patternsDir)
		if !vr.Passed {
			lastErr = IterationError{i, vr.Stage, vr.Summary, vr.FullOutput}
			result.Errors = append(result.Errors, lastErr)
			pi.emitProgress("  ✗ Logic-gate test failed: %s\n", vr.Summary)
			continue
		}

		// Validate: lint
		pi.emitProgress("Iteration %d/%d — validating lint\n", i, req.MaxIterations)
		vr = validateLint(req.Language, tmpDir)
		if !vr.Passed {
			lastErr = IterationError{i, vr.Stage, vr.Summary, vr.FullOutput}
			result.Errors = append(result.Errors, lastErr)
			pi.emitProgress("  ✗ Lint failed: %s\n", vr.Summary)
			continue
		}

		// All gates passed
		pi.emitProgress("Iteration %d/%d — all gates passed!\n", i, req.MaxIterations)
		result.Success = true
		result.FinalContent = content

		// Write pattern file
		if err := pi.writePatternFile(req, content); err != nil {
			return result, fmt.Errorf("failed to write pattern file: %w", err)
		}

		return result, nil
	}

	return result, fmt.Errorf("pattern generation exhausted %d iterations without passing all quality gates", req.MaxIterations)
}

// buildInitialPrompt constructs the first prompt to Gemma.
func (pi *PatternIterator) buildInitialPrompt(req PatternRequest, exampleContent string) string {
	var sb strings.Builder

	sb.WriteString("You are a Go text/template expert for the RationalAI code generation system.\n\n")

	sb.WriteString("## Task\n")
	sb.WriteString(fmt.Sprintf("Generate a text/template pattern file for the %s pattern in %s.\n\n", req.PatternName, req.Language))

	sb.WriteString("## Description\n")
	sb.WriteString(req.Description + "\n\n")

	sb.WriteString("## Template Syntax Reference\n")
	sb.WriteString("- Use {{.Entities}} to range over entities: {{range .Entities}}...{{end}}\n")
	sb.WriteString("- Use {{.Endpoints}} to range over endpoints: {{range .Endpoints}}...{{end}}\n")
	sb.WriteString("- Access field values: {{.Name}}, {{.Method}}, {{.GoType}}, etc.\n")
	sb.WriteString("- Template functions available: toLower, toUpper, ToTitle, fieldName, fieldTypeToSQL, camelCase, zeroValue, semanticTypeToGo\n")
	sb.WriteString("- Use {{if .Field}} ... {{end}} for conditionals\n")
	sb.WriteString("- IMPORTANT: Do not use backtick strings inside templates; use concat or proper escaping\n\n")

	if exampleContent != "" {
		sb.WriteString("## Existing Pattern Example (for formatting reference)\n")
		sb.WriteString(fmt.Sprintf("--- BEGIN EXAMPLE (%s/models) ---\n", req.Language))
		sb.WriteString(exampleContent)
		sb.WriteString("\n--- END EXAMPLE ---\n\n")
	}

	sb.WriteString("## Output Requirements\n")
	sb.WriteString("- Output ONLY the raw template content, no markdown code fences, no explanation\n")
	sb.WriteString("- The template must parse with Go text/template.Parse\n")
	sb.WriteString(fmt.Sprintf("- Generated code must be valid %s syntax\n", req.Language))
	sb.WriteString("- Follow idiomatic conventions for the target language\n")

	return sb.String()
}

// buildRetryPrompt constructs a repair prompt after a validation failure.
func (pi *PatternIterator) buildRetryPrompt(req PatternRequest, previousContent string, lastErr IterationError) string {
	var sb strings.Builder

	sb.WriteString("The previous template attempt failed during validation.\n\n")

	sb.WriteString(fmt.Sprintf("## Failure Stage: %s\n", lastErr.Stage))
	sb.WriteString(fmt.Sprintf("## Error Summary\n%s\n\n", lastErr.Summary))

	if lastErr.FullOutput != "" {
		sb.WriteString("## Full Error Output\n")
		sb.WriteString(lastErr.FullOutput)
		sb.WriteString("\n\n")
	}

	sb.WriteString("## Your Previous Template (that failed)\n")
	sb.WriteString(previousContent)
	sb.WriteString("\n\n")

	sb.WriteString("## Fix Instructions\n")
	switch lastErr.Stage {
	case "template_syntax":
		sb.WriteString("- The Go template has a parse error. Fix {{...}} syntax, unclosed actions, or bad function calls.\n")
	case "template_render":
		sb.WriteString("- The template panics or errors when executed. Check nil dereferences, invalid range operations, or type mismatches.\n")
	case "compile":
		sb.WriteString(fmt.Sprintf("- The generated %s code does not compile. Fix language-specific syntax errors.\n", req.Language))
	case "test":
		sb.WriteString("- The generated code compiles but fails its property test: the Field does not end up TrueValue/FalseValue under the forced condition. Check branch logic, variable scoping, or that the assignment actually happens inside the guarded branch.\n")
	case "lint":
		sb.WriteString("- The code fails lint/style checks. Fix code style issues, variable naming, or other quality issues.\n")
	}

	sb.WriteString("\n## Original Requirements\n")
	sb.WriteString(fmt.Sprintf("Language: %s\n", req.Language))
	sb.WriteString(fmt.Sprintf("Pattern: %s\n", req.PatternName))
	sb.WriteString(fmt.Sprintf("Description: %s\n\n", req.Description))

	sb.WriteString("Output ONLY the corrected raw template content.\n")

	return sb.String()
}

// findExamplePattern returns a representative pattern from the language directory.
func (pi *PatternIterator) findExamplePattern(language string) string {
	ext := pi.deriveExtension(language)

	// Try models, then handlers, then main
	candidates := []string{
		filepath.Join(pi.patternsDir, language, "models."+ext+".tmpl"),
		filepath.Join(pi.patternsDir, language, "handlers."+ext+".tmpl"),
		filepath.Join(pi.patternsDir, language, "main."+ext+".tmpl"),
	}

	for _, path := range candidates {
		content, err := os.ReadFile(path)
		if err == nil {
			// Trim to first 100 lines for brevity
			lines := strings.Split(string(content), "\n")
			if len(lines) > 100 {
				lines = lines[:100]
			}
			return strings.Join(lines, "\n")
		}
	}

	return ""
}

// deriveExtension maps language to file extension.
func (pi *PatternIterator) deriveExtension(language string) string {
	switch language {
	case "csharp", "c#":
		return "cs"
	case "python":
		return "py"
	case "typescript":
		return "ts"
	default:
		return language
	}
}

// writePatternFile writes the generated pattern to the patterns directory.
func (pi *PatternIterator) writePatternFile(req PatternRequest, content string) error {
	ext := pi.deriveExtension(req.Language)
	dir := filepath.Join(pi.patternsDir, req.Language)
	if req.IsLogicGate {
		dir = filepath.Join(dir, "logic")
	}

	// Create language directory if needed
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("failed to create patterns directory: %w", err)
	}

	filename := req.PatternName + "." + ext + ".tmpl"
	path := filepath.Join(dir, filename)

	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		return fmt.Errorf("failed to write pattern file: %w", err)
	}

	return nil
}

// emitProgress writes progress to the progress writer if set.
func (pi *PatternIterator) emitProgress(format string, args ...interface{}) {
	if pi.progressWriter != nil {
		fmt.Fprintf(pi.progressWriter, format, args...)
	}
}
