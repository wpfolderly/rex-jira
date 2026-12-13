package ui

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/textarea"
	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"
	"rex-jira/jira"
)

type managementSource interface {
	Comments(context.Context, string, int) (jira.CommentPage, error)
	AddComment(context.Context, string, string) error
	Transitions(context.Context, string) ([]jira.Transition, error)
	Transition(context.Context, string, string) error
}

type management struct {
	ctx                                     context.Context
	cancel                                  context.CancelFunc
	api                                     managementSource
	issue                                   jira.Issue
	status, busy, sending, writing, confirm bool
	message                                 string
	choices                                 []jira.Transition
	cursor                                  int
	page                                    jira.CommentPage
	previous                                []int
	scroll                                  viewport.Model
	editor                                  textarea.Model
}

type managementResult struct {
	dialog  *management
	choices []jira.Transition
	page    jira.CommentPage
	err     error
}

func (m *Model) beginManage(status bool) tea.Cmd {
	api, ok := m.source.(managementSource)
	if !ok {
		return nil
	}
	ctx, cancel := context.WithCancel(m.ctx)
	d := &management{ctx: ctx, cancel: cancel, api: api, issue: m.selected(), status: status, scroll: viewport.New(1, 1), editor: textarea.New()}
	d.editor.ShowLineNumbers = false
	d.editor.Prompt = "│ "
	d.editor.Placeholder = "Nhập bình luận…"
	d.editor.CharLimit = 0
	d.editor.MaxHeight = 0
	d.editor.KeyMap.Paste.SetEnabled(false)
	m.manage = d
	m.resizeManagement()
	return d.load(0)
}

func (d *management) load(start int) tea.Cmd {
	d.busy = true
	d.confirm = false
	d.message = ""
	return func() tea.Msg {
		r := managementResult{dialog: d}
		if d.status {
			r.choices, r.err = d.api.Transitions(d.ctx, d.issue.Key)
		} else {
			r.page, r.err = d.api.Comments(d.ctx, d.issue.Key, start)
		}
		return r
	}
}

func (m *Model) managed(r managementResult) tea.Cmd {
	d := m.manage
	if d == nil || r.dialog != d {
		return nil
	}
	d.busy = false
	sent := d.sending
	d.sending = false
	d.confirm = false
	if r.err != nil {
		if d.message != "" {
			d.message += " "
		}
		d.message += r.err.Error()
		return nil
	}
	if sent {
		if d.status {
			m.notice = clean(d.issue.Key) + " → " + clean(d.choices[d.cursor].To.Name)
			d.cancel()
			m.manage = nil
			m.loading = true
			m.err = nil
			return m.Init()
		}
		d.writing = false
		d.editor.Reset()
		d.editor.Blur()
		d.page = jira.CommentPage{}
		d.previous = nil
		cmd := d.load(0)
		d.message = "Đã gửi bình luận."
		return cmd
	}
	if r.page.StartAt == 0 {
		d.previous = nil
	} else if r.page.StartAt > d.page.StartAt {
		d.previous = append(d.previous, d.page.StartAt)
	} else if r.page.StartAt < d.page.StartAt && len(d.previous) > 0 {
		d.previous = d.previous[:len(d.previous)-1]
	}
	d.page = r.page
	d.choices = r.choices
	d.cursor = 0
	m.resizeManagement()
	d.scroll.GotoTop()
	return nil
}

func (m *Model) resizeManagement() {
	d := m.manage
	h := max(1, m.height-4)
	d.editor.SetWidth(max(4, m.width-1))
	d.editor.SetHeight(h)
	d.scroll.Width = m.width
	d.scroll.Height = h
	if d.status {
		return
	}
	doc := document{width: max(1, m.width-2)}
	for _, c := range d.page.Comments {
		date := clean(c.Created)
		for _, layout := range []string{"2006-01-02T15:04:05-0700", time.RFC3339} {
			if t, err := time.Parse(layout, c.Created); err == nil {
				date = t.Local().Format("02/01/06 15:04")
				break
			}
		}
		doc.add(ink(blue).Bold(true).Render(clean(c.Author.DisplayName)) + ink(muted).Render("  "+date))
		doc.description(c.Body)
		doc.add("")
	}
	d.scroll.SetContent(strings.Join(doc.lines, "\n"))
}

func (m *Model) editComment(msg tea.Msg) tea.Cmd {
	d := m.manage
	var cmd tea.Cmd
	d.editor, cmd = d.editor.Update(msg)
	return cmd
}

func (m *Model) manageKey(k tea.KeyMsg) tea.Cmd {
	d := m.manage
	if k.Type == tea.KeyCtrlC {
		return tea.Quit
	}
	if d.sending {
		return nil
	}
	if k.Type == tea.KeyEsc {
		if d.confirm {
			d.confirm = false
			return nil
		}
		if d.writing {
			d.writing = false
			d.editor.Blur()
			d.message = ""
			return nil
		}
		d.cancel()
		m.manage = nil
		return nil
	}
	if d.busy {
		return nil
	}
	if d.writing {
		if k.Type != tea.KeyCtrlS {
			if k.Type == tea.KeyRunes {
				d.message = ""
			}
			return m.editComment(k)
		}
		text := strings.TrimSpace(d.editor.Value())
		if text == "" {
			d.message = "Hãy nhập nội dung."
			return nil
		}
		d.message = ""
		d.sending = true
		return func() tea.Msg { return managementResult{dialog: d, err: d.api.AddComment(d.ctx, d.issue.Key, text)} }
	}
	if k.Paste {
		return nil
	}
	if k.String() == "q" {
		d.cancel()
		return tea.Quit
	}
	if k.String() == "r" {
		return d.load(0)
	}
	if d.status {
		if len(d.choices) == 0 {
			return nil
		}
		switch k.String() {
		case "up", "k":
			d.cursor = max(0, d.cursor-1)
		case "down", "j":
			d.cursor = min(len(d.choices)-1, d.cursor+1)
		case "enter":
			t := d.choices[d.cursor]
			if t.NeedsFields() {
				d.message = "Cần nhập thêm dữ liệu trên Jira."
				return nil
			}
			if !d.confirm {
				d.confirm = true
				d.message = ""
				return nil
			}
			d.sending = true
			return func() tea.Msg { return managementResult{dialog: d, err: d.api.Transition(d.ctx, d.issue.Key, t.ID)} }
		default:
			return nil
		}
		d.confirm = false
		d.message = ""
		return nil
	}
	switch k.String() {
	case "a":
		d.message = ""
		d.writing = true
		return d.editor.Focus()
	case "right":
		next := d.page.StartAt + len(d.page.Comments)
		if next < d.page.Total && len(d.page.Comments) > 0 {
			return d.load(next)
		}
	case "left":
		if len(d.previous) > 0 {
			return d.load(d.previous[len(d.previous)-1])
		}
	}
	var cmd tea.Cmd
	d.scroll, cmd = d.scroll.Update(k)
	return cmd
}

func (m *Model) managementView() string {
	d := m.manage
	title := "Bình luận"
	h := max(1, m.height-4)
	hint := "a Viết   ↑↓ Cuộn   r Tải   Esc Về"
	sub := clean(d.issue.Summary)
	var body []string
	if d.status {
		title = "Trạng thái"
		sub = "Hiện tại · " + clean(d.issue.Status)
		hint = "↑↓ Chọn   Enter Tiếp   Esc Về"
		start := max(0, d.cursor-h+1)
		for i := start; i < min(len(d.choices), start+h); i++ {
			t := d.choices[i]
			line := clean(t.To.Name)
			if t.Name != t.To.Name {
				line += "  ·  " + clean(t.Name)
			}
			if t.NeedsFields() {
				line += "  ·  Cần mở Jira"
			}
			if i == d.cursor {
				line = bold.Foreground(mint).Render("› " + line)
			} else {
				line = "  " + line
			}
			body = append(body, line)
		}
		if len(body) == 0 {
			body = []string{"Không có bước chuyển khả dụng."}
		}
		if d.confirm {
			hint = "Enter Xác nhận   Esc Hủy"
			sub = clean(d.issue.Status) + " → " + clean(d.choices[d.cursor].To.Name)
		}
	} else if d.writing {
		title = "Viết bình luận"
		sub = "Hiển thị theo quyền xem của task"
		hint = "Ctrl+S Gửi   Enter ↵   Esc Về"
		body = strings.Split(d.editor.View(), "\n")
	} else if len(d.page.Comments) > 0 {
		title += fmt.Sprintf(" · %d–%d/%d", d.page.StartAt+1, d.page.StartAt+len(d.page.Comments), d.page.Total)
		if d.page.Total > len(d.page.Comments) {
			hint = "a Viết  ↑↓ Cuộn  ←→ Trang  Esc Về"
		}
		body = strings.Split(d.scroll.View(), "\n")
	} else {
		body = []string{"Chưa có bình luận."}
	}
	if d.busy {
		body = []string{"Đang tải…"}
		hint = "Esc Hủy"
	}
	if d.sending {
		hint = "Đang gửi…"
		sub = "Vui lòng chờ Jira phản hồi."
	} else if d.message != "" {
		sub = ink(amber).Render(d.message)
		if len(body) == 1 && !d.busy && len(d.choices) == 0 && len(d.page.Comments) == 0 && !d.writing {
			body = strings.Split(ansi.Wrap(d.message, max(2, m.width), ""), "\n")
			sub = clean(d.issue.Summary)
		}
	}
	rows := []string{ink(blue).Bold(true).Render(clean(d.issue.Key) + "  /  " + title), ink(muted).Render(sub), ink(border).Render(strings.Repeat("─", m.width))}
	for i := 0; i < h; i++ {
		line := ""
		if i < len(body) {
			line = body[i]
		}
		rows = append(rows, line)
	}
	rows = append(rows, ink(lavender).Render(hint))
	rows = rows[:min(len(rows), m.height)]
	for i, row := range rows {
		rows[i] = clip(row, m.width)
	}
	return strings.Join(rows, "\n")
}
