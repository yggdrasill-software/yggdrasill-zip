package main

// Tekstene til «⚙ Innstillinger», på norsk og engelsk. Legges inn i translations ved oppstart.

var settingsTexts = map[string][3]string{ // knapp, vindustittel, «Utseende:»
	"en": {"⚙  Settings", "Settings", "Appearance:"},
	"nb": {"⚙  Innstillinger", "Innstillinger", "Utseende:"},
}

func init() {
	for lang, v := range settingsTexts {
		if translations[lang] == nil {
			continue
		}
		translations[lang]["btnSettings"] = v[0]
		translations[lang]["settingsTitle"] = v[1]
		translations[lang]["settingsTheme"] = v[2]
	}
	for lang, v := range privacyUpdTexts {
		if translations[lang] != nil {
			translations[lang]["about.privacyUpd"] = v
		}
	}
	for lang, v := range setupUpdRec {
		if translations[lang] != nil {
			translations[lang]["setup.updRec"] = v
		}
	}
	for lang, v := range setupTexts { // velkomstvinduet (appsetup_texts.go)
		if translations[lang] == nil {
			continue
		}
		for i, k := range setupKeys {
			translations[lang][k] = v[i]
		}
	}
}
