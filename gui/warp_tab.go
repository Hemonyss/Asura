package gui

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"

	"asura/warp"
)

// warpModes are the values accepted by "warp-cli mode".
var warpModes = []string{"warp", "doh", "warp+doh", "dot", "warp+dot", "proxy", "tunnel_only"}

// newWarpTab is the WARP tab.
func newWarpTab(w fyne.Window, log *Log) fyne.CanvasObject {
	connect := widget.NewButton(tr("connect"), func() {
		run(log, "warp connect", warp.StartWarp)
	})
	connect.Importance = widget.HighImportance

	disconnect := widget.NewButton(tr("disconnect"), func() {
		run(log, "warp disconnect", warp.StopWarp)
	})

	restart := widget.NewButton(tr("restart"), func() {
		run(log, "warp restart", warp.RestartWarp)
	})

	mode := widget.NewSelect(warpModes, func(v string) {
		run(log, "warp mode "+v, func() error { return warp.ChangeMode(v) })
	})
	mode.PlaceHolder = tr("mode_none")
	if current, err := warp.CurrentMode(); err != nil {
		log.Printf("current warp mode: %v", err)
	} else {
		mode.Selected = current
	}

	excludes := widget.NewButton(tr("fix_excludes"), func() {
		go func() {
			n, err := warp.FixExcludes()
			if err != nil {
				log.Printf("excludes: stopped after %d changes: %v", n, err)
				return
			}
			log.Printf("excludes: %d changes applied", n)
		}()
	})

	edit := widget.NewButton(tr("excludes_file"), func() {
		editExcludes(w, log)
	})

	excludeHint := widget.NewLabel(tr("hint_excludes"))
	excludeHint.Wrapping = fyne.TextWrapWord
	excludeHint.TextStyle = fyne.TextStyle{Italic: true}

	body := container.NewVBox(
		widget.NewLabelWithStyle(tr("tab.warp"), fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
		container.NewHBox(connect, disconnect, restart),
		widget.NewSeparator(),
		container.New(layout.NewFormLayout(),
			widget.NewLabel(tr("mode")), mode,
		),
		widget.NewSeparator(),
		container.NewHBox(excludes, edit),
		excludeHint,
	)

	return container.NewVScroll(body)
}

// editExcludes opens the host list editor.
func editExcludes(w fyne.Window, log *Log) {
	path, err := warp.ExcludePath()
	if err != nil {
		log.Printf("excludes path: %v", err)
		return
	}
	text, err := warp.LoadExcludes()
	if err != nil {
		log.Printf("excludes read: %v", err)
		return
	}

	editor := widget.NewMultiLineEntry()
	editor.TextStyle = fyne.TextStyle{Monospace: true}
	editor.Wrapping = fyne.TextWrapOff
	editor.SetText(text)
	editor.SetMinRowsVisible(16)

	pathLabel := widget.NewLabel(path)
	pathLabel.TextStyle = fyne.TextStyle{Monospace: true}
	pathLabel.Wrapping = fyne.TextWrapWord

	save := widget.NewButton(tr("save"), nil)
	save.Importance = widget.HighImportance
	cancel := widget.NewButton(tr("cancel"), nil)

	content := container.NewBorder(
		pathLabel,
		container.NewHBox(layout.NewSpacer(), cancel, save),
		nil, nil,
		editor,
	)
	d := dialog.NewCustomWithoutButtons(tr("excludes_file"), content, w)
	d.Resize(fyne.NewSize(720, 460))

	cancel.OnTapped = d.Hide
	save.OnTapped = func() {
		if err := warp.SaveExcludes(editor.Text); err != nil {
			log.Printf("excludes save: %v", err)
			return
		}
		d.Hide()
		log.Printf("excludes saved: %s", path)
	}
	d.Show()
}
