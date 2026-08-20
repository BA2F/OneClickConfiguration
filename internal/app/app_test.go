package app

import (
	"testing"

	"github.com/BA2F/OneClickConfiguration/internal/domain"
)

func TestAllSelectionChoosesOnlyDefaultMemberOfASelectionGroup(t *testing.T) {
	system := domain.System{OS: "darwin", Distro: "macos"}
	modules := []domain.Module{
		{ID: "base", Platforms: []string{"macos"}},
		{ID: "full", Platforms: []string{"macos"}, SelectionGroup: "rime", DefaultSelected: true},
		{ID: "flypy", Platforms: []string{"macos"}, SelectionGroup: "rime"},
	}
	selected, err := parseSelection("all", system, modules)
	if err != nil {
		t.Fatal(err)
	}
	if len(selected) != 2 || selected[0] != "base" || selected[1] != "full" {
		t.Fatalf("unexpected all selection: %#v", selected)
	}
}
