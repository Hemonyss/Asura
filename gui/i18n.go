package gui

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/lang"
)

func init() {
	// The ru locale lacks the default select placeholder;
	// Fyne logs a warning once per Select without this.
	_ = lang.AddTranslations(fyne.NewStaticResource("ru.json",
		[]byte(`{"(Select one)": "(не выбрано)"}`)))
}
