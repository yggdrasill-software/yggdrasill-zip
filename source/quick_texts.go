package main

// Tekstene fra versjon 1.7: hurtigpanelet (nylige filer og mine mapper),
// «Pakk ut til» og passord på 7z. På norsk og engelsk. Legges inn i translations
// ved oppstart.

var quickTexts = map[string]map[string]string{
	"en": {
		"btnPassword":        "Password…",
		"dlgPickZipPw":       "Choose the zip or 7z file to add, change or remove a password on",
		"errPwZipOnly":       "Passwords can be added, changed or removed on .zip and .7z files. RAR, tar and archives split into parts (.001) can only be extracted.",
		"filterPw":           "Zip and 7z files",
		"quickRecent":        "Recent files",
		"quickFolder":        "Folder: %s",
		"quickAddFolder":     "Add folder…",
		"quickRemoveFolder":  "Remove folder",
		"quickClearRecent":   "Clear list",
		"quickEmptyRecent":   "No recent files yet. Archives you zip, extract or open show up here.",
		"quickEmptyFolder":   "No archives in this folder yet.",
		"quickMissingFolder": "This folder can't be found. It may have been moved, renamed or deleted.",
		"quickExtract":       "Extract",
		"quickShow":          "Show contents",
		"quickConfirmRemove": "Remove «%s» from your folders?\n\nThe folder itself and the files in it are not touched.",
		"quickConfirmClear":  "Clear the list of recent files?\n\nThe files themselves are not touched.",
		"folderDownloads":    "Downloads",
		"dlgPickFavorite":    "Choose a folder to show in the list",
		"extractTo":          "Extract to: %s",
		"extractNextTo":      "next to the archive",
		"extractPickFolder":  "Choose folder…",
		"extractAsk":         "Ask every time",
		"dlgExtractDefault":  "Choose the folder archives should be extracted to",
		"aboutFeatQuick":     "• Quick access to recent files and your own folders (such as Downloads)",
	},
	"nb": {
		"btnPassword":        "Passord…",
		"dlgPickZipPw":       "Velg zip- eller 7z-filen du vil sette, bytte eller fjerne passord på",
		"errPwZipOnly":       "Passord kan settes, byttes eller fjernes på .zip- og .7z-filer. RAR, tar og arkiver delt i biter (.001) kan bare pakkes ut.",
		"filterPw":           "Zip- og 7z-filer",
		"quickRecent":        "Nylige filer",
		"quickFolder":        "Mappe: %s",
		"quickAddFolder":     "Legg til mappe…",
		"quickRemoveFolder":  "Fjern mappen",
		"quickClearRecent":   "Tøm listen",
		"quickEmptyRecent":   "Ingen nylige filer ennå. Arkiver du pakker, pakker ut eller åpner, kommer her.",
		"quickEmptyFolder":   "Ingen arkiver i denne mappen ennå.",
		"quickMissingFolder": "Finner ikke denne mappen. Den kan være flyttet, gitt nytt navn eller slettet.",
		"quickExtract":       "Pakk ut",
		"quickShow":          "Vis innhold",
		"quickConfirmRemove": "Fjerne «%s» fra mappene dine?\n\nSelve mappen og filene i den røres ikke.",
		"quickConfirmClear":  "Tømme listen over nylige filer?\n\nSelve filene røres ikke.",
		"folderDownloads":    "Nedlastinger",
		"dlgPickFavorite":    "Velg en mappe som skal vises i listen",
		"extractTo":          "Pakk ut til: %s",
		"extractNextTo":      "ved siden av arkivet",
		"extractPickFolder":  "Velg mappe…",
		"extractAsk":         "Spør hver gang",
		"dlgExtractDefault":  "Velg mappen arkiver skal pakkes ut til",
		"aboutFeatQuick":     "• Rask tilgang til nylige filer og dine egne mapper (som Nedlastinger)",
	},
}

func init() {
	for lang, texts := range quickTexts {
		if translations[lang] == nil {
			continue
		}
		for k, v := range texts {
			translations[lang][k] = v
		}
	}
}
