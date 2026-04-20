package cli

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

// UI provides terminal user interface primitives
type UI struct {
	reader *bufio.Reader
}

// NewUI creates a new terminal UI
func NewUI() *UI {
	return &UI{
		reader: bufio.NewReader(os.Stdin),
	}
}

// Header prints a section header
func (u *UI) Header(title string) {
	fmt.Printf("\n%s\n", strings.Repeat("=", 60))
	fmt.Printf("  %s\n", title)
	fmt.Printf("%s\n\n", strings.Repeat("=", 60))
}

// Section prints a subsection header
func (u *UI) Section(title string) {
	fmt.Printf("\n%s\n", title)
	fmt.Printf("%s\n", strings.Repeat("-", len(title)))
}

// Success prints a success message
func (u *UI) Success(msg string) {
	fmt.Printf("✓ %s\n", msg)
}

// Error prints an error message
func (u *UI) Error(msg string) {
	fmt.Printf("✗ %s\n", msg)
}

// Info prints an info message
func (u *UI) Info(msg string) {
	fmt.Printf("  %s\n", msg)
}

// Prompt asks for user input and returns the response
func (u *UI) Prompt(question string) string {
	fmt.Printf("%s: ", question)
	response, _ := u.reader.ReadString('\n')
	return strings.TrimSpace(response)
}

// Choice presents multiple options and returns the selected index
func (u *UI) Choice(options []*ChoiceOption) int {
	for i, opt := range options {
		fmt.Printf("\n[%d] %s\n", i+1, opt.Title)
		fmt.Printf("    Score: %.2f/1.0\n", opt.Score)
		fmt.Printf("    %s\n", opt.Description)
	}

	for {
		fmt.Printf("\nSelect option (1-%d): ", len(options))
		input, _ := u.reader.ReadString('\n')
		input = strings.TrimSpace(input)

		if input == "" {
			fmt.Print("Please enter a number: ")
			continue
		}

		var choice int
		_, err := fmt.Sscanf(input, "%d", &choice)
		if err != nil || choice < 1 || choice > len(options) {
			fmt.Printf("Invalid choice. Please enter a number between 1 and %d.\n", len(options))
			continue
		}

		return choice - 1
	}
}

// ChoiceOption represents an option for user selection
type ChoiceOption struct {
	Title       string
	Description string
	Score       float64
}

// Progress prints a progress indicator
func (u *UI) Progress(step, total int, message string) {
	percent := (step * 100) / total
	bar := progressBar(percent, 40)
	fmt.Printf("\r[%s] %3d%% - %s", bar, percent, message)
	if step == total {
		fmt.Printf("\n")
	}
}

// Table prints a simple table
func (u *UI) Table(headers []string, rows [][]string) {
	// Calculate column widths
	widths := make([]int, len(headers))
	for i, h := range headers {
		widths[i] = len(h)
	}
	for _, row := range rows {
		for i, cell := range row {
			if len(cell) > widths[i] {
				widths[i] = len(cell)
			}
		}
	}

	// Print header
	for i, h := range headers {
		fmt.Printf("%-*s  ", widths[i], h)
	}
	fmt.Printf("\n")

	// Print separator
	for i := range headers {
		fmt.Printf("%s  ", strings.Repeat("-", widths[i]))
	}
	fmt.Printf("\n")

	// Print rows
	for _, row := range rows {
		for i, cell := range row {
			fmt.Printf("%-*s  ", widths[i], cell)
		}
		fmt.Printf("\n")
	}
}

// progressBar creates a simple progress bar
func progressBar(percent, width int) string {
	filled := (percent * width) / 100
	bar := strings.Repeat("█", filled) + strings.Repeat("░", width-filled)
	return bar
}

// Summary prints a final summary
func (u *UI) Summary(projectPath string, files []string, duration float64, testsPassed int) {
	u.Header("Build Complete!")

	fmt.Printf("Project Location: %s\n", projectPath)
	fmt.Printf("Build Time: %.2f seconds\n", duration)
	fmt.Printf("Files Generated: %d\n", len(files))
	fmt.Printf("Tests Passed: %d\n\n", testsPassed)

	u.Section("Generated Files")
	for _, f := range files {
		u.Info(f)
	}

	u.Section("Next Steps")
	fmt.Printf("\n  cd %s\n", projectPath)
	fmt.Printf("  go run main.go\n")
	fmt.Printf("  curl http://localhost:8080/tasks\n\n")
}

// Confirm asks for yes/no confirmation
func (u *UI) Confirm(question string) bool {
	for {
		fmt.Printf("%s (y/n): ", question)
		response, _ := u.reader.ReadString('\n')
		response = strings.TrimSpace(strings.ToLower(response))

		if response == "y" || response == "yes" {
			return true
		}
		if response == "n" || response == "no" {
			return false
		}
		fmt.Print("Please enter 'y' or 'n': ")
	}
}

// ShowSchema displays all entities and their fields
func (u *UI) ShowSchema(entities []*SchemaEntity) {
	if len(entities) == 0 {
		u.Info("No entities defined")
		return
	}

	headers := []string{"Entity", "Field", "Type", "Required"}
	rows := [][]string{}

	for _, entity := range entities {
		if len(entity.Fields) == 0 {
			rows = append(rows, []string{entity.Name, "(no fields)", "", ""})
		} else {
			for i, field := range entity.Fields {
				entityCol := entity.Name
				if i > 0 {
					entityCol = ""
				}
				required := "no"
				if field.Required {
					required = "yes"
				}
				rows = append(rows, []string{entityCol, field.Name, field.Type, required})
			}
		}
	}

	u.Table(headers, rows)
}

// SchemaEntity wraps entity data for schema display
type SchemaEntity struct {
	Name   string
	Fields []*SchemaField
}

// SchemaField wraps field data for schema display
type SchemaField struct {
	Name     string
	Type     string
	Required bool
}

// SchemaCommand reads a schema review command from stdin
func (u *UI) SchemaCommand() string {
	fmt.Print("\nschema> ")
	response, _ := u.reader.ReadString('\n')
	return strings.TrimSpace(response)
}
