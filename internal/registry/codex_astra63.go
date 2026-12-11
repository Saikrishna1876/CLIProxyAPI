package registry

import (
	"fmt"
	"strings"

	"github.com/MoeForge/moego/ojson"
)

const (
	codexAstra62ID          = "gpt-6.2-astra"
	codexAstra63ID          = "gpt-6.3-astra"
	codexAstra63DisplayName = "GPT-6.3 Astra"
)

// withCodexTeamAstra63 supplements the Team catalog until upstream publishes the model.
func withCodexTeamAstra63(models []*ModelInfo) []*ModelInfo {
	if findStaticModel(models, codexAstra63ID) != nil {
		return models
	}
	previous := findStaticModel(models, codexAstra62ID)
	if previous == nil {
		return models
	}

	model := cloneModelInfo(previous)
	model.ID = codexAstra63ID
	model.DisplayName = codexAstra63DisplayName
	model.Version = "gpt-6.3"
	model.Created = 1797019934 // First observed in the Codex model catalog.
	model.Description = "Our most capable model for complex coding and professional work."
	return append(models, model)
}

// appendCodexAstra63ClientTemplate copies the compatible Astra client settings.
// Callers verify that the old template exists and the new one is missing.
func appendCodexAstra63ClientTemplate(data []byte) ([]byte, error) {
	catalog := ojson.NewDoc(data)
	for _, entry := range catalog.Get("models").Array() {
		slug := strings.ToLower(strings.TrimSpace(entry.Get("slug").String()))
		if slug != codexAstra62ID {
			continue
		}
		model := ojson.NewDocString(entry.Raw)
		if err := model.Set("slug", codexAstra63ID); err != nil {
			return nil, err
		}
		if err := model.Set("display_name", codexAstra63DisplayName); err != nil {
			return nil, err
		}
		if err := model.Set("priority", 2); err != nil {
			return nil, err
		}
		if err := catalog.SetRaw("models.-1", model.String()); err != nil {
			return nil, err
		}
		return catalog.Bytes(), nil
	}
	return nil, fmt.Errorf("Codex client template for %q is missing", codexAstra62ID)
}
