package cli

import (
	"fmt"
	"os"
	"path/filepath"
	"time"

	"codegen/engine"
	"codegen/library"
)

// App is the main CLI application
type App struct {
	UI            *UI
	Parser        IntentParser
	PromptOpt     *engine.PromptOptimizer
	UsingLocalLLM bool
}

// IntentParser is the interface for intent parsing
type IntentParser interface {
	Parse(userInput string) (*engine.Request, error)
	IsAvailable() bool
}

// NewApp creates a new CLI application
func NewApp() *App {
	app := &App{
		UI:        NewUI(),
		PromptOpt: engine.NewPromptOptimizer(),
	}

	// Try to use local Gemma (Ollama)
	gemmaParser := engine.NewGemmaParser(&engine.GemmaConfig{
		OllamaURL: "http://localhost:11434",
		Model:     "gemma:7b",
	})

	if gemmaParser.IsAvailable() {
		app.Parser = gemmaParser
		app.UsingLocalLLM = true
	} else {
		// Fall back to interactive mode
		app.Parser = nil
		app.UsingLocalLLM = false
	}

	return app
}

// Run executes the full RationalAI flow
func (a *App) Run() error {
	a.UI.Header("RationalAI - Code Generation")

	// Show mode
	if a.UsingLocalLLM {
		a.UI.Success("Using local Gemma (Ollama) for intent parsing")
	} else {
		a.UI.Info("Gemma not detected - using interactive mode")
		a.UI.Info("Tip: Install Ollama (https://ollama.ai) and run 'ollama pull gemma:7b' for faster parsing")
	}
	fmt.Println()

	// Step 1: Create or parse request
	req, err := a.parseIntent()
	if err != nil {
		a.UI.Error(fmt.Sprintf("Failed to parse intent: %v", err))
		return err
	}

	a.UI.Success(fmt.Sprintf("Created request: %s", req.ID))

	// Step 2: Find options
	a.UI.Section("Step 2: Finding Architecture Options")
	lib := library.New()
	agg := engine.NewAggregator(lib)

	options, err := agg.FindOptions(req)
	if err != nil {
		a.UI.Error(fmt.Sprintf("Aggregation failed: %v", err))
		return err
	}

	engine.SortOptions(options)

	// Present options to user
	choiceOpts := make([]*ChoiceOption, len(options))
	for i, opt := range options {
		choiceOpts[i] = &ChoiceOption{
			Title:       opt.Architecture,
			Description: opt.Reasoning,
			Score:       opt.Score,
		}
	}

	selected := a.UI.Choice(choiceOpts)
	selectedOpt := options[selected]

	a.UI.Success(fmt.Sprintf("Selected: %s (Score: %.2f)", selectedOpt.Architecture, selectedOpt.Score))

	// Step 3: Confirm proceeding
	a.UI.Section("Step 3: Review & Confirm")
	fmt.Printf("\nArchitecture: %s\n", selectedOpt.Architecture)
	fmt.Printf("Patterns: %v\n", selectedOpt.Patterns)
	fmt.Printf("Estimated Files: %d\n", len(selectedOpt.Files))
	fmt.Printf("Estimated LOC: %d\n\n", selectedOpt.EstimatedLOC)

	if !a.UI.Confirm("Proceed with generation?") {
		fmt.Println("Cancelled.")
		return nil
	}

	// Step 4: Execute orchestration
	a.UI.Section("Step 4: Generating Code")

	start := time.Now()
	projectPath := filepath.Join(os.TempDir(), "rationalai-"+req.ID)
	orch := engine.NewOrchestrator(projectPath, req.ID, selectedOpt.Architecture, selectedOpt.Patterns)

	if err := orch.Execute(req, selectedOpt); err != nil {
		a.UI.Error(fmt.Sprintf("Orchestration failed: %v", err))
		return err
	}

	duration := time.Since(start).Seconds()

	// Clean up compiled binaries to save space (keep source and docs)
	a.cleanupBinaries(projectPath)

	// Step 5: Summary
	a.UI.Summary(projectPath, selectedOpt.Files, duration, 6)

	return nil
}

// parseIntent uses LLM if available, falls back to interactive
func (a *App) parseIntent() (*engine.Request, error) {
	a.UI.Section("Step 1: Describe Your Intent")

	userInput := a.UI.Prompt("What do you want to build?")
	if userInput == "" {
		userInput = "REST API"
	}

	// Try LLM first
	if a.UsingLocalLLM && a.Parser != nil {
		fmt.Println("\nParsing intent with Gemma...")
		req, err := a.Parser.Parse(userInput)
		if err == nil {
			// Record for future prompt optimization
			a.PromptOpt.RecordFeedback(userInput, req, "good")
			return req, nil
		}
		// Fall back to interactive if LLM fails
		a.UI.Error(fmt.Sprintf("LLM parsing failed: %v - using interactive mode", err))
	}

	// Interactive fallback
	return a.createRequestInteractive(userInput)
}

// createRequestInteractive builds a request through user interaction (fallback)
func (a *App) createRequestInteractive(initialIntent string) (*engine.Request, error) {
	intent := initialIntent
	if intent == "" {
		intent = "REST API"
	}

	domain := a.UI.Prompt("What domain? (e.g., productivity, ecommerce)")
	if domain == "" {
		domain = "general"
	}

	// Create request with defaults (POC version)
	req := engine.NewRequest("req_interactive", intent, domain)

	// For POC: pre-populate with Task entity and endpoints
	task := req.AddEntity("Task")
	task.AddField("id", "uuid")
	task.AddField("title", "string")
	task.AddField("status", "string")
	task.AddField("dueDate", "date")
	task.AddField("createdAt", "timestamp")

	req.AddEndpoint("GET", "/tasks", "", "[]Task")
	req.AddEndpoint("POST", "/tasks", "Task", "Task")
	req.AddEndpoint("GET", "/tasks/{id}", "", "Task")
	req.AddEndpoint("PATCH", "/tasks/{id}", "Task", "Task")
	req.AddEndpoint("DELETE", "/tasks/{id}", "", "empty")

	// Add constraints
	req.Constraints.Hard = []string{"PostgreSQL", "stateless"}

	// Ask about preferences
	fmt.Println("\nCode Preferences (0.0 = not important, 1.0 = very important):")
	efficiency := a.promptFloat("Efficiency (speed/throughput)", 0.7)
	readability := a.promptFloat("Readability (clean, understandable code)", 0.8)

	req.Preferences.Efficiency = efficiency
	req.Preferences.Readability = readability

	// Validate
	if err := req.Validate(); err != nil {
		return nil, err
	}

	return req, nil
}

// promptFloat asks for a float input with a default value
func (a *App) promptFloat(question string, defaultVal float64) float64 {
	fmt.Printf("%s (default: %.1f): ", question, defaultVal)
	input, _ := a.UI.reader.ReadString('\n')
	if len(input) > 0 {
		input = input[:len(input)-1] // remove newline
	}

	if input == "" {
		return defaultVal
	}

	var val float64
	_, err := fmt.Sscanf(input, "%f", &val)
	if err != nil || val < 0 || val > 1 {
		fmt.Printf("Invalid input, using default: %.1f\n", defaultVal)
		return defaultVal
	}

	return val
}

// cleanupBinaries removes compiled executables to save disk space
func (a *App) cleanupBinaries(projectPath string) {
	// Remove compiled binaries but keep source code and docs
	binaries := []string{"main", "api", "task_api", "server"}
	for _, binary := range binaries {
		path := filepath.Join(projectPath, binary)
		if err := os.Remove(path); err == nil {
			a.UI.Success(fmt.Sprintf("Cleaned up %s", binary))
		}
	}
}
