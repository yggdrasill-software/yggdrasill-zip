package main

// Vennlig forklaring når noen prøver å lage en RAR-fil, på norsk og engelsk.
// Rekkefølge: forklaring + spørsmål (%s = zip eller 7z), WinRAR finnes, WinRAR finnes ikke.

var rarKeys = []string{"rarCreateInfo", "rarHasWinrar", "rarNoWinrar"}

var rarTexts = map[string][]string{
	"nb": {"RAR-filer kan ikke lages her. RAR-formatet eies av WinRAR, og bare WinRAR har lov til å lage RAR-filer (det gjelder alle andre programmer, også 7-Zip). Du kan fortsatt pakke ut RAR-filer her.\n\nFor de fleste fungerer zip og 7z like godt. Vil du lage en %s-fil i stedet?",
		"WinRAR finnes på denne PC-en. Vil du likevel ha RAR: høyreklikk filene i Utforsker og velg «Legg til i arkiv…».",
		"Trenger du likevel RAR, kan WinRAR lastes ned fra win-rar.com."},
	"en": {"RAR files can't be created here. The RAR format is owned by WinRAR, and only WinRAR may create RAR files (this applies to all other programs, including 7-Zip). You can still extract RAR files here.\n\nFor most people, zip and 7z work just as well. Do you want to create a %s file instead?",
		"WinRAR is installed on this PC. If you still want RAR: right-click the files in Explorer and choose “Add to archive…”.",
		"If you still need RAR, WinRAR can be downloaded from win-rar.com."},
}

func init() {
	for lang, v := range rarTexts {
		if translations[lang] == nil {
			continue
		}
		for i, k := range rarKeys {
			translations[lang][k] = v[i]
		}
	}
}
