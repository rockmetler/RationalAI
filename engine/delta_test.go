package engine

import (
	"testing"
)

func TestRequestDelta_AddField(t *testing.T) {
	// Create initial request
	req := NewRequest("req1", "REST API", "tasks")
	task := req.AddEntity("Task")
	task.AddField("id", "string")
	task.AddField("title", "string")

	// Create delta to add priority field
	delta := NewRequestDelta("add priority field")
	delta.AddField("Task", &Field{Name: "priority", Type: "int", Required: false})

	// Apply delta
	updated, err := req.ApplyDelta(delta)
	if err != nil {
		t.Fatalf("ApplyDelta failed: %v", err)
	}

	// Verify
	taskEntity := updated.GetEntity("Task")
	if taskEntity == nil {
		t.Fatal("Task entity not found after delta")
	}

	if len(taskEntity.Fields) != 3 {
		t.Errorf("Expected 3 fields, got %d", len(taskEntity.Fields))
	}

	priority := taskEntity.GetField("priority")
	if priority == nil {
		t.Fatal("Priority field not found")
	}

	if priority.Type != "int" {
		t.Errorf("Expected type int, got %s", priority.Type)
	}

	t.Log("✓ Add field delta works")
}

func TestRequestDelta_RemoveField(t *testing.T) {
	// Create initial request
	req := NewRequest("req1", "REST API", "tasks")
	task := req.AddEntity("Task")
	task.AddField("id", "string")
	task.AddField("title", "string")
	task.AddField("dueDate", "date")

	// Create delta to remove dueDate
	delta := NewRequestDelta("remove dueDate")
	delta.RemoveField("Task", "dueDate")

	// Apply delta
	updated, err := req.ApplyDelta(delta)
	if err != nil {
		t.Fatalf("ApplyDelta failed: %v", err)
	}

	// Verify
	taskEntity := updated.GetEntity("Task")
	if len(taskEntity.Fields) != 2 {
		t.Errorf("Expected 2 fields after removal, got %d", len(taskEntity.Fields))
	}

	dueDate := taskEntity.GetField("dueDate")
	if dueDate != nil {
		t.Fatal("dueDate field should have been removed")
	}

	t.Log("✓ Remove field delta works")
}

func TestRequestDelta_AddEndpoint(t *testing.T) {
	// Create initial request
	req := NewRequest("req1", "REST API", "tasks")
	req.AddEntity("Task")
	req.AddEndpoint("GET", "/tasks", "", "[]Task")

	// Create delta to add new endpoint
	delta := NewRequestDelta("add archive endpoint")
	delta.AddEndpoints = append(delta.AddEndpoints, &Endpoint{
		Name:    "ArchiveTask",
		Method:  "POST",
		Path:    "/tasks/{id}/archive",
		Accepts: "Task",
		Returns: "Task",
	})

	// Apply delta
	updated, err := req.ApplyDelta(delta)
	if err != nil {
		t.Fatalf("ApplyDelta failed: %v", err)
	}

	// Verify
	if len(updated.Endpoints) != 2 {
		t.Errorf("Expected 2 endpoints, got %d", len(updated.Endpoints))
	}

	archive := updated.GetEndpoint("/tasks/{id}/archive")
	if archive == nil {
		t.Fatal("Archive endpoint not found")
	}

	if archive.Method != "POST" {
		t.Errorf("Expected POST, got %s", archive.Method)
	}

	t.Log("✓ Add endpoint delta works")
}

func TestRequestDelta_Composition(t *testing.T) {
	// Test: Multiple deltas in sequence
	req := NewRequest("req1", "REST API", "tasks")
	task := req.AddEntity("Task")
	task.AddField("id", "string")
	task.AddField("title", "string")
	req.AddEndpoint("GET", "/tasks", "", "[]Task")

	// Delta 1: Add priority field
	delta1 := NewRequestDelta("add priority")
	delta1.AddField("Task", &Field{Name: "priority", Type: "int", Required: false})
	updated1, _ := req.ApplyDelta(delta1)

	// Delta 2: Add status field
	delta2 := NewRequestDelta("add status")
	delta2.AddField("Task", &Field{Name: "status", Type: "string", Required: true})
	updated2, _ := updated1.ApplyDelta(delta2)

	// Verify both changes applied
	taskEntity := updated2.GetEntity("Task")
	if len(taskEntity.Fields) != 4 {
		t.Errorf("Expected 4 fields (id, title, priority, status), got %d", len(taskEntity.Fields))
	}

	if taskEntity.GetField("priority") == nil {
		t.Fatal("Priority field missing")
	}
	if taskEntity.GetField("status") == nil {
		t.Fatal("Status field missing")
	}

	t.Log("✓ Delta composition works")
}

func TestRequestDelta_Clone(t *testing.T) {
	// Verify Clone works
	req := NewRequest("req1", "REST API", "tasks")
	task := req.AddEntity("Task")
	task.AddField("id", "string")
	req.AddEndpoint("GET", "/tasks", "", "[]Task")

	cloned := req.Clone()

	// Modify clone
	clonedTask := cloned.GetEntity("Task")
	clonedTask.AddField("custom", "string")

	// Original should be unchanged
	origTask := req.GetEntity("Task")
	if len(origTask.Fields) != 1 {
		t.Errorf("Original modified after clone change, expected 1 field, got %d", len(origTask.Fields))
	}

	if len(clonedTask.Fields) != 2 {
		t.Errorf("Clone should have 2 fields, got %d", len(clonedTask.Fields))
	}

	t.Log("✓ Clone works correctly")
}
