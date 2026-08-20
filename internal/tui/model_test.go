package tui

import (
	"testing"

	"github.com/BA2F/OneClickConfiguration/internal/domain"
)

func TestToggleSelectsOnlyOneModuleInASelectionGroup(t *testing.T) {
	full := domain.Module{ID: "full", SelectionGroup: "rime"}
	flypy := domain.Module{ID: "flypy", SelectionGroup: "rime"}
	model := Model{modules: []domain.Module{full, flypy}, selected: map[string]bool{"full": true}}
	model.toggle(flypy)
	if model.selected["full"] || !model.selected["flypy"] {
		t.Fatalf("selection group was not switched: %#v", model.selected)
	}
}
