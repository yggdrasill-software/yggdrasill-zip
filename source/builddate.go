package main

// Datoen denne utgaven ble bygget, vist ved versjonsnummeret i «Om»-vinduet.
// Rett den sammen med AppVersion (eller sett den ved bygging med
// -ldflags "-X main.BuildDate=2026-12-01").

import (
	"fmt"
	"strings"
	"time"
)

var BuildDate = "2026-12-01"

var monthNames = map[string]string{
	"en": "January February March April May June July August September October November December",
	"nb": "januar februar mars april mai juni juli august september oktober november desember",
	"da": "januar februar marts april maj juni juli august september oktober november december",
	"sv": "januari februari mars april maj juni juli augusti september oktober november december",
	"fi": "tammikuuta helmikuuta maaliskuuta huhtikuuta toukokuuta kesäkuuta heinäkuuta elokuuta syyskuuta lokakuuta marraskuuta joulukuuta",
	"de": "Januar Februar März April Mai Juni Juli August September Oktober November Dezember",
	"fr": "janvier février mars avril mai juin juillet août septembre octobre novembre décembre",
	"es": "enero febrero marzo abril mayo junio julio agosto septiembre octubre noviembre diciembre",
	"pt": "janeiro fevereiro março abril maio junho julho agosto setembro outubro novembro dezembro",
	"it": "gennaio febbraio marzo aprile maggio giugno luglio agosto settembre ottobre novembre dicembre",
	"nl": "januari februari maart april mei juni juli augustus september oktober november december",
	"pl": "stycznia lutego marca kwietnia maja czerwca lipca sierpnia września października listopada grudnia",
	"tr": "Ocak Şubat Mart Nisan Mayıs Haziran Temmuz Ağustos Eylül Ekim Kasım Aralık",
	"uk": "січня лютого березня квітня травня червня липня серпня вересня жовтня листопада грудня",
	"ru": "января февраля марта апреля мая июня июля августа сентября октября ноября декабря",
}

// FormatDate skriver datoen slik det er vanlig på språket, f.eks. «1. desember 2026».
func FormatDate(lang string, t time.Time) string {
	d, m, y := t.Day(), int(t.Month()), t.Year()
	switch lang {
	case "zh", "ja":
		return fmt.Sprintf("%d年%d月%d日", y, m, d)
	case "ko":
		return fmt.Sprintf("%d년 %d월 %d일", y, m, d)
	}
	names := strings.Fields(monthNames[lang])
	if len(names) != 12 {
		names = strings.Fields(monthNames["en"])
		lang = "en"
	}
	mn := names[m-1]
	switch lang {
	case "en":
		return fmt.Sprintf("%s %d, %d", mn, d, y)
	case "nb", "da", "fi", "de":
		return fmt.Sprintf("%d. %s %d", d, mn, y)
	case "es", "pt":
		return fmt.Sprintf("%d de %s de %d", d, mn, y)
	case "fr":
		if d == 1 {
			return fmt.Sprintf("1er %s %d", mn, y)
		}
	}
	return fmt.Sprintf("%d %s %d", d, mn, y)
}

// BuildDateText er byggedatoen på valgt språk (tom hvis datoen ikke kan leses).
func BuildDateText() string {
	t, err := time.Parse("2006-01-02", BuildDate)
	if err != nil {
		return ""
	}
	return FormatDate(langCode(), t)
}

// VersionLine er linjen under navnet i «Om»-vinduet: «Versjon 1.7 · 1. desember 2026».
func VersionLine() string {
	d := BuildDateText()
	if d == "" {
		return strings.TrimSuffix(T("aboutVersion", AppVersion, ""), " · ")
	}
	return T("aboutVersion", AppVersion, d)
}
