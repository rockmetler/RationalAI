package engine

import (
	"strings"
	"testing"
	"codegen/workers"
)

// TestWorkerOutputMatchesRequest verifies that generated code contains
// what was requested in the Request object
func TestWorkerOutputMatchesRequest(t *testing.T) {
	tests := []struct {
		name           string
		entities       []*Entity
		endpoints      []*Endpoint
		checkHandlers  func(string) error
		checkSchema    func(string) error
		checkModels    func(string) error
	}{
		{
			name: "Simple Task entity generates correct models",
			entities: []*Entity{
				{
					Name: "Task",
					Fields: []*Field{
						{Name: "id", Type: "uuid"},
						{Name: "title", Type: "string"},
						{Name: "status", Type: "string"},
					},
				},
			},
			checkModels: func(code string) error {
				checks := []struct {
					name   string
					should string
				}{
					{"type Task struct", "type Task struct"},
					{"ID field", "ID"},
					{"Title field", "Title"},
					{"Status field", "Status"},
					{"CreatedAt field", "CreatedAt"},
					{"UpdatedAt field", "UpdatedAt"},
					{"JSON tags", `json:"title"`},
				}

				for _, check := range checks {
					if !strings.Contains(code, check.should) {
						return errorf("%s: missing %q in generated models", check.name, check.should)
					}
				}
				return nil
			},
		},
		{
			name: "REST endpoints generate correct handlers",
			endpoints: []*Endpoint{
				{Name: "ListTasks", Method: "GET", Path: "/tasks", Returns: "[]Task"},
				{Name: "CreateTask", Method: "POST", Path: "/tasks", Accepts: "Task", Returns: "Task"},
			},
			checkHandlers: func(code string) error {
				checks := []struct {
					name   string
					should string
				}{
					{"ListTasks handler", "func handleListTasks"},
					{"CreateTask handler", "func handleCreateTask"},
					{"GET method", `"GET"`},
					{"POST method", `"POST"`},
					{"Routes setup", "setupRoutes"},
					{"HTTP handlers registered", "http.HandleFunc"},
				}

				for _, check := range checks {
					if !strings.Contains(code, check.should) {
						return errorf("%s: missing %q in generated handlers", check.name, check.should)
					}
				}
				return nil
			},
		},
		{
			name: "Database schema generates correct tables",
			entities: []*Entity{
				{
					Name: "User",
					Fields: []*Field{
						{Name: "id", Type: "uuid"},
						{Name: "email", Type: "string"},
						{Name: "name", Type: "string"},
					},
				},
			},
			checkSchema: func(code string) error {
				checks := []struct {
					name   string
					should string
				}{
					{"CREATE TABLE", "CREATE TABLE"},
					{"users table", "users"},
					{"id column", "id UUID"},
					{"email column", "email VARCHAR"},
					{"name column", "name VARCHAR"},
					{"created_at", "created_at TIMESTAMP"},
					{"updated_at", "updated_at TIMESTAMP"},
					{"index", "CREATE INDEX"},
				}

				for _, check := range checks {
					if !strings.Contains(code, check.should) {
						return errorf("%s: missing %q in generated schema", check.name, check.should)
					}
				}
				return nil
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.checkModels != nil {
				code := workers.GenerateModels(tt.entities)
				if err := tt.checkModels(code); err != nil {
					t.Error(err)
				}
			}

			if tt.checkHandlers != nil {
				code := workers.GenerateHandlers(tt.endpoints)
				if err := tt.checkHandlers(code); err != nil {
					t.Error(err)
				}
			}

			if tt.checkSchema != nil {
				code := workers.GenerateSchema(tt.entities)
				if err := tt.checkSchema(code); err != nil {
					t.Error(err)
				}
			}
		})
	}
}

// TestRequestToCodeGeneration verifies end-to-end: Request → Code
func TestRequestToCodeGeneration(t *testing.T) {
	// Simulate a team requesting a specific API structure
	entities := []*Entity{
		{
			Name: "Post",
			Fields: []*Field{
				{Name: "id", Type: "uuid"},
				{Name: "title", Type: "string"},
				{Name: "content", Type: "string"},
			},
		},
	}

	endpoints := []*Endpoint{
		{Name: "ListPosts", Method: "GET", Path: "/posts", Returns: "[]Post"},
		{Name: "CreatePost", Method: "POST", Path: "/posts", Accepts: "Post", Returns: "Post"},
		{Name: "GetPost", Method: "GET", Path: "/posts/{id}", Returns: "Post"},
		{Name: "UpdatePost", Method: "PATCH", Path: "/posts/{id}", Accepts: "Post", Returns: "Post"},
		{Name: "DeletePost", Method: "DELETE", Path: "/posts/{id}", Returns: "empty"},
	}

	// Generate code
	models := workers.GenerateModels(entities)
	handlers := workers.GenerateHandlers(endpoints)
	schema := workers.GenerateSchema(entities)

	// Verify we got what we asked for
	tests := []struct {
		name    string
		code    string
		checks  []string
	}{
		{
			name: "Models",
			code: models,
			checks: []string{
				"type Post struct",
				"ID",
				"Title",
				"Content",
				"CreatedAt",
				"UpdatedAt",
			},
		},
		{
			name: "Handlers",
			code: handlers,
			checks: []string{
				"func handleListPosts",
				"func handleCreatePost",
				"func handleGetPost",
				"func handleUpdatePost",
				"func handleDeletePost",
				"http.HandleFunc",
				"func setupRoutes",
			},
		},
		{
			name: "Schema",
			code: schema,
			checks: []string{
				"CREATE TABLE",
				"posts",
				"id UUID",
				"title VARCHAR",
				"content VARCHAR",
				"created_at TIMESTAMP",
				"updated_at TIMESTAMP",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			for _, check := range tt.checks {
				if !strings.Contains(tt.code, check) {
					t.Errorf("Missing %q in generated %s\n\nGot:\n%s", check, tt.name, tt.code)
				}
			}
		})
	}
}

// TestCustomFieldTypesGenerate verifies different field types work
func TestCustomFieldTypesGenerate(t *testing.T) {
	entities := []*Entity{
		{
			Name: "Article",
			Fields: []*Field{
				{Name: "id", Type: "uuid"},
				{Name: "title", Type: "string"},
				{Name: "views", Type: "int"},
				{Name: "rating", Type: "float"},
				{Name: "published", Type: "bool"},
				{Name: "publishedAt", Type: "timestamp"},
			},
		},
	}

	models := workers.GenerateModels(entities)
	schema := workers.GenerateSchema(entities)

	// Models should have correct Go types
	modelChecks := []string{
		"Title string",
		"Views int",
		"Rating float64",
		"Published bool",
		"PublishedAt time.Time",
	}

	for _, check := range modelChecks {
		if !strings.Contains(models, check) {
			t.Errorf("Models missing %q", check)
		}
	}

	// Schema should have correct SQL types
	schemaChecks := []string{
		"title VARCHAR",
		"views INTEGER",
		"rating DECIMAL",
		"published BOOLEAN",
		"publishedat TIMESTAMP", // field names are lowercase in SQL
	}

	for _, check := range schemaChecks {
		if !strings.Contains(schema, check) {
			t.Errorf("Schema missing %q", check)
		}
	}
}

// Helper
func errorf(format string, args ...interface{}) error {
	return &testError{msg: format}
}

type testError struct {
	msg string
}

func (e *testError) Error() string {
	return e.msg
}
