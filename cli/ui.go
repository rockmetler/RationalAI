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

// Card represents a single architecture option card for the deck UI
type Card struct {
	Title       string    // e.g., "Simple REST API"
	Verb        string    // e.g., "CRUD"
	Description string    // e.g., "Stateless REST API backed by PostgreSQL..."
	Patterns    []string  // e.g., ["postgres_schema", "validation", ...]
	Score       float64   // overall recommendation score (0-1)
	Efficiency  float64   // 0-1
	Readability float64   // 0-1
	Complexity  float64   // 0-1 (lower is simpler)
	Constraints []string  // which constraints this satisfies
	Warning     string    // optional note about constraint mismatches
}

// CardDeck displays a paged deck of architecture cards. A numeric pick
// returns (index, ""); typing free text instead of a number (anything other
// than a page number, "n", or "p") is treated as a natural-language
// refinement request and returns (-1, thatText).
func (u *UI) CardDeck(cards []*Card) (int, string) {
	if len(cards) == 0 {
		return -1, ""
	}

	currentPage := 0
	cardsPerPage := 3

	for {
		// Calculate page bounds
		start := currentPage * cardsPerPage
		end := start + cardsPerPage
		if end > len(cards) {
			end = len(cards)
		}

		u.Section("Architecture Options")
		fmt.Printf("Page %d of %d (showing %d-%d of %d options)\n\n",
			currentPage+1, (len(cards)+cardsPerPage-1)/cardsPerPage,
			start+1, end, len(cards))

		// Display cards on this page
		for pageIdx, card := range cards[start:end] {
			globalIdx := start + pageIdx
			u.displayCard(globalIdx+1, card)
		}

		// Display menu options
		fmt.Printf("\n")
		numOptions := end - start
		for i := 1; i <= numOptions; i++ {
			fmt.Printf("[%d] Select option %d\n", i, start+i)
		}

		if end < len(cards) {
			fmt.Printf("[N] Next page\n")
		}
		if currentPage > 0 {
			fmt.Printf("[P] Previous page\n")
		}
		fmt.Printf("Or type a refinement request (e.g. \"show me something more read-optimized\")\n")

		fmt.Printf("\nChoice: ")
		rawInput, _ := u.reader.ReadString('\n')
		rawInput = strings.TrimSpace(rawInput)
		input := strings.ToLower(rawInput)

		// Parse input
		if input == "n" && end < len(cards) {
			currentPage++
			continue
		}
		if input == "p" && currentPage > 0 {
			currentPage--
			continue
		}

		// Try to parse as number
		var choice int
		_, err := fmt.Sscanf(input, "%d", &choice)
		if err == nil && choice >= 1 && choice <= numOptions {
			return start + choice - 1, "" // Return global index
		}

		if rawInput == "" {
			fmt.Print("Invalid choice. Please try again: ")
			continue
		}

		// Anything else is treated as a free-text refinement request
		return -1, rawInput
	}
}

// displayCard renders a single card with metrics
func (u *UI) displayCard(number int, card *Card) {
	fmt.Printf("┌─────────────────────────────────────────────────────┐\n")
	fmt.Printf("│ [%d] %s\n", number, card.Title)
	fmt.Printf("│     Verb: %s\n", card.Verb)
	fmt.Printf("├─────────────────────────────────────────────────────┤\n")
	fmt.Printf("│ %s\n", card.Description)
	fmt.Printf("│\n")

	// Display metrics as text bars
	fmt.Printf("│ Efficiency:   %s %.0f%%\n", metricBar(card.Efficiency), card.Efficiency*100)
	fmt.Printf("│ Readability:  %s %.0f%%\n", metricBar(card.Readability), card.Readability*100)
	fmt.Printf("│ Simplicity:   %s %.0f%%\n", metricBar(1-card.Complexity), (1-card.Complexity)*100)
	fmt.Printf("│ Confidence:   %s %.0f%%\n", metricBar(card.Score), card.Score*100)

	// Display patterns
	fmt.Printf("│\n")
	fmt.Printf("│ Patterns: %s\n", strings.Join(card.Patterns, ", "))

	// Display warning if present
	if card.Warning != "" {
		fmt.Printf("│ ⚠ %s\n", card.Warning)
	}

	fmt.Printf("└─────────────────────────────────────────────────────┘\n")
}

// metricBar creates a simple metric visualization bar
func metricBar(value float64) string {
	barLength := 10
	filled := int(value * float64(barLength))
	if filled > barLength {
		filled = barLength
	}
	bar := strings.Repeat("█", filled) + strings.Repeat("░", barLength-filled)
	return "[" + bar + "]"
}
