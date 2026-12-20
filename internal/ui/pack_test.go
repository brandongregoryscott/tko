package ui

import (
	"testing"

	"github.com/brandongregoryscott/tko/internal/audio"
	"github.com/brandongregoryscott/tko/internal/engine"

	tea "github.com/charmbracelet/bubbletea"
)

func TestPackListSinglePackAutoLoads(t *testing.T) {
	m := New(engine.NewSequencer(), nil, nil, "samples", 44100)
	updated, cmd := m.Update(PackListMsg{Packs: []audio.Pack{{Name: "boombap", Folders: 1, Samples: 2}}})
	if cmd == nil {
		t.Fatal("single pack should start loading immediately")
	}
	if got := updated.(Model).selectedPack; got != "boombap" {
		t.Errorf("selectedPack = %q, want boombap", got)
	}
}

func TestPackPickerEnterSelectsCursor(t *testing.T) {
	m := New(engine.NewSequencer(), nil, nil, "samples", 44100)
	updated, _ := m.Update(PackListMsg{Packs: []audio.Pack{
		{Name: "boombap", Folders: 1, Samples: 2},
		{Name: "lofi", Folders: 1, Samples: 1},
	}})
	m = updated.(Model)
	if m.selectedPack != "" {
		t.Fatal("multiple packs should show picker, not auto-load")
	}
	updated, cmd := m.Update(tea.KeyMsg{Type: tea.KeyDown})
	m = updated.(Model)
	if m.packCursor != 1 {
		t.Fatalf("packCursor = %d, want 1", m.packCursor)
	}
	updated, cmd = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if cmd == nil {
		t.Fatal("Enter should start loading selected pack")
	}
	if got := updated.(Model).selectedPack; got != "lofi" {
		t.Errorf("selectedPack = %q, want lofi", got)
	}
}
