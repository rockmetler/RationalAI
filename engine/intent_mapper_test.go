package engine

import (
	"fmt"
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

// Regression pin: a live bug report showed Gemma putting a brand-new
// entity's name as an entityDeltas key (which validateDelta correctly
// rejects, since it can only reference entities that already exist)
// instead of using addEntities. Pins that both prompts keep the explicit
// new-vs-existing guidance and a concrete addEntities example that fixed it.
func TestBuildPrompt_DisambiguatesNewVsExistingEntities(t *testing.T) {
	mapper := NewIntentMapper()
	req := NewRequest("req1", "guitar shop", "guitars")
	req.AddEntity("Guitar")

	for name, prompt := range map[string]string{
		"buildPrompt":      mapper.buildPrompt("add an orders table", req),
		"buildRetryPrompt": mapper.buildRetryPrompt("add an orders table", req, fmt.Errorf("referenced entity does not exist: Orders")),
	} {
		if !contains(prompt, "BrandNewEntityName") {
			t.Errorf("%s: expected a concrete addEntities example, got none", name)
		}
		if !contains(prompt, "NEVER") && !contains(prompt, "brand new") {
			t.Errorf("%s: expected explicit new-vs-existing entity guidance", name)
		}
	}
}

// stubLLMClient returns a canned response per call, in order, and counts calls.
type stubLLMClient struct {
	responses []string
	calls     int
}

func (s *stubLLMClient) Generate(prompt string) (string, error) {
	idx := s.calls
	s.calls++
	if idx >= len(s.responses) {
		idx = len(s.responses) - 1
	}
	return s.responses[idx], nil
}

func TestMapIntent_RetriesOnBadJSONThenSucceeds(t *testing.T) {
	req := NewRequest("req1", "test", "test")
	req.AddEntity("Task")

	stub := &stubLLMClient{responses: []string{
		"not json at all",
		"still not json",
		`{"entityDeltas":{"Task":{"addFields":[{"name":"priority","type":"int","required":true}]}}}`,
	}}

	mapper := NewIntentMapper()
	mapper.SetLLM(stub)
	mapper.maxRetries = 5

	delta, err := mapper.MapIntent("add a priority field", req)
	if err != nil {
		t.Fatalf("expected success after retries, got: %v", err)
	}
	if stub.calls != 3 {
		t.Errorf("expected 3 LLM calls (2 failures + 1 success), got %d", stub.calls)
	}
	if len(delta.EntityDeltas["Task"].AddFields) != 1 {
		t.Errorf("expected the successful delta to be returned, got %+v", delta)
	}
}

func TestMapIntent_RemoveEntity(t *testing.T) {
	req := NewRequest("req1", "guitar shop", "guitars")
	req.AddEntity("Guitar")
	req.AddEntity("GuitarShop")

	stub := &stubLLMClient{responses: []string{
		`{"removeEntities":["GuitarShop"]}`,
	}}
	mapper := NewIntentMapper()
	mapper.SetLLM(stub)

	delta, err := mapper.MapIntent("remove the GuitarShop entity, we are the seller not a tracked entity", req)
	if err != nil {
		t.Fatalf("expected success, got: %v", err)
	}
	if len(delta.RemoveEntities) != 1 || delta.RemoveEntities[0] != "GuitarShop" {
		t.Fatalf("expected RemoveEntities=[GuitarShop], got %v", delta.RemoveEntities)
	}

	newReq, err := req.ApplyDelta(delta)
	if err != nil {
		t.Fatalf("ApplyDelta failed: %v", err)
	}
	if newReq.GetEntity("GuitarShop") != nil {
		t.Errorf("expected GuitarShop to be removed, but it's still present")
	}
	if newReq.GetEntity("Guitar") == nil {
		t.Errorf("expected Guitar to remain, but it was removed too")
	}
}

func TestMapIntent_RetriesOnEmptyDelta(t *testing.T) {
	req := NewRequest("req1", "guitar shop", "guitars")
	req.AddEntity("Guitar")
	req.AddEntity("GuitarShop")

	stub := &stubLLMClient{responses: []string{
		`{}`, // parses fine, validates fine, but changes nothing -- must be retried, not accepted
		`{"removeEntities":["GuitarShop"]}`,
	}}
	mapper := NewIntentMapper()
	mapper.SetLLM(stub)

	delta, err := mapper.MapIntent("we are the seller, not a tracked entity", req)
	if err != nil {
		t.Fatalf("expected eventual success, got: %v", err)
	}
	if stub.calls != 2 {
		t.Errorf("expected the empty-delta response to be retried (2 calls), got %d", stub.calls)
	}
	if len(delta.RemoveEntities) != 1 {
		t.Errorf("expected the corrected delta to be returned, got %+v", delta)
	}
}

func TestMapIntent_RejectsRemovingNonexistentEntity(t *testing.T) {
	req := NewRequest("req1", "guitar shop", "guitars")
	req.AddEntity("Guitar")

	stub := &stubLLMClient{responses: []string{`{"removeEntities":["Shop"]}`}}
	mapper := NewIntentMapper()
	mapper.SetLLM(stub)
	mapper.maxRetries = 1

	_, err := mapper.MapIntent("remove the shop", req)
	if err == nil {
		t.Fatal("expected error for removing a nonexistent entity, got success")
	}
}

func TestMapIntent_ExhaustsRetriesAndFails(t *testing.T) {
	req := NewRequest("req1", "test", "test")
	req.AddEntity("Task")

	stub := &stubLLMClient{responses: []string{"not json", "still not json", "nope"}}

	mapper := NewIntentMapper()
	mapper.SetLLM(stub)
	mapper.maxRetries = 3

	_, err := mapper.MapIntent("add a priority field", req)
	if err == nil {
		t.Fatal("expected error after exhausting retries")
	}
	if stub.calls != 3 {
		t.Errorf("expected exactly 3 LLM calls (maxRetries), got %d", stub.calls)
	}
	if !contains(err.Error(), "3 attempts") {
		t.Errorf("expected error to mention attempt count, got: %v", err)
	}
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
