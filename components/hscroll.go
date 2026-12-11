package components

import (
	"strings"

	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/bubbles/table"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"
	"github.com/mattn/go-runewidth"
)

// hScrollStep is how many cells a single left/right keypress scrolls.
const hScrollStep = 10

var (
	ScrollLeftHelp = key.NewBinding(
		key.WithKeys("h", "left"),
		key.WithHelp("←/h", "scroll left"),
	)
	ScrollRightHelp = key.NewBinding(
		key.WithKeys("l", "right"),
		key.WithHelp("→/l", "scroll right"),
	)
)

// HScroll tracks the horizontal scroll position of content that may be wider
// than the viewport.
type HScroll struct {
	Offset int
}

// Update scrolls on Left/Right key presses. contentWidth is the full width of
// the content and viewWidth the number of visible cells.
func (h *HScroll) Update(msg tea.KeyMsg, keys KeyMap, contentWidth, viewWidth int) {
	switch {
	case key.Matches(msg, keys.Left):
		h.Offset -= hScrollStep
	case key.Matches(msg, keys.Right):
		h.Offset += hScrollStep
	}
	h.Clamp(contentWidth, viewWidth)
}

// Clamp keeps the offset within the scrollable range.
func (h *HScroll) Clamp(contentWidth, viewWidth int) {
	maxOffset := max(contentWidth-viewWidth, 0)
	h.Offset = min(max(h.Offset, 0), maxOffset)
}

// View returns the visible window of every line of content.
func (h HScroll) View(content string, viewWidth int) string {
	lines := strings.Split(content, "\n")
	for i, l := range lines {
		lines[i] = ansi.Cut(l, h.Offset, h.Offset+viewWidth)
	}
	return strings.Join(lines, "\n")
}

// FitTableColumns sets the width of the flexible column at index flex so that
// it fills viewWidth, or is wide enough to show its longest value if that is
// wider. It returns the total width of all columns.
func FitTableColumns(cols []table.Column, rows []table.Row, flex, viewWidth int) ([]table.Column, int) {
	fixed := 0
	for i, c := range cols {
		if i != flex {
			fixed += c.Width
		}
	}
	width := max(viewWidth-fixed, runewidth.StringWidth(cols[flex].Title))
	for _, r := range rows {
		if flex < len(r) {
			width = max(width, runewidth.StringWidth(r[flex]))
		}
	}
	cols[flex].Width = width
	return cols, fixed + width
}
