package engine

import "strings"

// RequestVerb represents the architectural intent/pattern of the API
type RequestVerb string

const (
	VerbCRUD        RequestVerb = "CRUD"         // Create/Read/Update/Delete on entities
	VerbQuery       RequestVerb = "QUERY"        // Read-heavy, filtering, search, aggregation
	VerbEventDriven RequestVerb = "EVENT_DRIVEN" // React to events, pub/sub, async
	VerbWorker      RequestVerb = "WORKER"       // Background jobs, queues, retry
	VerbRealTime    RequestVerb = "REAL_TIME"    // WebSockets, live updates, subscriptions
	VerbStreaming   RequestVerb = "STREAMING"    // High-throughput data streams, pipelines
	VerbGraph       RequestVerb = "GRAPH"        // Complex relationships, nested queries
	VerbMicroservice RequestVerb = "MICROSERVICE" // Service-to-service, API gateway
)

// Request represents a code generation request (post-LLM)
type Request struct {
	ID           string
	Intent       string
	Domain       string
	Language     string    // e.g., "go", "typescript", "python"
	Architecture string    // e.g., "rest_simple" - determines which patterns to use
	Verb         RequestVerb // e.g., "CRUD", "WORKER" - architectural intent
	Entities     []*Entity
	Endpoints    []*Endpoint
	Constraints  *Constraints
	Preferences  *Preferences
}

// Entity represents a data model
type Entity struct {
	Name   string
	Fields []*Field
}

// Field represents a property of an entity
type Field struct {
	Name     string       // e.g., "id", "title"
	Type     string       // e.g., "uuid", "string", "int", "date"
	Required bool
	Rules    []*LogicRule // business rules that affect this field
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
	Efficiency          float64 // 0.0-1.0 (default 0.33)
	Readability         float64 // 0.0-1.0 (default 0.33)
	Complexity          float64 // 0.0-1.0 (default 0.33) - prefer simpler (lower complexity)
}

// NewRequest creates a request with sensible defaults
func NewRequest(id, intent, domain string) *Request {
	return &Request{
		ID:        id,
		Intent:    intent,
		Domain:    domain,
		Language:  "go", // Default to Go for backward compatibility; can be overridden for language-agnostic generation
		Verb:      VerbCRUD, // Default to CRUD; should be overridden by LLM intent extraction
		Entities:  make([]*Entity, 0),
		Endpoints: make([]*Endpoint, 0),
		Constraints: &Constraints{
			Hard: make([]string, 0),
			Soft: make([]string, 0),
		},
		Preferences: &Preferences{
			Efficiency:  0.33,
			Readability: 0.33,
			Complexity:  0.33,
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
// GET /users -> ListUsers
// POST /users -> CreateUser
// GET /users/{id} -> GetUser
func endpointName(method, path string) string {
	// Extract resource name from path: /users/{id}/posts -> posts
	parts := strings.Split(strings.Trim(path, "/"), "/")

	// Find the last non-parameter segment
	resourceName := ""
	for i := len(parts) - 1; i >= 0; i-- {
		if parts[i] != "" && !strings.HasPrefix(parts[i], "{") {
			resourceName = parts[i]
			break
		}
	}

	if resourceName == "" {
		resourceName = "Item"
	}

	// Singularize: simple heuristic of removing trailing 's' (except for "ss" like "class")
	singular := resourceName
	if strings.HasSuffix(resourceName, "s") && !strings.HasSuffix(resourceName, "ss") {
		singular = resourceName[:len(resourceName)-1]
	}

	singularCap := capitalizeFirst(singular)
	resourceCap := capitalizeFirst(resourceName)

	// Apply method -> verb mapping
	switch method {
	case "GET":
		// If path ends with {id} or similar parameter, it's a singular resource
		if strings.HasSuffix(path, "}") {
			return "Get" + singularCap
		}
		// Otherwise it's a collection (plural)
		return "List" + resourceCap
	case "POST":
		return "Create" + singularCap
	case "PATCH":
		return "Update" + singularCap
	case "DELETE":
		return "Delete" + singularCap
	default:
		return "Handle" + capitalizeFirst(method)
	}
}

// capitalizeFirst capitalizes the first letter of a string
func capitalizeFirst(s string) string {
	if len(s) == 0 {
		return s
	}
	return strings.ToUpper(s[:1]) + s[1:]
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

// Clone creates a deep copy of the Request
func (r *Request) Clone() *Request {
	cloned := &Request{
		ID:           r.ID,
		Intent:       r.Intent,
		Domain:       r.Domain,
		Language:     r.Language,
		Architecture: r.Architecture,
		Verb:         r.Verb,
		Entities:     make([]*Entity, len(r.Entities)),
		Endpoints:    make([]*Endpoint, len(r.Endpoints)),
		Constraints: &Constraints{
			Hard: append([]string{}, r.Constraints.Hard...),
			Soft: append([]string{}, r.Constraints.Soft...),
		},
		Preferences: &Preferences{
			Efficiency:  r.Preferences.Efficiency,
			Readability: r.Preferences.Readability,
			Complexity:  r.Preferences.Complexity,
		},
	}

	// Clone entities
	for i, e := range r.Entities {
		cloned.Entities[i] = &Entity{
			Name:   e.Name,
			Fields: make([]*Field, len(e.Fields)),
		}
		for j, f := range e.Fields {
			clonedRules := make([]*LogicRule, len(f.Rules))
			for k, rule := range f.Rules {
				clonedRules[k] = rule // LogicRule is immutable, safe to share pointer
			}
			cloned.Entities[i].Fields[j] = &Field{
				Name:     f.Name,
				Type:     f.Type,
				Required: f.Required,
				Rules:    clonedRules,
			}
		}
	}

	// Clone endpoints
	for i, ep := range r.Endpoints {
		cloned.Endpoints[i] = &Endpoint{
			Name:    ep.Name,
			Method:  ep.Method,
			Path:    ep.Path,
			Accepts: ep.Accepts,
			Returns: ep.Returns,
		}
	}

	return cloned
}

// GetEntity finds an entity by name
func (r *Request) GetEntity(name string) *Entity {
	for _, e := range r.Entities {
		if e.Name == name {
			return e
		}
	}
	return nil
}

// RemoveEntity removes an entity by name
func (r *Request) RemoveEntity(name string) {
	for i, e := range r.Entities {
		if e.Name == name {
			r.Entities = append(r.Entities[:i], r.Entities[i+1:]...)
			return
		}
	}
}

// GetEndpoint finds an endpoint by path
func (r *Request) GetEndpoint(path string) *Endpoint {
	for _, ep := range r.Endpoints {
		if ep.Path == path {
			return ep
		}
	}
	return nil
}

// RemoveEndpoint removes an endpoint by path
func (r *Request) RemoveEndpoint(path string) {
	for i, ep := range r.Endpoints {
		if ep.Path == path {
			r.Endpoints = append(r.Endpoints[:i], r.Endpoints[i+1:]...)
			return
		}
	}
}

// RemoveField removes a field from an entity
func (e *Entity) RemoveField(name string) {
	for i, f := range e.Fields {
		if f.Name == name {
			e.Fields = append(e.Fields[:i], e.Fields[i+1:]...)
			return
		}
	}
}

// ModifyField replaces a field with a new one (same name)
func (e *Entity) ModifyField(oldName string, newField *Field) {
	for i, f := range e.Fields {
		if f.Name == oldName {
			e.Fields[i] = newField
			return
		}
	}
}

// GetField finds a field by name
func (e *Entity) GetField(name string) *Field {
	for _, f := range e.Fields {
		if f.Name == name {
			return f
		}
	}
	return nil
}
