package gateway

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/yetone/magpie/internal/provider"
)

// nativeAt translates OpenAI embeddings into Vertex AI's embedContent request
// for Gemini embedding models
func (j *jsonRetrieval) nativeAt(p provider.Provider, model string) (*vendorAsk, string) {
	if !p.IsVertex() || !strings.HasPrefix(strings.ToLower(model), "gemini-embedding-") {
		return nil, ""
	}
	var input string
	if err := json.Unmarshal(j.req["input"], &input); err != nil || strings.TrimSpace(input) == "" {
		return nil, "Vertex embeddings require a non-empty string input"
	}
	parts := []map[string]string{{"text": input}}
	body := map[string]any{"content": map[string]any{"parts": parts}}
	if raw := j.req["dimensions"]; len(raw) > 0 {
		var dimensions int
		if err := json.Unmarshal(raw, &dimensions); err != nil || dimensions <= 0 {
			return nil, "Vertex embeddings dimensions must be a positive integer"
		}
		body["outputDimensionality"] = dimensions
	}
	out, err := json.Marshal(body)
	if err != nil {
		return nil, err.Error()
	}
	return &vendorAsk{
		url:   strings.TrimRight(p.Base(provider.Gemini), "/") + "/publishers/google/models/" + provider.GeminiModelPath(model) + ":embedContent",
		body:  out,
		proto: provider.Gemini,
		answer: func(_ context.Context, b []byte) ([]byte, string, int, int, error) {
			var res struct {
				Embedding struct {
					Values []float64 `json:"values"`
				} `json:"embedding"`
				Usage struct {
					Prompt int `json:"promptTokenCount"`
				} `json:"usageMetadata"`
			}
			if err := json.Unmarshal(b, &res); err != nil {
				return nil, "", 0, 0, fmt.Errorf("the answer isn't Vertex's embedContent: %v", err)
			}
			if len(res.Embedding.Values) == 0 {
				return nil, "", 0, 0, fmt.Errorf("Vertex's embedContent answer has no embedding")
			}
			answer, err := json.Marshal(map[string]any{
				"object": "list",
				"data":   []map[string]any{{"object": "embedding", "index": 0, "embedding": res.Embedding.Values}},
				"model":  model,
				"usage":  map[string]int{"prompt_tokens": res.Usage.Prompt, "total_tokens": res.Usage.Prompt},
			})
			return answer, "application/json", res.Usage.Prompt, 0, err
		},
	}, ""
}
