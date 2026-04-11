package engine

import "time"

// RequestDelta represents incremental changes to a Request
// Used to apply semantic edits: "add field X", "remove endpoint Y", etc.
type RequestDelta struct {
	// Entity modifications (e.g., add/remove fields to existing entities)
	EntityDeltas map[string]*EntityDelta

	// Endpoint modifications
	EndpointDeltas map[string]*EndpointDelta

	// New entities to add
	AddEntities []*Entity

	// New endpoints to add
	AddEndpoints []*Endpoint

	// Entities to remove (by name)
	RemoveEntities []string

	// Endpoints to remove (by path)
	RemoveEndpoints []string

	// Metadata for tracking
	CreatedAt time.Time
	Intent    string // Original user intent that generated this delta
}

// EntityDelta represents changes to a specific entity
type EntityDelta struct {
	// Fields to add
	AddFields []*Field

	// Field names to remove
	RemoveFields []string

	// Field modifications (name → modified field)
	ModifyFields map[string]*Field
}

// EndpointDelta represents changes to a specific endpoint
type EndpointDelta struct {
	// Endpoint metadata can be changed
	// If empty, no change to that field
	NewMethod  string
	NewPath    string
	NewAccepts string
	NewReturns string
}

// NewRequestDelta creates a new delta
func NewRequestDelta(intent string) *RequestDelta {
	return &RequestDelta{
		EntityDeltas:    make(map[string]*EntityDelta),
		EndpointDeltas:  make(map[string]*EndpointDelta),
		AddEntities:     make([]*Entity, 0),
		AddEndpoints:    make([]*Endpoint, 0),
		RemoveEntities:  make([]string, 0),
		RemoveEndpoints: make([]string, 0),
		CreatedAt:       time.Now(),
		Intent:          intent,
	}
}

// GetOrCreateEntityDelta gets or creates delta for an entity
func (d *RequestDelta) GetOrCreateEntityDelta(name string) *EntityDelta {
	if d.EntityDeltas[name] == nil {
		d.EntityDeltas[name] = &EntityDelta{
			AddFields:    make([]*Field, 0),
			RemoveFields: make([]string, 0),
			ModifyFields: make(map[string]*Field),
		}
	}
	return d.EntityDeltas[name]
}

// AddField adds a field to an entity delta
func (d *RequestDelta) AddField(entityName string, field *Field) {
	ed := d.GetOrCreateEntityDelta(entityName)
	ed.AddFields = append(ed.AddFields, field)
}

// RemoveField marks a field for removal
func (d *RequestDelta) RemoveField(entityName string, fieldName string) {
	ed := d.GetOrCreateEntityDelta(entityName)
	ed.RemoveFields = append(ed.RemoveFields, fieldName)
}

// ModifyField marks a field for modification
func (d *RequestDelta) ModifyField(entityName string, fieldName string, newField *Field) {
	ed := d.GetOrCreateEntityDelta(entityName)
	ed.ModifyFields[fieldName] = newField
}

// ApplyDelta applies this delta to a Request, returning a new Request
func (r *Request) ApplyDelta(delta *RequestDelta) (*Request, error) {
	// Clone the current request
	merged := r.Clone()

	// Apply entity deltas
	for entityName, entityDelta := range delta.EntityDeltas {
		entity := merged.GetEntity(entityName)
		if entity == nil {
			// Entity doesn't exist, this is an error
			return nil, ErrNotFound("entity not found: " + entityName)
		}

		// Add fields
		for _, field := range entityDelta.AddFields {
			entity.AddField(field.Name, field.Type)
		}

		// Remove fields
		for _, fieldName := range entityDelta.RemoveFields {
			entity.RemoveField(fieldName)
		}

		// Modify fields
		for oldName, newField := range entityDelta.ModifyFields {
			entity.ModifyField(oldName, newField)
		}
	}

	// Add new entities
	merged.Entities = append(merged.Entities, delta.AddEntities...)

	// Remove entities
	for _, name := range delta.RemoveEntities {
		merged.RemoveEntity(name)
	}

	// Apply endpoint deltas
	for oldPath, endpointDelta := range delta.EndpointDeltas {
		endpoint := merged.GetEndpoint(oldPath)
		if endpoint == nil {
			return nil, ErrNotFound("endpoint not found: " + oldPath)
		}

		// Update endpoint metadata if provided
		if endpointDelta.NewMethod != "" {
			endpoint.Method = endpointDelta.NewMethod
		}
		if endpointDelta.NewPath != "" {
			endpoint.Path = endpointDelta.NewPath
			endpoint.Name = endpointName(endpoint.Method, endpointDelta.NewPath)
		}
		if endpointDelta.NewAccepts != "" {
			endpoint.Accepts = endpointDelta.NewAccepts
		}
		if endpointDelta.NewReturns != "" {
			endpoint.Returns = endpointDelta.NewReturns
		}
	}

	// Add new endpoints
	merged.Endpoints = append(merged.Endpoints, delta.AddEndpoints...)

	// Remove endpoints
	for _, path := range delta.RemoveEndpoints {
		merged.RemoveEndpoint(path)
	}

	return merged, nil
}
