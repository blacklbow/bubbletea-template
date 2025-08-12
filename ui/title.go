package ui

import (
	"strings"

	tea "github.com/charmbracelet/bubbletea"
)

type Title struct {
	width  int
	height int
	ready  bool
}

func NewTitle() *Title { return &Title{} }

func (m *Title) Init() tea.Cmd { return nil }

func (m *Title) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
		m.ready = true
		return m, nil

	case tea.KeyMsg:
		switch msg.String() {
		case "enter":
			return m, func() tea.Msg { return GoToSplitMsg{} }
		case "q", "ctrl+c":
			return m, tea.Quit
		}
	}
	return m, nil
}

func (m *Title) View() string {
	lines := []string{
		titleStyle.Render("サンプルTUI：タイトル画面"),
		"",
		"このアプリは、タイトル → 分割レイアウト（左右）へ遷移します。",
		"",
		hintStyle.Render("Enter: スタート / q: 終了"),
	}
	return rootPadding.Render(strings.Join(lines, "\n"))
}
