# panes

A flexible, composable pane layout manager for [Bubble Tea](https://github.com/charmbracelet/bubbletea) applications.
Create split layouts with automatic focus management and intuitive keyboard navigation.

## Installation

```bash
go get github.com/XedMist/panes
```

## Quick Start

```go
package main

import (
    "github.com/XedMist/panes"
    tea "github.com/charmbracelet/bubbletea"
)

func main() {
    // Wrap your existing Bubble Tea models in panes
    left := panes.Pane(myLeftModel)
    right := panes.Pane(myRightModel)

    // Create a split layout:
    // Vertical split means the line is vertical (left/right)
    layout := panes.VSplit(0.5, left, right)

    // Run the program with the layout manager
    p := tea.NewProgram(panes.New(layout), tea.WithAltScreen())
    p.Run()
}
```

## Features

- **Split Layouts**: Easily create horizontal and vertical splits.
- **Composition**: Nest splits indefinitely to create complex grids.
- **Focus Management**: Built-in support for cycling focus (Tab/Shift+Tab) and directional navigation (Arrow keys/Vim keys).
- **Non-Intrusive**: Wraps standard `tea.Model` components.
- **Customizable**: Override default styles and keybindings.

## Layouts

The library provides three main constructors for layouts:

- `panes.Pane(model)`: Wraps a model in a pane.
- `panes.VSplit(ratio, left, right)`: Splits two nodes vertically (left/right).
- `panes.HSplit(ratio, top, bottom)`: Splits two nodes horizontally (top/bottom).

### Nested Layout Example

You can compose splits to create complex UIs.

```go
//  ┌──────────────────┬──────────────────┐
//  │    List (30%)    │   Editor (70%)   │
//  ├──────────────────┴──────────────────┤
//  │  Preview (60%)   │   Status (40%)   │
//  └──────────────────┴──────────────────┘

top := panes.VSplit(0.3, listPane, editorPane)
bottom := panes.VSplit(0.6, previewPane, statusPane)
mainLayout := panes.HSplit(0.6, top, bottom)
```

## Focus Management

To handle focus events in your models (e.g., to blink a cursor or highlight a selected item), implement the `Focusable` interface:

```go
type Focusable interface {
    Focus() tea.Cmd
    Blur()
}
```

When a user navigates to a pane, `Focus()` is called. When they leave, `Blur()` is called.

## Keybindings

Default navigation bindings are intuitive and Vim-friendly:

| Action | Key | Alternate |
|--------|-----|-----------|
| **Next Pane** | `Tab` | |
| **Prev Pane** | `Shift+Tab` | |
| **Move Left** | `Ctrl+h` | `Ctrl+←` |
| **Move Right** | `Ctrl+l` | `Ctrl+→` |
| **Move Up** | `Ctrl+k` | `Ctrl+↑` |
| **Move Down** | `Ctrl+j` | `Ctrl+↓` |
| **Quit** | `Ctrl+c` | |

## API Reference

### Constructors

#### `func Pane(m tea.Model) *Pane`
Wraps a Bubble Tea model in a generic pane using default styles.

#### `func VSplit(ratio float64, left, right Node) *Split`
Creates a vertical split (children arranged left-to-right). `ratio` (0.0-1.0) defines the width of the left child.

#### `func HSplit(ratio float64, top, bottom Node) *Split`
Creates a horizontal split (children arranged top-to-bottom). `ratio` (0.0-1.0) defines the height of the top child.

#### `func New(root Node) Model`
Initializes the main manager model with your layout.

### Configuration

You can customize the look and feel by modifying `panes.DefaultStyles()` or creating your own `Styles` struct.

```go
type Styles struct {
    ActiveBorder   lipgloss.Border
    InactiveBorder lipgloss.Border
    ActiveStyle    lipgloss.Style
    InactiveStyle  lipgloss.Style
}
```

## License

MIT
