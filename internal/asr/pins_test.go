package asr

import (
	"slices"
	"testing"

	"omni/internal/config"
)

func TestTheSettingsOfferExactlyTheseModelsInThisOrder(t *testing.T) {
	var ids []string
	for _, c := range Models {
		ids = append(ids, c.ID)
		if Licenses[c.ID] == "" {
			t.Errorf("%s has no licence link", c.ID)
		}
	}
	if !slices.Equal(ids, config.DictationModels) {
		t.Errorf("asr models %v, config offers %v", ids, config.DictationModels)
	}
}
