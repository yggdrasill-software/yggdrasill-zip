package main

// Endringsloggen for tidligere publiserte versjoner av Yggdrasill Zip, på norsk og engelsk
// (vises i «Hva er nytt – alle versjoner»). Rekkefølge: 1.6, 1.5.

var oldNewsKeys = []string{"news.v16", "news.v15"}

var oldNewsTexts = map[string][]string{
	"nb": {"• Lag 7z-arkiver (ofte mye mindre enn zip), også med passord og delt opp i flere deler.\n• Pakk ut tar, tar.gz, tar.bz2, tar.xz og tar.zst, og enkeltfiler som .gz, .bz2, .xz og .zst.\n• Zip-passord med æ, ø og å virker nå også i 7-Zip.\n• Åpne PDF-er i Yggdrasill PDF, og nytt Om-vindu.",
		"• Første versjon: pakk filer og mapper til zip, og pakk ut zip, 7z og rar (også med passord og i flere deler).\n• Se hva som er inni et arkiv, og pakk ut bare det du vil.\n• Passord (AES-256) og oppdeling av store zip-filer.\n• Høyreklikk-meny i Utforsker, 18 språk og lys/mørk modus."},
	"en": {"• Create 7z archives (often much smaller than zip), also with a password and split into parts.\n• Extract tar, tar.gz, tar.bz2, tar.xz and tar.zst, and single files such as .gz, .bz2, .xz and .zst.\n• Zip passwords with letters like æ, ø and å now also work in 7-Zip.\n• Open PDFs in Yggdrasill PDF, and a new About window.",
		"• First version: zip files and folders, and extract zip, 7z and rar (also with passwords and in several parts).\n• See what is inside an archive, and extract only what you want.\n• Passwords (AES-256) and splitting large zip files.\n• Explorer right-click menu, 18 languages and light/dark mode."},
}

func init() {
	for lang, v := range oldNewsTexts {
		if translations[lang] == nil {
			continue
		}
		for i, k := range oldNewsKeys {
			translations[lang][k] = v[i]
		}
	}
	for lang, v := range rollbackTexts { // rollback_texts.go (felles med Yggdrasill PDF)
		if translations[lang] == nil {
			continue
		}
		for i, k := range rollbackKeys {
			translations[lang][k] = v[i]
		}
	}
}
