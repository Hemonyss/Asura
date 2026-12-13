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

// NewWarpTab is the WARP tab.
func NewWarpTab(_ fyne.Window, log *Log) fyne.CanvasObject {
	connect := widget.NewButton("Подключить", func() {
		run(log, "warp connect", warp.StartWarp)
	})
	connect.Importance = widget.HighImportance

	disconnect := widget.NewButton("Отключить", func() {
		run(log, "warp disconnect", warp.StopWarp)
	})

	restart := widget.NewButton("Перезапустить", func() {
		run(log, "warp restart", warp.RestartWarp)
	})

	mode := widget.NewSelect(warpModes, func(v string) {
		run(log, "режим "+v, func() error { return warp.ChangeMode(v) })
	})
	mode.PlaceHolder = "выберите режим"
	if current, err := warp.CurrentMode(); err != nil {
		log.Printf("текущий режим warp: %v", err)
	} else {
		mode.Selected = current
	}

	excludes := widget.NewButton("Починить исключения", func() {
		go func() {
			n, err := warp.FixExcludes()
			if err != nil {
				log.Printf("исключения: остановились на %d правках: %v", n, err)
				return
			}
			log.Printf("исключения: применено правок — %d", n)
		}()
	})

	excludeHint := widget.NewLabel("Сверяет `warp-cli tunnel host list` с warp-exclude.txt.")
	excludeHint.Wrapping = fyne.TextWrapWord
	excludeHint.TextStyle = fyne.TextStyle{Italic: true}
	excludeHint.Importance = widget.LowImportance

	body := container.NewVBox(
		widget.NewLabelWithStyle("WARP", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
		container.NewHBox(connect, disconnect, restart),
		widget.NewSeparator(),
		container.New(layout.NewFormLayout(),
			widget.NewLabel("Режим"), mode,
		),
		widget.NewSeparator(),
		excludes,
		excludeHint,
	)

	return container.NewVScroll(body)
}
