package ui

import (
	"strings"

	"github.com/charmbracelet/bubbles/list"
	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type focusPane int

const (
	focusLeft focusPane = iota
	focusRight
)

// List のアイテム
type item struct{ title, desc string }

func (i item) Title() string       { return i.title }
func (i item) Description() string { return i.desc }
func (i item) FilterValue() string { return i.title }

type Split struct {
	width, height int
	ready         bool

	left  list.Model
	right viewport.Model
	focus focusPane
}

// constructor
func NewSplit() *Split {
	items := []list.Item{
		item{"はじめに", "Bubble Tea + Bubbles + Lip Gloss で構築。"},
		item{"レイアウト", "左右分割（左：リスト／右：詳細）。"},
		item{"操作", "↑/↓: 移動, Enter: 決定, Tab: フォーカス切替, Esc: タイトルへ"},
		item{"サイズ", "WindowSizeMsgで各ペインを再計算。"},
		item{"拡張", "タブ、ステータスバー、3分割など容易。"},
	}
	delegate := list.NewDefaultDelegate()
	l := list.New(items, delegate, 0, 0)
	l.Title = "メニュー"
	l.SetShowStatusBar(false)
	l.SetFilteringEnabled(false)
	l.SetShowHelp(false)

	vp := viewport.Model{}

	m := &Split{
		left:  l,
		right: vp,
		focus: focusLeft,
	}
	m.updateRightContentFromSelection()
	return m
}

func (m *Split) Init() tea.Cmd { return nil }

// Update メッセージを処理
func (m *Split) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
		m.ready = true
		m.ensureLayout()
		return m, nil

	case tea.KeyMsg:
		switch msg.String() {
		case "q", "ctrl+c":
			return m, tea.Quit
		case "esc":
			return m, func() tea.Msg { return GoToTitleMsg{} }
		case "tab":
			if m.focus == focusLeft {
				m.focus = focusRight
			} else {
				m.focus = focusLeft
			}
			return m, nil
		case "enter":
			if m.focus == focusLeft {
				m.updateRightContentFromSelection()
				return m, nil
			}
		}
	}

	// サブモデルに配信
	if m.focus == focusLeft {
		var cmd tea.Cmd
		m.left, cmd = m.left.Update(msg)
		if _, ok := msg.(tea.KeyMsg); ok {
			m.updateRightContentFromSelection()
		}
		return m, cmd
	} else {
		var cmd tea.Cmd
		m.right, cmd = m.right.Update(msg)
		return m, cmd
	}
}

// ビューのレンダリング
func (m *Split) View() string {
	if !m.ready {
		return "Loading..."
	}

	// フォーカスで枠色
	lbox := boxStyle
	rbox := boxStyle
	if m.focus == focusLeft {
		lbox = boxStyleFocused
	} else {
		rbox = boxStyleFocused
	}

	left := lbox.Render(m.left.View())
	right := rbox.Render(m.right.View())
	row := lipgloss.JoinHorizontal(lipgloss.Top, left, right)
	footer := hintStyle.Render("Esc: タイトルへ / Tab: フォーカス切替 / q: 終了")

	return rootPadding.Render(row + "\n\n" + footer)
}

// レイアウトの計算
func (m *Split) ensureLayout() {
	if !m.ready || m.width == 0 || m.height == 0 {
		return
	}
	innerW := m.width - rootPadding.GetHorizontalPadding()
	innerH := m.height - rootPadding.GetVerticalPadding()*3

	leftW := int(float64(innerW) * 0.3)
	rightW := innerW - leftW - 8

	m.left.SetSize(leftW, innerH)
	m.right.Width = rightW
	m.right.Height = innerH
}

// 更新右側の内容を選択されたアイテムに基づいて更新
func (m *Split) updateRightContentFromSelection() {
	if len(m.left.Items()) == 0 {
		m.right.SetContent("")
		return
	}
	it, _ := m.left.SelectedItem().(item)
	sb := strings.Builder{}
	sb.WriteString(lipgloss.NewStyle().Bold(true).Render("詳細") + "\n\n")
	sb.WriteString(lipgloss.NewStyle().Faint(true).Render("選択中: "))
	sb.WriteString(it.title + "\n\n")
	sb.WriteString(it.desc + "\n\n")
	sb.WriteString(hintStyle.Render("↑/↓で移動、Enterで更新、Tabでフォーカス切替"))
	m.right.SetContent(sb.String())
}
