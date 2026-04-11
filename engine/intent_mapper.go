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
}

// NewIntentMapper creates a new intent mapper
func NewIntentMapper() *IntentMapper {
	return &IntentMapper{}
}

// SetLLM sets the LLM client for intent mapping
func (im *IntentMapper) SetLLM(llm LLMClient) {
	im.llm = llm
}

// MapIntent converts user intent to RequestDelta
func (im *IntentMapper) MapIntent(intent string, current *Request) (*RequestDelta, error) {
	if intent == "" {
		return nil, fmt.Errorf("intent cannot be empty")
	}

	if current == nil {
		return nil, fmt.Errorf("current Request cannot be nil")
	}

	// Build prompt for LLM
	prompt := im.buildPrompt(intent, current)

	// Call LLM (interface will be Gemma or Claude API client)
	// For now, placeholder - user will wire this up
	response := im.callLLM(prompt)

	// Parse response as RequestDelta
	delta, err := im.parseResponse(response, current)
	if err != nil {
		return nil, fmt.Errorf("failed to parse LLM response: %w", err)
	}

	// Validate delta against current Request
	if err := im.validateDelta(delta, current); err != nil {
		return nil, fmt.Errorf("invalid delta generated: %w", err)
	}

	return delta, nil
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
    "EntityName": {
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
  "addEntities": [],
  "addEndpoints": [],
  "removeEntities": [],
  "removeEndpoints": []
}

Rules:
1. Only include fields you're modifying (omit empty maps/arrays)
2. Entity names and endpoint paths must exist in current structure
3. Return ONLY the JSON object, no explanation
4. All field names in camelCase
5. Types must be valid Go types (string, int, float64, date, timestamp, etc.)

Generate the delta:`, string(currentJSON), intent)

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
