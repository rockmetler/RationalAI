package engine

import (
	"testing"
)

func TestParseField(t *testing.T) {
	mapper := NewIntentMapper()

	fieldData := map[string]interface{}{
		"name":     "priority",
		"type":     "int",
		"required": true,
	}

	field := mapper.parseField(fieldData)

	if field == nil {
		t.Fatal("Failed to parse field")
	}

	if field.Name != "priority" {
		t.Errorf("Expected name priority, got %s", field.Name)
	}

	if field.Type != "int" {
		t.Errorf("Expected type int, got %s", field.Type)
	}

	if !field.Required {
		t.Error("Expected required true")
	}

	t.Log("✓ Field parsing works")
}

func TestParseEntity(t *testing.T) {
	mapper := NewIntentMapper()

	entityData := map[string]interface{}{
		"name": "Task",
		"fields": []interface{}{
			map[string]interface{}{
				"name":     "id",
				"type":     "string",
				"required": true,
			},
			map[string]interface{}{
				"name":     "title",
				"type":     "string",
				"required": true,
			},
		},
	}

	entity := mapper.parseEntity(entityData)

	if entity == nil {
		t.Fatal("Failed to parse entity")
	}

	if entity.Name != "Task" {
		t.Errorf("Expected name Task, got %s", entity.Name)
	}

	if len(entity.Fields) != 2 {
		t.Errorf("Expected 2 fields, got %d", len(entity.Fields))
	}

	t.Log("✓ Entity parsing works")
}

func TestParseEndpoint(t *testing.T) {
	mapper := NewIntentMapper()

	endpointData := map[string]interface{}{
		"method":   "GET",
		"path":     "/tasks",
		"accepts":  "",
		"returns":  "[]Task",
	}

	endpoint := mapper.parseEndpoint(endpointData)

	if endpoint == nil {
		t.Fatal("Failed to parse endpoint")
	}

	if endpoint.Method != "GET" {
		t.Errorf("Expected method GET, got %s", endpoint.Method)
	}

	if endpoint.Path != "/tasks" {
		t.Errorf("Expected path /tasks, got %s", endpoint.Path)
	}

	t.Log("✓ Endpoint parsing works")
}

func TestValidateDelta_ValidEntity(t *testing.T) {
	mapper := NewIntentMapper()

	// Create current Request
	req := NewRequest("req1", "test", "test")
	task := req.AddEntity("Task")
	task.AddField("id", "string")

	// Create delta that modifies existing entity
	delta := NewRequestDelta("test")
	delta.AddField("Task", &Field{Name: "priority", Type: "int"})

	// Should validate successfully
	err := mapper.validateDelta(delta, req)
	if err != nil {
		t.Errorf("Should validate successfully, got error: %v", err)
	}

	t.Log("✓ Delta validation works for valid entity")
}

func TestValidateDelta_NonexistentEntity(t *testing.T) {
	mapper := NewIntentMapper()

	// Create current Request
	req := NewRequest("req1", "test", "test")
	req.AddEntity("Task")

	// Create delta that references non-existent entity
	delta := NewRequestDelta("test")
	delta.AddField("NonExistent", &Field{Name: "field", Type: "string"})

	// Should fail validation
	err := mapper.validateDelta(delta, req)
	if err == nil {
		t.Fatal("Should fail validation for non-existent entity")
	}

	t.Logf("✓ Delta validation correctly rejects non-existent entity: %v", err)
}

func TestBuildPrompt(t *testing.T) {
	mapper := NewIntentMapper()

	req := NewRequest("req1", "REST API", "tasks")
	task := req.AddEntity("Task")
	task.AddField("id", "string")
	task.AddField("title", "string")

	prompt := mapper.buildPrompt("add priority field", req)

	if prompt == "" {
		t.Fatal("Prompt should not be empty")
	}

	if !contains(prompt, "Task") {
		t.Error("Prompt should include current entity name")
	}

	if !contains(prompt, "add priority field") {
		t.Error("Prompt should include user intent")
	}

	if !contains(prompt, "RequestDelta") {
		t.Error("Prompt should explain RequestDelta schema")
	}

	t.Log("✓ Prompt building works")
}

func TestIntentMapper_Stub(t *testing.T) {
	// This test verifies the intent mapper structure is ready
	// Actual LLM integration will be wired up later

	mapper := NewIntentMapper()

	if mapper == nil {
		t.Fatal("Failed to create intent mapper")
	}

	// Stub: mapper.SetInterpreter(gemmaClient)

	t.Log("✓ Intent mapper structure ready for LLM integration")
}
