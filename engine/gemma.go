package engine

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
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
	Model  string `json:"model"`
	Prompt string `json:"prompt"`
	Stream bool   `json:"stream"`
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

// Parse sends user input to Gemma and returns a Request
func (g *GemmaParser) Parse(userInput string) (*Request, error) {
	prompt := g.buildPrompt(userInput)

	resp, err := g.callOllama(prompt)
	if err != nil {
		return nil, err
	}

	// Parse JSON response
	req := &Request{}
	if err := json.Unmarshal([]byte(resp), req); err != nil {
		return nil, fmt.Errorf("failed to parse Gemma response as JSON: %w", err)
	}

	// Validate request
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("Gemma produced invalid request: %w", err)
	}

	return req, nil
}

// callOllama makes a request to the Ollama API
func (g *GemmaParser) callOllama(prompt string) (string, error) {
	ollamaReq := OllamaRequest{
		Model:  g.config.Model,
		Prompt: prompt,
		Stream: false,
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

	return ollamaResp.Response, nil
}

// buildPrompt constructs the prompt for Gemma
func (g *GemmaParser) buildPrompt(userInput string) string {
	return fmt.Sprintf(`You are a code generation intent parser. Extract structured intent from user input.

User intent: "%s"

Respond ONLY with valid JSON (no explanation) matching this schema:
{
  "id": "req_<timestamp>",
  "intent": "what they want to build",
  "domain": "problem domain",
  "entities": [],
  "endpoints": [],
  "constraints": {
    "hard": ["must_have_requirements"],
    "soft": ["nice_to_have"]
  },
  "preferences": {
    "efficiency": 0.7,
    "readability": 0.8
  }
}

For constraints, use these patterns:
- Hard: PostgreSQL, MongoDB, stateless, no_external_auth
- Soft: sub_second_response, minimal_dependencies

For preferences:
- efficiency: 0.0-1.0 (0=irrelevant, 1=critical)
- readability: 0.0-1.0 (0=irrelevant, 1=critical)

Return ONLY the JSON object, nothing else.`, userInput)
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
