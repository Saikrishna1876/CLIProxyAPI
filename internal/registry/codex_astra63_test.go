package registry

import (
	"bytes"
	"testing"
)

func TestCodexTeamAstra63Fallback(t *testing.T) {
	previous := &ModelInfo{ID: codexAstra62ID, ContextLength: 272000}
	models := withCodexTeamAstra63([]*ModelInfo{previous})
	model := findStaticModel(models, codexAstra63ID)
	if model == nil || model.ContextLength != previous.ContextLength || previous.ID != codexAstra62ID {
		t.Fatalf("Astra 6.3 = %+v, Astra 6.2 = %+v", model, previous)
	}

	upstream := &ModelInfo{ID: codexAstra63ID, DisplayName: "Upstream Astra 6.3"}
	models = withCodexTeamAstra63([]*ModelInfo{previous, upstream})
	if len(models) != 2 || findStaticModel(models, codexAstra63ID) != upstream {
		t.Fatalf("fallback replaced or duplicated the upstream Astra 6.3: %+v", models)
	}
}

func TestCodexAstra63ClientTemplateSurvivesRefresh(t *testing.T) {
	original := GetCodexClientModelsJSON()
	t.Cleanup(func() {
		if _, err := loadCodexClientModelsFromBytes(original, "test cleanup"); err != nil {
			t.Fatal(err)
		}
	})
	previous := testCodexClientModel(" GPT-6.2-ASTRA ", 3)
	previous["use_responses_lite"] = true
	source := testCodexClientCatalog(t, previous)
	if _, err := loadCodexClientModelsFromBytes(source, "test"); err != nil {
		t.Fatal(err)
	}
	data, revision := GetCodexClientModelsSnapshot()
	if err := ValidateCodexClientModelsJSON(data); err != nil {
		t.Fatal(err)
	}
	if !CodexClientModelUsesResponsesLite(codexAstra63ID) || len(CodexClientModelThinkingLevels(codexAstra63ID)) == 0 {
		t.Fatal("Astra 6.3 fallback is missing its client settings")
	}
	if changed, err := loadCodexClientModelsFromBytes(source, "test"); err != nil || changed || GetCodexClientModelsRevision() != revision {
		t.Fatalf("unchanged refresh: changed = %t, err = %v", changed, err)
	}

	upstream := testCodexClientCatalog(t, previous, testCodexClientModel(codexAstra63ID, 1))
	if _, err := loadCodexClientModelsFromBytes(upstream, "test"); err != nil {
		t.Fatal(err)
	}
	if got := GetCodexClientModelsJSON(); !bytes.Equal(got, upstream) {
		t.Fatal("fork fallback modified the upstream Astra 6.3 catalog")
	}
}
