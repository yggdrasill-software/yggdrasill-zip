package main

// Tekstene til «Del»-knappen, på norsk og engelsk. Legges inn i translations ved oppstart.

var shareKeys = []string{"btnShare", "shareMail", "shareCopy", "shareCopied", "shareNoMail"}

var shareTexts = map[string][]string{
	"nb": {"Del  ▾", "Del med e-post, Teams og andre apper…", "Kopier fila (lim inn i e-post, chat eller mappe)", "Fila er kopiert. Lim den inn (Ctrl + V) i en e-post, en chat eller en mappe.", "Fant ikke noe e-postprogram som kan legge ved filer. Fila er kopiert i stedet: lim den inn (Ctrl + V) i e-posten."},
	"en": {"Share  ▾", "Share by email, Teams and other apps…", "Copy the file (paste into email, chat or a folder)", "The file has been copied. Paste it (Ctrl + V) into an email, a chat or a folder.", "No email program that can attach files was found. The file has been copied instead: paste it (Ctrl + V) into your email."},
}

func init() {
	for lang, v := range shareTexts {
		if translations[lang] == nil {
			continue
		}
		for i, k := range shareKeys {
			translations[lang][k] = v[i]
		}
	}
}
