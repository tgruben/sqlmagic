package tui

import (
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

func TestNewModelPreselected(t *testing.T) {
	model := NewModel([]string{"prod", "local"}, "local", nil)
	if model.State != StateEdit {
		t.Fatalf("expected StateEdit, got %v", model.State)
	}
	if model.SelectedConn != "local" {
		t.Fatalf("expected local, got %q", model.SelectedConn)
	}
}

func TestPickerSelectsConnection(t *testing.T) {
	model := NewModel([]string{"prod", "local"}, "", nil)
	if model.State != StatePick {
		t.Fatalf("expected StatePick, got %v", model.State)
	}

	updated, _ := model.Update(tea.KeyMsg{Type: tea.KeyEnter})
	model = updated.(Model)

	if model.State != StateEdit {
		t.Fatalf("expected StateEdit after selection, got %v", model.State)
	}
	if model.SelectedConn != "prod" {
		t.Fatalf("expected prod, got %q", model.SelectedConn)
	}
}

func TestEditorSubmit(t *testing.T) {
	model := NewModel([]string{"prod"}, "prod", nil)
	model.Editor.SetValue("select 1")

	updated, cmd := model.Update(tea.KeyMsg{Type: tea.KeyCtrlS})
	model = updated.(Model)

	if model.State != StateDone {
		t.Fatalf("expected StateDone, got %v", model.State)
	}
	if model.SQL != "select 1" {
		t.Fatalf("expected SQL to be saved, got %q", model.SQL)
	}
	if cmd == nil {
		t.Fatalf("expected quit command")
	}
}

func TestEditorCancel(t *testing.T) {
	model := NewModel([]string{"prod"}, "prod", nil)

	updated, _ := model.Update(tea.KeyMsg{Type: tea.KeyEsc})
	model = updated.(Model)

	if model.State != StateCancelled {
		t.Fatalf("expected StateCancelled, got %v", model.State)
	}
	if model.Err == nil {
		t.Fatalf("expected error on cancel")
	}
}
