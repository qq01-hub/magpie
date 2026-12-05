package provider

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	"github.com/yetone/magpie/internal/catalog"
)

// LlamaCppPreset is llama-server's preset id.
const LlamaCppPreset = "llamacpp"

// llama-server serves System One decision models at /v1/systemone. Its
// /v1/models marks them in architecture.output_modalities, beside chat
// models served by the same process.
func (p Provider) llamaCppDecides() bool {
	return p.Preset == LlamaCppPreset && p.Decide != "" && !p.DecideOnly()
}

func llamaCppDecisions(base string) string {
	return strings.TrimRight(base, "/") + "/models"
}

func listedLlamaCppDecide(b []byte) ([]catalog.Model, error) {
	var out struct {
		Data *[]struct {
			ID           string `json:"id"`
			Architecture struct {
				InputModalities  []string `json:"input_modalities"`
				OutputModalities []string `json:"output_modalities"`
			} `json:"architecture"`
			Meta struct {
				Context int `json:"n_ctx"`
			} `json:"meta"`
		} `json:"data"`
	}
	if err := json.Unmarshal(b, &out); err != nil || out.Data == nil {
		return nil, fmt.Errorf("not llama-server's model list")
	}
	models := make([]catalog.Model, 0, len(*out.Data))
	for _, row := range *out.Data {
		if row.ID == "" || !slices.Contains(row.Architecture.OutputModalities, "decisions") {
			continue
		}
		var imageInput *bool
		images := false
		if len(row.Architecture.InputModalities) > 0 {
			images = slices.Contains(row.Architecture.InputModalities, "image")
			imageInput = &images
		}
		models = append(models, catalog.Model{
			ID:              row.ID,
			Name:            row.ID,
			Context:         row.Meta.Context,
			ImageInput:      imageInput,
			Images:          images,
			InputModalities: row.Architecture.InputModalities,
		})
	}
	return models, nil
}
