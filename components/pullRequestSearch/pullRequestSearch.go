package pullRequestSearch

import (
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/bubbles/table"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/dbd/ght/components"
	"github.com/dbd/ght/internal/api"
	"golang.org/x/term"
)

type Model struct {
	context      *components.Context
	pullRequests []api.PullRequestResponse
	focused      bool
	showHelp     bool
	table        table.Model
	query        string
	filter       textinput.Model
	allRows      []table.Row
	hscroll      components.HScroll
	// layoutWidth is the viewport width the columns were last fitted to.
	layoutWidth int
}

type OpenPR struct {
	PR api.PullRequestResponse
}

var (
	fullHelp = [][]key.Binding{
		{components.DefaultKeyMap.Up, components.DefaultKeyMap.Down, components.ScrollLeftHelp, components.ScrollRightHelp},
		{components.DefaultKeyMap.Enter, components.DefaultKeyMap.Filter, components.DefaultKeyMap.Close, components.DefaultKeyMap.Exit},
	}
	fetchingStatus = "Fetching pull requests..."
)

func (m Model) Init() tea.Cmd {
	var cmds []tea.Cmd
	m.table.SetHeight(m.context.ViewportHeight)
	m.context.StatusText = fetchingStatus
	cmds = append(cmds, api.GetPullRequestsCmd(m.query))
	return tea.Batch(cmds...)
}

func NewModel(prs []api.PullRequestResponse, query string, ctx *components.Context) *Model {
	t := newEmptyTable(prs, ctx)
	ts := table.Styles{Header: components.TableHeader, Selected: components.TableSelected}
	t.SetStyles(ts)
	m := Model{context: ctx, table: t, query: query, filter: textinput.New()}
	return &m
}

const (
	ciCol    = 5
	titleCol = 6
)

// getColumns returns the table columns. The Title column's width is set by
// components.FitTableColumns.
func getColumns() []table.Column {
	return []table.Column{
		{Title: "Age", Width: 10},
		{Title: "Repo", Width: 20},
		{Title: "Number", Width: 8},
		{Title: "Author", Width: 20},
		{Title: "Approved", Width: 10},
		{Title: "CI", Width: 10},
		{Title: "Title"},
	}
}

func newEmptyTable(prs []api.PullRequestResponse, ctx *components.Context) table.Model {
	maxWidth, _, _ := term.GetSize(int(os.Stdout.Fd()))
	columns, width := components.FitTableColumns(getColumns(), nil, titleCol, maxWidth)
	t := table.New(
		table.WithColumns(columns),
		table.WithWidth(width),
		table.WithFocused(true),
		table.WithHeight(ctx.ViewportHeight),
	)
	return t

}

// layout fits the columns to the viewport and the loaded rows, so the Title
// column is wide enough for the longest title and the table can scroll
// horizontally.
func (m *Model) layout() {
	columns, width := components.FitTableColumns(getColumns(), m.allRows, titleCol, m.context.ViewportWidth)
	m.table.SetColumns(columns)
	m.table.SetWidth(width)
	m.hscroll.Clamp(width, m.context.ViewportWidth)
	m.layoutWidth = m.context.ViewportWidth
}

func (m Model) Update(msg tea.Msg) (components.Page, tea.Cmd) {
	var cmds []tea.Cmd
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.table.SetHeight(m.context.ViewportHeight)
		t, cmd := m.table.Update(msg)
		m.table = t
		cmds = append(cmds, cmd)
	case api.PullRequests:
		if msg.Query == m.query {
			if m.context.StatusText == fetchingStatus {
				m.context.StatusText = ""
			}
			m.pullRequests = msg.PullRequests
			var rows []table.Row
			for _, pr := range m.pullRequests {
				rows = append(rows, table.Row{pr.CreatedAt.ShortSince(), pr.Repository.Name, strconv.FormatInt(pr.Number, 10), pr.Author.Login, "false", formatCIState(pr), pr.Title})
			}
			m.table.SetRows(rows)
			m.allRows = rows
			m.layout()
		}
	case tea.KeyMsg:
		if m.filter.Focused() {
			if key.Matches(msg, m.context.KeyMap.Exit) {
				m.filter.Blur()
				m.filter.SetValue("")
				m.table.SetRows(m.allRows)
				break
			}
			filter, cmd := m.filter.Update(msg)
			cmds = append(cmds, cmd)
			m.filter = filter
			if key.Matches(msg, m.context.KeyMap.Enter) {
				m.filter.Blur()
				break
			}
			m.table.SetRows(m.filteredRows())
			break
		}
		switch {
		case key.Matches(msg, m.context.KeyMap.Enter):
			cmds = append(cmds, m.openPR(m.table.SelectedRow()))
		case key.Matches(msg, m.context.KeyMap.Filter):
			m.filter.Focus()
			m.filter.Placeholder = "Filter..."
		case key.Matches(msg, m.context.KeyMap.Up):
			if m.table.Cursor() == 0 {
				cmds = append(cmds, m.Blur)
			}
		case key.Matches(msg, m.context.KeyMap.Left), key.Matches(msg, m.context.KeyMap.Right):
			m.hscroll.Update(msg, m.context.KeyMap, m.table.Width(), m.context.ViewportWidth)
		}
	}
	if m.layoutWidth != m.context.ViewportWidth {
		m.layout()
	}
	t, cmd := m.table.Update(msg)
	m.table = t
	cmds = append(cmds, cmd)
	return &m, tea.Batch(cmds...)
}

func colorizeTableCI(tableView string) string {
	// ciColStart is the character offset of the CI column in a rendered table
	// row: the sum of all preceding column widths.
	columns := getColumns()
	ciColStart := 0
	for _, c := range columns[:ciCol] {
		ciColStart += c.Width
	}
	ciColWidth := columns[ciCol].Width
	lines := strings.Split(tableView, "\n")
	for i, line := range lines {
		// Lines with ANSI codes are the header or the selected row — skip them.
		if strings.ContainsRune(line, '\x1b') || len(line) < ciColStart+ciColWidth {
			continue
		}
		cell := line[ciColStart : ciColStart+ciColWidth]
		value := strings.TrimRight(cell, " ")
		if !ciAllPassing(value) {
			continue
		}
		colored := lipgloss.NewStyle().Foreground(components.Green).Render(value)
		padding := strings.Repeat(" ", ciColWidth-len(value))
		lines[i] = line[:ciColStart] + colored + padding + line[ciColStart+ciColWidth:]
	}
	return strings.Join(lines, "\n")
}

func ciAllPassing(s string) bool {
	idx := strings.IndexByte(s, '|')
	if idx < 1 {
		return false
	}
	a, err1 := strconv.Atoi(s[:idx])
	b, err2 := strconv.Atoi(s[idx+1:])
	return err1 == nil && err2 == nil && a > 0 && a == b
}

func (m Model) View() string {
	doc := strings.Builder{}
	doc.WriteString(components.BoxBorderStyle.Width(m.context.ViewportWidth-2).Align(lipgloss.Left).Render(m.query) + "\n")
	doc.WriteString(m.hscroll.View(colorizeTableCI(m.table.View()), m.context.ViewportWidth))
	body := doc.String()
	if m.showHelp {
		width, height, _ := term.GetSize(int(os.Stdout.Fd()))
		width = width / 2
		vc := height / 2

		body = components.RenderHelpBox(m.context.Help.FullHelpView(fullHelp), body, width, vc, 0)
	}
	if m.filter.Focused() {
		width, _, _ := term.GetSize(int(os.Stdout.Fd()))
		width = width / 2
		vc := m.context.ViewportHeight / 2
		body = components.RenderFilter(m.filter.View(), body, width, vc, width/2)

	}
	return body
}

func (m *Model) Blur() tea.Msg {
	m.focused = false
	m.table.Blur()
	return components.Blur(true)
}

func (m *Model) Focus() tea.Msg {
	m.focused = true
	m.table.Focus()
	return m.focused
}

func (m *Model) ToggleHelp() tea.Msg {
	m.showHelp = !m.showHelp
	return m.showHelp
}

func (m *Model) ShowingHelp() bool {
	return m.showHelp
}

func (m *Model) IsInTextInput() bool {
	return m.filter.Focused()
}

func (m Model) openPR(row table.Row) tea.Cmd {
	var pr api.PullRequestResponse
	i, err := strconv.Atoi(row[2])
	if err != nil {
		panic(err)
	}
	for _, pr = range m.pullRequests {
		if row[1] == pr.Repository.Name && int64(i) == pr.Number {
			break
		}

	}
	return func() tea.Msg {
		return OpenPR{PR: pr}
	}
}

func (m *Model) GetQuery() string {
	return m.query
}

func formatCIState(pr api.PullRequestResponse) string {
	state := pr.CIState()
	if state == "" {
		return "-"
	}
	checks := pr.CIChecks()
	if len(checks) == 0 {
		switch state {
		case "SUCCESS":
			return "pass"
		case "FAILURE":
			return "fail"
		case "PENDING":
			return "running"
		default:
			return "-"
		}
	}
	passing := 0
	for _, c := range checks {
		switch c.Type {
		case "CheckRun":
			if c.CheckRun.Conclusion == "SUCCESS" {
				passing++
			}
		case "StatusContext":
			if c.StatusContext.State == "SUCCESS" {
				passing++
			}
		}
	}
	return fmt.Sprintf("%d|%d", passing, len(checks))
}

func (m Model) filteredRows() []table.Row {
	var rows []table.Row
	if m.filter.Value() != "" {
		val := strings.ToLower(m.filter.Value())
		for _, row := range m.allRows {
			if strings.Contains(strings.ToLower(fmt.Sprintf("%v", row)), val) {
				rows = append(rows, row)
			}
		}
	} else {
		rows = m.allRows
	}
	return rows
}
