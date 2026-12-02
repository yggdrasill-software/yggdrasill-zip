package main

// «Hva er nytt»: vises én gang etter en oppdatering, og fra Om-vinduet. På norsk og engelsk.
// Rekkefølge: knappen i Om, overskrift (%s = versjon), punktene for denne versjonen.
// Oppdateres for hver nye versjon (kort og i vanlig språk).

var newsKeys = []string{"news.btn", "news.title", "news.body"}

var newsTexts = map[string][]string{
	"nb": {"Hva er nytt", "Nytt i Yggdrasill Zip %s", "• Nylige filer og dine egne mapper i panelet til høyre.\n• Velg hvor det pakkes ut, og sett passord også på 7z-filer.\n• Del arkiver med e-post, Teams og andre apper.\n• ⚙ Innstillinger, større tekst, og et vindu som kan gjøres større.\n• Et velkomstvindu der du kan gjøre programmet til standard for zip, 7z og rar.\n• Tryggere utpakking: stopper zip-bomber og overskriver aldri filer."},
	"en": {"What's new", "New in Yggdrasill Zip %s", "• Recent files and your own folders in the panel on the right.\n• Choose where to extract, and set passwords on 7z files too.\n• Share archives by email, Teams and other apps.\n• ⚙ Settings, bigger text, and a window you can resize.\n• A welcome window where you can make the program your default for zip, 7z and rar.\n• Safer extraction: stops zip bombs and never overwrites files."},
}

func init() {
	for lang, v := range newsTexts {
		if translations[lang] == nil {
			continue
		}
		for i, k := range newsKeys {
			translations[lang][k] = v[i]
		}
	}
}
