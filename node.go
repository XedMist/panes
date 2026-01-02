package panes

import tea "github.com/charmbracelet/bubbletea"

// Direction of split
type Direction int

const (
	Horizontal Direction = iota // splits top/bottom
	Vertical                    // splits left/right
)

// Node is either a Split or a Pane
type Node interface {
	// Calculate size and update all children
	Layout(x, y, width, height int) tea.Cmd

	// Render the node
	Render() string

	// Update with a message (returns if it handled it)
	Update(msg tea.Msg) (tea.Cmd, bool)

	// Check if this node or its children contain the point
	ContainsPoint(x, y int) bool
}
