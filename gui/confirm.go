package gui

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"
)

// confirm shows a modal with localized buttons.
// dialog.ShowConfirm labels come from the OS locale, not from the UI language.
func confirm(w fyne.Window, title, message string, onYes func()) {
	label := widget.NewLabel(message)
	label.Wrapping = fyne.TextWrapWord

	cancel := widget.NewButton(tr("cancel"), nil)
	yes := widget.NewButton(tr("yes"), nil)
	yes.Importance = widget.HighImportance

	content := container.NewVBox(
		label,
		container.NewHBox(layout.NewSpacer(), cancel, yes),
	)
	d := dialog.NewCustomWithoutButtons(title, content, w)

	cancel.OnTapped = d.Hide
	yes.OnTapped = func() {
		d.Hide()
		onYes()
	}
	d.Show()
}
