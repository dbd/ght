package components

import (
	"github.com/charmbracelet/bubbles/help"
	tea "github.com/charmbracelet/bubbletea"
)

type Blur bool

type Context struct {
	ViewportWidth     int
	ViewportHeight    int
	ViewportYOffset   int
	ViewportYPosition int
	DetailWidth       int
	StatusText        string
	KeyMap            KeyMap
	Help              help.Model
}

type Page interface {
	Init() tea.Cmd
	Update(tea.Msg) (Page, tea.Cmd)
	View() string
	Blur() tea.Msg
	Focus() tea.Msg
	ToggleHelp() tea.Msg
	ShowingHelp() bool
	IsInTextInput() bool
}

type CmdMerge struct {
	Org           string
	Repo          string
	PullRequestId int
}

type CmdRefresh struct{}

type CmdNewTab struct {
	Query string
}

type CmdSaveTab struct {
	Name string
}

type CmdAddAssignee struct {
	Username string
}

type CmdAddReviewer struct {
	Username string
}

type CmdComment struct {
	Body string
}

type CmdApprove struct {
	Body string
}

type CmdRequestChanges struct {
	Body string
}

type CmdHelp struct{}

type CmdQuit struct{}

type CmdSwitchMode struct{ Mode string }

type CmdMilestones struct{ Repo string }

type CmdNewIssueTab struct{}

type OpenMilestoneByNumber struct {
	Repo   string
	Number int64
}

type IssueSetupNeeded struct{}

type IssueConfigCreated struct{}

// DetailContentWidth is the outer width of a detail page's content: the
// configured DetailWidth, shrunk to fit the viewport.
func (c *Context) DetailContentWidth() int {
	if c.ViewportWidth <= 0 {
		return c.DetailWidth
	}
	return min(c.DetailWidth, c.ViewportWidth)
}
