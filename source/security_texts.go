package main

// Tekstene til sikkerhetsvernet (security.go), på norsk og engelsk.
// Legges inn i translations ved oppstart.

var securityTexts = map[string]map[string]string{
	"en": {
		"yes":         "Yes",
		"no":          "No",
		"errBomb":     "%s was not extracted: it would become far too large or contain far too many files compared to its size. It is probably damaged, or a so-called «zip bomb» made to fill up the disk.",
		"openRunWarn": "%s is a program or script. Programs from archives can be harmful.\n\nOnly open it if you trust where the file came from. Open it?",
	},
	"nb": {
		"yes":         "Ja",
		"no":          "Nei",
		"errBomb":     "%s ble ikke pakket ut: den ville blitt altfor stor eller inneholdt altfor mange filer i forhold til størrelsen. Den er trolig skadet, eller en såkalt «zip-bombe» laget for å fylle opp disken.",
		"openRunWarn": "%s er et program eller skript. Programmer fra arkiver kan være skadelige.\n\nÅpne det bare hvis du stoler på hvor fila kommer fra. Vil du åpne det?",
	},
}

func init() {
	for lang, texts := range securityTexts {
		if translations[lang] == nil {
			continue
		}
		for k, v := range texts {
			translations[lang][k] = v
		}
	}
}
