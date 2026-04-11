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
// Sends a raw prompt to Gemma and returns the response text
func (g *GemmaParser) Generate(prompt string) (string, error) {
	return g.callOllama(prompt)
}

// Parse sends user input to Gemma and returns a Request
// Automatically retries with a reprompted prompt if JSON parsing or validation fails
func (g *GemmaParser) Parse(userInput string) (*Request, error) {
	const maxRetries = 5
	var lastErr error

	for attempt := 0; attempt <= maxRetries; attempt++ {
		debugLog("Parse attempt %d/%d", attempt+1, maxRetries+1)

		prompt := g.buildPrompt(userInput)
		if attempt > 0 {
			prompt = g.buildReprompt(userInput, lastErr)
			debugLog("Retrying with reprompt (attempt %d)", attempt+1)
		}
		debugLog("Built prompt (length=%d)", len(prompt))

		resp, err := g.callOllama(prompt)
		if err != nil {
			lastErr = err
			debugLog("Ollama call failed: %v", err)
			continue
		}
		debugLog("Cleaned response: %s", resp)

		// Parse JSON response
		req := &Request{}
		if err := json.Unmarshal([]byte(resp), req); err != nil {
			lastErr = fmt.Errorf("failed to parse as JSON: %v", err)
			debugLog("JSON parsing failed: %v - will retry", lastErr)
			continue
		}
		debugLog("Parsed request ID: %s, Intent: %s", req.ID, req.Intent)

		// Validate request
		if err := req.Validate(); err != nil {
			lastErr = fmt.Errorf("validation failed: %v", err)
			debugLog("Validation failed: %v - will retry", lastErr)
			continue
		}

		// Normalize entity names for code generation (singularize and capitalize)
		g.normalizeEntityNames(req)

		debugLog("Successfully validated request")
		return req, nil
	}

	return nil, fmt.Errorf("Gemma parsing failed after %d attempts: %w", maxRetries+1, lastErr)
}

// callOllama makes a request to the Ollama API
func (g *GemmaParser) callOllama(prompt string) (string, error) {
	ollamaReq := OllamaRequest{
		Model:  g.config.Model,
		Prompt: prompt,
		Stream: false,
		Format: getRequestSchema(), // Constrain output to valid JSON schema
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
			"domain": map[string]interface{}{
				"type": "string",
				"description": "problem domain",
			},
			"entities": map[string]interface{}{
				"type": "array",
				"minItems": 1,
				"items": map[string]interface{}{
					"type": "object",
					"properties": map[string]interface{}{
						"name": map[string]interface{}{"type": "string"},
						"fields": map[string]interface{}{
							"type": "array",
							"items": map[string]interface{}{"type": "object"},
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
		"required": []string{"id", "intent", "domain", "entities", "endpoints", "constraints", "preferences"},
	}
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

// buildPrompt constructs the prompt for Gemma
func (g *GemmaParser) buildPrompt(userInput string) string {
	return fmt.Sprintf("You are a code generation intent parser. Extract structured intent from user input.\n\nUser intent: \"%s\"\n\nRespond ONLY with valid JSON (no explanation) matching this schema:\n{\n  \"id\": \"req_1678945678\",\n  \"intent\": \"what they want to build\",\n  \"domain\": \"problem domain\",\n  \"language\": \"go|python|typescript|csharp\",\n  \"entities\": [],\n  \"endpoints\": [],\n  \"constraints\": {\n    \"hard\": [\"must_have_requirements\"],\n    \"soft\": [\"nice_to_have\"]\n  },\n  \"preferences\": {\n    \"efficiency\": 0.7,\n    \"readability\": 0.8\n  }\n}\n\nLanguage options: go, python, typescript, csharp (default: go if not mentioned)\n\nFor constraints, use these patterns:\n- Hard: PostgreSQL, MongoDB, stateless, no_external_auth\n- Soft: sub_second_response, minimal_dependencies\n\nFor preferences:\n- efficiency: 0.0-1.0 (0=irrelevant, 1=critical)\n- readability: 0.0-1.0 (0=irrelevant, 1=critical)\n\nIMPORTANT:\n- DO NOT wrap the JSON in markdown code blocks\n- DO NOT include any text before or after the JSON\n- DO NOT use backticks or triple backticks\n- Return ONLY the raw JSON object, nothing else.", userInput)
}

// buildReprompt constructs a stricter prompt when initial parse failed
func (g *GemmaParser) buildReprompt(userInput string, lastErr error) string {
	return fmt.Sprintf("You are a code generation intent parser. The previous response had an issue: %v\n\nPlease try again. Extract structured intent from this user input: \"%s\"\n\nCRITICAL REQUIREMENTS:\n1. Output ONLY raw JSON - NO MARKDOWN, NO BACKTICKS, NO TEXT BEFORE OR AFTER\n2. DO NOT use triple backticks or any backticks\n3. The JSON must be valid and parseable\n4. MUST include at least one entity in the \"entities\" array (required field)\n5. MUST include at least one endpoint in the \"endpoints\" array (required field)\n6. MUST include \"language\" field: go, python, typescript, or csharp\n\nSchema to match exactly:\n{\n  \"id\": \"req_1678945678\",\n  \"intent\": \"what they want to build\",\n  \"domain\": \"problem domain\",\n  \"language\": \"go\",\n  \"entities\": [{\"name\": \"EntityName\", \"fields\": []}],\n  \"endpoints\": [{\"method\": \"GET\", \"path\": \"/path\", \"input\": \"\", \"output\": \"EntityName\"}],\n  \"constraints\": {\n    \"hard\": [],\n    \"soft\": []\n  },\n  \"preferences\": {\n    \"efficiency\": 0.7,\n    \"readability\": 0.8\n  }\n}\n\nStart the response with exactly one '{' and end with exactly one '}'.", lastErr, userInput)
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
