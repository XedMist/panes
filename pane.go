package panes

import (
	tea "github.com/charmbracelet/bubbletea"
)

type pane struct {
	model  tea.Model
	x, y   int
	width  int
	height int
	active bool
	styles Styles
}

// Better API
func Pane(model tea.Model) *pane {
	return NewPaneWithStyles(model, DefaultStyles())
}

func NewPane(model tea.Model) *pane {
	return NewPaneWithStyles(model, DefaultStyles())
}

func NewPaneWithStyles(model tea.Model, styles Styles) *pane {
	return &pane{model: model, styles: styles}
}

func (p *pane) Layout(x, y, width, height int) tea.Cmd {
	p.x, p.y = x, y
	p.width, p.height = max(0, width-2), max(0, height-2)

	msg := tea.WindowSizeMsg{Width: max(0, width-2), Height: max(0, height-2)}
	var cmd tea.Cmd
	p.model, cmd = p.model.Update(msg)
	return cmd
}

func (p *pane) Render() string {
	view := p.model.View()

	if p.active {
		style := p.styles.ActiveStyle.Width(p.width).Height(p.height)
		return style.Render(view)
	}
	style := p.styles.InactiveStyle.Width(p.width).Height(p.height)
	return style.Render(view)
}

func (p *pane) Update(msg tea.Msg) (tea.Cmd, bool) {
	if !p.active {
		return nil, false
	}

	var cmd tea.Cmd
	p.model, cmd = p.model.Update(msg)
	return cmd, true
}

func (p *pane) ContainsPoint(x, y int) bool {
	return x >= p.x && x < p.x+p.width &&
		y >= p.y && y < p.y+p.height
}

func (p *pane) Focus() tea.Cmd {
	p.active = true
	if f, ok := p.model.(Focusable); ok {
		return f.Focus()
	}
	return nil
}

func (p *pane) Blur() {
	p.active = false
	if f, ok := p.model.(Focusable); ok {
		f.Blur()
	}
}
