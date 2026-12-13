package main

import (
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"rex-jira/jira"
)

type settingsForm struct {
	inputs        [4]textinput.Model
	active, width int
	old           settings
	path, problem string
	saving, saved bool
}

type saveResult struct{ err error }

func newSettingsForm(path string, old settings) *settingsForm {
	m := &settingsForm{old: old, path: path}
	for i, placeholder := range []string{"https://ten-site.atlassian.net", "ban@example.com", "Dán API token", "Dán link hoặc ID board (tùy chọn)"} {
		field := textinput.New()
		field.Prompt = ""
		field.Placeholder = placeholder
		field.KeyMap.Paste.SetEnabled(false) // Clipboard belongs to the Rex client.
		m.inputs[i] = field
	}
	m.inputs[0].SetValue(old.URL)
	m.inputs[1].SetValue(old.Email)
	m.inputs[3].SetValue(old.BoardID)
	if old.URL != "" && old.Email != "" {
		m.active = 2
	}
	m.resize(56)
	return m
}

func (m *settingsForm) resize(w int) {
	m.width = max(10, min(68, w-2))
	for i := range m.inputs {
		f := &m.inputs[i]
		f.Width = m.width - 5
		f.SetCursor(f.Position())
	}
}

func (m *settingsForm) Init() tea.Cmd { return m.inputs[m.active].Focus() }

func (m *settingsForm) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch v := msg.(type) {
	case tea.WindowSizeMsg:
		m.resize(v.Width)
		return m, nil
	case saveResult:
		m.saving = false
		if v.err != nil {
			m.problem = v.err.Error()
			return m, nil
		}
		m.saved = true
		m.inputs[2].Reset()
		return m, tea.Quit
	case tea.KeyMsg:
		if m.saving {
			return m, nil
		}
		m.problem = ""
		if v.Paste {
			pasted := strings.TrimSpace(string(v.Runes))
			if strings.ContainsAny(pasted, "\r\n\t") {
				m.problem = "Chỉ dán một giá trị mỗi lần."
				return m, nil
			}
			if pasted == "" {
				return m, nil
			}
			if m.active == 2 || m.active == 3 {
				m.inputs[m.active].Reset()
			}
			v.Runes = []rune(pasted)
			msg = v
		} else {
			switch v.Type {
			case tea.KeyEsc, tea.KeyCtrlC:
				return m, tea.Quit
			case tea.KeyTab, tea.KeyShiftTab, tea.KeyUp, tea.KeyDown:
				step := 1
				if v.Type == tea.KeyShiftTab || v.Type == tea.KeyUp {
					step = len(m.inputs) - 1
				}
				m.inputs[m.active].Blur()
				m.active = (m.active + step) % len(m.inputs)
				return m, m.inputs[m.active].Focus()
			case tea.KeyCtrlV:
				m.problem = "Dùng ⌘V hoặc Paste into Pane trong Rex."
				return m, nil
			case tea.KeyEnter:
				raw := m.inputs[0].Value() + "\n" + m.inputs[1].Value() + "\n" + m.inputs[2].Value()
				s, err := parseSettings(strings.NewReader(raw), m.old)
				if err != nil {
					m.problem = err.Error()
					return m, nil
				}
				s.BoardID, err = jira.ParseBoard(s.URL, m.inputs[3].Value())
				if err != nil {
					m.problem = err.Error()
					return m, nil
				}
				m.saving = true
				path := m.path
				return m, func() tea.Msg { return saveResult{verifyAndStore(path, s)} }
			}
		}
	}
	var cmd tea.Cmd
	m.inputs[m.active], cmd = m.inputs[m.active].Update(msg)
	return m, cmd
}

func (m *settingsForm) View() string {
	if m.saved {
		return ""
	}
	accent := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("81"))
	dim := lipgloss.NewStyle().Foreground(lipgloss.Color("245"))
	var b strings.Builder
	b.WriteString(accent.Render(" Jira  /  Cấu hình") + "\n")
	for i, label := range []string{"URL Jira", "Email", "API token", "Board Jira"} {
		f := m.inputs[i]
		marker := "  "
		if i == 2 {
			if n := utf8.RuneCountInString(f.Value()); n > 0 {
				label += fmt.Sprintf(" · %d ký tự", n)
			}
			if m.old.Token != "" && strings.TrimSuffix(strings.TrimSpace(m.inputs[0].Value()), "/") == m.old.URL && strings.TrimSpace(m.inputs[1].Value()) == m.old.Email {
				f.Placeholder = "Để trống để giữ token cũ"
			}
		}
		if i == m.active {
			marker = accent.Render("› ")
			label = accent.Render(label)
		} else {
			label = dim.Render(label)
		}
		b.WriteString("\n" + marker + label + "\n  " + f.View() + "\n")
	}
	status := accent.Render("Enter  Kiểm tra và lưu")
	if m.saving {
		status = "Đang xác thực với Jira…"
	} else if m.problem != "" {
		status = lipgloss.NewStyle().Foreground(lipgloss.Color("203")).Render(m.problem)
	}
	wrap := lipgloss.NewStyle().Width(m.width)
	return b.String() + "\n " + wrap.Render(status) + "\n " + wrap.Render(dim.Render("Tab  Đổi ô   ⌘V  Dán   Esc  Hủy"))
}

func editSettings() (bool, error) {
	path, err := credentialPath()
	if err != nil {
		return false, err
	}
	old, err := loadSettings(path)
	if err != nil {
		return false, err
	}
	m := newSettingsForm(path, old)
	_, err = tea.NewProgram(m, tea.WithAltScreen()).Run()
	return m.saved, err
}
