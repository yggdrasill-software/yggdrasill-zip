package main

// Tekstene til «Gå tilbake til en tidligere versjon» og vinduet med hele
// endringsloggen, på norsk og engelsk. Samme fil i Yggdrasill PDF og Yggdrasill Zip.
// Rekkefølge: knappen, ingen eldre versjon, spørsmålet (%s = versjon),
// ferdig (%s = versjon), tittel på endringsloggen, punktene for denne oppdateringen
// (PDF 1.9.1 / Zip 1.7.1).

var rollbackKeys = []string{"upd.rollback", "upd.rollbackNone", "upd.rollbackAsk", "upd.rollbackDone", "news.logTitle", "news.patch1"}

var rollbackTexts = map[string][]string{
	"nb": {"Gå tilbake til en tidligere versjon…", "Det finnes ingen tidligere versjon å gå tilbake til.",
		"Vil du gå tilbake til versjon %s?\n\nBruk dette bare hvis den nye versjonen gir deg problemer. Filene dine påvirkes ikke, men nyere forbedringer og rettelser forsvinner, og eldre versjoner kan ha andre innstillinger. Du kan oppdatere igjen når som helst med «Se etter oppdateringer».",
		"Versjon %s er lagt inn. Programmet starter på nytt.", "Hva er nytt – alle versjoner",
		"• Gir en ny versjon deg problemer, kan du gå tilbake til en tidligere versjon fra oppdateringsvinduet.\n• «Hva er nytt» viser nå hele endringsloggen, fra første versjon til nå."},
	"en": {"Go back to an earlier version…", "There is no earlier version to go back to.",
		"Do you want to go back to version %s?\n\nOnly use this if the new version causes problems for you. Your files are not affected, but newer improvements and fixes disappear, and older versions may have different settings. You can update again at any time with “Check for updates”.",
		"Version %s is installed. The program will restart.", "What's new – all versions",
		"• If a new version causes problems, you can go back to an earlier version from the update window.\n• “What's new” now shows the whole change log, from the first version until now."},
}
