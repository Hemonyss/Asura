package gui

import (
	"fmt"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"

	"asura/zapret"
)

// NewZapretTab is the zapret tab: strategy and filters.
func NewZapretTab(w fyne.Window, log *Log) fyne.CanvasObject {
	names, err := zapret.AvailableStrategies()
	if err != nil {
		log.Printf("список стратегий: %v", err)
	}

	// ChangeStrategy is 1-based; the select yields names.
	position := make(map[string]int, len(names))
	for i, name := range names {
		position[name] = i + 1
	}

	// applied is the last confirmed strategy.
	// suppress guards the revert in SetSelected, which fires OnChanged.
	applied, err := zapret.CurrentStrategy()
	if err != nil {
		log.Printf("текущая стратегия: %v", err)
	}
	suppress := false

	var strategy *widget.Select
	strategy = widget.NewSelect(names, func(v string) {
		if suppress || v == "" || v == applied {
			return
		}

		prev := applied
		dialog.ShowConfirm("Смена стратегии",
			fmt.Sprintf("Применить «%s»?\n\nТекущий конфиг будет перезаписан.", v),
			func(ok bool) {
				if !ok {
					suppress = true
					strategy.SetSelected(prev)
					suppress = false
					return
				}
				applied = v
				run(log, "стратегия «"+v+"»", func() error {
					return zapret.ChangeStrategy(position[v])
				})
			}, w)
	})
	strategy.PlaceHolder = "не выбрана"
	strategy.Selected = applied

	wsMode, err := zapret.YouTubeWS()
	if err != nil {
		log.Printf("YouTube WS: %v", err)
	}
	ws := widget.NewSelect(
		[]string{"disabled", "ws-disorder", "ws-disorder2", "ws-fake"},
		func(v string) {
			run(log, "YouTube WS → "+v, func() error { return zapret.SetYouTubeWS(v) })
		},
	)
	ws.Selected = wsMode // bypasses OnChanged
	ws.PlaceHolder = "не выбрано"

	gameMode, err := zapret.GameFilter()
	if err != nil {
		log.Printf("game filter: %v", err)
	}
	game := widget.NewSelect(
		[]string{"off", "all", "tcp", "udp"},
		func(v string) {
			run(log, "game filter → "+v, func() error { return zapret.SetGameFilter(v) })
		},
	)
	game.Selected = gameMode
	game.PlaceHolder = "не выбрано"

	ipMode, err := zapret.IPSet()
	if err != nil {
		log.Printf("ipset: %v", err)
	}
	ipset := widget.NewSelect(
		[]string{"any", "none", "loaded"},
		func(v string) {
			run(log, "ipset → "+v, func() error { return zapret.SetIPSet(v) })
		},
	)
	ipset.Selected = ipMode
	ipset.PlaceHolder = "не выбрано"

	restart := widget.NewButton("Перезапустить сервис", func() {
		run(log, "перезапуск сервиса", zapret.RestartService)
	})
	restart.Importance = widget.HighImportance

	form := container.New(layout.NewFormLayout(),
		widget.NewLabel("Стратегия"), strategy,
		widget.NewLabel("YouTube WS"), ws,
		widget.NewLabel("Game filter"), game,
		widget.NewLabel("IPSet"), ipset,
	)

	hint := widget.NewLabel("Смена стратегии перезаписывает конфиг, но не перезапускает сервис.")
	hint.Wrapping = fyne.TextWrapWord
	hint.TextStyle = fyne.TextStyle{Italic: true}
	hint.Importance = widget.LowImportance

	body := container.NewVBox(
		widget.NewLabelWithStyle("Zapret", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
		form,
		widget.NewSeparator(),
		restart,
		hint,
	)

	return container.NewVScroll(body)
}
