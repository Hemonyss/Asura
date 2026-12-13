package gui

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"

	"asura/warp"
)

// warpModes are the values accepted by "warp-cli mode".
var warpModes = []string{"warp", "doh", "warp+doh", "dot", "warp+dot", "proxy", "tunnel_only"}

// newWarpTab is the WARP tab.
func newWarpTab(_ fyne.Window, log *Log) fyne.CanvasObject {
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

	excludeHint := widget.NewLabel(tr("hint_excludes"))
	excludeHint.Wrapping = fyne.TextWrapWord
	excludeHint.TextStyle = fyne.TextStyle{Italic: true}
	excludeHint.Importance = widget.LowImportance

	body := container.NewVBox(
		widget.NewLabelWithStyle(tr("tab.warp"), fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
		container.NewHBox(connect, disconnect, restart),
		widget.NewSeparator(),
		container.New(layout.NewFormLayout(),
			widget.NewLabel(tr("mode")), mode,
		),
		widget.NewSeparator(),
		excludes,
		excludeHint,
	)

	return container.NewVScroll(body)
}
