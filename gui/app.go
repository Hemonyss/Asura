// Package gui implements the Asura UI.
package gui

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

// Run starts the UI and blocks until the window closes.
func Run() {
	a := app.NewWithID("asura")
	w := a.NewWindow("Asura")

	prefs := a.Preferences()
	setLang(prefs.StringWithFallback(langPref, systemLang()))

	log := NewLog()

	// rebuild recreates the content so labels pick up the current language.
	var rebuild func()
	rebuild = func() {
		w.SetContent(newRoot(w, log, func(code string) {
			prefs.SetString(langPref, code)
			setLang(code)
			rebuild()
		}))
	}
	rebuild()

	w.Resize(fyne.NewSize(880, 560))
	w.ShowAndRun()
}

// newRoot builds the layout: nav on the left, pages on the right.
func newRoot(w fyne.Window, log *Log, setLanguage func(string)) fyne.CanvasObject {
	pages := []page{
		{title: tr("tab.zapret"), icon: theme.ComputerIcon(), view: newZapretTab(w, log)},
		{title: tr("tab.warp"), icon: theme.DesktopIcon(), view: newWarpTab(w, log)},
		{title: tr("tab.log"), icon: theme.DocumentIcon(), view: log.View()},
	}

	return newSidebar(pages, setLanguage)
}

// page is one tab.
type page struct {
	title string
	icon  fyne.Resource
	view  fyne.CanvasObject
}

// newSidebar renders vertical nav and shows one page at a time.
func newSidebar(pages []page, setLanguage func(string)) fyne.CanvasObject {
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

	lang := widget.NewSelect([]string{langNames["ru"], langNames["en"]}, func(v string) {
		if code := codeFor(v); code != "" && code != activeLang {
			setLanguage(code)
		}
	})
	lang.Selected = langNames[activeLang]
	lang.PlaceHolder = langNames[activeLang]

	// Nav on top, language switcher at the bottom.
	left := container.NewBorder(nil, container.NewPadded(lang), nil, nil, nav)

	return container.NewBorder(nil, nil, container.NewPadded(left), nil, stack)
}
