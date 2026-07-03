package cli

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/pterm/pterm"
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
	pterm.Println()
	pterm.DefaultHeader.WithFullWidth().WithBackgroundStyle(pterm.NewStyle(pterm.BgCyan)).WithTextStyle(pterm.NewStyle(pterm.FgBlack, pterm.Bold)).Println(title)
	pterm.Println()
}

// Section prints a subsection header
func (u *UI) Section(title string) {
	pterm.DefaultSection.WithTopPadding(1).WithBottomPadding(0).Println(title)
}

// Success prints a success message
func (u *UI) Success(msg string) {
	pterm.Success.Println(msg)
}

// Error prints an error message
func (u *UI) Error(msg string) {
	pterm.Error.Println(msg)
}

// Info prints an info message
func (u *UI) Info(msg string) {
	pterm.Info.Println(msg)
}

// Prompt asks for user input and returns the response
func (u *UI) Prompt(question string) string {
	pterm.FgCyan.Printf("%s: ", question)
	response, _ := u.reader.ReadString('\n')
	return strings.TrimSpace(response)
}

// Choice presents multiple options and returns the selected index
func (u *UI) Choice(options []*ChoiceOption) int {
	for i, opt := range options {
		pterm.Println()
		pterm.NewStyle(pterm.FgCyan, pterm.Bold).Printf("[%d] %s\n", i+1, opt.Title)
		pterm.FgGray.Printf("    Score: %.2f/1.0\n", opt.Score)
		fmt.Printf("    %s\n", opt.Description)
	}

	for {
		pterm.NewStyle(pterm.FgCyan, pterm.Bold).Printf("\nSelect option (1-%d): ", len(options))
		input, _ := u.reader.ReadString('\n')
		input = strings.TrimSpace(input)

		if input == "" {
			pterm.Warning.Print("Please enter a number: ")
			continue
		}

		var choice int
		_, err := fmt.Sscanf(input, "%d", &choice)
		if err != nil || choice < 1 || choice > len(options) {
			pterm.Warning.Printfln("Invalid choice. Please enter a number between 1 and %d.", len(options))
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
	fmt.Printf("\r[%s] %s - %s", pterm.FgCyan.Sprint(bar), pterm.Bold.Sprintf("%3d%%", percent), message)
	if step == total {
		fmt.Printf("\n")
	}
}

// Table prints a simple table
func (u *UI) Table(headers []string, rows [][]string) {
	data := make(pterm.TableData, 0, len(rows)+1)
	data = append(data, headers)
	data = append(data, rows...)

	if err := pterm.DefaultTable.WithHasHeader().WithBoxed().WithData(data).Render(); err != nil {
		// Fall back to plain printing if rendering fails for any reason
		fmt.Println(strings.Join(headers, "  "))
		for _, row := range rows {
			fmt.Println(strings.Join(row, "  "))
		}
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

	pterm.NewStyle(pterm.FgLightWhite, pterm.Bold).Print("Project Location: ")
	fmt.Println(projectPath)
	pterm.NewStyle(pterm.FgLightWhite, pterm.Bold).Print("Build Time: ")
	fmt.Printf("%.2f seconds\n", duration)
	pterm.NewStyle(pterm.FgLightWhite, pterm.Bold).Print("Files Generated: ")
	fmt.Println(len(files))
	pterm.NewStyle(pterm.FgLightWhite, pterm.Bold).Print("Tests Passed: ")
	fmt.Println(testsPassed)

	u.Section("Generated Files")
	for _, f := range files {
		pterm.FgGreen.Printf("  + %s\n", f)
	}

	u.Section("Next Steps")
	pterm.Println()
	pterm.FgCyan.Printf("  cd %s\n", projectPath)
	pterm.FgCyan.Println("  go run main.go")
	pterm.FgCyan.Println("  curl http://localhost:8080/tasks")
	pterm.Println()
}

// Confirm asks for yes/no confirmation
func (u *UI) Confirm(question string) bool {
	for {
		pterm.NewStyle(pterm.FgCyan, pterm.Bold).Printf("%s (y/n): ", question)
		response, _ := u.reader.ReadString('\n')
		response = strings.TrimSpace(strings.ToLower(response))

		if response == "y" || response == "yes" {
			return true
		}
		if response == "n" || response == "no" {
			return false
		}
		pterm.Warning.Print("Please enter 'y' or 'n': ")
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
					required = pterm.FgYellow.Sprint("yes")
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
	pterm.NewStyle(pterm.FgMagenta, pterm.Bold).Print("\nschema> ")
	response, _ := u.reader.ReadString('\n')
	return strings.TrimSpace(response)
}

// Card represents a single architecture option card for the deck UI
type Card struct {
	Title       string   // e.g., "Simple REST API"
	Verb        string   // e.g., "CRUD"
	Description string   // e.g., "Stateless REST API backed by PostgreSQL..."
	Patterns    []string // e.g., ["postgres_schema", "validation", ...]
	Score       float64  // overall recommendation score (0-1)
	Efficiency  float64  // 0-1
	Readability float64  // 0-1
	Complexity  float64  // 0-1 (lower is simpler)
	Constraints []string // which constraints this satisfies
	Warning     string   // optional note about constraint mismatches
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
		end := min(start+cardsPerPage, len(cards))

		u.Section("Architecture Options")
		pterm.FgGray.Printfln("Page %d of %d (showing %d-%d of %d options)\n",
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
			pterm.FgCyan.Printfln("[%d] Select option %d", i, start+i)
		}

		if end < len(cards) {
			pterm.FgGray.Println("[N] Next page")
		}
		if currentPage > 0 {
			pterm.FgGray.Println("[P] Previous page")
		}
		pterm.FgGray.Println("Or type a refinement request (e.g. \"show me something more read-optimized\")")

		pterm.NewStyle(pterm.FgMagenta, pterm.Bold).Print("\nChoice: ")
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
			pterm.Warning.Print("Invalid choice. Please try again: ")
			continue
		}

		// Anything else is treated as a free-text refinement request
		return -1, rawInput
	}
}

// displayCard renders a single card with metrics
func (u *UI) displayCard(number int, card *Card) {
	var body strings.Builder

	fmt.Fprintf(&body, "%s\n", pterm.NewStyle(pterm.FgGray).Sprintf("Verb: %s", card.Verb))
	fmt.Fprintln(&body)
	fmt.Fprintln(&body, card.Description)
	fmt.Fprintln(&body)

	fmt.Fprintf(&body, "%-13s %s %s\n", "Efficiency:", metricBar(card.Efficiency), metricPercent(card.Efficiency))
	fmt.Fprintf(&body, "%-13s %s %s\n", "Readability:", metricBar(card.Readability), metricPercent(card.Readability))
	fmt.Fprintf(&body, "%-13s %s %s\n", "Simplicity:", metricBar(1-card.Complexity), metricPercent(1-card.Complexity))
	fmt.Fprintf(&body, "%-13s %s %s\n", "Confidence:", metricBar(card.Score), metricPercent(card.Score))

	fmt.Fprintln(&body)
	fmt.Fprintf(&body, "%s %s\n", pterm.NewStyle(pterm.FgGray).Sprint("Patterns:"), strings.Join(card.Patterns, ", "))

	if card.Warning != "" {
		fmt.Fprintf(&body, "%s\n", pterm.Warning.Sprintf("⚠ %s", card.Warning))
	}

	title := pterm.NewStyle(pterm.FgCyan, pterm.Bold).Sprintf(" [%d] %s ", number, card.Title)
	pterm.DefaultBox.WithTitle(title).WithTitleTopCenter().Println(strings.TrimRight(body.String(), "\n"))
}

// metricBar creates a colored metric visualization bar
func metricBar(value float64) string {
	barLength := 10
	filled := min(int(value*float64(barLength)), barLength)
	bar := strings.Repeat("█", filled) + strings.Repeat("░", barLength-filled)

	color := pterm.FgRed
	switch {
	case value >= 0.7:
		color = pterm.FgGreen
	case value >= 0.4:
		color = pterm.FgYellow
	}

	return color.Sprint("[" + bar + "]")
}

// metricPercent renders a percentage matching a metric's color band.
func metricPercent(value float64) string {
	color := pterm.FgRed
	switch {
	case value >= 0.7:
		color = pterm.FgGreen
	case value >= 0.4:
		color = pterm.FgYellow
	}
	return color.Sprintf("%.0f%%", value*100)
}
