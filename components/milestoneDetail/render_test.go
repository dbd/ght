package milestoneDetail

import (
	"strings"
	"testing"

	"github.com/charmbracelet/lipgloss"
	"github.com/dbd/ght/internal/api"
)

func TestRenderMilestoneHeaderWraps(t *testing.T) {
	var ms api.MilestoneResponse
	ms.Title = "Universe Generation"
	ms.State = "OPEN"
	ms.Description = "Generate the universe from a seed: noise generators, layering, point " +
		"picking on a jittered grid, and the rivers and settlements built on top of them.\nSecond paragraph."

	for _, width := range []int{30, 60, 120} {
		out := renderMilestoneHeader(ms, width)
		for _, line := range strings.Split(out, "\n") {
			if w := lipgloss.Width(line); w > width {
				t.Errorf("width %d: line %q is %d wide", width, line, w)
			}
		}
		for _, word := range []string{"Generate", "settlements", "Second paragraph."} {
			if !strings.Contains(out, word) {
				t.Errorf("width %d: description is missing %q", width, word)
			}
		}
	}
}
