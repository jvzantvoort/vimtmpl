package main

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/widget"
)

// Fyne delivers key events to the focused widget instead of the canvas, so
// each focusable widget in the window is wrapped to route Escape to the
// window's quit handler. Ctrl+S is a main-menu shortcut, which Fyne
// triggers regardless of focus.

// escEntry is a widget.Entry that calls onEsc when Escape is pressed.
type escEntry struct {
	widget.Entry
	onEsc func()
}

func newEscEntry(onEsc func()) *escEntry {
	e := &escEntry{onEsc: onEsc}
	e.ExtendBaseWidget(e)
	return e
}

// TypedKey implements fyne.Focusable.
func (e *escEntry) TypedKey(ev *fyne.KeyEvent) {
	if ev.Name == fyne.KeyEscape && e.onEsc != nil {
		e.onEsc()
		return
	}
	e.Entry.TypedKey(ev)
}

// escSelect is a widget.Select that calls onEsc when Escape is pressed.
type escSelect struct {
	widget.Select
	onEsc func()
}

func newEscSelect(options []string, changed func(string), onEsc func()) *escSelect {
	s := &escSelect{onEsc: onEsc}
	s.Options = options
	s.OnChanged = changed
	s.ExtendBaseWidget(s)
	return s
}

// TypedKey implements fyne.Focusable.
func (s *escSelect) TypedKey(ev *fyne.KeyEvent) {
	if ev.Name == fyne.KeyEscape && s.onEsc != nil {
		s.onEsc()
		return
	}
	s.Select.TypedKey(ev)
}

// escCheck is a widget.Check that calls onEsc when Escape is pressed.
type escCheck struct {
	widget.Check
	onEsc func()
}

func newEscCheck(label string, changed func(bool), onEsc func()) *escCheck {
	c := &escCheck{onEsc: onEsc}
	c.Text = label
	c.OnChanged = changed
	c.ExtendBaseWidget(c)
	return c
}

// TypedKey implements fyne.Focusable.
func (c *escCheck) TypedKey(ev *fyne.KeyEvent) {
	if ev.Name == fyne.KeyEscape && c.onEsc != nil {
		c.onEsc()
		return
	}
	c.Check.TypedKey(ev)
}
