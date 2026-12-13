package gui

import (
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/lang"
)

// langPref is the preferences key holding the UI language code.
const langPref = "language"

// langNames maps a code to its own-language label.
var langNames = map[string]string{
	"ru": "Русский",
	"en": "English",
}

// langOrder is the display order of languages.
var langOrder = []string{"ru", "en"}

var messages = map[string]map[string]string{
	"ru": {
		"tab.zapret":      "Zapret",
		"tab.warp":        "WARP",
		"tab.log":         "Лог",
		"tab.settings":    "Настройки",
		"language":        "Язык",
		"theme":           "Тема",
		"theme.system":    "Системная",
		"theme.dark":      "Тёмная",
		"theme.light":     "Светлая",
		"strategy":        "Стратегия",
		"youtube_ws":      "YouTube WS",
		"game_filter":     "Game filter",
		"ipset":           "IPSet",
		"mode":            "Режим",
		"none":            "не выбрано",
		"mode_none":       "выберите режим",
		"restart_service": "Перезапустить сервис",
		"connect":         "Подключить",
		"disconnect":      "Отключить",
		"restart":         "Перезапустить",
		"fix_excludes":    "Обновить исключения",
		"excludes_file":   "Файл исключений",
		"save":            "Сохранить",
		"hint_strategy":   "Смена стратегии перезаписывает конфиг, но не перезапускает сервис.",
		"hint_excludes":   "Сверяет `warp-cli tunnel host list` с warp-exclude.txt.",
		"change_strategy": "Смена стратегии",
		"apply_strategy":  "Применить «%s»?\n\nТекущий конфиг будет перезаписан.",
		"yes":             "Да",
		"cancel":          "Отмена",
	},
	"en": {
		"tab.zapret":      "Zapret",
		"tab.warp":        "WARP",
		"tab.log":         "Log",
		"tab.settings":    "Settings",
		"language":        "Language",
		"theme":           "Theme",
		"theme.system":    "System",
		"theme.dark":      "Dark",
		"theme.light":     "Light",
		"strategy":        "Strategy",
		"youtube_ws":      "YouTube WS",
		"game_filter":     "Game filter",
		"ipset":           "IPSet",
		"mode":            "Mode",
		"none":            "not selected",
		"mode_none":       "select a mode",
		"restart_service": "Restart service",
		"connect":         "Connect",
		"disconnect":      "Disconnect",
		"restart":         "Restart",
		"fix_excludes":    "Update excludes",
		"excludes_file":   "Excludes file",
		"save":            "Save",
		"hint_strategy":   "Changing the strategy rewrites the config but does not restart the service.",
		"hint_excludes":   "Diffs `warp-cli tunnel host list` against warp-exclude.txt.",
		"change_strategy": "Change strategy",
		"apply_strategy":  "Apply \"%s\"?\n\nThe current config will be overwritten.",
		"yes":             "Yes",
		"cancel":          "Cancel",
	},
}

// activeLang is the language code in use.
var activeLang = "en"

// activePage is the visible tab index; keeps the tab after a language switch.
var activePage = 0

func init() {
	// The ru locale lacks the default select placeholder; Fyne logs a warning per Select.
	_ = lang.AddTranslations(fyne.NewStaticResource("ru.json",
		[]byte(`{"(Select one)": "(не выбрано)"}`)))
}

// systemLang returns the OS language if supported, otherwise en.
func systemLang() string {
	if strings.HasPrefix(string(lang.SystemLocale()), "ru") {
		return "ru"
	}
	return "en"
}

// setLang switches the language; unknown codes fall back to en.
func setLang(code string) {
	if _, ok := messages[code]; !ok {
		code = "en"
	}
	activeLang = code
}

// tr returns the message for key in the active language.
func tr(key string) string {
	if s, ok := messages[activeLang][key]; ok {
		return s
	}
	return messages["en"][key]
}

// codeFor maps a display name back to its language code.
func codeFor(name string) string {
	for code, n := range langNames {
		if n == name {
			return code
		}
	}
	return ""
}
