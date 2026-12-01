package main

// Oversettelser. Alle tekster programmet viser, slås opp her med T("nøkkel").
// Selve tekstene ligger i translations.go.

import (
	"fmt"
	"sync/atomic"
)

type language struct {
	Code string // f.eks. "nb"
	Name string // navnet på språket, på språket selv
	Flag string // hvilket flagg som tegnes (se flags.go)
}

// Rekkefølgen her er rekkefølgen i språkmenyen.
var languages = []language{
	{"en", "English", "gb"},
	{"da", "Dansk", "dk"},
	{"de", "Deutsch", "de"},
	{"es", "Español", "es"},
	{"fr", "Français", "fr"},
	{"it", "Italiano", "it"},
	{"nl", "Nederlands", "nl"},
	{"nb", "Norsk", "no"},
	{"pl", "Polski", "pl"},
	{"pt", "Português (BR)", "br"},
	{"fi", "Suomi", "fi"},
	{"sv", "Svenska", "se"},
	{"tr", "Türkçe", "tr"},
	{"uk", "Українська", "ua"},
	{"ru", "Русский", "ru"},
	{"zh", "中文（简体）", "cn"},
	{"ja", "日本語", "jp"},
	{"ko", "한국어", "kr"},
}

var currentLang atomic.Value // string

func init() { currentLang.Store("en") }

func setLanguage(code string) {
	if _, ok := translations[code]; ok {
		currentLang.Store(code)
	}
}

func langCode() string { return currentLang.Load().(string) }

func langByCode(code string) language {
	for _, l := range languages {
		if l.Code == code {
			return l
		}
	}
	return languages[0]
}

// T gir teksten for nøkkelen på valgt språk (engelsk hvis den mangler).
func T(key string, args ...any) string {
	s, ok := translations[langCode()][key]
	if !ok {
		s, ok = translations["en"][key]
	}
	if !ok {
		s = key
	}
	if len(args) > 0 {
		return fmt.Sprintf(s, args...)
	}
	return s
}

// locErr er en feil som oversettes først når den vises, så den alltid
// kommer på språket brukeren har valgt.
type locErr struct {
	key  string
	args []any
	err  error // teknisk årsak (vises i parentes), kan være nil
}

func (e *locErr) Error() string {
	s := T(e.key, e.args...)
	if e.err != nil {
		s += "\n\n(" + e.err.Error() + ")"
	}
	return s
}

func (e *locErr) Unwrap() error { return e.err }

func lerr(key string, cause error, args ...any) error {
	return &locErr{key: key, args: args, err: cause}
}
