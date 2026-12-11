package issueDetail

import (
	"strings"
	"testing"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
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
		out := RenderIssueDetail(issue, width, highlight{})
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

func TestRenderRelations(t *testing.T) {
	var issue api.IssueResponse
	issue.Repository.NameWithOwner = "dbd/ShellQuest"
	ref := func(n int64, repo, title string) api.IssueRef {
		var r api.IssueRef
		r.Number, r.Title, r.State = n, title, "OPEN"
		r.Repository.NameWithOwner = repo
		return r
	}
	issue.BlockedBy.Nodes = []api.IssueRef{
		ref(81, "dbd/ShellQuest", "[universe] Rename domain/world to domain/area"),
		ref(7, "dbd/other", "Shared noise package"),
	}
	issue.Blocking.Nodes = []api.IssueRef{ref(85, "dbd/ShellQuest", "[universe] Terrain grid")}

	out := ansi.Strip(renderIssueHeader(issue, 50, highlight{}))
	for _, want := range []string{
		"Blocked by [B] #81 [universe] Rename domain/world…",
		"               dbd/other#7 Shared noise package",
		"Blocking   [b] #85 [universe] Terrain grid",
	} {
		if !strings.Contains(out, want+"\n") {
			t.Errorf("header is missing line %q:\n%s", want, out)
		}
	}

	// The highlighted issue is drawn in reverse video.
	out = renderIssueHeader(issue, 50, highlight{relation: relationBlockedBy, index: 1})
	if !strings.Contains(out, highlightStyle.Render("dbd/other#7 Shared noise package")) {
		t.Errorf("dbd/other#7 is not highlighted:\n%q", out)
	}

	// With nothing linked there are no Blocked by or Blocking lines.
	out = ansi.Strip(renderIssueHeader(api.IssueResponse{}, 50, highlight{}))
	if strings.Contains(out, "Blocked by") || strings.Contains(out, "Blocking") {
		t.Errorf("unlinked issue shows relations:\n%s", out)
	}
}
