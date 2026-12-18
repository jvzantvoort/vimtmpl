package main

import (
	"fmt"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

// ui holds the widgets and state of the main window.
type ui struct {
	app    fyne.App
	window fyne.Window

	filename    *escEntry
	template    *escSelect
	switchBox   *fyne.Container
	status      *widget.Label
	generateBtn *widget.Button

	langs    []string
	switches []switchItem

	// written is the path of the generated file, set on success so the
	// editor can be opened once the GUI has shut down.
	written string
}

// appID identifies vimtmpl-gui to Fyne (preferences, storage).
const appID = "com.github.jvzantvoort.vimtmpl-gui"

// newApp creates the Fyne application used by vimtmpl-gui.
func newApp() fyne.App {
	return app.NewWithID(appID)
}

// newUI builds the main window on app a, pre-filling the filename field.
func newUI(a fyne.App, prefill string) *ui {
	u := &ui{
		app:    a,
		window: a.NewWindow(fmt.Sprintf("vimtmpl-gui %s (%s)", version, revision)),
		langs:  listTemplates(),
	}

	u.filename = newEscEntry(u.quit)
	u.filename.SetPlaceHolder("output filename, e.g. deploy.sh")
	u.filename.SetText(prefill)
	u.filename.OnSubmitted = func(string) { u.generate() }

	u.switchBox = container.NewVBox()

	u.template = newEscSelect(u.langs, u.selectTemplate, u.quit)
	u.template.PlaceHolder = "(select a template)"

	u.status = widget.NewLabel("")
	u.status.Wrapping = fyne.TextWrapWord

	u.generateBtn = widget.NewButtonWithIcon("Generate", theme.DocumentSaveIcon(), u.generate)
	u.generateBtn.Importance = widget.HighImportance
	quitBtn := widget.NewButtonWithIcon("Quit", theme.CancelIcon(), u.quit)

	if len(u.langs) == 0 {
		u.template.Disable()
		u.generateBtn.Disable()
		u.setStatus(errNoTemplates.Error(), true)
		u.renderSwitches()
	} else {
		u.template.SetSelectedIndex(0) // triggers selectTemplate
	}

	form := widget.NewForm(
		widget.NewFormItem("Filename", u.filename),
		widget.NewFormItem("Template", u.template),
	)

	switchesCard := widget.NewCard("Switches", "", container.NewVScroll(u.switchBox))

	buttons := container.NewHBox(layout.NewSpacer(), quitBtn, u.generateBtn)
	bottom := container.NewVBox(widget.NewSeparator(), u.status, buttons)

	u.window.SetContent(container.NewPadded(container.NewBorder(form, bottom, nil, nil, switchesCard)))
	u.window.Resize(fyne.NewSize(560, 460))

	// Main-menu shortcuts fire whichever widget has focus.
	generateItem := fyne.NewMenuItem("Generate", u.generate)
	generateItem.Icon = theme.DocumentSaveIcon()
	generateItem.Shortcut = &desktop.CustomShortcut{KeyName: fyne.KeyS, Modifier: fyne.KeyModifierShortcutDefault}
	u.window.SetMainMenu(fyne.NewMainMenu(fyne.NewMenu("File", generateItem)))

	// Escape when no widget has focus.
	u.window.Canvas().SetOnTypedKey(func(ev *fyne.KeyEvent) {
		if ev.Name == fyne.KeyEscape {
			u.quit()
		}
	})

	u.window.Canvas().Focus(u.filename)

	return u
}

// run shows the window and blocks until the application quits.
func (u *ui) run() {
	u.window.ShowAndRun()
}

func (u *ui) quit() {
	u.app.Quit()
}

func (u *ui) setStatus(text string, isErr bool) {
	u.status.SetText(text)
	if isErr {
		u.status.Importance = widget.DangerImportance
	} else {
		u.status.Importance = widget.SuccessImportance
	}
	u.status.Refresh()
}

// selectTemplate loads the switches of the newly selected template.
func (u *ui) selectTemplate(lang string) {
	u.switches = loadSwitches(lang)
	u.setStatus("", false)
	u.renderSwitches()
}

// renderSwitches rebuilds the check boxes for the current switches.
func (u *ui) renderSwitches() {
	u.switchBox.RemoveAll()

	if len(u.switches) == 0 {
		hint := widget.NewLabel("(this template has no switches)")
		hint.Importance = widget.LowImportance
		u.switchBox.Add(hint)
		return
	}

	for i := range u.switches {
		sw := &u.switches[i]
		label := sw.Name
		if sw.Description != "" {
			label = fmt.Sprintf("%s — %s", sw.Name, sw.Description)
		}
		check := newEscCheck(label, func(on bool) { sw.Enabled = on }, u.quit)
		check.SetChecked(sw.Enabled)
		u.switchBox.Add(check)
	}
}

// generate writes the file and, on success, quits so the editor can open.
func (u *ui) generate() {
	path, err := generateFile(u.filename.Text, u.template.Selected, u.switches)
	if err != nil {
		u.setStatus(err.Error(), true)
		return
	}

	u.written = path
	u.setStatus(fmt.Sprintf("wrote %s, opening editor...", path), false)
	u.quit()
}
