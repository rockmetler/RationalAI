package engine

// Request represents a code generation request (post-LLM)
type Request struct {
	ID          string
	Intent      string
	Domain      string
	Entities    []*Entity
	Endpoints   []*Endpoint
	Constraints *Constraints
	Preferences *Preferences
}

// Entity represents a data model
type Entity struct {
	Name   string
	Fields []*Field
}

// Field represents a property of an entity
type Field struct {
	Name     string // e.g., "id", "title"
	Type     string // e.g., "uuid", "string", "int", "date"
	Required bool
}

// Endpoint represents a REST endpoint
type Endpoint struct {
	Name    string // Derived: capitalized path, e.g., "ListTasks", "CreateTask"
	Method  string // GET, POST, PATCH, DELETE
	Path    string // /tasks, /tasks/{id}
	Accepts string // Entity name (for POST/PATCH) or ""
	Returns string // Entity name, "[]Entity", or "empty"
}

// Constraints represents hard and soft constraints
type Constraints struct {
	Hard []string // Must be satisfied (e.g., "PostgreSQL", "stateless")
	Soft []string // Nice to have (e.g., "sub-second response")
}

// Preferences represents user scoring preferences
type Preferences struct {
	Efficiency  float64 // 0.0-1.0 (default 0.5)
	Readability float64 // 0.0-1.0 (default 0.5)
}

// NewRequest creates a request with sensible defaults
func NewRequest(id, intent, domain string) *Request {
	return &Request{
		ID:        id,
		Intent:    intent,
		Domain:    domain,
		Entities:  make([]*Entity, 0),
		Endpoints: make([]*Endpoint, 0),
		Constraints: &Constraints{
			Hard: make([]string, 0),
			Soft: make([]string, 0),
		},
		Preferences: &Preferences{
			Efficiency:  0.5,
			Readability: 0.5,
		},
	}
}

// AddEntity adds an entity to the request
func (r *Request) AddEntity(name string) *Entity {
	e := &Entity{
		Name:   name,
		Fields: make([]*Field, 0),
	}
	r.Entities = append(r.Entities, e)
	return e
}

// AddField adds a field to an entity
func (e *Entity) AddField(name, typ string) *Field {
	f := &Field{
		Name:     name,
		Type:     typ,
		Required: true,
	}
	e.Fields = append(e.Fields, f)
	return f
}

// AddEndpoint adds a REST endpoint to the request
func (r *Request) AddEndpoint(method, path, accepts, returns string) *Endpoint {
	ep := &Endpoint{
		Name:    endpointName(method, path),
		Method:  method,
		Path:    path,
		Accepts: accepts,
		Returns: returns,
	}
	r.Endpoints = append(r.Endpoints, ep)
	return ep
}

// endpointName generates a Go function name from HTTP method and path
// GET /tasks -> ListTasks
// POST /tasks -> CreateTask
// GET /tasks/{id} -> GetTask
// PATCH /tasks/{id} -> UpdateTask
// DELETE /tasks/{id} -> DeleteTask
func endpointName(method, path string) string {
	switch {
	case method == "GET" && path == "/tasks":
		return "ListTasks"
	case method == "GET":
		return "GetTask"
	case method == "POST":
		return "CreateTask"
	case method == "PATCH":
		return "UpdateTask"
	case method == "DELETE":
		return "DeleteTask"
	}
	return "Handle" + method
}

// Validate checks if the request is valid
func (r *Request) Validate() error {
	if r.ID == "" {
		return ErrInvalidRequest("ID required")
	}
	if r.Intent == "" {
		return ErrInvalidRequest("Intent required")
	}
	if len(r.Entities) == 0 {
		return ErrInvalidRequest("At least one entity required")
	}
	if len(r.Endpoints) == 0 {
		return ErrInvalidRequest("At least one endpoint required")
	}
	return nil
}
