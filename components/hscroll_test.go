package components

import (
	"strings"
	"testing"

	"github.com/charmbracelet/bubbles/table"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"
)

func TestFitTableColumns(t *testing.T) {
	cols := []table.Column{{Title: "A", Width: 4}, {Title: "Title"}}

	// Short values: the flexible column fills the viewport.
	got, width := FitTableColumns(cols, []table.Row{{"x", "short"}}, 1, 20)
	if got[1].Width != 16 || width != 20 {
		t.Errorf("fill: got col width %d total %d, want 16 and 20", got[1].Width, width)
	}

	// Long values: the flexible column grows past the viewport.
	got, width = FitTableColumns(cols, []table.Row{{"x", "a very long pull request title"}}, 1, 20)
	if got[1].Width != 30 || width != 34 {
		t.Errorf("grow: got col width %d total %d, want 30 and 34", got[1].Width, width)
	}
}

func TestHScroll(t *testing.T) {
	right := tea.KeyMsg{Type: tea.KeyRight}
	left := tea.KeyMsg{Type: tea.KeyLeft}
	var h HScroll

	h.Update(right, DefaultKeyMap, 25, 10)
	if h.Offset != 10 {
		t.Fatalf("offset after right = %d, want 10", h.Offset)
	}
	h.Update(right, DefaultKeyMap, 25, 10)
	if h.Offset != 15 {
		t.Fatalf("offset clamped at end = %d, want 15", h.Offset)
	}
	h.Update(left, DefaultKeyMap, 25, 10)
	h.Update(left, DefaultKeyMap, 25, 10)
	if h.Offset != 0 {
		t.Fatalf("offset clamped at start = %d, want 0", h.Offset)
	}

	h.Offset = 3
	styled := "\x1b[1m0123456789\x1b[0m"
	lines := strings.Split(h.View("abcdefghij\n"+styled, 4), "\n")
	if lines[0] != "defg" {
		t.Errorf("plain line = %q, want %q", lines[0], "defg")
	}
	if ansi.Strip(lines[1]) != "3456" || !strings.HasPrefix(lines[1], "\x1b[1m") {
		t.Errorf("styled line = %q, want bold %q", lines[1], "3456")
	}
}
