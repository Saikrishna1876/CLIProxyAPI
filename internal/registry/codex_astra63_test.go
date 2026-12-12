package registry

import (
	"bytes"
	"slices"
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

func TestAstraPersistentAfterCatalogRefresh(t *testing.T) {
	upstream := &ModelInfo{ID: codexAstra63ID, Thinking: &ThinkingSupport{Levels: []string{"low", "max"}}}
	models := WithCodexBuiltins([]*ModelInfo{upstream})
	models = WithCodexBuiltins(models)
	got := findStaticModel(models, codexAstra63ID)
	if got == nil || !slices.Equal(got.Thinking.Levels, []string{"low", "max", "disabled"}) {
		t.Fatalf("unexpected refreshed Astra 6.3 definition: %+v", got)
	}
	if !slices.Equal(upstream.Thinking.Levels, []string{"low", "max"}) {
		t.Fatal("mutated shared upstream definition")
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
	if !CodexClientModelUsesResponsesLite(codexAstra63ID) || !slices.Contains(CodexClientModelThinkingLevels(codexAstra63ID), "persistent") {
		t.Fatal("Astra 6.3 fallback is missing its client settings")
	}
	if changed, err := loadCodexClientModelsFromBytes(source, "test"); err != nil || changed || GetCodexClientModelsRevision() != revision {
		t.Fatalf("unchanged refresh: changed = %t, err = %v", changed, err)
	}

	previous["supported_reasoning_levels"] = []map[string]any{{"effort": "medium"}, {"effort": " persistent "}}
	if _, err := loadCodexClientModelsFromBytes(testCodexClientCatalog(t, previous), "test"); err != nil {
		t.Fatal(err)
	}
	if levels := CodexClientModelThinkingLevels(codexAstra63ID); !slices.Equal(levels, []string{"medium", "persistent"}) {
		t.Fatalf("duplicate persistent effort: %v", levels)
	}

	upstream := testCodexClientCatalog(t, previous, testCodexClientModel(codexAstra63ID, 1))
	if _, err := loadCodexClientModelsFromBytes(upstream, "test"); err != nil {
		t.Fatal(err)
	}
	if got := GetCodexClientModelsJSON(); !bytes.Equal(got, upstream) {
		t.Fatal("fork fallback modified the upstream Astra 6.3 catalog")
	}
}
