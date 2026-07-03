package engine

import (
	"encoding/json"
	"fmt"
	"time"
)

// ConstraintsDelta represents additions/removals to a Request's Constraints.
type ConstraintsDelta struct {
	AddHard    []string
	RemoveHard []string
	AddSoft    []string
	RemoveSoft []string
}

// ArchitectureDelta represents a refinement to the scoring inputs that drive
// architecture selection: Verb, Preferences, and Constraints. Unlike
// RequestDelta (entity/endpoint structure), this is scoped entirely to the
// inputs Aggregator.FindOptions uses to filter and score candidates.
type ArchitectureDelta struct {
	Verb        RequestVerb       // "" = no change
	Preferences *Preferences      // nil = no change
	Constraints *ConstraintsDelta // nil = no change
	Reasoning   string            // explanation shown to the user
	Intent      string            // original refinement text
	CreatedAt   time.Time
}

// ArchitectureRefiner converts natural language refinement requests into an
// ArchitectureDelta. Mirrors IntentMapper's shape (including its bounded
// retry-with-reprompt loop) but is scoped to Verb/Preferences/Constraints
// instead of Entities/Endpoints.
type ArchitectureRefiner struct {
	llm        LLMClient
	maxRetries int
}

// NewArchitectureRefiner creates a new architecture refiner.
func NewArchitectureRefiner() *ArchitectureRefiner {
	return &ArchitectureRefiner{}
}

// SetLLM sets the LLM client used for refinement.
func (r *ArchitectureRefiner) SetLLM(llm LLMClient) {
	r.llm = llm
}

// Refine converts a natural language refinement request into an
// ArchitectureDelta, retrying with a corrective reprompt if the LLM's
// response fails to parse or fails validation.
func (r *ArchitectureRefiner) Refine(intent string, current *Request) (*ArchitectureDelta, error) {
	if intent == "" {
		return nil, fmt.Errorf("intent cannot be empty")
	}
	if current == nil {
		return nil, fmt.Errorf("current Request cannot be nil")
	}

	maxRetries := r.maxRetries
	if maxRetries <= 0 {
		maxRetries = 3
	}

	var lastErr error
	for attempt := 0; attempt < maxRetries; attempt++ {
		var prompt string
		if attempt == 0 {
			prompt = r.buildPrompt(intent, current)
		} else {
			prompt = r.buildRetryPrompt(intent, current, lastErr)
		}

		response := r.callLLM(prompt)

		delta, err := r.parseResponse(response, intent)
		if err != nil {
			lastErr = fmt.Errorf("failed to parse LLM response: %w", err)
			continue
		}

		if err := r.validateDelta(delta); err != nil {
			lastErr = fmt.Errorf("invalid delta generated: %w", err)
			continue
		}

		return delta, nil
	}

	return nil, fmt.Errorf("failed to refine architecture after %d attempts: %w", maxRetries, lastErr)
}

const verbDescriptions = `- CRUD: Create/Read/Update/Delete operations on entities (standard REST APIs)
- QUERY: Read-heavy, filtering, search, aggregation (analytics, dashboards, search)
- EVENT_DRIVEN: Asynchronous event processing, pub/sub patterns
- WORKER: Background jobs, queues, retry logic, batch processing
- REAL_TIME: WebSockets, live updates, subscriptions
- STREAMING: High-throughput data pipelines
- GRAPH: Complex relationships, nested queries
- MICROSERVICE: Service-to-service communication, API gateways`

// buildPrompt constructs the prompt for the LLM.
func (r *ArchitectureRefiner) buildPrompt(intent string, current *Request) string {
	prefsJSON, _ := json.Marshal(current.Preferences)
	constraintsJSON, _ := json.Marshal(current.Constraints)

	return fmt.Sprintf(`You are helping refine which architecture to generate code with.

## Current Selection Inputs
Verb: %s
Preferences: %s
Constraints: %s

## Architectural Verbs (pick one if the user wants a different style)
%s

## User Refinement Request
"%s"

Generate ONLY a valid JSON object describing what should change:
{
  "verb": "WORKER",
  "preferences": {"efficiency": 0.7, "readability": 0.5, "complexity": 0.3},
  "addHardConstraints": [],
  "removeHardConstraints": [],
  "addSoftConstraints": [],
  "removeSoftConstraints": [],
  "reasoning": "one sentence explaining the change"
}

Rules:
1. Omit "verb" entirely if the user didn't ask for a different architectural style
2. Omit "preferences" entirely if the user didn't ask to weight efficiency/readability/complexity differently -- otherwise include all three fields (0.0-1.0), preserving any the user didn't mention
3. Constraint arrays may be empty; omit ones you're not changing
4. "verb" must be exactly one of: CRUD, QUERY, EVENT_DRIVEN, WORKER, REAL_TIME, STREAMING, GRAPH, MICROSERVICE
5. Return ONLY the JSON object, no explanation, no markdown code fences

Generate the delta:`, current.Verb, string(prefsJSON), string(constraintsJSON), verbDescriptions, intent)
}

// buildRetryPrompt constructs a corrective reprompt after a failed attempt.
func (r *ArchitectureRefiner) buildRetryPrompt(intent string, current *Request, lastErr error) string {
	prefsJSON, _ := json.Marshal(current.Preferences)

	return fmt.Sprintf(`Your previous response could not be used.

## Error
%s

## Current Selection Inputs
Verb: %s
Preferences: %s

## Architectural Verbs
%s

## User Refinement Request
"%s"

Generate ONLY a valid JSON object:
{
  "verb": "WORKER",
  "preferences": {"efficiency": 0.7, "readability": 0.5, "complexity": 0.3},
  "addHardConstraints": [],
  "removeHardConstraints": [],
  "addSoftConstraints": [],
  "removeSoftConstraints": [],
  "reasoning": "one sentence explaining the change"
}

"verb" must be exactly one of: CRUD, QUERY, EVENT_DRIVEN, WORKER, REAL_TIME, STREAMING, GRAPH, MICROSERVICE.
Return ONLY the raw JSON object, no markdown fences, no explanation before or after.

Generate the corrected delta:`, lastErr.Error(), current.Verb, string(prefsJSON), verbDescriptions, intent)
}

// callLLM sends the prompt to the configured LLM backend.
func (r *ArchitectureRefiner) callLLM(prompt string) string {
	if r.llm == nil {
		return ""
	}
	response, err := r.llm.Generate(prompt)
	if err != nil {
		return ""
	}
	return response
}

// parseResponse parses the LLM response into an ArchitectureDelta.
func (r *ArchitectureRefiner) parseResponse(response, intent string) (*ArchitectureDelta, error) {
	if response == "" {
		return nil, fmt.Errorf("empty LLM response")
	}

	var data map[string]interface{}
	if err := json.Unmarshal([]byte(response), &data); err != nil {
		return nil, fmt.Errorf("response is not valid JSON: %w", err)
	}

	delta := &ArchitectureDelta{
		Intent:    intent,
		CreatedAt: time.Now(),
	}

	if verb, ok := data["verb"].(string); ok && verb != "" {
		delta.Verb = RequestVerb(verb)
	}

	if prefsMap, ok := data["preferences"].(map[string]interface{}); ok {
		prefs := &Preferences{}
		if v, ok := prefsMap["efficiency"].(float64); ok {
			prefs.Efficiency = v
		}
		if v, ok := prefsMap["readability"].(float64); ok {
			prefs.Readability = v
		}
		if v, ok := prefsMap["complexity"].(float64); ok {
			prefs.Complexity = v
		}
		delta.Preferences = prefs
	}

	cd := &ConstraintsDelta{}
	hasConstraintChange := false
	if v, ok := data["addHardConstraints"].([]interface{}); ok && len(v) > 0 {
		cd.AddHard = toStringSlice(v)
		hasConstraintChange = true
	}
	if v, ok := data["removeHardConstraints"].([]interface{}); ok && len(v) > 0 {
		cd.RemoveHard = toStringSlice(v)
		hasConstraintChange = true
	}
	if v, ok := data["addSoftConstraints"].([]interface{}); ok && len(v) > 0 {
		cd.AddSoft = toStringSlice(v)
		hasConstraintChange = true
	}
	if v, ok := data["removeSoftConstraints"].([]interface{}); ok && len(v) > 0 {
		cd.RemoveSoft = toStringSlice(v)
		hasConstraintChange = true
	}
	if hasConstraintChange {
		delta.Constraints = cd
	}

	if reasoning, ok := data["reasoning"].(string); ok {
		delta.Reasoning = reasoning
	}

	return delta, nil
}

// toStringSlice converts a []interface{} of strings into a []string,
// skipping any non-string entries.
func toStringSlice(items []interface{}) []string {
	out := make([]string, 0, len(items))
	for _, item := range items {
		if s, ok := item.(string); ok {
			out = append(out, s)
		}
	}
	return out
}

// validateDelta checks that the delta is well-formed.
func (r *ArchitectureRefiner) validateDelta(delta *ArchitectureDelta) error {
	if delta.Verb != "" {
		switch delta.Verb {
		case VerbCRUD, VerbQuery, VerbEventDriven, VerbWorker, VerbRealTime, VerbStreaming, VerbGraph, VerbMicroservice:
			// valid
		default:
			return fmt.Errorf("invalid verb: %s", delta.Verb)
		}
	}

	if delta.Verb == "" && delta.Preferences == nil && delta.Constraints == nil {
		return fmt.Errorf("delta contains no changes -- refinement request was not understood")
	}

	return nil
}
