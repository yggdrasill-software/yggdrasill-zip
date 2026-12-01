package main

// Tekstene til «⚙ Innstillinger», på alle 18 språk. Legges inn i translations ved oppstart.

var settingsTexts = map[string][3]string{ // knapp, vindustittel, «Utseende:»
	"en": {"⚙  Settings", "Settings", "Appearance:"},
	"nb": {"⚙  Innstillinger", "Innstillinger", "Utseende:"},
	"sv": {"⚙  Inställningar", "Inställningar", "Utseende:"},
	"da": {"⚙  Indstillinger", "Indstillinger", "Udseende:"},
	"fi": {"⚙  Asetukset", "Asetukset", "Ulkoasu:"},
	"de": {"⚙  Einstellungen", "Einstellungen", "Darstellung:"},
	"fr": {"⚙  Réglages", "Réglages", "Apparence :"},
	"es": {"⚙  Ajustes", "Ajustes", "Apariencia:"},
	"pt": {"⚙  Configurações", "Configurações", "Aparência:"},
	"it": {"⚙  Impostazioni", "Impostazioni", "Aspetto:"},
	"nl": {"⚙  Instellingen", "Instellingen", "Weergave:"},
	"pl": {"⚙  Ustawienia", "Ustawienia", "Wygląd:"},
	"tr": {"⚙  Ayarlar", "Ayarlar", "Görünüm:"},
	"uk": {"⚙  Налаштування", "Налаштування", "Вигляд:"},
	"ru": {"⚙  Настройки", "Настройки", "Оформление:"},
	"zh": {"⚙  设置", "设置", "外观："},
	"ja": {"⚙  設定", "設定", "外観:"},
	"ko": {"⚙  설정", "설정", "모양:"},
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
