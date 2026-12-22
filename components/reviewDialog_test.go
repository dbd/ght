package components

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/dbd/ght/internal/api"
)

func TestReviewDialogTypingAfterLargePaste(t *testing.T) {
	tests := map[string]string{
		"long line":  strings.Repeat("a", 2000),
		"many lines": strings.Repeat("line\n", 150),
	}
	for name, pasted := range tests {
		t.Run(name, func(t *testing.T) {
			m := NewReviewDialogModel(&Context{}, api.PullRequestResponse{})
			m.FocusWithMode(ReviewModeComment)
			for _, msg := range []tea.KeyMsg{
				{Type: tea.KeyRunes, Runes: []rune(pasted), Paste: true},
				{Type: tea.KeyRunes, Runes: []rune("x")},
				{Type: tea.KeyEnter},
				{Type: tea.KeyRunes, Runes: []rune("y")},
			} {
				next, _ := m.Update(msg)
				m = next.(*ReviewDialogModel)
				_ = m.View()
			}
			if got, want := m.textarea.Value(), pasted+"x\ny"; got != want {
				t.Errorf("got %d chars, want %d", len(got), len(want))
			}
		})
	}
}
