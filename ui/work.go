package ui

import (
	"context"
	"fmt"
	"path/filepath"
	"strings"

	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"
	"rex-jira/jira"
	"rex-jira/workspace"
)

type workDialog struct {
	repos             []string
	index             int
	agent             string
	brief             workspace.Brief
	pending, starting bool
	message           string
	preview           viewport.Model
}
type prepared struct {
	dialog *workDialog
	brief  workspace.Brief
	err    error
}
type started struct {
	dialog *workDialog
	err    error
}

func (m *Model) beginWork() tea.Cmd {
	issue := m.selected()
	source, ok := m.source.(detailSource)
	if !ok || issue.Key == "" || m.loading {
		return nil
	}
	d := &workDialog{pending: true, agent: "codex"}
	m.work = d
	return func() tea.Msg {
		detail, err := source.Detail(m.ctx, issue.Key)
		if err != nil {
			return prepared{dialog: d, err: err}
		}
		b, err := workspace.Prepare(issue, detail)
		return prepared{d, b, err}
	}
}
func (m *Model) resizeWork() {
	d := m.work
	d.preview.Width = max(1, m.width-2)
	d.preview.Height = max(1, m.height-7)
	prompt := d.brief.Prompt
	if len(d.repos) > 0 {
		prompt = "Repo: " + clean(d.repos[d.index]) + "\n\n" + prompt
	}
	d.preview.SetContent(ansi.Wrap(prompt, max(2, d.preview.Width), ""))
	d.preview.SetYOffset(d.preview.YOffset)
}
func (m *Model) workKey(v tea.KeyMsg) tea.Cmd {
	d := m.work
	if d.starting {
		return nil
	}
	switch v.String() {
	case "esc":
		m.work = nil
		return nil
	case "q", "ctrl+c":
		return tea.Quit
	}
	if d.pending || len(d.repos) == 0 {
		return nil
	}
	switch v.String() {
	case "left", "right":
		step := 1
		if v.String() == "left" {
			step = -1
		}
		d.index = (d.index + step + len(d.repos)) % len(d.repos)
		m.resizeWork()
		d.preview.GotoTop()
		d.message = ""
	case "tab", "shift+tab":
		if d.agent == "codex" {
			d.agent = "claude"
		} else {
			d.agent = "codex"
		}
		d.message = ""
	case "enter":
		if m.height < 9 || m.width < 28 {
			return nil
		}
		d.starting = true
		repo, agent := d.repos[d.index], d.agent
		return func() tea.Msg { return started{d, workspace.Start(m.ctx, repo, agent, d.brief)} }
	default:
		d.preview, _ = d.preview.Update(v)
	}
	return nil
}
func (m *Model) workView() string {
	d := m.work
	msg := d.message
	if msg != "" {
		msg = clean(msg)
	}
	switch {
	case d.starting:
		msg = "Đang mở workspace…"
	case d.pending:
		msg = "Đang lấy mô tả Jira…"
	case m.width < 28 || m.height < 9:
		msg = "Mở rộng pane · Esc"
	case len(d.repos) > 0:
		lines := []string{
			ink(lavender).Bold(true).Render(" WORKSPACE  " + d.brief.Issue.Key),
			fmt.Sprintf(" ← →  Repo %d/%d  %s", d.index+1, len(d.repos), clean(filepath.Base(d.repos[d.index]))),
			" Tab  Agent  " + ink(mint).Bold(true).Render(d.agent),
			" Git  feature/" + d.brief.Issue.Key + " · worktree từ HEAD hoặc dùng lại",
			ink(blue).Render(" Prompt gửi cho agent · ↑↓ cuộn"),
			d.preview.View(),
			ink(coral).Render(msg),
			" Enter mở · Esc hủy",
		}
		return fitWork(strings.Join(lines, "\n"), m.width, m.height)
	}
	return fitWork(ansi.Wrap(clean(msg), max(m.width, 2), "")+"\nEsc quay lại", m.width, m.height)
}
func fitWork(s string, w, h int) string {
	lines := strings.Split(s, "\n")
	lines = lines[:min(len(lines), h)]
	for i, line := range lines {
		lines[i] = clip(line, w)
	}
	return strings.Join(lines, "\n")
}

// NewBrief shows the issue snapshot without Jira credentials in the new pane.
func NewBrief(ctx context.Context, b workspace.Brief) *Model {
	m := New(ctx, nil)
	m.replace([]jira.Issue{b.Issue})
	m.detail = true
	m.read = reader{data: b.Detail, current: -1, ctx: ctx, viewport: viewport.New(m.width, m.bodyHeight())}
	m.loading = false
	m.renderReader()
	return m
}
