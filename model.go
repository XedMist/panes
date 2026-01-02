package panes

import (
	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type Styles struct {
	ActiveBorder   lipgloss.Border
	InactiveBorder lipgloss.Border

	ActiveStyle   lipgloss.Style
	InactiveStyle lipgloss.Style
}

func DefaultStyles() Styles {
	b := lipgloss.RoundedBorder()
	return Styles{
		ActiveStyle:    lipgloss.NewStyle().Border(b).BorderForeground(lipgloss.Color("228")),
		InactiveStyle:  lipgloss.NewStyle().Border(b).BorderForeground(lipgloss.Color("63")),
		ActiveBorder:   b,
		InactiveBorder: b,
	}
}

type KeyMap struct {
	Next key.Binding
	Prev key.Binding
	Quit key.Binding

	Up    key.Binding
	Down  key.Binding
	Left  key.Binding
	Right key.Binding
}

func DefaultKeyMap() KeyMap {
	return KeyMap{
		Next: key.NewBinding(key.WithKeys("tab")),
		Prev: key.NewBinding(key.WithKeys("shift+tab")),
		Quit: key.NewBinding(key.WithKeys("ctrl+c")),

		Up:    key.NewBinding(key.WithKeys("ctrl+k", "ctrl+up")),
		Down:  key.NewBinding(key.WithKeys("ctrl+j", "ctrl+down")),
		Left:  key.NewBinding(key.WithKeys("ctrl+h", "ctrl+left")),
		Right: key.NewBinding(key.WithKeys("ctrl+l", "ctrl+right")),
	}
}

type Focusable interface {
	Focus() tea.Cmd
	Blur()
}

type Model struct {
	root      Node
	allPanes  []*pane
	activeIdx int

	keyMap KeyMap
}

func New(root Node) Model {
	panes := collectPanes(root)

	if len(panes) > 0 {
		panes[0].active = true
	}

	return Model{
		root:      root,
		allPanes:  panes,
		activeIdx: 0,
		keyMap:    DefaultKeyMap(),
	}
}

func collectPanes(node Node) []*pane {
	switch n := node.(type) {
	case *pane:
		return []*pane{n}
	case *Split:
		first := collectPanes(n.first)
		second := collectPanes(n.second)
		return append(first, second...)
	}
	return nil
}

func (m Model) Init() tea.Cmd {
	var cmds []tea.Cmd
	for _, pane := range m.allPanes {
		if cmd := pane.model.Init(); cmd != nil {
			cmds = append(cmds, cmd)
		}
	}
	cmd := m.allPanes[0].Focus()
	cmds = append(cmds, cmd)
	return tea.Batch(cmds...)
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		return m.handleKey(msg)

	case tea.WindowSizeMsg:
		cmd := m.root.Layout(0, 0, msg.Width, msg.Height)
		return m, cmd
	}

	cmd, _ := m.root.Update(msg)
	return m, cmd
}

func (m Model) handleKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch {
	case key.Matches(msg, m.keyMap.Quit):
		return m, tea.Quit

	case key.Matches(msg, m.keyMap.Next):
		m.allPanes[m.activeIdx].Blur()
		m.activeIdx = (m.activeIdx + 1) % len(m.allPanes)
		cmd := m.allPanes[m.activeIdx].Focus()
		return m, cmd

	case key.Matches(msg, m.keyMap.Prev):
		m.allPanes[m.activeIdx].Blur()
		m.activeIdx--
		if m.activeIdx < 0 {
			m.activeIdx = len(m.allPanes) - 1
		}
		cmd := m.allPanes[m.activeIdx].Focus()
		return m, cmd

	case key.Matches(msg, m.keyMap.Up):
		return m.moveFocus(Horizontal, false)

	case key.Matches(msg, m.keyMap.Down):
		return m.moveFocus(Horizontal, true)

	case key.Matches(msg, m.keyMap.Left):
		return m.moveFocus(Vertical, false)

	case key.Matches(msg, m.keyMap.Right):
		return m.moveFocus(Vertical, true)

	default:
		cmd, _ := m.root.Update(msg)
		return m, cmd
	}
}

func (m Model) View() string {
	return m.root.Render()
}

func (m Model) findPaneInDirection(dir Direction, positive bool) int {
	if len(m.allPanes) == 0 || m.activeIdx < 0 {
		return -1
	}

	current := m.allPanes[m.activeIdx]
	bestIdx := -1
	bestDist := int(^uint(0) >> 1) // max int

	for i, pane := range m.allPanes {
		if i == m.activeIdx {
			continue
		}

		var inDirection bool
		var primaryDist int
		var overlap int

		switch dir {
		case Horizontal: // Up/Down
			if positive { // Down
				inDirection = pane.y >= current.y+current.height
				primaryDist = pane.y - (current.y + current.height)
			} else { // Up
				inDirection = pane.y+pane.height <= current.y
				primaryDist = current.y - (pane.y + pane.height)
			}
			// Calculate horizontal overlap
			overlap = min(current.x+current.width, pane.x+pane.width) -
				max(current.x, pane.x)

		case Vertical: // Left/Right
			if positive { // Right
				inDirection = pane.x >= current.x+current.width
				primaryDist = pane.x - (current.x + current.width)
			} else { // Left
				inDirection = pane.x+pane.width <= current.x
				primaryDist = current.x - (pane.x + pane.width)
			}
			// Calculate vertical overlap
			overlap = min(current.y+current.height, pane.y+pane.height) -
				max(current.y, pane.y)
		}

		if !inDirection || overlap <= 0 {
			continue
		}

		// Prefer panes with more overlap, then closer distance
		score := primaryDist*1000 - overlap

		if score < bestDist {
			bestDist = score
			bestIdx = i
		}
	}

	return bestIdx
}

func (m Model) moveFocus(dir Direction, positive bool) (tea.Model, tea.Cmd) {
	idx := m.findPaneInDirection(dir, positive)
	if idx == -1 {
		return m, nil
	}

	m.allPanes[m.activeIdx].Blur()
	m.activeIdx = idx
	cmd := m.allPanes[m.activeIdx].Focus()
	return m, cmd
}
