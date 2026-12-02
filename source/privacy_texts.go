package main

// Personvern-teksten i «Om»-vinduet, på norsk og engelsk (samme tekst som i
// Yggdrasill PDF). %s er programnavnet. Legges inn i translations ved oppstart.

var privacyTexts = map[string]string{
	"en": "Privacy\n%s collects nothing about you. There is no account, no ads, no tracking and no statistics, and your files never leave your PC.\nThe program only goes online when you ask it to:\n• Check for updates: asks GitHub whether there is a new version (and downloads it if you want). Nothing about you is sent.\n• Feedback: sends only what you write, your email if you fill it in, and the program version, Windows version and language. This is shown before you press Send.\nSettings are stored only on your PC (in %%APPDATA%%\\Yggdrasill).",
	"nb": "Personvern\n%s samler ikke inn noe om deg. Det er ingen konto, ingen reklame, ingen sporing og ingen statistikk, og filene dine forlater aldri PC-en.\nProgrammet går bare på nett når du selv ber om det:\n• Se etter oppdateringer: spør GitHub om det finnes en ny versjon (og laster den ned hvis du vil). Ingenting om deg sendes.\n• Tilbakemelding: sender bare det du skriver, e-posten din hvis du fyller den inn, og programversjon, Windows-versjon og språk. Det vises før du trykker Send.\nInnstillingene lagres bare på din PC (i %%APPDATA%%\\Yggdrasill).",
}

func init() {
	for lang, v := range privacyTexts {
		if translations[lang] != nil {
			translations[lang]["aboutPrivacy"] = v
		}
	}
}
