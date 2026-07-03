package engine

import (
	"encoding/json"
	"fmt"
)

// LLMClient is the interface for any LLM backend (Gemma, Claude, etc.)
type LLMClient interface {
	// Generate sends a prompt to the LLM and returns the response
	Generate(prompt string) (string, error)
}

// IntentMapper converts natural language intent to semantic RequestDelta
// Uses an LLMClient (Gemma or Claude) for intent understanding
type IntentMapper struct {
	// LLM backend (Gemma, Claude API, etc.)
	llm LLMClient
	// maxRetries bounds self-correction attempts on bad LLM output (default 3)
	maxRetries int
}

// NewIntentMapper creates a new intent mapper
func NewIntentMapper() *IntentMapper {
	return &IntentMapper{}
}

// SetLLM sets the LLM client for intent mapping
func (im *IntentMapper) SetLLM(llm LLMClient) {
	im.llm = llm
}

// MapIntent converts user intent to RequestDelta, retrying with a corrective
// reprompt if the LLM's response fails to parse or fails validation --
// mirrors PatternIterator.Generate's retry-with-reprompt shape.
func (im *IntentMapper) MapIntent(intent string, current *Request) (*RequestDelta, error) {
	if intent == "" {
		return nil, fmt.Errorf("intent cannot be empty")
	}

	if current == nil {
		return nil, fmt.Errorf("current Request cannot be nil")
	}

	maxRetries := im.maxRetries
	if maxRetries <= 0 {
		maxRetries = 3
	}

	var lastErr error
	for attempt := 0; attempt < maxRetries; attempt++ {
		var prompt string
		if attempt == 0 {
			prompt = im.buildPrompt(intent, current)
		} else {
			prompt = im.buildRetryPrompt(intent, current, lastErr)
		}

		response := im.callLLM(prompt)

		delta, err := im.parseResponse(response, current)
		if err != nil {
			lastErr = fmt.Errorf("failed to parse LLM response: %w", err)
			continue
		}

		if err := im.validateDelta(delta, current); err != nil {
			lastErr = fmt.Errorf("invalid delta generated: %w", err)
			continue
		}

		return delta, nil
	}

	return nil, fmt.Errorf("failed to map intent after %d attempts: %w", maxRetries, lastErr)
}

// buildPrompt constructs the prompt for the LLM
func (im *IntentMapper) buildPrompt(intent string, current *Request) string {
	// Serialize current Request as JSON for context
	currentJSON, _ := json.MarshalIndent(current, "", "  ")

	prompt := fmt.Sprintf(`You are a semantic code editor. Convert user intent into structural changes.

Current Code Structure:
%s

User Intent:
"%s"

Generate ONLY a valid JSON RequestDelta with this structure:
{
  "entityDeltas": {
    "ExistingEntityName": {
      "addFields": [{"name": "fieldName", "type": "string", "required": true}],
      "removeFields": ["fieldToRemove"],
      "modifyFields": {}
    }
  },
  "endpointDeltas": {
    "/path": {
      "newMethod": "GET",
      "newPath": "/newpath",
      "newAccepts": "Entity",
      "newReturns": "Entity"
    }
  },
  "addEntities": [
    {"name": "BrandNewEntityName", "fields": [{"name": "id", "type": "uuid", "required": true}, {"name": "fieldName", "type": "string", "required": true}]}
  ],
  "addEndpoints": [],
  "removeEntities": [],
  "removeEndpoints": []
}

Rules:
1. Only include fields you're modifying (omit empty maps/arrays)
2. entityDeltas/endpointDeltas keys must reference names that ALREADY EXIST in "Current Code Structure" above
3. Return ONLY the JSON object, no explanation
4. All field names in camelCase
5. Types must be valid Go types (string, int, float64, date, timestamp, etc.)
6. To delete an ENTIRE entity, put its name in the top-level "removeEntities" array. Do NOT express this by listing all of its fields under entityDeltas.<Entity>.removeFields -- that leaves an empty entity behind instead of deleting it.
7. Only use entityDeltas.<Entity>.removeFields when the entity should still exist afterward, just without that specific field
8. If the user asks to add a NEW entity/table/resource that is NOT already listed in "Current Code Structure" above (e.g. "add an orders table" when there is no Order entity yet), it MUST go in the top-level "addEntities" array as a full object with "name" and "fields" -- NEVER put a brand-new entity's name as a key under "entityDeltas", since entityDeltas can only reference entities that already exist

Generate the delta:`, string(currentJSON), intent)

	return prompt
}

// buildRetryPrompt constructs a corrective reprompt after a failed attempt,
// restating the intent and the current structure alongside what went wrong.
func (im *IntentMapper) buildRetryPrompt(intent string, current *Request, lastErr error) string {
	currentJSON, _ := json.MarshalIndent(current, "", "  ")

	prompt := fmt.Sprintf(`Your previous response could not be used.

## Error
%s

## Current Code Structure
%s

## User Intent
"%s"

Generate ONLY a valid JSON RequestDelta with this structure:
{
  "entityDeltas": {
    "ExistingEntityName": {
      "addFields": [{"name": "fieldName", "type": "string", "required": true}],
      "removeFields": ["fieldToRemove"],
      "modifyFields": {}
    }
  },
  "endpointDeltas": {
    "/path": {
      "newMethod": "GET",
      "newPath": "/newpath",
      "newAccepts": "Entity",
      "newReturns": "Entity"
    }
  },
  "addEntities": [
    {"name": "BrandNewEntityName", "fields": [{"name": "id", "type": "uuid", "required": true}, {"name": "fieldName", "type": "string", "required": true}]}
  ],
  "addEndpoints": [],
  "removeEntities": [],
  "removeEndpoints": []
}

Rules:
1. Only include fields you're modifying (omit empty maps/arrays)
2. entityDeltas/endpointDeltas keys must reference names that ALREADY EXIST in the current structure above -- if the entity/endpoint is brand new, it belongs in "addEntities"/"addEndpoints" as a full object instead, NEVER as a key under entityDeltas/endpointDeltas
3. Return ONLY the JSON object, no explanation, no markdown code fences
4. All field names in camelCase
5. Types must be valid Go types (string, int, float64, date, timestamp, etc.)
6. To delete an ENTIRE entity, put its name in the top-level "removeEntities" array -- do not list all of its fields under entityDeltas.<Entity>.removeFields instead

Generate the corrected delta:`, lastErr.Error(), string(currentJSON), intent)

	return prompt
}

// callLLM sends prompt to the configured LLM backend
func (im *IntentMapper) callLLM(prompt string) string {
	if im.llm == nil {
		return ""
	}

	response, err := im.llm.Generate(prompt)
	if err != nil {
		// Log error but don't fail - fallback to empty response
		// which will be caught in MapIntent validation
		return ""
	}

	return response
}

// parseResponse parses LLM response into RequestDelta
func (im *IntentMapper) parseResponse(response string, current *Request) (*RequestDelta, error) {
	if response == "" {
		return nil, fmt.Errorf("empty LLM response")
	}

	// Try to parse as JSON
	var deltaData map[string]interface{}
	if err := json.Unmarshal([]byte(response), &deltaData); err != nil {
		return nil, fmt.Errorf("response is not valid JSON: %w", err)
	}

	// Reconstruct RequestDelta from parsed data
	delta := NewRequestDelta("from_llm_intent")

	// Parse entity deltas
	if entityDeltas, ok := deltaData["entityDeltas"].(map[string]interface{}); ok {
		for entityName, changes := range entityDeltas {
			if changesMap, ok := changes.(map[string]interface{}); ok {
				// Add fields
				if addFields, ok := changesMap["addFields"].([]interface{}); ok {
					for _, fieldData := range addFields {
						if fieldMap, ok := fieldData.(map[string]interface{}); ok {
							field := im.parseField(fieldMap)
							if field != nil {
								delta.AddField(entityName, field)
							}
						}
					}
				}

				// Remove fields
				if removeFields, ok := changesMap["removeFields"].([]interface{}); ok {
					for _, fieldName := range removeFields {
						if name, ok := fieldName.(string); ok {
							delta.RemoveField(entityName, name)
						}
					}
				}
			}
		}
	}

	// Parse endpoint deltas (simplified for now)
	if endpointDeltas, ok := deltaData["endpointDeltas"].(map[string]interface{}); ok {
		for path, changes := range endpointDeltas {
			if changesMap, ok := changes.(map[string]interface{}); ok {
				epDelta := &EndpointDelta{}
				if method, ok := changesMap["newMethod"].(string); ok {
					epDelta.NewMethod = method
				}
				if newPath, ok := changesMap["newPath"].(string); ok {
					epDelta.NewPath = newPath
				}
				delta.EndpointDeltas[path] = epDelta
			}
		}
	}

	// Parse add entities
	if addEntities, ok := deltaData["addEntities"].([]interface{}); ok {
		for _, entityData := range addEntities {
			if entityMap, ok := entityData.(map[string]interface{}); ok {
				entity := im.parseEntity(entityMap)
				if entity != nil {
					delta.AddEntities = append(delta.AddEntities, entity)
				}
			}
		}
	}

	// Parse add endpoints
	if addEndpoints, ok := deltaData["addEndpoints"].([]interface{}); ok {
		for _, endpointData := range addEndpoints {
			if endpointMap, ok := endpointData.(map[string]interface{}); ok {
				endpoint := im.parseEndpoint(endpointMap)
				if endpoint != nil {
					delta.AddEndpoints = append(delta.AddEndpoints, endpoint)
				}
			}
		}
	}

	// Parse removed entities
	if removeEntities, ok := deltaData["removeEntities"].([]interface{}); ok {
		for _, name := range removeEntities {
			if s, ok := name.(string); ok {
				delta.RemoveEntities = append(delta.RemoveEntities, s)
			}
		}
	}

	// Parse removed endpoints
	if removeEndpoints, ok := deltaData["removeEndpoints"].([]interface{}); ok {
		for _, path := range removeEndpoints {
			if s, ok := path.(string); ok {
				delta.RemoveEndpoints = append(delta.RemoveEndpoints, s)
			}
		}
	}

	return delta, nil
}

// parseField extracts a Field from JSON
func (im *IntentMapper) parseField(data map[string]interface{}) *Field {
	field := &Field{}

	if name, ok := data["name"].(string); ok {
		field.Name = name
	}
	if fieldType, ok := data["type"].(string); ok {
		field.Type = fieldType
	}
	if required, ok := data["required"].(bool); ok {
		field.Required = required
	}

	if field.Name == "" || field.Type == "" {
		return nil // Invalid field
	}

	return field
}

// parseEntity extracts an Entity from JSON
func (im *IntentMapper) parseEntity(data map[string]interface{}) *Entity {
	entity := &Entity{
		Fields: make([]*Field, 0),
	}

	if name, ok := data["name"].(string); ok {
		entity.Name = name
	}

	if fields, ok := data["fields"].([]interface{}); ok {
		for _, fieldData := range fields {
			if fieldMap, ok := fieldData.(map[string]interface{}); ok {
				field := im.parseField(fieldMap)
				if field != nil {
					entity.Fields = append(entity.Fields, field)
				}
			}
		}
	}

	if entity.Name == "" {
		return nil // Invalid entity
	}

	return entity
}

// parseEndpoint extracts an Endpoint from JSON
func (im *IntentMapper) parseEndpoint(data map[string]interface{}) *Endpoint {
	endpoint := &Endpoint{}

	if method, ok := data["method"].(string); ok {
		endpoint.Method = method
	}
	if path, ok := data["path"].(string); ok {
		endpoint.Path = path
	}
	if accepts, ok := data["accepts"].(string); ok {
		endpoint.Accepts = accepts
	}
	if returns, ok := data["returns"].(string); ok {
		endpoint.Returns = returns
	}

	if endpoint.Method == "" || endpoint.Path == "" {
		return nil // Invalid endpoint
	}

	endpoint.Name = endpointName(endpoint.Method, endpoint.Path)
	return endpoint
}

// validateDelta checks that delta makes sense for current Request
func (im *IntentMapper) validateDelta(delta *RequestDelta, current *Request) error {
	// Check that referenced entities exist
	for entityName := range delta.EntityDeltas {
		if current.GetEntity(entityName) == nil {
			return fmt.Errorf("referenced entity does not exist: %s", entityName)
		}
	}

	// Check that referenced endpoints exist
	for endpointPath := range delta.EndpointDeltas {
		if current.GetEndpoint(endpointPath) == nil {
			return fmt.Errorf("referenced endpoint does not exist: %s", endpointPath)
		}
	}

	// Check new entities don't duplicate existing ones
	for _, newEntity := range delta.AddEntities {
		if current.GetEntity(newEntity.Name) != nil {
			return fmt.Errorf("entity already exists: %s", newEntity.Name)
		}
	}

	// Check new endpoints don't duplicate existing ones
	for _, newEndpoint := range delta.AddEndpoints {
		if current.GetEndpoint(newEndpoint.Path) != nil {
			return fmt.Errorf("endpoint already exists: %s", newEndpoint.Path)
		}
	}

	// Check removed entities/endpoints actually exist -- RemoveEntity/
	// RemoveEndpoint silently no-op on an unknown name, which would
	// otherwise let a misspelled or misremembered name through as a
	// silent no-op instead of a retried failure.
	for _, name := range delta.RemoveEntities {
		if current.GetEntity(name) == nil {
			return fmt.Errorf("cannot remove entity that does not exist: %s", name)
		}
	}
	for _, path := range delta.RemoveEndpoints {
		if current.GetEndpoint(path) == nil {
			return fmt.Errorf("cannot remove endpoint that does not exist: %s", path)
		}
	}

	// Reject a delta that describes no actual change at all -- otherwise a
	// confused LLM response that parses fine but changes nothing silently
	// "succeeds," rather than triggering a corrective retry.
	if delta.IsEmpty() {
		return fmt.Errorf("delta contains no changes -- the request may not have been understood")
	}

	return nil
}

// SetInterpreter wires up the LLM client (deprecated, use SetLLM)
func (im *IntentMapper) SetInterpreter(client interface{}) error {
	// Support old interface for backward compatibility
	if llmClient, ok := client.(LLMClient); ok {
		im.llm = llmClient
		return nil
	}
	return fmt.Errorf("client does not implement LLMClient interface")
}
