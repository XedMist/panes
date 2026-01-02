package main

import (
	"fmt"
	"strings"

	"github.com/XedMist/panes"
	"github.com/charmbracelet/bubbles/list"
	"github.com/charmbracelet/bubbles/textarea"
	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type listItem struct {
	title, desc string
}

func (i listItem) Title() string       { return i.title }
func (i listItem) Description() string { return i.desc }
func (i listItem) FilterValue() string { return i.title }

type ListPane struct {
	list   list.Model
	width  int
	height int
}

func NewListPane() *ListPane {
	items := []list.Item{
		listItem{title: "Bubble Tea", desc: "The fun, functional TUI framework"},
		listItem{title: "Lip Gloss", desc: "Style definitions for nice terminal layouts"},
		listItem{title: "Bubbles", desc: "Common UI components for Bubble Tea"},
		listItem{title: "Wish", desc: "SSH apps made easy"},
		listItem{title: "Gum", desc: "A tool for glamorous shell scripts"},
	}

	delegate := list.NewDefaultDelegate()
	l := list.New(items, delegate, 0, 0)
	l.Title = "Charm Libraries"
	l.SetShowStatusBar(false)
	l.SetShowHelp(false)

	return &ListPane{list: l}
}

func (p *ListPane) Init() tea.Cmd { return nil }

func (p *ListPane) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		p.width = msg.Width
		p.height = msg.Height
		p.list.SetSize(msg.Width, msg.Height)
		return p, nil
	}

	var cmd tea.Cmd
	p.list, cmd = p.list.Update(msg)
	return p, cmd
}

func (p *ListPane) View() string {
	return p.list.View()
}

func (p *ListPane) Focus() tea.Cmd { return nil }
func (p *ListPane) Blur()          {}

type EditorPane struct {
	textarea textarea.Model
	title    string
}

func NewEditorPane(title, placeholder string) *EditorPane {
	ta := textarea.New()
	ta.Placeholder = placeholder
	ta.ShowLineNumbers = true

	return &EditorPane{
		textarea: ta,
		title:    title,
	}
}

func (p *EditorPane) Init() tea.Cmd {
	return textarea.Blink
}

func (p *EditorPane) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		p.textarea.SetWidth(msg.Width)
		p.textarea.SetHeight(msg.Height - 1)
		return p, nil
	}

	var cmd tea.Cmd
	p.textarea, cmd = p.textarea.Update(msg)
	return p, cmd
}

func (p *EditorPane) View() string {
	titleStyle := lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("205"))

	return titleStyle.Render(p.title) + "\n" + p.textarea.View()
}

func (p *EditorPane) Focus() tea.Cmd {
	return p.textarea.Focus()
}

func (p *EditorPane) Blur() {
	p.textarea.Blur()
}

type PreviewPane struct {
	viewport viewport.Model
	content  string
	ready    bool
}

func NewPreviewPane() *PreviewPane {
	content := `# Panes Library

A flexible pane layout manager for Bubble Tea applications.

## Features

• Split layouts (horizontal & vertical)
• Nested splits for complex layouts
• Keyboard navigation between panes
• Focus management with visual feedback
• Customizable styles and keybindings

## Navigation

Use these keys to navigate between panes:

  Tab / Shift+Tab    Cycle through panes
  Ctrl+h / Ctrl+←    Move focus left
  Ctrl+l / Ctrl+→    Move focus right
  Ctrl+k / Ctrl+↑    Move focus up
  Ctrl+j / Ctrl+↓    Move focus down
  Ctrl+c             Quit

## Architecture

The layout is built using a tree structure:

  ┌─────────────────────────────────────┐
  │              Split                  │
  │   ┌─────────────┬─────────────┐     │
  │   │    Pane     │    Split    │     │
  │   │             │  ┌───────┐  │     │
  │   │             │  │ Pane  │  │     │
  │   │             │  ├───────┤  │     │
  │   │             │  │ Pane  │  │     │
  │   │             │  └───────┘  │     │
  │   └─────────────┴─────────────┘     │
  └─────────────────────────────────────┘

Scroll down for more content...

━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━

Lorem ipsum dolor sit amet, consectetur adipiscing elit.
Sed do eiusmod tempor incididunt ut labore et dolore magna aliqua.
Ut enim ad minim veniam, quis nostrud exercitation ullamco laboris.

Duis aute irure dolor in reprehenderit in voluptate velit esse.
Cillum dolore eu fugiat nulla pariatur. Excepteur sint occaecat.
Cupidatat non proident, sunt in culpa qui officia deserunt mollit.
`
	return &PreviewPane{content: content}
}

func (p *PreviewPane) Init() tea.Cmd { return nil }

func (p *PreviewPane) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		if !p.ready {
			p.viewport = viewport.New(msg.Width, msg.Height)
			p.viewport.SetContent(p.content)
			p.ready = true
		} else {
			p.viewport.Width = msg.Width
			p.viewport.Height = msg.Height
		}
		return p, nil
	}

	var cmd tea.Cmd
	p.viewport, cmd = p.viewport.Update(msg)
	return p, cmd
}

func (p *PreviewPane) View() string {
	if !p.ready {
		return "Loading..."
	}
	return p.viewport.View()
}

func (p *PreviewPane) Focus() tea.Cmd { return nil }
func (p *PreviewPane) Blur()          {}

type StatusPane struct {
	width  int
	height int
}

func NewStatusPane() *StatusPane {
	return &StatusPane{}
}

func (p *StatusPane) Init() tea.Cmd { return nil }

func (p *StatusPane) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		p.width = msg.Width
		p.height = msg.Height
		return p, nil
	}
	return p, nil
}

func (p *StatusPane) View() string {
	titleStyle := lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("86"))

	infoStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("241"))

	keyStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("229"))

	valStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("255"))

	var b strings.Builder
	b.WriteString(titleStyle.Render("Status"))
	b.WriteString("\n\n")

	info := []struct{ key, val string }{
		{"Panes", "4"},
		{"Layout", "Nested Split"},
		{"Focus", "Tab/Arrow keys"},
	}

	for _, i := range info {
		b.WriteString(keyStyle.Render(i.key + ": "))
		b.WriteString(valStyle.Render(i.val))
		b.WriteString("\n")
	}

	b.WriteString("\n")
	b.WriteString(infoStyle.Render("Press Ctrl+C to quit"))

	return b.String()
}

func (p *StatusPane) Focus() tea.Cmd { return nil }
func (p *StatusPane) Blur()          {}

// Layout structure:
// ┌──────────────────┬──────────────────┐
// │    List (30%)    │   Editor (70%)   │
// ├──────────────────┴──────────────────┤
// │  Preview (60%)   │   Status (40%)   │
// └──────────────────┴──────────────────┘
func main() {
	listPane := panes.Pane(NewListPane())
	editorPane := panes.Pane(NewEditorPane("Editor", "Type something here..."))
	previewPane := panes.Pane(NewPreviewPane())
	statusPane := panes.Pane(NewStatusPane())

	topRow := panes.VSplit(0.3, listPane, editorPane)
	bottomRow := panes.VSplit(0.6, previewPane, statusPane)
	layout := panes.HSplit(0.6, topRow, bottomRow)

	p := tea.NewProgram(panes.New(layout), tea.WithAltScreen())

	if _, err := p.Run(); err != nil {
		fmt.Println("Error running program:", err)
	}
}
