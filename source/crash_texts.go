package main

// Tekstene til krasjrapportene, på norsk og engelsk (samme som i Yggdrasill PDF).
// Rekkefølge: spørsmålet ved oppstart (%s = programnavn), overskrift i meldingen,
// linje i personvern-avsnittet i Om.

var crashKeys = []string{"crashAsk", "crashIntro", "aboutPrivacyCrash"}

var crashTexts = map[string][]string{
	"nb": {"%s stoppet uventet forrige gang. Vil du sende en feilrapport, så feilen kan rettes?\n\nRapporten inneholder bare tekniske detaljer om feilen (ingen filer, filnavn eller brukernavn). Du ser den før noe sendes.",
		"Feilrapport (programmet stoppet uventet):",
		"• Stopper programmet uventet, lagres en feilrapport bare på din PC. Neste gang spør programmet om du vil sende den, og du ser hva den inneholder først."},
	"en": {"%s stopped unexpectedly last time. Do you want to send an error report so the problem can be fixed?\n\nThe report only contains technical details about the error (no files, file names or user names). You will see it before anything is sent.",
		"Error report (the program stopped unexpectedly):",
		"• If the program stops unexpectedly, an error report is saved on your PC only. Next time the program asks whether you want to send it, and you see what it contains first."},
}

func init() {
	for lang, v := range crashTexts {
		if translations[lang] == nil {
			continue
		}
		for i, k := range crashKeys {
			translations[lang][k] = v[i]
		}
	}
}
