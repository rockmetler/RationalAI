package cli

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/pterm/pterm"

	"codegen/engine"
	"codegen/engine/analyzer"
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
// It also implements LLMClient for semantic edits
type IntentParser interface {
	Parse(userInput string) (*engine.Request, error)
	IsAvailable() bool
	Generate(prompt string) (string, error) // LLMClient interface
}

// NewApp creates a new CLI application
func NewApp() *App {
	app := &App{
		UI:        NewUI(),
		PromptOpt: engine.NewPromptOptimizer(),
	}

	// Try to use local Gemma (Ollama)
	fmt.Fprintf(os.Stderr, "[DEBUG] Creating Gemma parser\n")
	gemmaParser := engine.NewGemmaParser(&engine.GemmaConfig{
		OllamaURL: "http://localhost:11434",
		Model:     "gemma:7b",
		Timeout:   60 * time.Second, // Add timeout to prevent hanging
	})

	fmt.Fprintf(os.Stderr, "[DEBUG] Checking Gemma availability\n")
	if gemmaParser.IsAvailable() {
		fmt.Fprintf(os.Stderr, "[DEBUG] Gemma IS available\n")
		app.Parser = gemmaParser
		app.UsingLocalLLM = true
	} else {
		// Fall back to interactive mode
		fmt.Fprintf(os.Stderr, "[DEBUG] Gemma NOT available\n")
		app.Parser = nil
		app.UsingLocalLLM = false
	}

	return app
}

// Run executes the main menu and dispatches to workflows.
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

	// Main menu
	choices := []*ChoiceOption{
		{Title: "Generate code", Description: "Generate a new project from intent"},
		{Title: "Add a pattern", Description: "Use Gemma to build and validate a new template pattern"},
	}
	action := a.UI.Choice(choices)

	switch action {
	case 0:
		return a.runGenerate()
	case 1:
		return a.RunPatternAdd()
	}
	return nil
}

// runGenerate executes the full RationalAI generation flow.
func (a *App) runGenerate() error {
	// Step 1: Create or parse request
	req, err := a.parseIntent()
	if err != nil {
		a.UI.Error(fmt.Sprintf("Failed to parse intent: %v", err))
		return err
	}

	a.UI.Success(fmt.Sprintf("Created request: %s", req.ID))

	// Step 1b: Review & refine schema
	a.UI.Section("Step 1b: Review Schema")
	if err := a.reviewSchema(req); err != nil {
		a.UI.Error(fmt.Sprintf("Schema review failed: %v", err))
		return err
	}

	// Step 2: Find options, with a refinement loop
	a.UI.Section("Step 2: Finding Architecture Options")

	cards, options, err := a.buildArchitectureCards(req)
	if err != nil {
		a.UI.Error(fmt.Sprintf("Aggregation failed: %v", err))
		return err
	}

	var selectedOpt *engine.AggregationOption
	for {
		selected, refineText := a.UI.CardDeck(cards)
		if refineText == "" {
			selectedOpt = options[selected]
			break
		}

		refiner := engine.NewArchitectureRefiner()
		if a.UsingLocalLLM && a.Parser != nil {
			refiner.SetLLM(a.Parser)
		}
		delta, err := refiner.Refine(refineText, req)
		if err != nil {
			a.UI.Error(fmt.Sprintf("Couldn't understand that refinement: %v", err))
			continue
		}
		newReq := req.ApplyArchitectureDelta(delta)

		newCards, newOptions, err := a.buildArchitectureCards(newReq)
		if err != nil {
			var appErr *engine.AppError
			if errors.As(err, &appErr) && appErr.Code == "NOT_FOUND" {
				a.UI.Info(fmt.Sprintf("No architectures support that yet (%s) — keeping current options.", newReq.Verb))
				continue
			}
			a.UI.Error(fmt.Sprintf("Refinement failed: %v", err))
			continue
		}
		*req = *newReq
		cards, options = newCards, newOptions
		if delta.Reasoning != "" {
			a.UI.Info(delta.Reasoning)
		}
	}

	a.UI.Success(fmt.Sprintf("Selected: %s (Score: %.2f)", selectedOpt.Architecture, selectedOpt.Score))

	// Step 3: Confirm proceeding
	a.UI.Section("Step 3: Review & Confirm")
	fmt.Println()
	pterm.NewStyle(pterm.FgLightWhite, pterm.Bold).Print("Architecture: ")
	fmt.Println(selectedOpt.Architecture)
	pterm.NewStyle(pterm.FgLightWhite, pterm.Bold).Print("Patterns: ")
	fmt.Printf("%v\n", selectedOpt.Patterns)
	pterm.NewStyle(pterm.FgLightWhite, pterm.Bold).Print("Estimated Files: ")
	fmt.Println(len(selectedOpt.Files))
	pterm.NewStyle(pterm.FgLightWhite, pterm.Bold).Print("Estimated LOC: ")
	fmt.Println(selectedOpt.EstimatedLOC)
	fmt.Println()

	if !a.UI.Confirm("Proceed with generation?") {
		fmt.Println("Cancelled.")
		return nil
	}

	// Step 4: Execute orchestration
	a.UI.Section("Step 4: Generating Code")

	start := time.Now()
	// Create unique directory for each generation (includes timestamp to avoid collisions)
	timestamp := time.Now().Format("20060102-150405")
	projectPath := filepath.Join(os.TempDir(), fmt.Sprintf("rationalai-%s-%s", req.ID, timestamp))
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

// buildArchitectureCards scores architecture options for req and converts
// them into Cards for the deck UI. Called once initially and again after
// every architecture-stage refinement.
func (a *App) buildArchitectureCards(req *engine.Request) ([]*Card, []*engine.AggregationOption, error) {
	lib := library.NewWithDiskPatterns("./patterns")
	agg := engine.NewAggregator(lib)

	options, err := agg.FindOptions(req)
	if err != nil {
		return nil, nil, err
	}

	engine.SortOptions(options)

	// Convert AggregationOption to Card for the deck UI
	cards := make([]*Card, len(options))
	archList := lib.ListArchitectures()
	for i, opt := range options {
		// Find the Architecture object to get Verb
		var arch *library.Architecture
		for _, candidate := range archList {
			if candidate.ID == opt.Architecture {
				arch = candidate
				break
			}
		}

		card := &Card{
			Title:       arch.Name,
			Verb:        arch.Verb,
			Description: arch.Description,
			Patterns:    opt.Patterns,
			Score:       opt.Score,
			Efficiency:  0.85, // TODO: calculate from patterns
			Readability: 0.85, // TODO: calculate from patterns
			Complexity:  0.5,  // TODO: calculate from patterns
		}
		cards[i] = card
	}

	return cards, options, nil
}

// RunPatternAdd orchestrates interactive pattern generation and validation with Gemma.
func (a *App) RunPatternAdd() error {
	if !a.UsingLocalLLM || a.Parser == nil {
		a.UI.Error("Pattern generation requires Gemma (Ollama) to be running.")
		a.UI.Info("Install Ollama from https://ollama.ai and run 'ollama pull gemma:7b', then start the Ollama service.")
		return fmt.Errorf("LLM not available")
	}

	a.UI.Header("RationalAI - Add Pattern")

	// Collect language
	languages := a.getAvailableLanguages()
	if len(languages) == 0 {
		a.UI.Error("No language directories found in ./patterns")
		return fmt.Errorf("no languages available")
	}

	lang := a.selectLanguage(languages)

	// Collect pattern name and description
	patternName := a.UI.Prompt("Pattern name (e.g., strategy, observer, repository)")
	description := a.UI.Prompt("Describe what this pattern should do")

	isLogicGate := a.UI.Choice([]*ChoiceOption{
		{Title: "No", Description: "A regular whole-file pattern (handlers, models, etc.)"},
		{Title: "Yes", Description: "A logic-gate snippet under patterns/{lang}/logic/ - requires a linked _test pattern and passes a behavioral test gate, not just compile/lint"},
	}) == 1

	// Build request
	req := engine.PatternRequest{
		Language:      lang,
		PatternName:   patternName,
		Description:   description,
		MaxIterations: 30,
		IsLogicGate:   isLogicGate,
	}

	// Create iterator and run generation
	iterator := engine.NewPatternIterator(a.Parser, "./patterns")
	iterator.SetProgressWriter(os.Stdout)

	a.UI.Section("Generating Pattern")
	fmt.Printf("Language: %s\nPattern: %s\nMax iterations: %d\n\n", lang, patternName, req.MaxIterations)

	result, err := iterator.Generate(req)
	if err != nil {
		a.UI.Error(fmt.Sprintf("Generation failed: %v", err))
		return err
	}

	if result.Success {
		ext := a.deriveExtensionForDisplay(lang)
		filepath := fmt.Sprintf("patterns/%s/%s.%s.tmpl", lang, patternName, ext)
		if isLogicGate {
			filepath = fmt.Sprintf("patterns/%s/logic/%s.%s.tmpl", lang, patternName, ext)
		}
		a.UI.Success(fmt.Sprintf("Pattern created successfully in %d iteration(s)", result.Iterations))
		a.UI.Success(fmt.Sprintf("Added: %s", filepath))
		fmt.Println()
		a.UI.Info("The pattern is now available for code generation.")
		return nil
	}

	a.UI.Error(fmt.Sprintf("Pattern could not be validated after %d iterations", result.Iterations))
	if len(result.Errors) > 0 {
		fmt.Println("\nFailed validation stages:")
		for _, err := range result.Errors {
			fmt.Printf("  Iteration %d (%s): %s\n", err.Iteration, err.Stage, err.Summary)
		}
	}
	return fmt.Errorf("pattern generation exhausted retries")
}

// getAvailableLanguages returns the list of language directories in patterns/.
func (a *App) getAvailableLanguages() []string {
	entries, err := os.ReadDir("./patterns")
	if err != nil {
		return []string{}
	}

	var languages []string
	for _, entry := range entries {
		if entry.IsDir() && entry.Name() != "logic" && !strings.Contains(entry.Name(), ".") {
			languages = append(languages, entry.Name())
		}
	}
	return languages
}

// selectLanguage prompts the user to choose a language from the available list.
func (a *App) selectLanguage(languages []string) string {
	choices := make([]*ChoiceOption, len(languages))
	for i, lang := range languages {
		choices[i] = &ChoiceOption{
			Title:       lang,
			Description: "",
		}
	}
	selected := a.UI.Choice(choices)
	return languages[selected]
}

// deriveExtensionForDisplay maps language to file extension for display purposes.
func (a *App) deriveExtensionForDisplay(language string) string {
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

// RunEdit runs the semantic edit loop workflow
// Takes a project path and user intent, applies semantic changes and regenerates code
func (a *App) RunEdit(projectPath, userIntent string) error {
	a.UI.Header("RationalAI - Semantic Edit Loop")

	// Step 1: Analyze current project
	a.UI.Section("Step 1: Analyzing Current Project")
	currentReq, editedFiles, err := a.analyzeProject(projectPath)
	if err != nil {
		a.UI.Error(fmt.Sprintf("Project analysis failed: %v", err))
		return err
	}
	a.UI.Success(fmt.Sprintf("Reconstructed Request: %d entities, %d endpoints",
		len(currentReq.Entities), len(currentReq.Endpoints)))

	// Step 2: Map intent to delta
	a.UI.Section("Step 2: Mapping Intent to Semantic Changes")
	fmt.Printf("User Intent: %s\n\n", userIntent)

	mapper := engine.NewIntentMapper()

	// Wire up LLM if available
	if a.UsingLocalLLM && a.Parser != nil {
		mapper.SetLLM(a.Parser)
		a.UI.Info("Using Gemma for intent understanding")
	} else {
		a.UI.Info("Note: Gemma not available - intent mapping will be limited")
	}

	delta, err := mapper.MapIntent(userIntent, currentReq)
	if err != nil {
		a.UI.Error(fmt.Sprintf("Intent mapping failed: %v", err))
		return err
	}
	a.UI.Success(fmt.Sprintf("Generated RequestDelta: %d entity changes, %d endpoint changes",
		len(delta.EntityDeltas), len(delta.EndpointDeltas)))

	// Step 3: Apply delta
	a.UI.Section("Step 3: Applying Semantic Changes")
	newReq, err := currentReq.ApplyDelta(delta)
	if err != nil {
		a.UI.Error(fmt.Sprintf("Failed to apply delta: %v", err))
		return err
	}
	a.UI.Success("Delta applied successfully")

	// Step 4: Show preview and confirm
	a.UI.Section("Step 4: Preview Changes")
	a.showChangeSummary(currentReq, newReq)

	if !a.UI.Confirm("Proceed with regeneration?") {
		fmt.Println("Edit cancelled.")
		return nil
	}

	// Step 5: Regenerate with edit preservation
	a.UI.Section("Step 5: Regenerating Code")

	start := time.Now()
	orch := engine.NewOrchestrator(projectPath, newReq.ID, "REST", []string{})

	if err := orch.RegenerateWithEdits(currentReq, newReq, editedFiles); err != nil {
		a.UI.Error(fmt.Sprintf("Regeneration failed: %v", err))
		return err
	}

	duration := time.Since(start).Seconds()

	// Step 6: Summary
	a.UI.Section("Step 6: Complete")
	a.UI.Success(fmt.Sprintf("Project updated in %.2f seconds", duration))

	return nil
}

// analyzeProject reconstructs the current Request from existing code
func (a *App) analyzeProject(projectPath string) (*engine.Request, map[string]string, error) {
	lib := library.New()
	anal := analyzer.NewAnalyzer(lib)

	editedFiles := make(map[string]string)
	currentReq := engine.NewRequest(
		fmt.Sprintf("edit-%d", time.Now().Unix()),
		"reconstructed",
		"",
	)

	// Analyze key files
	for _, filename := range []string{"models.go", "handlers.go", "schema.sql"} {
		filePath := filepath.Join(projectPath, filename)
		content, err := os.ReadFile(filePath)
		if err != nil {
			// File doesn't exist, skip
			continue
		}

		fileStr := string(content)
		editedFiles[filename] = fileStr

		// Try to match snippets
		matches, err := anal.MatchSnippets(fileStr, filename)
		if err != nil {
			// Log error but continue
			fmt.Printf("Warning: Failed to analyze %s: %v\n", filename, err)
			continue
		}

		// Extract semantics from matches
		for _, match := range matches {
			a.integrateMatchIntoRequest(currentReq, match)
		}
	}

	if len(currentReq.Entities) == 0 {
		return nil, nil, fmt.Errorf("could not reconstruct any entities from code")
	}

	return currentReq, editedFiles, nil
}

// integrateMatchIntoRequest incorporates a snippet match into the reconstructed Request
func (a *App) integrateMatchIntoRequest(req *engine.Request, match *analyzer.SnippetMatch) {
	if match == nil || match.Parameters == nil {
		return
	}

	switch match.SnippetID {
	case "db_models":
		// Extract entity name and fields from db_models pattern
		if entityName, ok := match.Parameters["EntityName"].(string); ok && entityName != "" {
			// Check if entity already exists
			if req.GetEntity(entityName) != nil {
				return
			}

			entity := req.AddEntity(entityName)

			// Add extracted fields if available
			if fieldsRaw, ok := match.Parameters["Fields"].([]map[string]string); ok {
				for _, fieldMap := range fieldsRaw {
					if fieldName, ok := fieldMap["Name"]; ok && fieldName != "" {
						fieldType := "string" // default type
						if ft, ok := fieldMap["GoType"]; ok {
							fieldType = ft
						}
						entity.AddField(fieldName, fieldType)
					}
				}
			}
		}

	case "rest_handler":
		// Extract endpoint function names from rest_handler pattern
		if endpointsRaw, ok := match.Parameters["Endpoints"].([]string); ok {
			for _, endpointFunc := range endpointsRaw {
				// Parse function name like "handleListTasks" -> method + resource
				// This is a simplified heuristic; in production, parse the actual code
				if strings.HasPrefix(endpointFunc, "handle") {
					suffix := strings.TrimPrefix(endpointFunc, "handle")
					// Try to infer HTTP method and resource from function name
					method, resource := inferMethodAndResource(suffix)
					if method != "" && resource != "" {
						path := "/" + resource
						req.AddEndpoint(method, path, "", "")
					}
				}
			}
		}

	case "validators":
		// Validators don't directly contribute to entities/endpoints, just note we found validation logic
		_ = match
	}
}

// inferMethodAndResource parses function names like "ListTasks" -> ("GET", "tasks")
func inferMethodAndResource(suffix string) (string, string) {
	// Simple heuristics based on verb prefixes
	switch {
	case strings.HasPrefix(suffix, "List"):
		resource := strings.TrimPrefix(suffix, "List")
		return "GET", strings.ToLower(resource)
	case strings.HasPrefix(suffix, "Get"):
		resource := strings.TrimPrefix(suffix, "Get")
		return "GET", strings.ToLower(resource) + "/{id}"
	case strings.HasPrefix(suffix, "Create"):
		resource := strings.TrimPrefix(suffix, "Create")
		return "POST", strings.ToLower(resource)
	case strings.HasPrefix(suffix, "Update"):
		resource := strings.TrimPrefix(suffix, "Update")
		return "PATCH", strings.ToLower(resource) + "/{id}"
	case strings.HasPrefix(suffix, "Delete"):
		resource := strings.TrimPrefix(suffix, "Delete")
		return "DELETE", strings.ToLower(resource) + "/{id}"
	case strings.HasPrefix(suffix, "Search"):
		resource := strings.TrimPrefix(suffix, "Search")
		return "GET", strings.ToLower(resource) + "/search"
	default:
		return "", ""
	}
}

// showChangeSummary displays a summary of how the Request will change
func (a *App) showChangeSummary(oldReq, newReq *engine.Request) {
	added := pterm.FgGreen
	removed := pterm.FgRed
	modified := pterm.FgYellow
	changed := false

	pterm.DefaultSection.WithTopPadding(1).WithBottomPadding(0).Println("Change Summary")

	oldEntityMap := make(map[string]*engine.Entity)
	for _, e := range oldReq.Entities {
		oldEntityMap[e.Name] = e
	}
	newEntityMap := make(map[string]*engine.Entity)
	for _, e := range newReq.Entities {
		newEntityMap[e.Name] = e
	}

	fmt.Println("Entities:")
	for _, newEnt := range newReq.Entities {
		oldEnt := oldEntityMap[newEnt.Name]
		if oldEnt == nil {
			changed = true
			added.Printfln("  + %s (new entity)", newEnt.Name)
			for _, f := range newEnt.Fields {
				added.Printfln("      %s: %s", f.Name, f.Type)
			}
			continue
		}

		oldFieldMap := make(map[string]*engine.Field)
		for _, f := range oldEnt.Fields {
			oldFieldMap[f.Name] = f
		}
		newFieldMap := make(map[string]*engine.Field)
		for _, f := range newEnt.Fields {
			newFieldMap[f.Name] = f
		}

		var fieldLines []string
		for _, newField := range newEnt.Fields {
			if oldFieldMap[newField.Name] == nil {
				fieldLines = append(fieldLines, added.Sprintf("      + %s: %s (added)", newField.Name, newField.Type))
			}
		}
		for _, oldField := range oldEnt.Fields {
			if newFieldMap[oldField.Name] == nil {
				fieldLines = append(fieldLines, removed.Sprintf("      - %s: %s (removed)", oldField.Name, oldField.Type))
			}
		}
		if len(fieldLines) > 0 {
			changed = true
			modified.Printfln("  ~ %s", newEnt.Name)
			for _, line := range fieldLines {
				fmt.Println(line)
			}
		}
	}
	for _, oldEnt := range oldReq.Entities {
		if newEntityMap[oldEnt.Name] == nil {
			changed = true
			removed.Printfln("  - %s (removed)", oldEnt.Name)
		}
	}

	oldEpMap := make(map[string]*engine.Endpoint)
	for _, ep := range oldReq.Endpoints {
		oldEpMap[ep.Method+" "+ep.Path] = ep
	}
	newEpMap := make(map[string]*engine.Endpoint)
	for _, ep := range newReq.Endpoints {
		newEpMap[ep.Method+" "+ep.Path] = ep
	}

	fmt.Println("\nEndpoints:")
	for _, newEp := range newReq.Endpoints {
		key := newEp.Method + " " + newEp.Path
		if oldEpMap[key] == nil {
			changed = true
			added.Printfln("  + %s %s (new endpoint)", newEp.Method, newEp.Path)
		}
	}
	for _, oldEp := range oldReq.Endpoints {
		key := oldEp.Method + " " + oldEp.Path
		if newEpMap[key] == nil {
			changed = true
			removed.Printfln("  - %s %s (removed)", oldEp.Method, oldEp.Path)
		}
	}

	if !changed {
		pterm.FgGray.Println("  (no changes)")
	}

	fmt.Println()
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

// reviewSchema presents the inferred schema to the user for review and refinement
func (a *App) reviewSchema(req *engine.Request) error {
	for {
		// Convert to display format
		displayEntities := make([]*SchemaEntity, len(req.Entities))
		for i, e := range req.Entities {
			displayFields := make([]*SchemaField, len(e.Fields))
			for j, f := range e.Fields {
				displayFields[j] = &SchemaField{
					Name:     f.Name,
					Type:     f.Type,
					Required: f.Required,
				}
			}
			displayEntities[i] = &SchemaEntity{
				Name:   e.Name,
				Fields: displayFields,
			}
		}

		a.UI.ShowSchema(displayEntities)
		fmt.Println("\nType 'ok' to proceed, 'enrich <Entity>'/'enrich all' to ask Gemma for more fields,")
		fmt.Println("'help' for details, or describe any change in plain English (e.g. \"cars need a mileage field, drop color\").")

		cmd := a.UI.SchemaCommand()
		if cmd == "" || cmd == "ok" || cmd == "done" || cmd == "approve" {
			return nil
		}

		parts := strings.Fields(cmd)
		if len(parts) == 0 {
			continue
		}

		switch {
		case parts[0] == "help":
			fmt.Println("\nAvailable commands:")
			fmt.Println("  ok              - Approve schema and proceed to architecture selection")
			fmt.Println("  enrich <Entity> - Ask Gemma to add fields to an entity")
			fmt.Println("  enrich all      - Ask Gemma to enrich all entities")
			fmt.Println("  <anything else> - Describe a change in plain English; Gemma maps it to a structural delta")

		case parts[0] == "enrich" && len(parts) >= 2:
			if parts[1] == "all" {
				for _, e := range req.Entities {
					a.enrichEntity(req, e)
				}
			} else {
				entityName := parts[1]
				entity := req.GetEntity(entityName)
				if entity == nil {
					a.UI.Error(fmt.Sprintf("Entity '%s' not found", entityName))
					continue
				}
				a.enrichEntity(req, entity)
			}

		default:
			if !a.UsingLocalLLM || a.Parser == nil {
				a.UI.Info("Gemma not available - only 'ok', 'enrich', and 'help' commands work without it.")
				continue
			}

			mapper := engine.NewIntentMapper()
			mapper.SetLLM(a.Parser)

			delta, err := mapper.MapIntent(cmd, req)
			if err != nil {
				a.UI.Error(fmt.Sprintf("Couldn't understand that refinement: %v", err))
				continue
			}

			newReq, err := req.ApplyDelta(delta)
			if err != nil {
				a.UI.Error(fmt.Sprintf("Failed to apply change: %v", err))
				continue
			}

			a.showChangeSummary(req, newReq)
			*req = *newReq // ApplyDelta returns a clone; propagate through the existing pointer
			a.UI.Success("Applied.")
		}
	}
}

// enrichEntity calls Gemma to add more fields to an entity
func (a *App) enrichEntity(req *engine.Request, entity *engine.Entity) {
	if a.Parser == nil {
		a.UI.Info("Gemma not available - cannot enrich entities")
		return
	}

	// Type assert to check if Parser supports enrichment
	gemmaParser, ok := a.Parser.(*engine.GemmaParser)
	if !ok {
		a.UI.Info("Current parser does not support enrichment")
		return
	}

	start := time.Now()
	a.UI.Info(fmt.Sprintf("Enriching %s entity...", entity.Name))
	newFields, err := gemmaParser.EnrichEntity(entity, req.Domain)
	if err != nil {
		a.UI.Error(fmt.Sprintf("Enrichment failed: %v", err))
		return
	}

	added := 0
	for _, f := range newFields {
		if entity.GetField(f.Name) == nil {
			entity.Fields = append(entity.Fields, f)
			added++
		}
	}
	duration := time.Since(start)
	if added > 0 {
		a.UI.Success(fmt.Sprintf("Added %d fields to %s (%.2fs)", added, entity.Name, duration.Seconds()))
	} else {
		a.UI.Info(fmt.Sprintf("No new fields to add for %s (%.2fs)", entity.Name, duration.Seconds()))
	}
}
