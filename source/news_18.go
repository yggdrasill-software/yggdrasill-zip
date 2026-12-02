package main

// Flere punkter i «Hva er nytt» for 1.8, på norsk og engelsk.
var news18Texts = map[string]string{
	"nb": "• Fremdrift i prosent mens programmet pakker og pakker ut, og en vennlig forklaring hvis du prøver å lage en RAR-fil.",
	"en": "• Progress in percent while zipping and extracting, and a friendly explanation if you try to create a RAR file.",
}

func init() {
	for lang, v := range news18Texts {
		if translations[lang] != nil {
			translations[lang]["news.more18"] = v
		}
	}
}
