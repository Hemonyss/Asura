// Package gui implements the Asura UI.
package gui

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

// Run starts the UI and blocks until the window closes.
func Run() {
	a := app.New()
	w := a.NewWindow("Asura")
	w.SetContent(NewRoot(w))
	w.Resize(fyne.NewSize(880, 560))
	w.ShowAndRun()
}

// NewRoot builds the layout: nav on the left, pages on the right.
func NewRoot(w fyne.Window) fyne.CanvasObject {
	log := NewLog()

	pages := []page{
		{title: "Zapret", icon: theme.ComputerIcon(), view: NewZapretTab(w, log)},
		{title: "WARP", icon: theme.DesktopIcon(), view: NewWarpTab(w, log)},
		{title: "Лог", icon: theme.DocumentIcon(), view: log.View()},
	}

	return newSidebar(pages)
}

// page is one tab.
type page struct {
	title string
	icon  fyne.Resource
	view  fyne.CanvasObject
}

// newSidebar renders vertical nav and shows one page at a time.
func newSidebar(pages []page) fyne.CanvasObject {
	stack := container.NewStack()
	for i, p := range pages {
		stack.Add(p.view)
		if i > 0 {
			p.view.Hide()
		}
	}

	var selectPage func(int)

	nav := container.NewVBox()
	buttons := make([]*widget.Button, len(pages))
	for i, p := range pages {
		buttons[i] = &widget.Button{
			Text:          p.title,
			Icon:          p.icon,
			Alignment:     widget.ButtonAlignLeading,
			IconPlacement: widget.ButtonIconLeadingText,
			Importance:    widget.LowImportance,
			OnTapped:      func() { selectPage(i) },
		}
		nav.Add(container.NewGridWrap(fyne.NewSize(170, 40), buttons[i]))
	}

	selectPage = func(idx int) {
		for i := range pages {
			if i == idx {
				buttons[i].Importance = widget.HighImportance
				pages[i].view.Show()
			} else {
				buttons[i].Importance = widget.LowImportance
				pages[i].view.Hide()
			}
			buttons[i].Refresh()
		}
	}
	selectPage(0)

	// Pins nav to the top.
	left := container.NewBorder(nil, layout.NewSpacer(), nil, nil, nav)

	return container.NewBorder(nil, nil, container.NewPadded(left), nil, stack)
}
