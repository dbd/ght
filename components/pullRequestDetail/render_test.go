package pullRequestDetail

import (
	"strings"
	"testing"

	"github.com/charmbracelet/lipgloss"
	"github.com/dbd/ght/internal/api"
)

func widestLine(s string) int {
	widest := 0
	for _, line := range strings.Split(s, "\n") {
		widest = max(widest, lipgloss.Width(line))
	}
	return widest
}

func TestRenderPullRequestDetailFitsWidth(t *testing.T) {
	var pr api.PullRequestResponse
	pr.Title = "[components] horizontal scrolling for the search tables"
	pr.Author.Login = "dbd"
	pr.BaseRefName = "master"
	pr.HeadRefName = "a-fairly-long-branch-name-for-horizontal-scrolling"
	pr.Body = "## Summary\n\nThe table view can scroll left and right with h and l, so long titles " +
		"are no longer cut off at the edge of the terminal. The Title column is as wide as the " +
		"longest title.\n\n- Adds `components.HScroll`\n- Fixes the CI column colouring\n"

	for _, width := range []int{40, 60, 80, 120} {
		widest := widestLine(RenderPullRequestDetail(pr, width))
		if widest > width {
			t.Errorf("width %d: widest line is %d", width, widest)
		}
		if widest < width-1 {
			t.Errorf("width %d: widest line is only %d, box does not fill the width", width, widest)
		}
	}
}

func TestRenderPullDiffFitsWidth(t *testing.T) {
	m := Model{diff: "diff --git a/main.go b/main.go\n" +
		"index 1111111..2222222 100644\n" +
		"--- a/main.go\n" +
		"+++ b/main.go\n" +
		"@@ -1,3 +1,3 @@\n" +
		" package main\n" +
		"-func main() { fmt.Println(\"a line that is quite long, longer than a narrow pane is wide\") }\n" +
		"+func main() { fmt.Println(\"another line that is quite long, longer than a narrow pane\") }\n"}

	for _, width := range []int{40, 60, 120} {
		if widest := widestLine(m.RenderPullDiff(width)); widest > width {
			t.Errorf("width %d: widest line is %d", width, widest)
		}
	}
}
