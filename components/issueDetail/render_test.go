package issueDetail

import (
	"strings"
	"testing"

	"github.com/charmbracelet/lipgloss"
	"github.com/dbd/ght/internal/api"
)

func TestRenderIssueDetailFitsWidth(t *testing.T) {
	var issue api.IssueResponse
	issue.Title = "[universe] Noise generators"
	issue.Author.Login = "dbd"
	issue.Body = "## Context\n\nPart 1, stage 1. The noise generators are written in this repository, " +
		"not taken from a library, so that several kinds can be layered and so the arithmetic is the " +
		"same on every machine. See `docs/plans/universe-milestone.md`.\n\n## Tasks\n\n" +
		"- One hash primitive, `hash(seed, layer, x, y)`, in integers, in `internal/rand` so name " +
		"generation can use it without importing `gridgen`.\n"

	for _, width := range []int{40, 60, 80, 120} {
		out := RenderIssueDetail(issue, width)
		widest := 0
		for _, line := range strings.Split(out, "\n") {
			widest = max(widest, lipgloss.Width(line))
		}
		if widest > width {
			t.Errorf("width %d: widest line is %d", width, widest)
		}
		if widest < width-1 {
			t.Errorf("width %d: widest line is only %d, box does not fill the width", width, widest)
		}
	}
}
