package engine

import (
	"encoding/json"
	"testing"
)

// TestStripMarkdownCodeBlocks tests various markdown formatting variations
func TestStripMarkdownCodeBlocks(t *testing.T) {
	testCases := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:     "basic json markdown",
			input:    "```json\n{\"id\": \"test\"}\n```",
			expected: "{\"id\": \"test\"}",
		},
		{
			name: "json with multiple lines",
			input: "```json\n{\n  \"id\": \"test\",\n  \"intent\": \"API\"\n}\n```",
			expected: "{\n  \"id\": \"test\",\n  \"intent\": \"API\"\n}",
		},
		{
			name:     "markdown without language specified",
			input:    "```\n{\"id\": \"test\"}\n```",
			expected: "{\"id\": \"test\"}",
		},
		{
			name:     "with leading/trailing whitespace",
			input:    "\n```json\n{\"id\": \"test\"}\n```\n",
			expected: "{\"id\": \"test\"}",
		},
		{
			name:     "no markdown formatting",
			input:    "{\"id\": \"test\"}",
			expected: "{\"id\": \"test\"}",
		},
		{
			name: "complex nested json",
			input: "```json\n{\n  \"id\": \"req_1234\",\n  \"intent\": \"REST API\",\n  \"constraints\": {\n    \"hard\": [\"PostgreSQL\"],\n    \"soft\": [\"sub_second_response\"]\n  },\n  \"preferences\": {\n    \"efficiency\": 0.7,\n    \"readability\": 0.8\n  }\n}\n```",
			expected: "{\n  \"id\": \"req_1234\",\n  \"intent\": \"REST API\",\n  \"constraints\": {\n    \"hard\": [\"PostgreSQL\"],\n    \"soft\": [\"sub_second_response\"]\n  },\n  \"preferences\": {\n    \"efficiency\": 0.7,\n    \"readability\": 0.8\n  }\n}",
		},
		{
			name:     "backticks only",
			input:    "```",
			expected: "```",
		},
		{
			name:     "already stripped json",
			input:    "{\"id\": \"test\", \"name\": \"example\"}",
			expected: "{\"id\": \"test\", \"name\": \"example\"}",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			result := stripMarkdownCodeBlocks(tc.input)
			if result != tc.expected {
				t.Errorf("stripMarkdownCodeBlocks(%q) = %q, want %q", tc.input, result, tc.expected)
			}
		})
	}
}

// TestStripMarkdownCodeBlocksWithActualGemmaResponse tests with real-world Gemma output
func TestStripMarkdownCodeBlocksWithActualGemmaResponse(t *testing.T) {
	// This mimics the actual response format from Gemma
	gemmaResponse := "```json\n{\n  \"id\": \"req_1678945678\",\n  \"intent\": \"REST API\",\n  \"domain\": \"Software Development\",\n  \"entities\": [],\n  \"endpoints\": [],\n  \"constraints\": {\n    \"hard\": [\n      \"PostgreSQL\",\n      \"stateless\",\n      \"no_external_auth\"\n    ],\n    \"soft\": [\n      \"sub_second_response\",\n      \"minimal_dependencies\"\n    ]\n  },\n  \"preferences\": {\n    \"efficiency\": 0.7,\n    \"readability\": 0.8\n  }\n}\n```"

	result := stripMarkdownCodeBlocks(gemmaResponse)

	// Should not contain backticks
	for _, c := range result {
		if c == '`' {
			t.Errorf("Result still contains backticks: %s", result)
			break
		}
	}

	// Should be valid JSON
	var req Request
	if err := json.Unmarshal([]byte(result), &req); err != nil {
		t.Errorf("Result is not valid JSON: %v", err)
	}

	// Check parsed values
	if req.ID != "req_1678945678" {
		t.Errorf("ID = %q, want %q", req.ID, "req_1678945678")
	}
	if req.Intent != "REST API" {
		t.Errorf("Intent = %q, want %q", req.Intent, "REST API")
	}
}
