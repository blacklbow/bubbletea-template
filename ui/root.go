package ui

import tea "github.com/charmbracelet/bubbletea"

type screen int

// iota is used to create a sequence of constants
const (
	screenTitle screen = iota // 0
	screenSplit               // 1
)

// Root is the main UI structure that holds the current screen and its components.
type Root struct {
	active screen // active screen

	// components
	title *Title
	split *Split

	// state
	ready  bool
	width  int
	height int
}

// constructor
func NewRoot() Root {
	return Root{
		active: screenTitle,
		title:  NewTitle(),
		split:  NewSplit(),
	}
}

func (r Root) Init() tea.Cmd { return nil }

func (r Root) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	// handle window size messages
	case tea.WindowSizeMsg:
		r.width = msg.Width
		r.height = msg.Height
		r.ready = true
		// notify components of the new size
		_, _ = r.title.Update(msg)
		_, _ = r.split.Update(msg)
		return r, nil

	// handle screen change messages
	case GoToSplitMsg:
		r.active = screenSplit
		return r, nil
	case GoToTitleMsg:
		r.active = screenTitle
		return r, nil
	}

	// delegate to the active screen's update method
	switch r.active {
	case screenTitle:
		next, cmd := r.title.Update(msg)
		r.title = next.(*Title)
		return r, cmd
	case screenSplit:
		next, cmd := r.split.Update(msg)
		r.split = next.(*Split)
		return r, cmd
	default:
		return r, nil
	}
}

func (r Root) View() string {
	if !r.ready {
		return "Loading..."
	}
	switch r.active {
	case screenTitle:
		return r.title.View()
	case screenSplit:
		return r.split.View()
	default:
		return ""
	}
}

// change active screen msg
type GoToSplitMsg struct{}
type GoToTitleMsg struct{}
