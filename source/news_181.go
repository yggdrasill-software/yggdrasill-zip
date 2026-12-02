package main

// «Hva er nytt» for patch 1.8.1 (rettinger etter den uavhengige gjennomgangen), på norsk og engelsk.
var news181Texts = map[string]string{
	"nb": "• En skadet 7z-fil kunne få programmet til å stoppe. Nå får du en vanlig feilmelding.\n• «Pakk ut til» bruker nå alltid mappen du har valgt.\n• Avbrytes en utpakking, blir det ikke liggende igjen en halvferdig mappe.\n• Gamle zip-filer med kinesiske, japanske, russiske eller polske filnavn vises riktig.\n• Zip-filer som bruker en metode vi ikke støtter ennå, gir en tydelig melding med råd.\n• Tryggere: passordbytte på 7z skjer i Windows' midlertidige mappe, og Windows-filer lastes bare fra systemmappen.\n• Programmet finnes nå på norsk og engelsk. Ønsker du et annet språk, si fra med ✉ Tilbakemelding.",
	"en": "• A damaged 7z file could make the program stop. Now you get a normal error message.\n• “Extract to” now always uses the folder you have chosen.\n• If extracting is cancelled, no half-finished folder is left behind.\n• Old zip files with Chinese, Japanese, Russian or Polish file names are shown correctly.\n• Zip files that use a method we don't support yet give a clear message with advice.\n• Safer: changing the password on a 7z file happens in Windows' temporary folder, and Windows files are only loaded from the system folder.\n• The program is now available in English and Norwegian. Would you like another language? Tell us with ✉ Feedback.",
}

func init() {
	for lang, v := range news181Texts {
		if translations[lang] != nil {
			translations[lang]["news.v181"] = v
		}
	}
}
