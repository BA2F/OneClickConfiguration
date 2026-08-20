package planner

import (
	"strings"
	"testing"

	"github.com/BA2F/OneClickConfiguration/internal/domain"
)

func TestBuildResolvesCapabilityDependency(t *testing.T) {
	modules := []domain.Module{
		module("terminal", []string{"fonts"}, nil, nil),
		module("fonts", nil, []string{"fonts"}, nil),
	}
	plan, err := Build(system(), modules, []string{"terminal"})
	if err != nil {
		t.Fatal(err)
	}
	if len(plan.Items) != 2 || plan.Items[0].Module.ID != "fonts" || plan.Items[1].Module.ID != "terminal" {
		t.Fatalf("unexpected order: %#v", plan.Items)
	}
}

func TestBuildRejectsConflict(t *testing.T) {
	modules := []domain.Module{
		module("fish", nil, nil, []string{"zsh"}),
		module("zsh", nil, nil, nil),
	}
	_, err := Build(system(), modules, []string{"fish", "zsh"})
	if err == nil || !strings.Contains(err.Error(), "conflict") {
		t.Fatalf("expected conflict, got %v", err)
	}
}

func TestBuildRejectsUnsupportedPlatform(t *testing.T) {
	value := module("linux-only", nil, nil, nil)
	value.Platforms = []string{"arch"}
	_, err := Build(system(), []domain.Module{value}, []string{value.ID})
	if err == nil || !strings.Contains(err.Error(), "does not support") {
		t.Fatalf("expected unsupported platform, got %v", err)
	}
}

func TestBuildHonorsModuleOrderWithoutBreakingDependencies(t *testing.T) {
	late := module("late", nil, nil, nil)
	late.Order = 200
	early := module("early", nil, nil, nil)
	early.Order = 10
	plan, err := Build(system(), []domain.Module{late, early}, []string{"late", "early"})
	if err != nil {
		t.Fatal(err)
	}
	if plan.Items[0].Module.ID != "early" || plan.Items[1].Module.ID != "late" {
		t.Fatalf("unexpected order: %#v", plan.Items)
	}
}

func module(id string, requires, provides, conflicts []string) domain.Module {
	return domain.Module{
		Schema: 1, ID: id, Name: id, Category: "test", Platforms: []string{"macos"},
		Requires: requires, Provides: provides, Conflicts: conflicts,
		Adapters: map[string]string{"macos": "adapter.sh"}, Dir: "/tmp/test",
	}
}

func system() domain.System { return domain.System{OS: "darwin", Distro: "macos", Arch: "arm64"} }
