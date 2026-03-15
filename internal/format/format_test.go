package format

import (
	"encoding/json"
	"testing"
)

func TestFormatOutputWithMetrics(t *testing.T) {
	tests := []struct {
		name             string
		content          string
		format           string
		cost             float64
		promptTokens     int64
		completionTokens int64
		wantPlain        bool   // if true, expect raw content back
		wantContent      string // expected response field in JSON (or plain text)
		wantCost         float64
		wantPrompt       int64
		wantCompletion   int64
	}{
		{
			name:             "json with non-zero metrics",
			content:          "Hello, world!",
			format:           "json",
			cost:             0.04329,
			promptTokens:     13985,
			completionTokens: 89,
			wantContent:      "Hello, world!",
			wantCost:         0.04329,
			wantPrompt:       13985,
			wantCompletion:   89,
		},
		{
			name:             "json with zero metrics omits cost and token fields",
			content:          "No metrics here",
			format:           "json",
			cost:             0,
			promptTokens:     0,
			completionTokens: 0,
			wantContent:      "No metrics here",
			wantCost:         0,
			wantPrompt:       0,
			wantCompletion:   0,
		},
		{
			name:             "json with partial metrics",
			content:          "Partial",
			format:           "json",
			cost:             0.001,
			promptTokens:     500,
			completionTokens: 0,
			wantContent:      "Partial",
			wantCost:         0.001,
			wantPrompt:       500,
			wantCompletion:   0,
		},
		{
			name:             "text format returns plain content regardless of metrics",
			content:          "Just text",
			format:           "text",
			cost:             0.04329,
			promptTokens:     13985,
			completionTokens: 89,
			wantPlain:        true,
			wantContent:      "Just text",
		},
		{
			name:             "invalid format falls back to text",
			content:          "Fallback",
			format:           "xml",
			cost:             1.0,
			promptTokens:     100,
			completionTokens: 50,
			wantPlain:        true,
			wantContent:      "Fallback",
		},
		{
			name:             "json with special characters in content",
			content:          "line1\nline2\ttab \"quoted\"",
			format:           "json",
			cost:             0.01,
			promptTokens:     10,
			completionTokens: 5,
			wantContent:      "line1\nline2\ttab \"quoted\"",
			wantCost:         0.01,
			wantPrompt:       10,
			wantCompletion:   5,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := FormatOutputWithMetrics(tt.content, tt.format, tt.cost, tt.promptTokens, tt.completionTokens)

			if tt.wantPlain {
				if result != tt.wantContent {
					t.Errorf("expected plain content %q, got %q", tt.wantContent, result)
				}
				return
			}

			// Verify the output is valid JSON
			var parsed JSONResponse
			if err := json.Unmarshal([]byte(result), &parsed); err != nil {
				t.Fatalf("output is not valid JSON: %v\nraw output: %s", err, result)
			}

			if parsed.Response != tt.wantContent {
				t.Errorf("response = %q, want %q", parsed.Response, tt.wantContent)
			}
			if parsed.Cost != tt.wantCost {
				t.Errorf("cost = %v, want %v", parsed.Cost, tt.wantCost)
			}
			if parsed.PromptTokens != tt.wantPrompt {
				t.Errorf("prompt_tokens = %d, want %d", parsed.PromptTokens, tt.wantPrompt)
			}
			if parsed.CompletionTokens != tt.wantCompletion {
				t.Errorf("completion_tokens = %d, want %d", parsed.CompletionTokens, tt.wantCompletion)
			}
		})
	}
}

func TestFormatOutputWithMetrics_OmitemptyBehavior(t *testing.T) {
	// When all metrics are zero, the JSON should NOT contain cost, prompt_tokens, or completion_tokens keys.
	result := FormatOutputWithMetrics("test", "json", 0, 0, 0)

	var raw map[string]interface{}
	if err := json.Unmarshal([]byte(result), &raw); err != nil {
		t.Fatalf("output is not valid JSON: %v", err)
	}

	if _, ok := raw["cost"]; ok {
		t.Error("expected cost field to be omitted when zero")
	}
	if _, ok := raw["prompt_tokens"]; ok {
		t.Error("expected prompt_tokens field to be omitted when zero")
	}
	if _, ok := raw["completion_tokens"]; ok {
		t.Error("expected completion_tokens field to be omitted when zero")
	}

	// When metrics are non-zero, the JSON SHOULD contain those keys.
	result = FormatOutputWithMetrics("test", "json", 0.04329, 13985, 89)

	raw = map[string]interface{}{}
	if err := json.Unmarshal([]byte(result), &raw); err != nil {
		t.Fatalf("output is not valid JSON: %v", err)
	}

	for _, key := range []string{"cost", "prompt_tokens", "completion_tokens"} {
		if _, ok := raw[key]; !ok {
			t.Errorf("expected %s field to be present when non-zero", key)
		}
	}
}

func TestFormatOutputWithMetrics_RealWorldValues(t *testing.T) {
	result := FormatOutputWithMetrics(
		"Here is your answer based on the codebase analysis.",
		"json",
		0.04329,
		13985,
		89,
	)

	var parsed JSONResponse
	if err := json.Unmarshal([]byte(result), &parsed); err != nil {
		t.Fatalf("output is not valid JSON: %v\nraw: %s", err, result)
	}

	if parsed.Response != "Here is your answer based on the codebase analysis." {
		t.Errorf("unexpected response: %s", parsed.Response)
	}
	if parsed.Cost != 0.04329 {
		t.Errorf("cost = %v, want 0.04329", parsed.Cost)
	}
	if parsed.PromptTokens != 13985 {
		t.Errorf("prompt_tokens = %d, want 13985", parsed.PromptTokens)
	}
	if parsed.CompletionTokens != 89 {
		t.Errorf("completion_tokens = %d, want 89", parsed.CompletionTokens)
	}
}
