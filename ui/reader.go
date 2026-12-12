package ui

import (
	"context"
	"image"
	"os"
	"os/exec"
	"runtime"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"
	"rex-jira/jira"
)

type detailSource interface {
	Detail(context.Context, string) (jira.Detail, error)
	Thumbnail(context.Context, jira.Attachment) (image.Image, error)
}
type reader struct {
	ctx     context.Context
	cancel  context.CancelFunc
	data    jira.Detail
	images  map[string]image.Image
	doc     document
	pending []jira.Attachment
	current int
	message string
}
type loaded struct {
	ctx  context.Context
	data jira.Detail
	err  error
}
type thumbnail struct {
	ctx context.Context
	id  string
	img image.Image
}
type opened struct {
	ctx context.Context
	err error
}

func (m *Model) stopReader() {
	if m.read.cancel != nil {
		m.read.cancel()
	}
	m.read = reader{current: -1}
}
func (m *Model) loadDetail() tea.Cmd {
	m.stopReader()
	source, ok := m.source.(detailSource)
	if !ok {
		return nil
	}
	key := m.selected().Key
	ctx, cancel := context.WithCancel(m.ctx)
	m.read = reader{ctx: ctx, cancel: cancel, current: -1, message: "Đang tải mô tả…", images: make(map[string]image.Image)}
	return func() tea.Msg {
		data, err := source.Detail(ctx, key)
		return loaded{ctx, data, err}
	}
}
func (m *Model) nextImage() tea.Cmd {
	r := &m.read
	if len(r.pending) == 0 {
		return nil
	}
	f := r.pending[0]
	r.pending = r.pending[1:]
	ctx := r.ctx
	source := m.source.(detailSource)
	return func() tea.Msg {
		img, _ := source.Thumbnail(ctx, f)
		return thumbnail{ctx, f.ID, img}
	}
}
func (m *Model) renderReader() {
	r := &m.read
	if r.data.URL == "" {
		return
	}
	width := m.width
	if width >= 20 {
		width -= 4
	}
	r.doc = renderDocument(r.data, r.images, width)
}
func (m *Model) loaded(v loaded) tea.Cmd {
	if v.ctx != m.read.ctx {
		return nil
	}
	if v.err != nil {
		m.read.message = v.err.Error()
		return nil
	}
	m.read.message = ""
	m.read.data = v.data
	if lipgloss.ColorProfile() != termenv.Ascii {
		for _, f := range v.data.Files {
			if strings.HasPrefix(f.MimeType, "image/") && len(m.read.pending) < 12 {
				m.read.pending = append(m.read.pending, f)
			}
		}
	}
	m.renderReader()
	return m.nextImage()
}
func (m *Model) cycle(step int) {
	r := &m.read
	size := len(r.doc.links)
	if size == 0 {
		return
	}
	if r.current < 0 && step < 0 {
		r.current = 0
	}
	r.current = (r.current + step + size) % size
	m.offset = len(m.detailLines()) - len(r.doc.lines) + r.doc.links[r.current].row - 1
}
func (m *Model) openLink() tea.Cmd {
	r := &m.read
	target := r.data.URL
	if r.current >= 0 && r.current < len(r.doc.links) {
		target = r.doc.links[r.current].target
	}
	if safeURL(target) == "" {
		return nil
	}
	r.message = ""
	ctx := r.ctx
	return func() tea.Msg {
		command := "xdg-open"
		if os.Getenv("BROWSER") == "rex-open" || os.Getenv("REX_BLOCK") != "" {
			command = "rex-open"
		} else if runtime.GOOS == "darwin" {
			command = "open"
		} else if _, err := exec.LookPath("rex-open"); err == nil {
			command = "rex-open"
		}
		cmd := exec.CommandContext(ctx, command, target)
		for _, entry := range os.Environ() {
			if !strings.HasPrefix(entry, "JIRA_") {
				cmd.Env = append(cmd.Env, entry)
			}
		}
		return opened{ctx, cmd.Run()}
	}
}
