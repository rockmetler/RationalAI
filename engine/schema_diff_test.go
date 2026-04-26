package engine

import (
	"strings"
	"testing"
)

func TestDiffRequests_AddField(t *testing.T) {
	oldReq := NewRequest("v1", "task api", "")
	oldTask := oldReq.AddEntity("Task")
	oldTask.AddField("id", "uuid")
	oldTask.AddField("title", "string")

	newReq := NewRequest("v2", "task api with priority", "")
	newTask := newReq.AddEntity("Task")
	newTask.AddField("id", "uuid")
	newTask.AddField("title", "string")
	newTask.AddField("priority", "int")

	changes := DiffRequests(oldReq, newReq)

	// Should detect added field
	if len(changes) != 1 {
		t.Errorf("expected 1 change, got %d", len(changes))
	}
	if changes[0].Kind != "add_column" || changes[0].Column != "priority" {
		t.Errorf("expected add_column priority, got %+v", changes[0])
	}
}

func TestDiffRequests_AddEntity(t *testing.T) {
	oldReq := NewRequest("v1", "task api", "")
	oldReq.AddEntity("Task")

	newReq := NewRequest("v2", "task api with users", "")
	newReq.AddEntity("Task")
	newReq.AddEntity("User")

	changes := DiffRequests(oldReq, newReq)

	// Should detect added entity
	hasAddTable := false
	for _, c := range changes {
		if c.Kind == "add_table" && c.Table == "users" {
			hasAddTable = true
		}
	}
	if !hasAddTable {
		t.Errorf("expected add_table users, got %+v", changes)
	}
}

func TestDiffRequests_ChangeType(t *testing.T) {
	oldReq := NewRequest("v1", "task api", "")
	oldTask := oldReq.AddEntity("Task")
	oldTask.AddField("id", "uuid")
	oldTask.AddField("count", "int")

	newReq := NewRequest("v2", "task api", "")
	newTask := newReq.AddEntity("Task")
	newTask.AddField("id", "uuid")
	newTask.AddField("count", "string")

	changes := DiffRequests(oldReq, newReq)

	// Should detect type change
	hasTypeChange := false
	for _, c := range changes {
		if c.Kind == "change_type" && c.Column == "count" && c.OldType == "int" && c.NewType == "string" {
			hasTypeChange = true
		}
	}
	if !hasTypeChange {
		t.Errorf("expected change_type count int->string, got %+v", changes)
	}
}

func TestGenerateMigration_AddColumn(t *testing.T) {
	changes := []*SchemaChange{
		{Kind: "add_column", Table: "tasks", Column: "priority", NewType: "int"},
	}

	migration := GenerateMigration(changes, "001", "Add priority field")

	if !strings.Contains(migration.Up, "ALTER TABLE tasks ADD COLUMN priority") {
		t.Errorf("expected ALTER TABLE in UP, got:\n%s", migration.Up)
	}
	if !strings.Contains(migration.Down, "ALTER TABLE tasks DROP COLUMN priority") {
		t.Errorf("expected DROP COLUMN in DOWN, got:\n%s", migration.Down)
	}
}

func TestGenerateMigration_DropColumn(t *testing.T) {
	changes := []*SchemaChange{
		{Kind: "drop_column", Table: "tasks", Column: "oldfield"},
	}

	migration := GenerateMigration(changes, "002", "Remove old field")

	if !strings.Contains(migration.Up, "ALTER TABLE tasks DROP COLUMN oldfield") {
		t.Errorf("expected DROP COLUMN in UP, got:\n%s", migration.Up)
	}
}

func TestFieldTypeToSQL(t *testing.T) {
	tests := []struct {
		goType   string
		expected string
	}{
		{"string", "VARCHAR(255)"},
		{"int", "INTEGER"},
		{"float64", "DECIMAL(10,2)"},
		{"bool", "BOOLEAN"},
		{"time.Time", "TIMESTAMP"},
		{"uuid", "UUID"},
	}

	for _, tt := range tests {
		result := fieldTypeToSQL(tt.goType)
		if result != tt.expected {
			t.Errorf("fieldTypeToSQL(%q) = %q, want %q", tt.goType, result, tt.expected)
		}
	}
}
