package gui

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"
)

// themeOptions lists theme preferences in display order.
var themeOptions = []struct {
	name string
	key  string
}{
	{themeSystem, "theme.system"},
	{themeDark, "theme.dark"},
	{themeLight, "theme.light"},
}

// newSettingsTab is the settings tab: language and theme.
func newSettingsTab(s settings) fyne.CanvasObject {
	langs := make([]string, 0, len(langNames))
	for _, code := range langOrder {
		langs = append(langs, langNames[code])
	}
	lang := widget.NewSelect(langs, func(v string) {
		if code := codeFor(v); code != "" && code != activeLang {
			s.language(code)
		}
	})
	lang.Selected = langNames[activeLang]

	var names []string
	var currentTheme string
	for _, o := range themeOptions {
		label := tr(o.key)
		names = append(names, label)
		if o.name == forcedTheme {
			currentTheme = label
		}
	}
	th := widget.NewSelect(names, func(v string) {
		for _, o := range themeOptions {
			if tr(o.key) == v && o.name != forcedTheme {
				s.theme(o.name)
				return
			}
		}
	})
	th.Selected = currentTheme

	form := container.New(layout.NewFormLayout(),
		widget.NewLabel(tr("language")), lang,
		widget.NewLabel(tr("theme")), th,
	)

	body := container.NewVBox(
		widget.NewLabelWithStyle(tr("tab.settings"), fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
		form,
	)

	return container.NewVScroll(body)
}
