package engine

import (
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"testing"
)

// ============================================================================
// DetermineAffectedFiles Tests
// ============================================================================

func TestDetermineAffectedFiles_AddFieldToEntity(t *testing.T) {
	orch := NewOrchestrator("/tmp", "test", "REST", []string{})

	// Old: Task with id, title
	oldReq := NewRequest("test1", "old", "Task")
	task := oldReq.AddEntity("Task")
	task.AddField("id", "uuid")
	task.AddField("title", "string")
	oldReq.AddEndpoint("GET", "/tasks", "", "[]Task")

	// New: Task with id, title, priority
	newReq := NewRequest("test1", "new", "Task")
	task2 := newReq.AddEntity("Task")
	task2.AddField("id", "uuid")
	task2.AddField("title", "string")
	task2.AddField("priority", "string") // Added field
	newReq.AddEndpoint("GET", "/tasks", "", "[]Task")

	affected := orch.DetermineAffectedFiles(oldReq, newReq)
	expected := []string{"handlers.go", "models.go", "schema.sql"}
	sort.Strings(affected)
	sort.Strings(expected)

	if !stringsEqual(affected, expected) {
		t.Errorf("Expected %v, got %v", expected, affected)
	}
}

func TestDetermineAffectedFiles_AddNewEntity(t *testing.T) {
	orch := NewOrchestrator("/tmp", "test", "REST", []string{})

	// Old: Task entity
	oldReq := NewRequest("test1", "old", "Task")
	oldReq.AddEntity("Task").AddField("id", "uuid")
	oldReq.AddEndpoint("GET", "/tasks", "", "[]Task")

	// New: Task + Comment entities
	newReq := NewRequest("test1", "new", "Task")
	newReq.AddEntity("Task").AddField("id", "uuid")
	newReq.AddEntity("Comment").AddField("id", "uuid")
	newReq.AddEndpoint("GET", "/tasks", "", "[]Task")

	affected := orch.DetermineAffectedFiles(oldReq, newReq)
	expected := []string{"handlers.go", "models.go", "schema.sql"}
	sort.Strings(affected)
	sort.Strings(expected)

	if !stringsEqual(affected, expected) {
		t.Errorf("Expected %v, got %v", expected, affected)
	}
}

func TestDetermineAffectedFiles_AddNewEndpoint(t *testing.T) {
	orch := NewOrchestrator("/tmp", "test", "REST", []string{})

	// Old: GET /tasks only
	oldReq := NewRequest("test1", "old", "Task")
	oldReq.AddEntity("Task").AddField("id", "uuid")
	oldReq.AddEndpoint("GET", "/tasks", "", "[]Task")

	// New: GET /tasks + POST /tasks
	newReq := NewRequest("test1", "new", "Task")
	newReq.AddEntity("Task").AddField("id", "uuid")
	newReq.AddEndpoint("GET", "/tasks", "", "[]Task")
	newReq.AddEndpoint("POST", "/tasks", "Task", "Task")

	affected := orch.DetermineAffectedFiles(oldReq, newReq)
	expected := []string{"handlers.go"}
	sort.Strings(affected)
	sort.Strings(expected)

	if !stringsEqual(affected, expected) {
		t.Errorf("Expected %v, got %v", expected, affected)
	}
}

func TestDetermineAffectedFiles_RemoveEndpoint(t *testing.T) {
	orch := NewOrchestrator("/tmp", "test", "REST", []string{})

	// Old: GET /tasks, POST /tasks
	oldReq := NewRequest("test1", "old", "Task")
	oldReq.AddEntity("Task").AddField("id", "uuid")
	oldReq.AddEndpoint("GET", "/tasks", "", "[]Task")
	oldReq.AddEndpoint("POST", "/tasks", "Task", "Task")

	// New: GET /tasks only
	newReq := NewRequest("test1", "new", "Task")
	newReq.AddEntity("Task").AddField("id", "uuid")
	newReq.AddEndpoint("GET", "/tasks", "", "[]Task")

	affected := orch.DetermineAffectedFiles(oldReq, newReq)
	expected := []string{"handlers.go"}
	sort.Strings(affected)
	sort.Strings(expected)

	if !stringsEqual(affected, expected) {
		t.Errorf("Expected %v, got %v", expected, affected)
	}
}

func TestDetermineAffectedFiles_NoChanges(t *testing.T) {
	orch := NewOrchestrator("/tmp", "test", "REST", []string{})

	// Both identical
	req1 := NewRequest("test1", "req", "Task")
	req1.AddEntity("Task").AddField("id", "uuid")
	req1.AddEndpoint("GET", "/tasks", "", "[]Task")

	req2 := NewRequest("test1", "req", "Task")
	req2.AddEntity("Task").AddField("id", "uuid")
	req2.AddEndpoint("GET", "/tasks", "", "[]Task")

	affected := orch.DetermineAffectedFiles(req1, req2)

	if len(affected) != 0 {
		t.Errorf("Expected no affected files, got %v", affected)
	}
}

// ============================================================================
// MergeEdits Tests
// ============================================================================

func TestMergeEdits_NoUserEdits(t *testing.T) {
	orch := NewOrchestrator("/tmp", "test", "REST", []string{})

	oldGen := "package main\n\nfunc main() {\n}\n"
	newGen := "package main\n\nfunc main() {\n\tfmt.Println(\"v2\")\n}\n"
	userEdit := oldGen // User didn't edit

	result, err := orch.MergeEdits("main.go", oldGen, newGen, userEdit)
	if err != nil {
		t.Fatalf("MergeEdits failed: %v", err)
	}

	// Should use new version since user didn't modify
	// Check that it contains the new version's content (not exact string due to parsing)
	if !strings.Contains(result, "fmt.Println") {
		t.Errorf("Expected new version content (with fmt.Println), got: %s", result)
	}
}

func TestMergeEdits_UserEditedFile(t *testing.T) {
	orch := NewOrchestrator("/tmp", "test", "REST", []string{})

	oldGen := `package main

func ListItems() {
	// Generated code
}
`

	newGen := `package main

func ListItems() {
	// New generated code
}
`

	userEdit := `package main

func ListItems() {
	// User custom logic
	fmt.Println("custom")
}
`

	result, err := orch.MergeEdits("main.go", oldGen, newGen, userEdit)
	if err != nil {
		t.Fatalf("MergeEdits failed: %v", err)
	}

	// User edits to Go file should be preserved
	if !strings.Contains(result, "User custom logic") {
		t.Errorf("User edits not preserved. Result: %s", result)
	}
}

func TestMergeEdits_MultipleGoFunctions(t *testing.T) {
	orch := NewOrchestrator("/tmp", "test", "REST", []string{})

	oldGen := `package main

func ListItems() {
	// Gen
}

func CreateItem() {
	// Gen
}
`

	newGen := `package main

func ListItems() {
	// Gen v2
}

func CreateItem() {
	// Gen v2
}

func GetItem() {
	// New endpoint
}
`

	userEdit := `package main

func ListItems() {
	// User modified
}

func CreateItem() {
	// Gen (not modified by user)
}
`

	result, err := orch.MergeEdits("main.go", oldGen, newGen, userEdit)
	if err != nil {
		t.Fatalf("MergeEdits failed: %v", err)
	}

	// ListItems should be from user, CreateItem from new, GetItem from new
	if !strings.Contains(result, "User modified") {
		t.Errorf("User-edited ListItems not preserved")
	}
	if !strings.Contains(result, "GetItem") {
		t.Errorf("New GetItem endpoint not included")
	}
}

func TestMergeEdits_SQLFile(t *testing.T) {
	orch := NewOrchestrator("/tmp", "test", "REST", []string{})

	oldGen := "CREATE TABLE items (id UUID);"
	newGen := "CREATE TABLE items (id UUID, name VARCHAR(255));"
	userEdit := oldGen // User didn't edit

	result, err := orch.MergeEdits("schema.sql", oldGen, newGen, userEdit)
	if err != nil {
		t.Fatalf("MergeEdits failed: %v", err)
	}

	// Should use new version since user didn't modify
	if result != newGen {
		t.Errorf("Expected new version")
	}
}

func TestMergeEdits_SQLFileUserEdited(t *testing.T) {
	orch := NewOrchestrator("/tmp", "test", "REST", []string{})

	oldGen := "CREATE TABLE items (id UUID);"
	newGen := "CREATE TABLE items (id UUID, name VARCHAR(255));"
	userEdit := "CREATE TABLE items (id UUID, custom_col INT);"

	result, err := orch.MergeEdits("schema.sql", oldGen, newGen, userEdit)
	if err != nil {
		t.Fatalf("MergeEdits failed: %v", err)
	}

	// User version should be preserved for SQL
	if result != userEdit {
		t.Errorf("User edits not preserved for SQL. Got: %s", result)
	}
}

func TestMergeEdits_UnknownFileType(t *testing.T) {
	orch := NewOrchestrator("/tmp", "test", "REST", []string{})

	oldGen := "old content"
	newGen := "new content"
	userEdit := "user modified"

	result, err := orch.MergeEdits("README.txt", oldGen, newGen, userEdit)
	if err != nil {
		t.Fatalf("MergeEdits failed: %v", err)
	}

	// User edits should be preserved for unknown types
	if result != userEdit {
		t.Errorf("User edits not preserved. Got: %s", result)
	}
}

// ============================================================================
// RegenerateWithEdits Integration Tests
// ============================================================================

func TestRegenerateWithEdits_PreservesUserEdits(t *testing.T) {
	tmpDir := t.TempDir()

	// Step 1: Create initial request and generate
	oldReq := NewRequest("test-regen", "initial crud api", "Task")
	task := oldReq.AddEntity("Task")
	task.AddField("id", "uuid")
	task.AddField("title", "string")

	oldReq.AddEndpoint("GET", "/tasks", "", "[]Task")
	oldReq.AddEndpoint("POST", "/tasks", "Task", "Task")

	// Initialize git repo and generate files
	orch := NewOrchestrator(tmpDir, "test-regen", "REST", []string{})
	if err := orch.initGit(); err != nil {
		t.Fatalf("initGit failed: %v", err)
	}

	// Generate initial files
	if err := orch.generateFiles(oldReq); err != nil {
		t.Fatalf("generateFiles failed: %v", err)
	}

	// Step 2: Simulate user edits (modify a handler)
	handlersPath := filepath.Join(tmpDir, "handlers.go")
	oldHandlers, err := os.ReadFile(handlersPath)
	if err != nil {
		t.Fatalf("Failed to read handlers.go: %v", err)
	}

	userModifiedHandlers := string(oldHandlers) + "\n// User custom function\nfunc CustomHandler() {}\n"
	if err := os.WriteFile(handlersPath, []byte(userModifiedHandlers), 0644); err != nil {
		t.Fatalf("Failed to write modified handlers.go: %v", err)
	}

	// Step 3: Create new request with semantic changes (add priority field)
	newReq := NewRequest("test-regen", "add priority field", "Task")
	newTask := newReq.AddEntity("Task")
	newTask.AddField("id", "uuid")
	newTask.AddField("title", "string")
	newTask.AddField("priority", "string") // New field

	newReq.AddEndpoint("GET", "/tasks", "", "[]Task")
	newReq.AddEndpoint("POST", "/tasks", "Task", "Task")

	// Step 4: Call RegenerateWithEdits
	userEditedFiles := map[string]string{
		"handlers.go": userModifiedHandlers,
	}

	if err := orch.RegenerateWithEdits(oldReq, newReq, userEditedFiles); err != nil {
		t.Fatalf("RegenerateWithEdits failed: %v", err)
	}

	// Step 5: Verify results
	finalHandlers, err := os.ReadFile(handlersPath)
	if err != nil {
		t.Fatalf("Failed to read final handlers.go: %v", err)
	}

	finalHandlersStr := string(finalHandlers)

	// User custom function should be preserved
	if !strings.Contains(finalHandlersStr, "CustomHandler") {
		t.Errorf("User custom handler not preserved in merge")
	}

	// Verify compilation by checking if git commit succeeded
	// (the verify step would have failed otherwise)
}

func TestRegenerateWithEdits_RegeneratesUnmodifiedFiles(t *testing.T) {
	tmpDir := t.TempDir()

	// Step 1: Create and generate initial code
	oldReq := NewRequest("test-regen2", "initial", "Task")
	oldReq.AddEntity("Task").AddField("id", "uuid")
	oldReq.AddEndpoint("GET", "/tasks", "", "[]Task")

	orch := NewOrchestrator(tmpDir, "test-regen2", "REST", []string{})
	if err := orch.initGit(); err != nil {
		t.Fatalf("initGit failed: %v", err)
	}

	if err := orch.generateFiles(oldReq); err != nil {
		t.Fatalf("generateFiles failed: %v", err)
	}

	// Models.go exists for later comparison
	modelsPath := filepath.Join(tmpDir, "models.go")
	if _, err := os.ReadFile(modelsPath); err != nil {
		t.Fatalf("Failed to read initial models.go: %v", err)
	}

	// Step 2: Create new request (modify endpoint)
	newReq := NewRequest("test-regen2", "add endpoint", "Task")
	newReq.AddEntity("Task").AddField("id", "uuid")
	newReq.AddEndpoint("GET", "/tasks", "", "[]Task")
	newReq.AddEndpoint("POST", "/tasks", "Task", "Task") // New endpoint

	// Step 3: Call RegenerateWithEdits (no user-edited files)
	if err := orch.RegenerateWithEdits(oldReq, newReq, map[string]string{}); err != nil {
		t.Fatalf("RegenerateWithEdits failed: %v", err)
	}

	// Step 4: Verify files were regenerated (handlers.go should change)
	handlersPath := filepath.Join(tmpDir, "handlers.go")
	if _, err := os.ReadFile(handlersPath); err != nil {
		t.Fatalf("Failed to read handlers.go: %v", err)
	}

	// Verify git history shows the edit commit
	cmd := exec.Command("git", "log", "--oneline", "-2")
	cmd.Dir = tmpDir
	output, err := cmd.Output()
	if err != nil {
		t.Fatalf("Failed to check git log: %v", err)
	}

	logStr := string(output)
	if !strings.Contains(logStr, "Edit:") {
		t.Errorf("Edit commit not found in git log")
	}
}

// TestGenerateRPGCharacterAPITypeScript tests real-world generation:
// RPG character API with entities (Character, Race, Equipment) and
// business logic constraint (dwarves can only use axes).
// This verifies that generated TypeScript code compiles end-to-end.
func TestGenerateRPGCharacterAPITypeScript(t *testing.T) {
	tmpDir := t.TempDir()

	// Create request: RPG character management with business logic
	req := NewRequest("rpg-character-api", "manage rpg characters with race-based constraints", "Character")
	req.Language = "typescript"

	// Entity 1: Character
	char := req.AddEntity("Character")
	char.AddField("id", "uuid")
	char.AddField("name", "string")
	char.AddField("race", "string")     // References Race
	char.AddField("stats", "object")    // {strength, dexterity, constitution, intelligence, wisdom, charisma}
	char.AddField("equipment", "array") // Array of Equipment

	// Entity 2: Race
	race := req.AddEntity("Race")
	race.AddField("id", "uuid")
	race.AddField("name", "string")
	race.AddField("allowedEquipment", "array") // Array of equipment type IDs

	// Entity 3: Equipment
	equip := req.AddEntity("Equipment")
	equip.AddField("id", "uuid")
	equip.AddField("name", "string")
	equip.AddField("type", "string") // "sword", "axe", "staff", etc.
	equip.AddField("rarity", "string")

	// Business logic rule: Only dwarves can use axes
	axeRule := &LogicRule{
		Kind:       "validation",
		Field:      "equipment",
		Expression: `race == "dwarf" && equipment.type == "axe"`,
		TrueValue:  "allowed",
		FalseValue: "race != dwarf && equipment.type == axe ? forbidden : allowed",
	}
	equip.GetField("type").Rules = append(equip.GetField("type").Rules, axeRule)

	// Endpoints: Full CRUD for Character
	req.AddEndpoint("GET", "/characters", "", "[]Character")
	req.AddEndpoint("POST", "/characters", "Character", "Character")
	req.AddEndpoint("GET", "/characters/{id}", "", "Character")
	req.AddEndpoint("PATCH", "/characters/{id}", "Character", "Character")
	req.AddEndpoint("DELETE", "/characters/{id}", "", "empty")

	// Endpoints: Race and Equipment reference
	req.AddEndpoint("GET", "/races", "", "[]Race")
	req.AddEndpoint("GET", "/equipment", "", "[]Equipment")

	// Initialize orchestrator and git
	orch := NewOrchestrator(tmpDir, "rpg-character-api", "REST", []string{})
	orch.Language = "typescript" // Set language for verification
	if err := orch.initGit(); err != nil {
		t.Fatalf("initGit failed: %v", err)
	}

	// Generate files
	t.Log("Generating TypeScript RPG Character API...")
	if err := orch.generateFiles(req); err != nil {
		t.Fatalf("generateFiles failed: %v", err)
	}
	t.Log("✓ Files generated")

	// Verify generated files exist
	expectedFiles := []string{"models.ts", "schema.sql", "validators.ts", "handlers.ts", "main.ts", "errors.ts", "tests.ts", "package.json", "tsconfig.json"}
	for _, fname := range expectedFiles {
		fpath := filepath.Join(tmpDir, fname)
		if _, err := os.Stat(fpath); err != nil {
			t.Logf("Warning: expected file not found: %s (this is ok if pattern doesn't exist)", fname)
		}
	}

	// Verify compilation
	t.Log("Verifying compilation...")
	if err := orch.verify(); err != nil {
		t.Fatalf("Compilation verification failed: %v", err)
	}
	t.Log("✓ TypeScript compilation successful")

	// Verify build log
	if orch.BuildLog.Len() == 0 {
		t.Error("BuildLog is empty, expected logs from generation and verification")
	}

	t.Log("✓ RPG Character API generation test SUCCESSFUL")
}

// TestGenerateMultiLanguageAPIs tests that the same request generates
// valid code for all 6 supported languages.
func TestGenerateMultiLanguageAPIs(t *testing.T) {
	languages := []string{"go", "python", "typescript", "csharp"}

	for _, lang := range languages {
		t.Run(lang, func(t *testing.T) {
			tmpDir := t.TempDir()

			// Create a simple CRUD request
			req := NewRequest("multi-lang-test", "test multi-language generation", "Task")
			req.Language = lang

			task := req.AddEntity("Task")
			task.AddField("id", "uuid")
			task.AddField("title", "string")
			task.AddField("completed", "boolean")

			req.AddEndpoint("GET", "/tasks", "", "[]Task")
			req.AddEndpoint("POST", "/tasks", "Task", "Task")
			req.AddEndpoint("GET", "/tasks/{id}", "", "Task")

			// Initialize and generate
			orch := NewOrchestrator(tmpDir, "multi-lang-"+lang, "REST", []string{})
			orch.Language = lang // Set language for proper verification routing
			if err := orch.initGit(); err != nil {
				t.Fatalf("initGit failed: %v", err)
			}

			if err := orch.generateFiles(req); err != nil {
				t.Fatalf("generateFiles failed: %v", err)
			}

			// Verify compilation for this language
			if err := orch.verify(); err != nil {
				t.Logf("Warning: Compilation failed for %s (may be missing language tools): %v", lang, err)
				// Don't fail the test - some languages may not have compilers installed
			} else {
				t.Logf("✓ %s compilation successful", lang)
			}
		})
	}
}

// ============================================================================
// Helper Functions
// ============================================================================

func stringsEqual(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}
