package engine

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"regexp"
	"strings"
	"time"
)

// GemmaConfig holds configuration for Gemma inference
type GemmaConfig struct {
	OllamaURL string        // e.g., http://localhost:11434
	Model     string        // e.g., gemma:7b
	Timeout   time.Duration // per request timeout
}

// rawField is used for unmarshaling fields with optional type and rule information from Gemma
type rawField struct {
	Name     string `json:"name"`
	Type     string `json:"type"`     // e.g., "string", "int", "bool", "uuid", "date", "timestamp"
	Required bool   `json:"required"`
	Rule     *rawRule `json:"rule,omitempty"`
}

// rawRule is used for unmarshaling business logic rules
type rawRule struct {
	Expression string `json:"expression"`
	TrueValue  string `json:"trueValue"`
	FalseValue string `json:"falseValue"`
}

// rawEntity is used for unmarshaling entities with detailed field information
type rawEntity struct {
	Name   string      `json:"name"`
	Fields []*rawField `json:"fields"`
}

// rawRequest is used for unmarshaling JSON responses from Gemma with field types and rules
type rawRequest struct {
	ID          string       `json:"id"`
	Intent      string       `json:"intent"`
	Domain      string       `json:"domain"`
	Language    string       `json:"language"`
	Verb        string       `json:"verb"` // e.g., "CRUD", "WORKER", "EVENT_DRIVEN"
	Entities    []*rawEntity `json:"entities"`
	Endpoints   []rawEndpoint `json:"endpoints"`
	Constraints rawConstraints `json:"constraints"`
	Preferences rawPreferences `json:"preferences"`
}

// rawEndpoint is used for unmarshaling endpoints
type rawEndpoint struct {
	Method string `json:"method"`
	Path   string `json:"path"`
	Input  string `json:"input"`
	Output string `json:"output"`
}

// rawConstraints is used for unmarshaling constraints
type rawConstraints struct {
	Hard []string `json:"hard"`
	Soft []string `json:"soft"`
}

// rawPreferences is used for unmarshaling preferences
type rawPreferences struct {
	Efficiency  float64 `json:"efficiency"`
	Readability float64 `json:"readability"`
}

// GemmaParser uses local Gemma for intent parsing
type GemmaParser struct {
	config *GemmaConfig
	client *http.Client
}

// OllamaRequest is the request format for Ollama API
type OllamaRequest struct {
	Model  string      `json:"model"`
	Prompt string      `json:"prompt"`
	Stream bool        `json:"stream"`
	Format interface{} `json:"format,omitempty"` // For structured output (JSON schema)
}

// OllamaResponse is the response from Ollama API
type OllamaResponse struct {
	Response string `json:"response"`
}

// NewGemmaParser creates a new Gemma parser
func NewGemmaParser(config *GemmaConfig) *GemmaParser {
	if config == nil {
		config = &GemmaConfig{
			OllamaURL: "http://localhost:11434",
			Model:     "gemma:7b",
			Timeout:   30 * time.Second,
		}
	}

	return &GemmaParser{
		config: config,
		client: &http.Client{
			Timeout: config.Timeout,
		},
	}
}

// debugLog logs messages if GEMMA_DEBUG is set
func debugLog(format string, args ...interface{}) {
	if os.Getenv("GEMMA_DEBUG") != "" {
		log.Printf("[GEMMA] "+format, args...)
	}
}

// IsAvailable checks if Ollama server is running
func (g *GemmaParser) IsAvailable() bool {
	url := fmt.Sprintf("%s/api/tags", g.config.OllamaURL)
	resp, err := http.Get(url)
	if err != nil {
		return false
	}
	defer resp.Body.Close()
	return resp.StatusCode == 200
}

// Generate implements the LLMClient interface
// Sends a raw prompt to Gemma and returns the response text. Used generically
// by IntentMapper, ArchitectureRefiner, and PatternIterator, each of which
// describes its own desired output shape in the prompt text itself -- so,
// unlike Parse, this does NOT constrain Ollama's structured output to the
// full Request JSON schema (that constraint would silently override
// whatever shape the caller's prompt actually asked for).
func (g *GemmaParser) Generate(prompt string) (string, error) {
	start := time.Now()
	resp, err := g.callOllama(prompt, nil)
	duration := time.Since(start)
	fmt.Fprintf(os.Stderr, "[GEMMA] Generate() completed in %.2fs\n", duration.Seconds())
	debugLog("Generate() completed in %.2fs", duration.Seconds())
	return resp, err
}

// Parse sends user input to Gemma and returns a Request
// Automatically retries with a reprompted prompt if JSON parsing or validation fails
func (g *GemmaParser) Parse(userInput string) (*Request, error) {
	const maxRetries = 5
	var lastErr error
	parseStart := time.Now()

	for attempt := 0; attempt <= maxRetries; attempt++ {
		debugLog("Parse attempt %d/%d", attempt+1, maxRetries+1)

		prompt := g.buildPrompt(userInput)
		if attempt > 0 {
			prompt = g.buildReprompt(userInput, lastErr)
			debugLog("Retrying with reprompt (attempt %d)", attempt+1)
		}
		debugLog("Built prompt (length=%d)", len(prompt))

		callStart := time.Now()
		resp, err := g.callOllama(prompt, getRequestSchema())
		callDuration := time.Since(callStart)
		fmt.Fprintf(os.Stderr, "[GEMMA] Ollama call (attempt %d) completed in %.2fs\n", attempt+1, callDuration.Seconds())
		debugLog("Ollama call completed in %.2fs", callDuration.Seconds())
		if err != nil {
			lastErr = err
			fmt.Fprintf(os.Stderr, "[GEMMA] Ollama call failed: %v\n", err)
			debugLog("Ollama call failed: %v", err)
			continue
		}
		debugLog("Cleaned response: %s", resp)

		// Parse JSON response into intermediate raw structure first
		var rawReq rawRequest
		if err := json.Unmarshal([]byte(resp), &rawReq); err != nil {
			lastErr = fmt.Errorf("failed to parse as JSON: %v", err)
			debugLog("JSON parsing failed: %v - will retry", lastErr)
			continue
		}

		// Check for pipe-separated values (common Gemma mistake)
		if g.hasPipeSeparatedValues(&rawReq) {
			lastErr = fmt.Errorf("response contains pipe-separated values (pick ONE value per field, not multiple)")
			debugLog("Detected pipe-separated values in response - will retry with stricter prompt")
			continue
		}

		// Sanitize raw request as fallback (in case pipes slip through)
		g.sanitizeRawRequest(&rawReq)

		// Convert raw structure to Request
		req := g.convertRawToRequest(&rawReq)
		if req == nil {
			lastErr = fmt.Errorf("failed to convert raw request")
			continue
		}
		debugLog("Parsed request ID: %s, Intent: %s", req.ID, req.Intent)

		// Validate request
		if err := req.Validate(); err != nil {
			lastErr = fmt.Errorf("validation failed: %v", err)
			debugLog("Validation failed: %v - will retry", lastErr)
			continue
		}

		// Check for duplicate endpoints
		if g.hasDuplicateEndpoints(req) {
			lastErr = fmt.Errorf("request contains duplicate endpoints (each endpoint method+path must be unique)")
			debugLog("Detected duplicate endpoints - will retry with stricter prompt")
			continue
		}

		// Check for collapsed entities (entity names listed as string fields)
		if g.hasCollapsedEntities(req) {
			lastErr = fmt.Errorf("request has collapsed entities (entity names as string fields instead of separate entities)")
			debugLog("Detected collapsed entities - will retry with stricter prompt")
			continue
		}

		// Check for too-few fields per entity (shallow entities)
		if g.hasTooFewFields(req) {
			lastErr = fmt.Errorf("request entities lack depth (each entity needs at least 3 fields with real domain names)")
			debugLog("Detected shallow entities - will retry with stricter prompt")
			continue
		}

		// Normalize entity names for code generation (singularize and capitalize)
		g.normalizeEntityNames(req)

		// Compute endpoint names from method and path
		g.populateEndpointNames(req)

		// Apply type inference and extract business rules
		g.enrichFieldsWithTypeAndRules(req)

		debugLog("Successfully validated request")
		totalDuration := time.Since(parseStart)
		fmt.Fprintf(os.Stderr, "[GEMMA] Parse() completed successfully in %.2fs (attempt %d/%d)\n", totalDuration.Seconds(), attempt+1, maxRetries+1)
		debugLog("Parse() completed successfully in %.2fs (attempt %d/%d)", totalDuration.Seconds(), attempt+1, maxRetries+1)
		return req, nil
	}

	totalDuration := time.Since(parseStart)
	fmt.Fprintf(os.Stderr, "[GEMMA] Parse() failed after %.2fs and %d attempts\n", totalDuration.Seconds(), maxRetries+1)
	debugLog("Parse() failed after %.2fs and %d attempts", totalDuration.Seconds(), maxRetries+1)
	return nil, fmt.Errorf("Gemma parsing failed after %d attempts: %w", maxRetries+1, lastErr)
}

// callOllama makes a request to the Ollama API. format constrains Ollama's
// structured output to a JSON schema; pass nil for unconstrained output
// (the prompt itself describes the desired shape).
func (g *GemmaParser) callOllama(prompt string, format interface{}) (string, error) {
	ollamaReq := OllamaRequest{
		Model:  g.config.Model,
		Prompt: prompt,
		Stream: false,
		Format: format,
	}

	body, err := json.Marshal(ollamaReq)
	if err != nil {
		return "", err
	}

	url := fmt.Sprintf("%s/api/generate", g.config.OllamaURL)
	resp, err := g.client.Post(url, "application/json", bytes.NewReader(body))
	if err != nil {
		return "", fmt.Errorf("failed to connect to Ollama: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		return "", fmt.Errorf("Ollama returned status %d", resp.StatusCode)
	}

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}

	var ollamaResp OllamaResponse
	if err := json.Unmarshal(respBody, &ollamaResp); err != nil {
		return "", fmt.Errorf("failed to parse Ollama response: %w", err)
	}

	debugLog("Raw Gemma response:\n%s", ollamaResp.Response)
	cleaned := stripMarkdownCodeBlocks(ollamaResp.Response)
	debugLog("After stripping markdown:\n%s", cleaned)

	return cleaned, nil
}

// getRequestSchema returns the JSON schema for structured output
func getRequestSchema() map[string]interface{} {
	return map[string]interface{}{
		"type": "object",
		"properties": map[string]interface{}{
			"id": map[string]interface{}{
				"type": "string",
				"description": "unique request ID",
			},
			"intent": map[string]interface{}{
				"type": "string",
				"description": "what the user wants to build",
			},
			"language": map[string]interface{}{
				"type": "string",
				"enum": []string{"go", "python", "typescript", "csharp"},
				"description": "target programming language",
			},
			"verb": map[string]interface{}{
				"type": "string",
				"enum": []string{"CRUD", "QUERY", "EVENT_DRIVEN", "WORKER", "REAL_TIME", "STREAMING", "GRAPH", "MICROSERVICE"},
				"description": "architectural intent: CRUD (entity operations), QUERY (read-heavy), EVENT_DRIVEN (async/pub-sub), WORKER (background jobs), REAL_TIME (websockets/subscriptions), STREAMING (high-throughput), GRAPH (complex relationships), MICROSERVICE (service-to-service)",
			},
			"domain": map[string]interface{}{
				"type": "string",
				"description": "problem domain",
			},
			"entities": map[string]interface{}{
				"type": "array",
				"minItems": 2,
				"description": "At least 2 entities (one per distinct domain concept). NEVER collapse entity names into string fields.",
				"items": map[string]interface{}{
					"type": "object",
					"properties": map[string]interface{}{
						"name": map[string]interface{}{"type": "string"},
						"fields": map[string]interface{}{
							"type": "array",
							"minItems": 3,
							"description": "At least 3 meaningful fields per entity (NOT placeholder names)",
							"items": map[string]interface{}{
								"type": "object",
								"properties": map[string]interface{}{
									"name": map[string]interface{}{
										"type": "string",
									},
									"type": map[string]interface{}{
										"type": "string",
										"enum": []string{"string", "int", "bool", "float", "uuid", "date", "timestamp"},
										"description": "semantic type of the field",
									},
									"required": map[string]interface{}{
										"type": "boolean",
									},
									"rule": map[string]interface{}{
										"type": "object",
										"properties": map[string]interface{}{
											"expression": map[string]interface{}{
												"type": "string",
												"description": "boolean condition, e.g. 'Year < 2010'",
											},
											"trueValue": map[string]interface{}{
												"type": "string",
												"description": "value when condition is true, e.g. 'true' or 'legacy'",
											},
											"falseValue": map[string]interface{}{
												"type": "string",
												"description": "value when condition is false (empty = no else branch)",
											},
										},
										"description": "optional business rule for computed/validation logic",
									},
								},
								"required": []string{"name", "type"},
							},
						},
					},
					"required": []string{"name", "fields"},
				},
			},
			"endpoints": map[string]interface{}{
				"type": "array",
				"minItems": 1,
				"items": map[string]interface{}{
					"type": "object",
					"properties": map[string]interface{}{
						"method": map[string]interface{}{"type": "string"},
						"path": map[string]interface{}{"type": "string"},
						"input": map[string]interface{}{"type": "string"},
						"output": map[string]interface{}{"type": "string"},
					},
					"required": []string{"method", "path", "input", "output"},
				},
			},
			"constraints": map[string]interface{}{
				"type": "object",
				"properties": map[string]interface{}{
					"hard": map[string]interface{}{
						"type": "array",
						"items": map[string]interface{}{"type": "string"},
					},
					"soft": map[string]interface{}{
						"type": "array",
						"items": map[string]interface{}{"type": "string"},
					},
				},
				"required": []string{"hard", "soft"},
			},
			"preferences": map[string]interface{}{
				"type": "object",
				"properties": map[string]interface{}{
					"efficiency": map[string]interface{}{
						"type": "number",
						"minimum": 0,
						"maximum": 1,
					},
					"readability": map[string]interface{}{
						"type": "number",
						"minimum": 0,
						"maximum": 1,
					},
				},
				"required": []string{"efficiency", "readability"},
			},
		},
		"required": []string{"id", "intent", "domain", "verb", "entities", "endpoints", "constraints", "preferences"},
	}
}

// populateEndpointNames generates endpoint function names from method and path if not already set
func (g *GemmaParser) populateEndpointNames(req *Request) {
	for _, endpoint := range req.Endpoints {
		// If name is already set, skip
		if endpoint.Name != "" {
			continue
		}

		// Generate name from method and path using the same logic as request.go
		endpoint.Name = g.endpointNameFromMethodPath(endpoint.Method, endpoint.Path)
	}
}

// endpointNameFromMethodPath generates a Go function name from HTTP method and path
// GET /tasks -> ListTasks
// POST /tasks -> CreateTask
// GET /tasks/{id} -> GetTask
// PATCH /tasks/{id} -> UpdateTask
// DELETE /tasks/{id} -> DeleteTask
func (g *GemmaParser) endpointNameFromMethodPath(method, path string) string {
	// Extract resource name from path (e.g., /tasks -> task, /blog-posts -> blog_post)
	parts := strings.Split(strings.Trim(path, "/"), "/")
	if len(parts) == 0 {
		return "Handle" + method
	}

	resource := parts[0]
	// Remove {id} or similar path parameters
	if strings.HasPrefix(resource, "{") {
		// This is a parameter, use previous part or default
		if len(parts) > 1 {
			resource = parts[len(parts)-2]
		} else {
			resource = "Item"
		}
	}

	// Singularize and capitalize resource name
	resourceName := g.singularizeAndCapitalize(resource)

	// Generate function name based on method
	switch method {
	case "GET":
		if len(parts) > 1 {
			// GET /resources/{id} -> GetResource
			return "Get" + resourceName
		}
		// GET /resources -> ListResources
		return "List" + resourceName + "s"
	case "POST":
		return "Create" + resourceName
	case "PATCH":
		return "Update" + resourceName
	case "PUT":
		return "Replace" + resourceName
	case "DELETE":
		return "Delete" + resourceName
	}

	return "Handle" + method
}

// singularizeAndCapitalize converts a resource name to singular capitalized form
func (g *GemmaParser) singularizeAndCapitalize(name string) string {
	// Convert hyphens and underscores to spaces
	name = strings.ReplaceAll(name, "-", "_")
	name = strings.ReplaceAll(name, "_", " ")

	// Remove trailing 's' for plurals
	if strings.HasSuffix(strings.ToLower(name), "s") && len(name) > 1 {
		lastChar := name[len(name)-1]
		// Only remove if it looks like a plural (not possessive or already singular)
		if lastChar == 's' {
			name = name[:len(name)-1]
		}
	}

	// Capitalize each word
	parts := strings.Fields(name)
	for i, part := range parts {
		if len(part) > 0 {
			parts[i] = strings.ToUpper(part[:1]) + part[1:]
		}
	}

	return strings.Join(parts, "")
}

// normalizeEntityNames ensures entity names are properly capitalized for code generation
func (g *GemmaParser) normalizeEntityNames(req *Request) {
	for _, entity := range req.Entities {
		entity.Name = g.capitalize(entity.Name)
	}

	// Update endpoint references to match new entity names
	for _, endpoint := range req.Endpoints {
		if endpoint.Accepts != "" {
			endpoint.Accepts = g.capitalize(endpoint.Accepts)
		}
		if endpoint.Returns != "" && endpoint.Returns != "empty" && !strings.HasPrefix(endpoint.Returns, "[]") {
			endpoint.Returns = g.capitalize(endpoint.Returns)
		} else if strings.HasPrefix(endpoint.Returns, "[]") {
			// Handle array returns like "[]Task"
			entityName := endpoint.Returns[2:] // Remove "[]"
			endpoint.Returns = "[]" + g.capitalize(entityName)
		}
	}
}

// capitalize capitalizes the first letter of a string
func (g *GemmaParser) capitalize(s string) string {
	if len(s) == 0 {
		return s
	}
	return strings.ToUpper(s[:1]) + s[1:]
}

// stripMarkdownCodeBlocks removes markdown code block formatting (e.g., ```json ... ```)
func stripMarkdownCodeBlocks(response string) string {
	trimmed := strings.TrimSpace(response)

	// Remove markdown code block syntax: ```[language]\n...\n```
	// Using (?s) flag to make . match newlines (DOTALL mode)
	re := regexp.MustCompile("(?s)^```[a-z]*\n?(.*?)\n?```$")
	match := re.FindStringSubmatch(trimmed)
	if len(match) > 1 {
		return strings.TrimSpace(match[1])
	}
	return trimmed
}

// inferFieldType guesses a field's semantic type based on its name
// Used as a fallback when Gemma doesn't extract type information
func inferFieldType(name string) string {
	n := strings.ToLower(name)

	// UUID patterns
	if n == "id" || strings.HasSuffix(n, "_id") {
		return "uuid"
	}

	// Numeric patterns
	if n == "year" || n == "age" || n == "count" || n == "quantity" || n == "amount" || n == "price" {
		return "int"
	}

	// Boolean patterns - prefix and suffix checks
	if strings.HasPrefix(n, "is_") || strings.HasPrefix(n, "has_") || strings.HasPrefix(n, "can_") {
		return "bool"
	}
	if n == "active" || n == "enabled" || n == "disabled" || n == "verified" || n == "archived" || n == "legacy" || n == "deleted" {
		return "bool"
	}

	// Timestamp patterns
	if strings.HasSuffix(n, "_at") || n == "date" || n == "created" || n == "updated" || n == "modified" || n == "timestamp" {
		return "timestamp"
	}

	// Default to string for all other types
	return "string"
}

// kindFromExpression infers the LogicRule kind from the expression content
func kindFromExpression(expr string) string {
	exprLower := strings.ToLower(expr)

	// Validation if it mentions null/empty/nil/error checks
	if strings.Contains(exprLower, "null") || strings.Contains(exprLower, "empty") ||
		strings.Contains(exprLower, "nil") || strings.Contains(exprLower, "error") {
		return "validation"
	}

	// Default kind
	return "computed"
}

// buildPrompt constructs the prompt for Gemma
func (g *GemmaParser) buildPrompt(userInput string) string {
	return fmt.Sprintf("You are a code generation intent parser. Extract structured intent from user input.\n\nUser intent: \"%s\"\n\nRespond ONLY with valid JSON (no explanation) matching this schema:\n{\n  \"id\": \"req_1678945678\",\n  \"intent\": \"what they want to build\",\n  \"domain\": \"problem domain\",\n  \"language\": \"go\",\n  \"verb\": \"CRUD\",\n  \"entities\": [\n    {\n      \"name\": \"Product\",\n      \"fields\": [\n        {\"name\": \"id\", \"type\": \"uuid\", \"required\": true},\n        {\"name\": \"title\", \"type\": \"string\", \"required\": true},\n        {\"name\": \"price\", \"type\": \"float\", \"required\": true},\n        {\"name\": \"inStock\", \"type\": \"bool\", \"required\": true}\n      ]\n    },\n    {\n      \"name\": \"Order\",\n      \"fields\": [\n        {\"name\": \"id\", \"type\": \"uuid\", \"required\": true},\n        {\"name\": \"customerId\", \"type\": \"uuid\", \"required\": true},\n        {\"name\": \"totalPrice\", \"type\": \"float\", \"required\": true},\n        {\"name\": \"status\", \"type\": \"string\", \"required\": true},\n        {\"name\": \"createdAt\", \"type\": \"date\", \"required\": true}\n      ]\n    }\n  ],\n  \"endpoints\": [\n    {\"method\": \"GET\", \"path\": \"/products\", \"input\": \"\", \"output\": \"[]Product\"},\n    {\"method\": \"POST\", \"path\": \"/orders\", \"input\": \"Order\", \"output\": \"Order\"}\n  ],\n  \"constraints\": {\"hard\": [], \"soft\": []},\n  \"preferences\": {\"efficiency\": 0.7, \"readability\": 0.8}\n}\n\nARCHITECTURAL VERB (choose one that best describes the architectural pattern):\n- CRUD: Create/Read/Update/Delete operations on entities (e.g., \"task management API\", \"customer database\")\n- QUERY: Read-heavy with filtering/search/aggregation (e.g., \"analytics dashboard\", \"search interface\")\n- EVENT_DRIVEN: Asynchronous event processing, pub/sub patterns (e.g., \"order notification system\", \"event broadcaster\")\n- WORKER: Background jobs, queues, retry logic (e.g., \"email scheduler\", \"batch processor\")\n- REAL_TIME: WebSockets, live updates, subscriptions (e.g., \"live chat\", \"real-time collaboration\")\n- STREAMING: High-throughput data pipelines (e.g., \"log aggregator\", \"data stream processor\")\n- GRAPH: Complex relationships, nested queries (e.g., \"social network\", \"knowledge graph\")\n- MICROSERVICE: Service-to-service communication, API gateways (e.g., \"microservices coordinator\")\n\nCRITICAL REQUIREMENTS FOR ENTITIES:\n0. The \"domain\" field is CONTEXT/BACKGROUND, NOT an entity itself. INFER entities FROM the domain.\n   - Input: \"guitar shop api\" → domain=\"guitar shop\" → entities=[Guitar, Customer, Order] (NOT GuitarShop)\n   - Input: \"social media platform\" → domain=\"social media\" → entities=[User, Post, Comment] (NOT SocialMedia)\n   - Input: \"ecommerce site\" → domain=\"ecommerce\" → entities=[Product, Customer, Order] (NOT Ecommerce)\n1. Create ONE entity per distinct domain concept (minimum 2 entities for any real domain)\n2. Each entity MUST have at least 3 meaningful fields with real domain-specific names\n3. NEVER list entity names as string fields on another entity\n   - WRONG: type DomainModel struct { Customer string; Order string }\n   - RIGHT: type Customer struct { Name string; Email string; ... } type Order struct { CustomerId uuid; Total float; ... }\n4. Use realistic field names (brand, price, customerId, serialNumber) — NOT placeholder names like \"fieldName\"\n5. Include varied field types (string, uuid, int, float, bool, date, timestamp) for richness\n\nFor endpoint output, use:\n- Single entity: \"Product\"\n- Array of entities: \"[]Order\"\n- Empty response: \"empty\"\n\nFOR CONSTRAINTS, use these patterns:\n- Hard: PostgreSQL, MongoDB, stateless, no_external_auth\n- Soft: sub_second_response, minimal_dependencies\n\nIMPORTANT:\n- DO NOT wrap the JSON in markdown code blocks\n- DO NOT include any text before or after the JSON\n- Return ONLY the raw JSON object, nothing else.", userInput)
}

// buildReprompt constructs a stricter prompt when initial parse failed
func (g *GemmaParser) buildReprompt(userInput string, lastErr error) string {
	return fmt.Sprintf("You are a code generation intent parser. The previous response had an issue: %v\n\nPlease try again. Extract structured intent from this user input: \"%s\"\n\nCRITICAL REQUIREMENTS:\n0. The \"domain\" is CONTEXT, NOT an entity. For \"guitar shop api\", the domain is \"guitar shop\" but entities are Guitar, Customer, Order (NOT GuitarShop).\n1. Output ONLY raw JSON - NO MARKDOWN, NO BACKTICKS, NO TEXT BEFORE OR AFTER\n2. DO NOT use pipe characters (|) or pipes in field values\n3. DO NOT use triple backticks or any backticks\n4. For single-choice fields, pick ONE value only (not multiple values)\n5. The JSON must be valid and parseable\n6. MUST include AT LEAST 2 entities in the \"entities\" array (one per domain concept)\n7. MUST include AT LEAST 3 fields per entity with real domain-specific field names\n8. NEVER list entity names as string fields on another entity (WRONG: {\"name\": \"DomainModel\", \"fields\": [{\"name\": \"Customer\", \"type\": \"string\"}]})\n9. MUST include at least one endpoint in the \"endpoints\" array (required field)\n10. MUST include \"language\" field: pick ONE of go, python, typescript, csharp\n11. MUST include \"verb\" field: pick ONE of CRUD, QUERY, EVENT_DRIVEN, WORKER, REAL_TIME, STREAMING, GRAPH, MICROSERVICE\n12. MUST use \"method\" as ONE of: GET, POST, PATCH, DELETE, PUT (not multiple)\n\nARCHITECTURAL VERBS:\n- CRUD: Create/Read/Update/Delete (entity operations, standard APIs)\n- QUERY: Read-heavy, filtering, search, aggregation\n- EVENT_DRIVEN: Async events, pub/sub, message queues\n- WORKER: Background jobs, batch processing, retry logic\n- REAL_TIME: WebSockets, live updates, subscriptions\n- STREAMING: High-throughput data pipelines\n- GRAPH: Complex relationships, nested queries\n- MICROSERVICE: Service-to-service, API coordination\n\nGOOD Example (what we want):\n{\n  \"id\": \"req_001\",\n  \"intent\": \"task management API\",\n  \"domain\": \"project management\",\n  \"language\": \"go\",\n  \"verb\": \"CRUD\",\n  \"entities\": [\n    {\"name\": \"Task\", \"fields\": [{\"name\": \"id\", \"type\": \"uuid\"}, {\"name\": \"title\", \"type\": \"string\"}, {\"name\": \"completed\", \"type\": \"bool\"}]},\n    {\"name\": \"Project\", \"fields\": [{\"name\": \"id\", \"type\": \"uuid\"}, {\"name\": \"name\", \"type\": \"string\"}, {\"name\": \"owner\", \"type\": \"string\"}]}\n  ],\n  \"endpoints\": [{\"method\": \"GET\", \"path\": \"/tasks\", \"input\": \"\", \"output\": \"[]Task\"}],\n  \"constraints\": {\"hard\": [], \"soft\": []},\n  \"preferences\": {\"efficiency\": 0.5, \"readability\": 0.5}\n}\n\nBAD Example (what NOT to do):\n{\n  \"entities\": [{\"name\": \"DomainModel\", \"fields\": [{\"name\": \"Product\", \"type\": \"string\"}, {\"name\": \"Order\", \"type\": \"string\"}]}]\n}\n\nValid field types: string, int, bool, float, uuid, date, timestamp (pick ONE per field)\nValid methods: GET, POST, PATCH, DELETE, PUT (pick ONE per endpoint)\nValid languages: go, python, typescript, csharp (pick ONE)\nValid verbs: CRUD, QUERY, EVENT_DRIVEN, WORKER, REAL_TIME, STREAMING, GRAPH, MICROSERVICE (pick ONE)\n\nStart the response with exactly one '{' and end with exactly one '}'.", lastErr, userInput)
}

// PromptOptimizer improves prompts over time (future feature)
type PromptOptimizer struct {
	history []PromptFeedback
}

// PromptFeedback tracks feedback on parsed intents
type PromptFeedback struct {
	UserInput     string
	ParsedRequest *Request
	Feedback      string // "good", "ambiguous", "wrong"
	Timestamp     time.Time
}

// NewPromptOptimizer creates a new optimizer
func NewPromptOptimizer() *PromptOptimizer {
	return &PromptOptimizer{
		history: make([]PromptFeedback, 0),
	}
}

// RecordFeedback logs feedback on a parse result
func (po *PromptOptimizer) RecordFeedback(input string, req *Request, feedback string) {
	po.history = append(po.history, PromptFeedback{
		UserInput:     input,
		ParsedRequest: req,
		Feedback:      feedback,
		Timestamp:     time.Now(),
	})
}

// OptimizePrompt suggests improvements to the base prompt
// TODO: Implement using collected feedback
// Strategy:
// 1. Analyze common parsing errors
// 2. Identify ambiguous phrases that confuse Gemma
// 3. Add clarifying examples to prompt
// 4. Track improvement metrics
func (po *PromptOptimizer) OptimizePrompt(basePrompt string) string {
	// Future: Analyze feedback and improve prompt
	// For now, return unchanged
	return basePrompt
}

// GetStats returns parsing statistics
func (po *PromptOptimizer) GetStats() map[string]interface{} {
	if len(po.history) == 0 {
		return map[string]interface{}{"total": 0}
	}

	good := 0
	ambiguous := 0
	wrong := 0

	for _, fb := range po.history {
		switch fb.Feedback {
		case "good":
			good++
		case "ambiguous":
			ambiguous++
		case "wrong":
			wrong++
		}
	}

	return map[string]interface{}{
		"total":      len(po.history),
		"good":       good,
		"ambiguous":  ambiguous,
		"wrong":      wrong,
		"success_rate": float64(good) / float64(len(po.history)),
	}
}

// hasCollapsedEntities detects when Gemma lists entity names as string fields on another entity
// Example (bad): type DomainModel { Customer string; Order string; InventoryItem string }
// This indicates Gemma collapsed multiple concepts into one entity
func (g *GemmaParser) hasCollapsedEntities(req *Request) bool {
	entityNames := make(map[string]bool)
	for _, e := range req.Entities {
		entityNames[strings.ToLower(e.Name)] = true
	}

	// Check if any field name matches an entity name
	for _, e := range req.Entities {
		for _, f := range e.Fields {
			fieldNameLower := strings.ToLower(f.Name)
			if entityNames[fieldNameLower] {
				debugLog("Detected collapsed entity: field '%s' matches entity name '%s'", f.Name, fieldNameLower)
				return true
			}
		}
	}

	return false
}

// hasTooFewFields detects entities that lack depth (fewer than 3 fields)
func (g *GemmaParser) hasTooFewFields(req *Request) bool {
	for _, e := range req.Entities {
		if len(e.Fields) < 3 {
			debugLog("Detected shallow entity: '%s' has only %d fields (need at least 3)", e.Name, len(e.Fields))
			return true
		}
	}
	return false
}

// hasDuplicateEndpoints checks if the request has multiple endpoints with the same method+path
func (g *GemmaParser) hasDuplicateEndpoints(req *Request) bool {
	seen := make(map[string]bool)
	for _, ep := range req.Endpoints {
		key := ep.Method + " " + ep.Path
		if seen[key] {
			debugLog("Detected duplicate endpoint: %s %s", ep.Method, ep.Path)
			return true
		}
		seen[key] = true
	}
	return false
}

// hasPipeSeparatedValues detects if Gemma included pipe characters in single-choice fields
func (g *GemmaParser) hasPipeSeparatedValues(raw *rawRequest) bool {
	// Check language
	if strings.Contains(raw.Language, "|") {
		return true
	}

	// Check field types in entities
	for _, entity := range raw.Entities {
		for _, field := range entity.Fields {
			if strings.Contains(field.Type, "|") {
				return true
			}
		}
	}

	// Check methods in endpoints
	for _, endpoint := range raw.Endpoints {
		if strings.Contains(endpoint.Method, "|") {
			return true
		}
	}

	return false
}

// sanitizeRawRequest cleans up Gemma responses that include pipe-separated values
// (e.g., "go|python|typescript" instead of just "go")
// For single-choice fields, extracts the first value before the pipe
func (g *GemmaParser) sanitizeRawRequest(raw *rawRequest) {
	// Clean language field
	if raw.Language != "" && strings.Contains(raw.Language, "|") {
		parts := strings.Split(raw.Language, "|")
		raw.Language = strings.TrimSpace(parts[0])
		debugLog("Sanitized language: extracted '%s' from pipe-separated value", raw.Language)
	}

	// Clean entities
	for _, entity := range raw.Entities {
		// Clean field types
		for _, field := range entity.Fields {
			if field.Type != "" && strings.Contains(field.Type, "|") {
				parts := strings.Split(field.Type, "|")
				field.Type = strings.TrimSpace(parts[0])
				debugLog("Sanitized %s.%s type: extracted '%s' from pipe-separated value", entity.Name, field.Name, field.Type)
			}
		}
	}

	// Clean endpoints
	for _, endpoint := range raw.Endpoints {
		if endpoint.Method != "" && strings.Contains(endpoint.Method, "|") {
			parts := strings.Split(endpoint.Method, "|")
			endpoint.Method = strings.TrimSpace(parts[0])
			debugLog("Sanitized method: extracted '%s' from pipe-separated value", endpoint.Method)
		}
	}
}

// convertRawToRequest converts the intermediate raw request structure to a Request
func (g *GemmaParser) convertRawToRequest(raw *rawRequest) *Request {
	// Convert string verb to RequestVerb
	verb := RequestVerb(raw.Verb)
	if verb == "" {
		verb = VerbCRUD // Default fallback
	}

	req := &Request{
		ID:        raw.ID,
		Intent:    raw.Intent,
		Domain:    raw.Domain,
		Language:  raw.Language,
		Verb:      verb,
		Entities:  make([]*Entity, 0),
		Endpoints: make([]*Endpoint, 0),
		Constraints: &Constraints{
			Hard: raw.Constraints.Hard,
			Soft: raw.Constraints.Soft,
		},
		Preferences: &Preferences{
			Efficiency:  raw.Preferences.Efficiency,
			Readability: raw.Preferences.Readability,
		},
	}

	// Convert entities
	for _, rawEnt := range raw.Entities {
		entity := &Entity{
			Name:   rawEnt.Name,
			Fields: make([]*Field, 0),
		}

		// Convert fields
		for _, rawFld := range rawEnt.Fields {
			field := &Field{
				Name:     rawFld.Name,
				Type:     rawFld.Type,
				Required: rawFld.Required,
				Rules:    make([]*LogicRule, 0),
			}

			// Convert rule if present
			if rawFld.Rule != nil && rawFld.Rule.Expression != "" && rawFld.Rule.TrueValue != "" {
				rule := &LogicRule{
					Kind:       kindFromExpression(rawFld.Rule.Expression),
					Field:      rawFld.Name,
					Expression: rawFld.Rule.Expression,
					TrueValue:  rawFld.Rule.TrueValue,
					FalseValue: rawFld.Rule.FalseValue,
				}
				field.Rules = append(field.Rules, rule)
			}

			entity.Fields = append(entity.Fields, field)
		}

		req.Entities = append(req.Entities, entity)
	}

	// Convert endpoints
	for _, rawEp := range raw.Endpoints {
		endpoint := &Endpoint{
			Method:  rawEp.Method,
			Path:    rawEp.Path,
			Accepts: rawEp.Input,
			Returns: rawEp.Output,
		}
		req.Endpoints = append(req.Endpoints, endpoint)
	}

	return req
}

// enrichFieldsWithTypeAndRules applies type inference and validates rules
func (g *GemmaParser) enrichFieldsWithTypeAndRules(req *Request) {
	for _, entity := range req.Entities {
		for _, field := range entity.Fields {
			// Apply type inference if type is empty
			if field.Type == "" {
				field.Type = inferFieldType(field.Name)
				debugLog("Inferred type for %s.%s: %s", entity.Name, field.Name, field.Type)
			}

			// Validate rules if present
			for _, rule := range field.Rules {
				if err := rule.Validate(); err != nil {
					debugLog("Warning: invalid rule for %s.%s: %v", entity.Name, field.Name, err)
				}
			}
		}
	}
}

// EnrichEntity asks Gemma to suggest additional fields for an entity in a given domain
func (g *GemmaParser) EnrichEntity(entity *Entity, domain string) ([]*Field, error) {
	enrichStart := time.Now()
	debugLog("EnrichEntity() starting for %s (domain: %s)", entity.Name, domain)

	if entity == nil || len(entity.Fields) == 0 {
		return nil, fmt.Errorf("entity must have at least one field to enrich")
	}

	// Collect existing field names
	existingNames := make([]string, len(entity.Fields))
	for i, f := range entity.Fields {
		existingNames[i] = f.Name
	}
	existingList := strings.Join(existingNames, ", ")

	prompt := fmt.Sprintf(`You are enriching the "%s" entity for a %s system.

Existing fields: %s

Suggest 3-5 additional meaningful fields for this entity. Return ONLY a JSON array with no explanation:
[{"name": "fieldName", "type": "string|int|float|bool|uuid|date|timestamp"}]`, entity.Name, domain, existingList)

	response, err := g.Generate(prompt)
	if err != nil {
		return nil, fmt.Errorf("enrichment request failed: %w", err)
	}

	// Parse JSON response
	var newFields []*rawField
	decoder := json.NewDecoder(strings.NewReader(response))
	if err := decoder.Decode(&newFields); err != nil {
		return nil, fmt.Errorf("failed to parse enrichment response: %w", err)
	}

	// Convert rawField to Field
	fields := make([]*Field, len(newFields))
	for i, rf := range newFields {
		fields[i] = &Field{
			Name:     rf.Name,
			Type:     rf.Type,
			Required: rf.Required,
		}
	}

	enrichDuration := time.Since(enrichStart)
	fmt.Fprintf(os.Stderr, "[GEMMA] EnrichEntity() completed in %.2fs (added %d fields)\n", enrichDuration.Seconds(), len(fields))
	debugLog("EnrichEntity() completed in %.2fs (added %d fields)", enrichDuration.Seconds(), len(fields))
	return fields, nil
}
