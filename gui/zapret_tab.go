package gui

import (
	"fmt"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"

	"asura/zapret"
)

// newZapretTab is the zapret tab: strategy and filters.
func newZapretTab(w fyne.Window, log *Log) fyne.CanvasObject {
	names, err := zapret.AvailableStrategies()
	if err != nil {
		log.Printf("strategies: %v", err)
	}

	// ChangeStrategy is 1-based; the select yields names.
	position := make(map[string]int, len(names))
	for i, name := range names {
		position[name] = i + 1
	}

	// applied is the last confirmed strategy.
	// suppress guards SetSelected, which fires OnChanged.
	applied, err := zapret.CurrentStrategy()
	if err != nil {
		log.Printf("current strategy: %v", err)
	}
	suppress := false

	var strategy *widget.Select
	strategy = widget.NewSelect(names, func(v string) {
		if suppress || v == "" || v == applied {
			return
		}

		prev := applied
		selectValue(strategy, prev, &suppress)

		confirm(w, tr("change_strategy"), fmt.Sprintf(tr("apply_strategy"), v), func() {
			applied = v
			selectValue(strategy, v, &suppress)
			run(log, "strategy "+v, func() error {
				return zapret.ChangeStrategy(position[v])
			})
		})
	})
	strategy.PlaceHolder = tr("none")
	strategy.Selected = applied

	wsMode, err := zapret.YouTubeWS()
	if err != nil {
		log.Printf("youtube ws: %v", err)
	}
	ws := widget.NewSelect(
		[]string{"disabled", "ws-disorder", "ws-disorder2", "ws-fake"},
		func(v string) {
			run(log, "youtube ws -> "+v, func() error { return zapret.SetYouTubeWS(v) })
		},
	)
	ws.Selected = wsMode // bypasses OnChanged
	ws.PlaceHolder = tr("none")

	gameMode, err := zapret.GameFilter()
	if err != nil {
		log.Printf("game filter: %v", err)
	}
	game := widget.NewSelect(
		[]string{"off", "all", "tcp", "udp"},
		func(v string) {
			run(log, "game filter -> "+v, func() error { return zapret.SetGameFilter(v) })
		},
	)
	game.Selected = gameMode
	game.PlaceHolder = tr("none")

	ipMode, err := zapret.IPSet()
	if err != nil {
		log.Printf("ipset: %v", err)
	}
	ipset := widget.NewSelect(
		[]string{"any", "none", "loaded"},
		func(v string) {
			run(log, "ipset -> "+v, func() error { return zapret.SetIPSet(v) })
		},
	)
	ipset.Selected = ipMode
	ipset.PlaceHolder = tr("none")

	restart := widget.NewButton(tr("restart_service"), func() {
		run(log, "service restart", zapret.RestartService)
	})
	restart.Importance = widget.HighImportance

	form := container.New(layout.NewFormLayout(),
		widget.NewLabel(tr("strategy")), strategy,
		widget.NewLabel(tr("youtube_ws")), ws,
		widget.NewLabel(tr("game_filter")), game,
		widget.NewLabel(tr("ipset")), ipset,
	)

	hint := widget.NewLabel(tr("hint_strategy"))
	hint.Wrapping = fyne.TextWrapWord
	hint.TextStyle = fyne.TextStyle{Italic: true}
	hint.Importance = widget.LowImportance

	body := container.NewVBox(
		widget.NewLabelWithStyle(tr("tab.zapret"), fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
		form,
		widget.NewSeparator(),
		restart,
		hint,
	)

	return container.NewVScroll(body)
}

// selectValue sets the select without firing its change handler.
func selectValue(s *widget.Select, v string, suppress *bool) {
	*suppress = true
	if v == "" {
		s.ClearSelected()
	} else {
		s.SetSelected(v)
	}
	*suppress = false
}
