package cli

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"

	"codegen/engine"
)

// AnalyzeCommand implements the "analyze" subcommand for Phase 2
type AnalyzeCommand struct {
	fs     *flag.FlagSet
	path   string
	lang   string
	format string
}

// NewAnalyzeCommand creates the analyze command
func NewAnalyzeCommand() *AnalyzeCommand {
	ac := &AnalyzeCommand{
		fs: flag.NewFlagSet("analyze", flag.ContinueOnError),
	}

	ac.fs.StringVar(&ac.lang, "language", "", "Filter by language (go, typescript, python, etc.)")
	ac.fs.StringVar(&ac.format, "format", "summary", "Output format: summary, detailed, json")

	return ac
}

// Execute runs the analyze command
func (ac *AnalyzeCommand) Execute(args []string) error {
	if err := ac.fs.Parse(args); err != nil {
		return err
	}

	if ac.fs.NArg() < 1 {
		return fmt.Errorf("usage: rational-ai analyze <project-path> [options]")
	}

	ac.path = ac.fs.Arg(0)

	// Verify path exists
	if _, err := os.Stat(ac.path); os.IsNotExist(err) {
		return fmt.Errorf("project path does not exist: %s", ac.path)
	}

	// Load project
	loader := engine.NewProjectLoader(ac.path)
	meta, err := loader.Load()
	if err != nil {
		return fmt.Errorf("failed to load project: %w", err)
	}

	// Output results based on format
	switch ac.format {
	case "summary":
		ac.printSummary(meta)
	case "detailed":
		ac.printDetailed(meta)
	case "json":
		ac.printJSON(meta)
	default:
		return fmt.Errorf("unknown format: %s", ac.format)
	}

	return nil
}

// printSummary prints a summary of the project
func (ac *AnalyzeCommand) printSummary(meta *engine.ProjectMetadata) {
	fmt.Println("\n" + meta.Summary())
	fmt.Printf("\nFiles by Language:\n")

	// Count files by language
	langCounts := make(map[string]int)
	for _, f := range meta.Files {
		langCounts[f.Language]++
	}

	for lang, count := range langCounts {
		fmt.Printf("  %s: %d\n", lang, count)
	}

	fmt.Printf("\nLargest Files:\n")
	// Find largest files
	type FileSize struct {
		Path string
		Size int64
	}
	var sizes []FileSize
	for _, f := range meta.Files {
		if !f.IsTest {
			sizes = append(sizes, FileSize{f.RelativePath, f.Size})
		}
	}

	// Sort and print top 5
	for i := 0; i < 5 && i < len(sizes); i++ {
		for j := i + 1; j < len(sizes); j++ {
			if sizes[j].Size > sizes[i].Size {
				sizes[i], sizes[j] = sizes[j], sizes[i]
			}
		}
	}

	for i := 0; i < 5 && i < len(sizes); i++ {
		fmt.Printf("  %d bytes: %s\n", sizes[i].Size, sizes[i].Path)
	}
}

// printDetailed prints detailed project analysis
func (ac *AnalyzeCommand) printDetailed(meta *engine.ProjectMetadata) {
	ac.printSummary(meta)

	fmt.Printf("\nFile Details:\n")
	for _, f := range meta.Files {
		marker := ""
		if f.IsTest {
			marker = "[TEST]"
		} else if f.IsGenerated {
			marker = "[GENERATED]"
		}

		fmt.Printf("\n  %s %s\n", marker, f.RelativePath)
		fmt.Printf("    Language: %s\n", f.Language)
		fmt.Printf("    Lines: %d\n", f.Lines)
		fmt.Printf("    Size: %d bytes\n", f.Size)

		if len(f.Imports) > 0 {
			fmt.Printf("    Imports: %v\n", f.Imports[:minInt(3, len(f.Imports))])
			if len(f.Imports) > 3 {
				fmt.Printf("             ... and %d more\n", len(f.Imports)-3)
			}
		}
	}
}

// printJSON prints project metadata as JSON (simplified)
func (ac *AnalyzeCommand) printJSON(meta *engine.ProjectMetadata) {
	fmt.Printf(`{
  "name": "%s",
  "path": "%s",
  "architecture": "%s",
  "statistics": {
    "total_files": %d,
    "source_files": %d,
    "test_files": %d,
    "total_lines": %d,
    "languages": %v
  }
}
`, meta.Name, meta.Path, meta.Architecture,
		meta.Stats.TotalFiles, meta.Stats.SourceFiles, meta.Stats.TestFiles,
		meta.Stats.TotalLines, meta.Stats.Languages)
}

// SuggestCommand implements the "suggest" subcommand
type SuggestCommand struct {
	fs   *flag.FlagSet
	path string
}

// NewSuggestCommand creates the suggest command
func NewSuggestCommand() *SuggestCommand {
	return &SuggestCommand{
		fs: flag.NewFlagSet("suggest", flag.ContinueOnError),
	}
}

// Execute runs the suggest command
func (sc *SuggestCommand) Execute(args []string) error {
	if err := sc.fs.Parse(args); err != nil {
		return err
	}

	if sc.fs.NArg() < 1 {
		return fmt.Errorf("usage: rational-ai suggest <project-path>")
	}

	sc.path = sc.fs.Arg(0)

	// Load project
	loader := engine.NewProjectLoader(sc.path)
	meta, err := loader.Load()
	if err != nil {
		return fmt.Errorf("failed to load project: %w", err)
	}

	fmt.Printf("Project Analysis: %s\n", meta.Name)
	fmt.Printf("Architecture: %s\n", meta.Architecture)
	fmt.Printf("Files: %d (Source: %d, Tests: %d)\n\n",
		meta.Stats.TotalFiles, meta.Stats.SourceFiles, meta.Stats.TestFiles)

	fmt.Printf("Phase 2 Work in Progress\n")
	fmt.Printf("=======================\n\n")
	fmt.Printf("This command will provide refactoring suggestions based on:\n")
	fmt.Printf("1. Pattern Library comparison\n")
	fmt.Printf("2. Linter integration (golangci-lint, ESLint, Semgrep)\n")
	fmt.Printf("3. Code quality metrics\n\n")

	fmt.Printf("Next Steps:\n")
	fmt.Printf("- Extract patterns from this project\n")
	fmt.Printf("- Compare against team patterns\n")
	fmt.Printf("- Generate refactoring suggestions\n")

	return nil
}

// InteractiveCommand implements the "interactive" subcommand
type InteractiveCommand struct {
	fs   *flag.FlagSet
	path string
}

// NewInteractiveCommand creates the interactive command
func NewInteractiveCommand() *InteractiveCommand {
	return &InteractiveCommand{
		fs: flag.NewFlagSet("interactive", flag.ContinueOnError),
	}
}

// Execute runs the interactive command
func (ic *InteractiveCommand) Execute(args []string) error {
	if err := ic.fs.Parse(args); err != nil {
		return err
	}

	if ic.fs.NArg() < 1 {
		return fmt.Errorf("usage: rational-ai interactive <project-path>")
	}

	ic.path = ic.fs.Arg(0)

	// Load project
	loader := engine.NewProjectLoader(ic.path)
	meta, err := loader.Load()
	if err != nil {
		return fmt.Errorf("failed to load project: %w", err)
	}

	fmt.Printf(`
╭─ RationalAI Interactive Mode ─────────────────────────────────╮
│                                                                │
│ Project: %s
│ Architecture: %s
│ Files: %d (Source: %d, Tests: %d)
│                                                                │
│ Available Commands:                                            │
│   analyze     - Show project analysis summary                  │
│   files       - List all source files                          │
│   patterns    - Show detected patterns                         │
│   suggest     - Generate refactoring suggestions               │
│   help        - Show this help                                 │
│   quit        - Exit                                           │
│                                                                │
╰────────────────────────────────────────────────────────────────╯

`, filepath.Base(meta.Path), meta.Architecture,
		meta.Stats.TotalFiles, meta.Stats.SourceFiles, meta.Stats.TestFiles)

	fmt.Println("Type 'help' for commands or 'quit' to exit")
	fmt.Println()

	// Interactive loop
	for {
		fmt.Print("rational-ai> ")
		var cmd string
		_, err := fmt.Scanln(&cmd)
		if err != nil {
			break
		}

		switch cmd {
		case "analyze":
			ac := NewAnalyzeCommand()
			ac.path = ic.path
			ac.format = "summary"
			ac.printSummary(meta)
		case "files":
			fmt.Printf("Source Files (%d):\n", meta.Stats.SourceFiles)
			count := 0
			for _, f := range meta.Files {
				if !f.IsTest {
					fmt.Printf("  %3d. %s (%d lines)\n", count+1, f.RelativePath, f.Lines)
					count++
					if count >= 10 {
						fmt.Printf("       ... and %d more\n", meta.Stats.SourceFiles-count)
						break
					}
				}
			}
		case "patterns":
			fmt.Printf("Detected Architecture: %s\n", meta.Architecture)
			fmt.Printf("Suggested Patterns:\n")
			fmt.Printf("  - models / entities\n")
			fmt.Printf("  - handlers / controllers\n")
			fmt.Printf("  - validators\n")
			fmt.Printf("  - errors\n")
		case "suggest":
			fmt.Println("Refactoring suggestions coming in Phase 2...")
			fmt.Println("  - Pattern conformance analysis")
			fmt.Println("  - Linter integration results")
			fmt.Println("  - Actionable refactoring recommendations")
		case "help":
			fmt.Println("Commands: analyze, files, patterns, suggest, help, quit")
		case "quit", "exit":
			fmt.Println("Goodbye!")
			return nil
		default:
			fmt.Printf("Unknown command: %s (type 'help' for commands)\n", cmd)
		}
		fmt.Println()
	}

	return nil
}

// minInt returns the minimum of two integers
func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}
