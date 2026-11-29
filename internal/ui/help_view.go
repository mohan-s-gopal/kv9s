package ui

import (
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

// HelpView represents the help view
type HelpView struct {
	flex *tview.Flex
	text *tview.TextView
}

// NewHelpView creates a new help view
func NewHelpView() *HelpView {
	view := &HelpView{}
	view.setupUI()
	return view
}

// setupUI initializes the UI components
func (v *HelpView) setupUI() {
	v.text = tview.NewTextView().
		SetDynamicColors(true).
		SetWrap(false).
		SetTextAlign(tview.AlignLeft)

	v.text.SetBorder(true).
		SetTitle("Help")

	// Set up input capture to pass through global navigation keys
	v.text.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		// Let all keys pass through to global handler
		return event
	})

	helpText := `[yellow]Views[white]
  [yellow]1[white]..............Keys view
  [yellow]2[white]..............Info view
  [yellow]3[white]..............Monitor view
  [yellow]4[white]..............CLI view
  [yellow]5[white]..............Config view
  [yellow]6[white]..............Help view

[yellow]Keys View[white]
  [yellow]/[white]..............Focus filter (filters as you type)
  [yellow]Tab[white]............Cycle focus
  [yellow]Enter[white]..........View key details
  [yellow]r[white]..............Reload keys
  [yellow]e[white]..............Edit string value (read-write)
  [yellow]d[white]..............Delete key (read-write)
  [yellow]t[white]..............Set/remove TTL (read-write)
  [yellow]Ctrl+L[white].........Clear filter

[yellow]Monitor View[white]
  [yellow]s[white]..............Start/stop monitoring
  [yellow]d[white]..............Cycle refresh rate
  [yellow]c[white]..............Clear screen
  [yellow]r[white]..............Refresh

[yellow]CLI View[white]
  [yellow]Enter[white]..........Execute command
  [yellow]Up/Down[white]........Command history
  [yellow]Tab[white]............Switch input/output focus
  [yellow]Ctrl+L[white].........Clear output

[yellow]Global[white]
  [yellow]m[white]..............Toggle read-only / read-write
  [yellow]Esc[white]............Back to Keys view
  [yellow]?[white]..............Show/hide help modal
  [yellow]Ctrl+R[white].........Refresh current view
  [yellow]Ctrl+C[white].........Quit`

	v.text.SetText(helpText)

	v.flex = tview.NewFlex().
		AddItem(nil, 0, 1, false).
		AddItem(v.text, 70, 1, true).
		AddItem(nil, 0, 1, false)
}

// GetComponent returns the view's main component
func (v *HelpView) GetComponent() tview.Primitive {
	return v.flex
}
