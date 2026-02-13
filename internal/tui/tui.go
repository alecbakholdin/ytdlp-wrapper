package tui

import (
	"github.com/charmbracelet/bubbles/help"
	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/bubbles/textarea"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type KeyMap struct {
	Quit   key.Binding
	Submit key.Binding
}

func (k KeyMap) ShortHelp() []key.Binding {
	return []key.Binding{k.Submit, k.Quit}
}

func (k KeyMap) FullHelp() [][]key.Binding {
	return [][]key.Binding{{k.Submit, k.Quit}}
}

var DefaultKeyMap KeyMap = KeyMap{
	Quit: key.NewBinding(
		key.WithKeys("ctrl+c"),
		key.WithHelp("ctrl+c", "Quit"),
	),
	Submit: key.NewBinding(
		key.WithKeys("ctrl+d"),
		key.WithHelp("ctrl+d", "Submit"),
	),
}

type Model struct {
	tsvContents textarea.Model
	helpKeys    help.Model
	keys        KeyMap
}

func New() Model {
	ta := textarea.New()
	ta.Placeholder = "Paste your tab-separated table here"
	ta.Focus()
	ta.FocusedStyle.CursorLine = lipgloss.NewStyle()

	h := help.New()

	return Model{
		tsvContents: ta,
		keys:        DefaultKeyMap,
		helpKeys:    h,
	}
}

func (m Model) Init() tea.Cmd {
	return textarea.Blink
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmds []tea.Cmd
	var cmd tea.Cmd

	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.tsvContents.SetWidth(msg.Width - 4)
	case tea.KeyMsg:
		switch {
		case key.Matches(msg, DefaultKeyMap.Quit):
			return m, tea.Quit
		case key.Matches(msg, DefaultKeyMap.Submit):
			return m, tea.Quit
		}
	}
	m.tsvContents, cmd = m.tsvContents.Update(msg)
	cmds = append(cmds, cmd)
	return m, tea.Batch(cmds...)
}

func (m Model) View() string {
	return m.tsvContents.View() + m.helpKeys.View(m.keys)
}
