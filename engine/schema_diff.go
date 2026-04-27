package engine

import (
	"fmt"
	"strings"
)

// SchemaChange represents a single change to the database schema
type SchemaChange struct {
	Kind      string // "add_column", "drop_column", "change_type", "add_table", "drop_table"
	Table     string // affected table (lowercase)
	Column    string // affected column (if applicable)
	OldType   string // previous type (if type change)
	NewType   string // new type (if type change)
}

// DiffRequests compares two Requests and returns the schema changes needed
// to transform oldReq's schema into newReq's schema
func DiffRequests(oldReq, newReq *Request) []*SchemaChange {
	if oldReq == nil || newReq == nil {
		return []*SchemaChange{}
	}

	var changes []*SchemaChange

	// Map entities by name for quick lookup
	oldEntities := make(map[string]*Entity)
	for _, e := range oldReq.Entities {
		oldEntities[e.Name] = e
	}

	newEntities := make(map[string]*Entity)
	for _, e := range newReq.Entities {
		newEntities[e.Name] = e
	}

	// Check for added entities
	for name := range newEntities {
		if oldEntities[name] == nil {
			// New entity -> add table
			changes = append(changes, &SchemaChange{
				Kind:  "add_table",
				Table: strings.ToLower(name) + "s",
			})
		}
	}

	// Check for removed entities
	for name := range oldEntities {
		if newEntities[name] == nil {
			// Removed entity -> drop table
			changes = append(changes, &SchemaChange{
				Kind:  "drop_table",
				Table: strings.ToLower(name) + "s",
			})
		}
	}

	// Check for modified entities (field additions, removals, type changes)
	for name := range newEntities {
		newEntity := newEntities[name]
		oldEntity := oldEntities[name]
		if oldEntity == nil {
			continue // Already handled above
		}

		// Map old fields by name
		oldFields := make(map[string]*Field)
		for _, f := range oldEntity.Fields {
			oldFields[f.Name] = f
		}

		newFields := make(map[string]*Field)
		for _, f := range newEntity.Fields {
			newFields[f.Name] = f
		}

		// Check for added columns
		for fieldName, newField := range newFields {
			if oldFields[fieldName] == nil {
				// New field -> add column
				changes = append(changes, &SchemaChange{
					Kind:    "add_column",
					Table:   strings.ToLower(name) + "s",
					Column:  fieldName,
					NewType: newField.Type,
				})
			}
		}

		// Check for removed columns
		for fieldName := range oldFields {
			if newFields[fieldName] == nil {
				// Removed field -> drop column
				changes = append(changes, &SchemaChange{
					Kind:   "drop_column",
					Table:  strings.ToLower(name) + "s",
					Column: fieldName,
				})
			}
		}

		// Check for type changes
		for fieldName, newField := range newFields {
			oldField := oldFields[fieldName]
			if oldField != nil && oldField.Type != newField.Type {
				// Type changed
				changes = append(changes, &SchemaChange{
					Kind:    "change_type",
					Table:   strings.ToLower(name) + "s",
					Column:  fieldName,
					OldType: oldField.Type,
					NewType: newField.Type,
				})
			}
		}
	}

	return changes
}

// Migration represents a database migration with UP and DOWN scripts
type Migration struct {
	Version     string // timestamp or version number
	Description string // user-provided intent/description
	Up          string // SQL to apply changes
	Down        string // SQL to revert changes
}

// GenerateMigration creates UP and DOWN SQL scripts from schema changes
func GenerateMigration(changes []*SchemaChange, version, description string) *Migration {
	up := &strings.Builder{}
	down := &strings.Builder{}

	for _, change := range changes {
		switch change.Kind {
		case "add_table":
			// For add_table, we'd need full entity structure
			// For now, just document what was added
			up.WriteString(fmt.Sprintf("-- TODO: Create table %s\n", change.Table))
			down.WriteString(fmt.Sprintf("DROP TABLE IF EXISTS %s;\n", change.Table))

		case "drop_table":
			// Removing a table is destructive, document it
			down.WriteString(fmt.Sprintf("-- TODO: Restore table %s\n", change.Table))
			up.WriteString(fmt.Sprintf("DROP TABLE IF EXISTS %s;\n", change.Table))

		case "add_column":
			sqlType := fieldTypeToSQL(change.NewType)
			up.WriteString(fmt.Sprintf(
				"ALTER TABLE %s ADD COLUMN %s %s DEFAULT NULL;\n",
				change.Table,
				change.Column,
				sqlType,
			))
			down.WriteString(fmt.Sprintf(
				"ALTER TABLE %s DROP COLUMN %s;\n",
				change.Table,
				change.Column,
			))

		case "drop_column":
			down.WriteString(fmt.Sprintf(
				"ALTER TABLE %s ADD COLUMN %s VARCHAR(255);\n",
				change.Table,
				change.Column,
			))
			up.WriteString(fmt.Sprintf(
				"ALTER TABLE %s DROP COLUMN %s;\n",
				change.Table,
				change.Column,
			))

		case "change_type":
			sqlType := fieldTypeToSQL(change.NewType)
			up.WriteString(fmt.Sprintf(
				"ALTER TABLE %s ALTER COLUMN %s TYPE %s;\n",
				change.Table,
				change.Column,
				sqlType,
			))
			oldSqlType := fieldTypeToSQL(change.OldType)
			down.WriteString(fmt.Sprintf(
				"ALTER TABLE %s ALTER COLUMN %s TYPE %s;\n",
				change.Table,
				change.Column,
				oldSqlType,
			))
		}
	}

	// Add migration tracking
	upFinal := "BEGIN TRANSACTION;\n" + up.String() +
		fmt.Sprintf("INSERT INTO schema_migrations (version, description) VALUES ('%s', '%s');\n", version, description) +
		"COMMIT;\n"

	downFinal := "BEGIN TRANSACTION;\n" +
		fmt.Sprintf("DELETE FROM schema_migrations WHERE version = '%s';\n", version) +
		down.String() + "COMMIT;\n"

	return &Migration{
		Version:     version,
		Description: description,
		Up:          upFinal,
		Down:        downFinal,
	}
}

// fieldTypeToSQL maps Go types to PostgreSQL column types
// (reuses the same mapping as the template system)
func fieldTypeToSQL(goType string) string {
	switch goType {
	case "string":
		return "VARCHAR(255)"
	case "int":
		return "INTEGER"
	case "float64":
		return "DECIMAL(10,2)"
	case "bool":
		return "BOOLEAN"
	case "*time.Time", "time.Time":
		return "TIMESTAMP"
	case "uuid", "UUID":
		return "UUID"
	default:
		return "VARCHAR(255)"
	}
}
