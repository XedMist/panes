package panes

import (
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// Split divides space between two children
type Split struct {
	direction Direction
	ratio     float64 // 0.0 to 1.0, how much space first child gets

	first  Node
	second Node

	x, y   int
	width  int
	height int
}

func NewSplit(dir Direction, ratio float64, first, second Node) *Split {
	return &Split{
		direction: dir,
		ratio:     ratio,
		first:     first,
		second:    second,
	}
}

func VSplit(ratio float64, first, second Node) *Split {
	return &Split{
		direction: Vertical,
		ratio:     ratio,
		first:     first,
		second:    second,
	}
}

func HSplit(ratio float64, first, second Node) *Split {
	return &Split{
		direction: Horizontal,
		ratio:     ratio,
		first:     first,
		second:    second,
	}
}

func (s *Split) Layout(x, y, width, height int) tea.Cmd {
	s.x, s.y = x, y
	s.width, s.height = width, height

	var cmds []tea.Cmd

	if s.direction == Vertical {
		// Split left/right
		splitPos := int(float64(width) * s.ratio)

		if cmd := s.first.Layout(x, y, splitPos, height); cmd != nil {
			cmds = append(cmds, cmd)
		}

		if cmd := s.second.Layout(x+splitPos, y, width-splitPos, height); cmd != nil {
			cmds = append(cmds, cmd)
		}

	} else {
		// Split top/bottom
		splitPos := int(float64(height) * s.ratio)

		if cmd := s.first.Layout(x, y, width, splitPos); cmd != nil {
			cmds = append(cmds, cmd)
		}

		if cmd := s.second.Layout(x, y+splitPos, width, height-splitPos); cmd != nil {
			cmds = append(cmds, cmd)
		}
	}

	return tea.Batch(cmds...)
}

func (s *Split) Render() string {
	first := s.first.Render()
	second := s.second.Render()

	if s.direction == Vertical {
		return lipgloss.JoinHorizontal(lipgloss.Top, first, second)
	} else {
		return lipgloss.JoinVertical(lipgloss.Left, first, second)
	}
}

func (s *Split) Update(msg tea.Msg) (tea.Cmd, bool) {
	// Try first child
	if cmd, handled := s.first.Update(msg); handled {
		return cmd, true
	}

	// Try second child
	return s.second.Update(msg)
}

func (s *Split) ContainsPoint(x, y int) bool {
	return s.first.ContainsPoint(x, y) || s.second.ContainsPoint(x, y)
}
