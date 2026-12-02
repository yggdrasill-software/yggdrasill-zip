package main

// «Kjente begrensninger» nederst i Om-vinduet, på norsk og engelsk. Ærlig og nøkternt,
// uten å love datoer (tekst fra «Styring\Kjente svakheter og planer.md»).
// RAR er en lisensregel (bare WinRAR får lage RAR), ikke en svakhet ved programmet.

var limitsTexts = map[string]string{
	"nb": "Kjente begrensninger: programmet er ikke digitalt signert ennå, så Windows kan advare første gang. RAR kan pakkes ut, men ikke lages, fordi formatet er lisensbeskyttet (som i de fleste gratisprogrammer). Krypterte zip-filer åpnes ikke i Windows' innebygde zip. Zip-filer pakket med Deflate64, BZip2 eller LZMA kan ikke pakkes ut ennå. Vi retter meldte feil først, og legger til én ny ting om gangen, uten å love noen dato. Programmet finnes på norsk og engelsk. Ønsker du et annet språk, si fra med ✉ Tilbakemelding, så vurderer vi det.",
	"en": "Known limitations: the program is not digitally signed yet, so Windows may warn the first time. RAR can be extracted but not created, because the format is licence-protected (as in most free programs). Encrypted zip files don't open in Windows' built-in zip support. Zip files packed with Deflate64, BZip2 or LZMA can't be extracted yet. We fix reported bugs first, and add one new thing at a time, without promising dates. The program is available in English and Norwegian. If you would like another language, let us know with ✉ Feedback and we will consider it.",
}

func init() {
	for lang, v := range limitsTexts {
		if translations[lang] != nil {
			translations[lang]["aboutLimits"] = v
		}
	}
}
