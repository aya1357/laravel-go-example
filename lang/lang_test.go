package lang

import (
	"encoding/json"
	"maps"
	"slices"
	"testing"
)

func TestEveryLanguageHasTheSameMessages(t *testing.T) {
	ja, en := messageIDs(t, "active.ja.json"), messageIDs(t, "active.en.json")

	if !slices.Equal(ja, en) {
		t.Errorf("message IDs differ:\nja: %v\nen: %v", ja, en)
	}
}

func messageIDs(t *testing.T, name string) []string {
	t.Helper()

	data, err := files.ReadFile(name)
	if err != nil {
		t.Fatal(err)
	}

	var messages map[string]string
	if err := json.Unmarshal(data, &messages); err != nil {
		t.Fatal(err)
	}

	return slices.Sorted(maps.Keys(messages))
}
