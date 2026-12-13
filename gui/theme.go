package gui

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/theme"
)

// Theme preference values.
const (
	themePref   = "theme"
	themeSystem = "system"
	themeDark   = "dark"
	themeLight  = "light"
)

// colorSidebar is the nav column background.
const colorSidebar fyne.ThemeColorName = "sidebar"

// forcedTheme is the theme preference in use.
var forcedTheme = themeSystem

// setTheme switches the palette; unknown names fall back to system.
func setTheme(name string) {
	switch name {
	case themeDark, themeLight:
		forcedTheme = name
	default:
		forcedTheme = themeSystem
	}
}

// variant overrides the OS variant with the selected theme.
func variant(v fyne.ThemeVariant) fyne.ThemeVariant {
	switch forcedTheme {
	case themeDark:
		return theme.VariantDark
	case themeLight:
		return theme.VariantLight
	}
	return v
}

// appTheme overrides two colors; everything else comes from the default theme.
type appTheme struct{ fyne.Theme }

func (t appTheme) Color(name fyne.ThemeColorName, v fyne.ThemeVariant) color.Color {
	v = variant(v)
	switch name {
	case theme.ColorNameBackground:
		if v == theme.VariantDark {
			return color.NRGBA{R: 0x2a, G: 0x2a, B: 0x2a, A: 0xff}
		}
		return color.NRGBA{R: 0xf0, G: 0xf0, B: 0xf0, A: 0xff}
	case colorSidebar:
		if v == theme.VariantDark {
			return color.NRGBA{R: 0x33, G: 0x33, B: 0x33, A: 0xff}
		}
		return color.NRGBA{R: 0xfa, G: 0xfa, B: 0xfa, A: 0xff}
	}
	return t.Theme.Color(name, v)
}
