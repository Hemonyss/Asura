// Package gui implements the Asura UI.
package gui

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"asura/zapret"
)

// settings holds the callbacks the settings tab needs.
type settings struct {
	language func(code string)
	theme    func(name string)
}

// Run starts the UI and blocks until the window closes.
func Run() {
	a := app.NewWithID("asura")
	a.Settings().SetTheme(appTheme{theme.DefaultTheme()})
	w := a.NewWindow("Asura")

	zapret.UseGraphicalElevation()

	prefs := a.Preferences()
	setLang(prefs.StringWithFallback(langPref, systemLang()))
	setTheme(prefs.StringWithFallback(themePref, themeSystem))

	log := NewLog()

	// rebuild recreates the content so labels and colors pick up the new settings.
	var rebuild func()
	rebuild = func() {
		root := newRoot(w, log, settings{
			language: func(code string) {
				prefs.SetString(langPref, code)
				setLang(code)
				rebuild()
			},
			theme: func(name string) {
				prefs.SetString(themePref, name)
				setTheme(name)
				rebuild()
			},
		})
		w.SetContent(container.NewStack(
			canvas.NewRectangle(theme.Color(theme.ColorNameBackground)),
			root,
		))
	}
	rebuild()

	w.Resize(fyne.NewSize(880, 560))
	w.ShowAndRun()
}

// newRoot builds the layout: nav on the left, pages on the right.
func newRoot(w fyne.Window, log *Log, s settings) fyne.CanvasObject {
	pages := []page{
		{title: tr("tab.zapret"), icon: theme.ComputerIcon(), view: newZapretTab(w, log)},
		{title: tr("tab.warp"), icon: theme.DesktopIcon(), view: newWarpTab(w, log)},
		{title: tr("tab.log"), icon: theme.DocumentIcon(), view: log.View()},
		{title: tr("tab.settings"), icon: theme.SettingsIcon(), view: newSettingsTab(s)},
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
		activePage = idx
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
	selectPage(activePage)

	panel := container.NewStack(
		canvas.NewRectangle(theme.Color(colorSidebar)),
		container.NewPadded(nav),
	)

	return container.NewBorder(nil, nil, panel, nil, stack)
}
