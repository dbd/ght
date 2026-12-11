package issueDetail

import (
	"fmt"
	"slices"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
	"github.com/dbd/ght/components"
	"github.com/dbd/ght/internal/api"
)

// relation is a list of issues linked from the issue shown.
type relation int

const (
	relationNone relation = iota
	relationBlockedBy
	relationBlocking
)

// highlight picks one linked issue to highlight in the header.
type highlight struct {
	relation relation
	index    int
}

// relatedIssues returns the issues linked from issue by r.
func relatedIssues(issue api.IssueResponse, r relation) []api.IssueRef {
	switch r {
	case relationBlockedBy:
		return issue.BlockedBy.Nodes
	case relationBlocking:
		return issue.Blocking.Nodes
	}
	return nil
}

// RenderIssueDetail renders the issue so that no line is wider than width,
// with the linked issue hl picks highlighted.
func RenderIssueDetail(issue api.IssueResponse, width int, hl highlight) string {
	// Boxes are given their inner width: lipgloss adds a border column on
	// each side, and the box style pads one column inside each border.
	boxWidth := width - 2
	textWidth := boxWidth - 2
	doc := strings.Builder{}
	doc.WriteString(renderIssueHeader(issue, width, hl))
	if issue.Milestone != nil {
		doc.WriteString(renderMilestoneBanner(*issue.Milestone) + "\n")
	}
	body, err := components.RenderMarkdown(issue.Body, textWidth)
	if err != nil {
		body = issue.Body
	}
	doc.WriteString(components.RenderBoxWithTitleCorner(issue.Author.Login, body, boxWidth, false, true) + "\n")
	doc.WriteString(renderIssueTimeline(issue, boxWidth))
	return doc.String()
}

func renderIssueHeader(issue api.IssueResponse, width int, hl highlight) string {
	doc := strings.Builder{}
	doc.WriteString(components.PrTitleStyle.Width(width).Render(issue.Title) + "\n")

	var stateColor lipgloss.Color
	if issue.State == "OPEN" {
		stateColor = components.Green
	} else {
		stateColor = components.Grey
	}
	state := lipgloss.NewStyle().Foreground(stateColor).Bold(true).Render(issue.State)
	doc.WriteString(fmt.Sprintf("#%d · %s · %s · %s\n", issue.Number, issue.Repository.NameWithOwner, issue.Author.Login, state))

	if len(issue.Labels.Nodes) > 0 {
		var labelParts []string
		for _, l := range issue.Labels.Nodes {
			labelParts = append(labelParts, lipgloss.NewStyle().Background(lipgloss.Color("#"+l.Color)).Render(l.Name))
		}
		doc.WriteString("Labels: " + strings.Join(labelParts, " ") + "\n")
	}

	if len(issue.Assignees.Nodes) > 0 {
		var names []string
		for _, a := range issue.Assignees.Nodes {
			names = append(names, components.BoldStyle.Render(a.Login))
		}
		doc.WriteString("Assignees: " + strings.Join(names, ", ") + "\n")
	}

	for _, r := range []relation{relationBlockedBy, relationBlocking} {
		selected := -1
		if hl.relation == r {
			selected = hl.index
		}
		doc.WriteString(renderRelation(issue, r, selected, width))
	}

	return doc.String()
}

func renderMilestoneBanner(m api.IssueMilestone) string {
	var stateColor lipgloss.Color
	if m.State == "OPEN" {
		stateColor = components.Green
	} else {
		stateColor = components.Grey
	}
	state := lipgloss.NewStyle().Foreground(stateColor).Render(m.State)

	var due string
	if string(m.DueOn) != "" {
		due = " · due " + m.DueOn.ShortSince() + " ago"
	}

	hint := components.RenderColoredText("[M] open milestone", "blue")
	content := fmt.Sprintf("Milestone: %s  %s%s  %s", components.BoldStyle.Render(m.Title), state, due, hint)
	return lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(components.Blue).
		Padding(0, 1).
		Render(content)
}

func renderIssueTimeline(issue api.IssueResponse, width int) string {
	doc := strings.Builder{}
	doc.WriteString(renderIssueTimelineItems(issue.TimelineItems.Nodes, width))
	return doc.String()
}

func renderIssueTimelineItems(tis []api.IssueTimelineItem, width int) string {
	doc := strings.Builder{}
	type rr struct {
		body   string
		prefix bool
		ti     api.IssueTimelineItem
	}
	var ss []rr
	renderLater := []string{"IssueComment"}
	for _, ti := range tis {
		prefix := true
		s := formatIssueTimelineItem(ti, width, true, true)
		if s != "" {
			if slices.Contains(renderLater, ti.Type) {
				prefix = false
				s = ""
			}
			ss = append(ss, rr{body: s, prefix: prefix, ti: ti})
		}
	}
	for i, s := range ss {
		last := i == len(ss)-1
		body := s.body
		doc.WriteString(components.LineStyle.Render("│"))
		doc.WriteString("\n")
		if s.prefix {
			var c string
			if last {
				c = "╰ "
			} else {
				c = "├ "
			}
			doc.WriteString(components.LineStyle.Render(c))
		}
		if body == "" {
			body = formatIssueTimelineItem(s.ti, width, true, !last)
		}
		doc.WriteString(body)
		doc.WriteString("\n")
	}
	return doc.String()
}

func formatIssueTimelineItem(ti api.IssueTimelineItem, width int, topCorner, bottomCorner bool) string {
	switch ti.Type {
	case "IssueComment":
		t := fmt.Sprintf("%s commented %s ago", ti.IssueComment.Author.Login, ti.IssueComment.CreatedAt.ShortSince())
		return components.RenderBoxWithTitleCorner(t, ti.IssueComment.Body, width, topCorner, bottomCorner)
	case "AssignedEvent":
		return fmt.Sprintf("%s assigned %s %s ago", formatActor(ti.AssignedEvent.Actor), formatAssignee(ti.AssignedEvent.Assignee), ti.AssignedEvent.CreatedAt.ShortSince())
	case "UnassignedEvent":
		return fmt.Sprintf("%s removed assignee %s %s ago", formatActor(ti.UnassignedEvent.Actor), formatAssignee(ti.UnassignedEvent.Assignee), ti.UnassignedEvent.CreatedAt.ShortSince())
	case "LabeledEvent":
		label := lipgloss.NewStyle().Background(lipgloss.Color("#" + ti.LabeledEvent.Label.Color)).Render(ti.LabeledEvent.Label.Name)
		return fmt.Sprintf("%s added %s label %s ago", formatActor(ti.LabeledEvent.Actor), label, ti.LabeledEvent.CreatedAt.ShortSince())
	case "UnlabeledEvent":
		label := lipgloss.NewStyle().Background(lipgloss.Color("#" + ti.UnlabeledEvent.Label.Color)).Render(ti.UnlabeledEvent.Label.Name)
		return fmt.Sprintf("%s removed %s label %s ago", formatActor(ti.UnlabeledEvent.Actor), label, ti.UnlabeledEvent.CreatedAt.ShortSince())
	case "ClosedEvent":
		return formatClosedEvent(ti.ClosedEvent)
	case "CrossReferencedEvent":
		return formatCrossReferencedEvent(ti.CrossReferencedEvent)
	case "ReopenedEvent":
		return fmt.Sprintf("%s reopened the issue %s ago", formatActor(ti.ReopenedEvent.Actor), ti.ReopenedEvent.CreatedAt.ShortSince())
	case "RenamedTitleEvent":
		return fmt.Sprintf("%s changed title from '%s' to '%s' %s ago", formatActor(ti.RenamedTitleEvent.Actor), ti.RenamedTitleEvent.PreviousTitle, ti.RenamedTitleEvent.CurrentTitle, ti.RenamedTitleEvent.CreatedAt.ShortSince())
	case "MilestonedEvent":
		return fmt.Sprintf("%s added to milestone '%s' %s ago", formatActor(ti.MilestonedEvent.Actor), ti.MilestonedEvent.MilestoneTitle, ti.MilestonedEvent.CreatedAt.ShortSince())
	case "DemilestonedEvent":
		return fmt.Sprintf("%s removed from milestone '%s' %s ago", formatActor(ti.DemilestonedEvent.Actor), ti.DemilestonedEvent.MilestoneTitle, ti.DemilestonedEvent.CreatedAt.ShortSince())
	}
	return ""
}

func formatClosedEvent(e api.ClosedEvent) string {
	actor := formatActor(e.Actor)
	ago := e.CreatedAt.ShortSince()

	var reason string
	switch e.StateReason {
	case "COMPLETED":
		reason = components.RenderColoredText("completed", "green")
	case "NOT_PLANNED":
		reason = components.RenderColoredText("not planned", "grey")
	default:
		reason = "closed"
	}

	switch e.Closer.Type {
	case "PullRequest":
		pr := e.Closer.PullRequest
		prRef := components.BoldStyle.Render(fmt.Sprintf("#%d %s", pr.Number, pr.Title))
		return fmt.Sprintf("%s closed as %s via %s %s ago", actor, reason, prRef, ago)
	case "Commit":
		commit := e.Closer.Commit
		sha := components.BoldStyle.Render(commit.AbbreviatedOid)
		return fmt.Sprintf("%s closed as %s via commit %s %s ago", actor, reason, sha, ago)
	}
	return fmt.Sprintf("%s closed as %s %s ago", actor, reason, ago)
}

func formatCrossReferencedEvent(e api.CrossReferencedEvent) string {
	ago := e.CreatedAt.ShortSince()
	switch e.Source.Type {
	case "PullRequest":
		pr := e.Source.PullRequest
		prRef := components.BoldStyle.Render(fmt.Sprintf("%s#%d", pr.Repository.NameWithOwner, pr.Number))
		var stateColor string
		switch pr.State {
		case "OPEN":
			stateColor = "green"
		case "MERGED":
			stateColor = "purple"
		default:
			stateColor = "grey"
		}
		state := components.RenderColoredText(pr.State, stateColor)
		if e.WillCloseTarget {
			return fmt.Sprintf("mentioned in PR %s [%s] — will close this issue %s ago", prRef, state, ago)
		}
		return fmt.Sprintf("mentioned in PR %s [%s] %s ago", prRef, state, ago)
	case "Issue":
		issue := e.Source.Issue
		issueRef := components.BoldStyle.Render(fmt.Sprintf("%s#%d", issue.Repository.NameWithOwner, issue.Number))
		return fmt.Sprintf("mentioned in issue %s %s ago", issueRef, ago)
	}
	return ""
}

func formatActor(a api.Actor) string {
	switch a.Type {
	case "User":
		return components.BoldStyle.Render(fmt.Sprintf("%s (%s)", a.User.Login, a.User.Name))
	case "Bot":
		return components.BoldStyle.Render(a.Bot.Login)
	case "Organization":
		return components.BoldStyle.Render(a.Organization.Name)
	case "Mannequin":
		return components.BoldStyle.Render(fmt.Sprintf("%s (%s)", a.Mannequin.Login, a.Mannequin.Claimant.Name))
	}
	return a.Login
}

func formatAssignee(a api.Assignee) string {
	switch a.Type {
	case "User":
		return components.BoldStyle.Render(fmt.Sprintf("%s (%s)", a.User.Login, a.User.Name))
	}
	return ""
}

// renderRelation renders the issues linked by r, one per line, with the
// issue at index selected highlighted. It renders nothing if there are none.
func renderRelation(issue api.IssueResponse, r relation, selected, width int) string {
	refs := relatedIssues(issue, r)
	if len(refs) == 0 {
		return ""
	}
	var label, hint string
	switch r {
	case relationBlockedBy:
		label, hint = "Blocked by", "[B]"
	case relationBlocking:
		label, hint = "Blocking", "[b]"
	}
	// "Blocked by [B] " is the widest label; later lines are indented to it.
	label = fmt.Sprintf("%-10s %s ", label, components.RenderColoredText(hint, "blue"))
	indent := strings.Repeat(" ", lipgloss.Width(label))
	textWidth := max(width-lipgloss.Width(label), 1)

	doc := strings.Builder{}
	for i, ref := range refs {
		if i == 0 {
			doc.WriteString(label)
		} else {
			doc.WriteString(indent)
		}
		number := fmt.Sprintf("#%d", ref.Number)
		if ref.Repository.NameWithOwner != issue.Repository.NameWithOwner {
			number = ref.Repository.NameWithOwner + number
		}
		title := ansi.Truncate(" "+ref.Title, max(textWidth-lipgloss.Width(number), 0), "…")
		if i == selected {
			doc.WriteString(highlightStyle.Render(number + title))
		} else {
			doc.WriteString(lipgloss.NewStyle().Foreground(issueStateColor(ref.State)).Render(number) + title)
		}
		doc.WriteString("\n")
	}
	return doc.String()
}

var highlightStyle = lipgloss.NewStyle().Reverse(true)

func issueStateColor(state string) lipgloss.Color {
	if state == "OPEN" {
		return components.Green
	}
	return components.Grey
}
