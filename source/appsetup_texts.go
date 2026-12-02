package main

// Tekstene til førstegangsoppsettet (og de samme valgene under ⚙ Innstillinger),
// på norsk og engelsk. Samme fil i Yggdrasill PDF og Yggdrasill Zip.
// Rekkefølge: velkommen (%s = programnavn), innledning (%s = navnet på Innstillinger), språk, mørk modus,
// standardprogram-knapp (%s = programnavn), forklaring (%s = programnavn, %s = filtyper),
// Start-meny, skrivebord, oppgavelinjen, ferdig, feilmelding (%s = feilen),
// programmet ligger allerede på skrivebordet.

var setupKeys = []string{"setup.welcome", "setup.intro", "setup.language", "setup.dark", "setup.default", "setup.defaultHint",
	"setup.startMenu", "setup.desktop", "setup.taskbar", "setup.done", "setup.error", "setup.onDesktop"}

var setupTexts = map[string][]string{
	"nb": {"Velkommen til %s", "Velg hvordan du vil bruke programmet. Alt dette kan endres senere under ⚙ %s.",
		"Språk:", "Mørk modus", "Gjør %s til standardprogram…",
		"Windows åpner «Standardapper». Velg %s for filtypene du vil (%s). Av sikkerhetshensyn må du gjøre dette valget selv i Windows.",
		"Snarvei i Start-menyen", "Snarvei på skrivebordet",
		"Fest til oppgavelinjen: Windows lar ikke programmer gjøre dette selv. Høyreklikk på programmets ikon på oppgavelinjen mens det er åpent, og velg «Fest til oppgavelinjen».",
		"Ferdig", "Det gikk ikke:\n\n%s", "(programmet ligger allerede på skrivebordet)"},
	"en": {"Welcome to %s", "Choose how you want to use the program. You can change all of this later in ⚙ %s.",
		"Language:", "Dark mode", "Make %s the default program…",
		"Windows opens “Default apps”. Choose %s for the file types you want (%s). For security reasons, Windows requires you to make this choice yourself.",
		"Shortcut in the Start menu", "Shortcut on the desktop",
		"Pin to the taskbar: Windows doesn't let programs do this themselves. Right-click the program's icon on the taskbar while it is open and choose “Pin to taskbar”.",
		"Done", "That didn't work:\n\n%s", "(the program is already on the desktop)"},
}

// Anbefalingen under «Se etter oppdateringer automatisk» (velkomstvinduet og Innstillinger).
var setupUpdRec = map[string]string{
	"nb": "Anbefales sterkt: da får du sikkerhetsrettinger og nye funksjoner med en gang. Programmet spør bare GitHub om det finnes en ny versjon, og sender ingenting om deg.",
	"en": "Strongly recommended: you get security fixes and new features right away. The program only asks GitHub whether there is a new version, and sends nothing about you.",
}

// Linje i personvern-avsnittet i Om (begge programmene).
var privacyUpdTexts = map[string]string{
	"nb": "• Automatisk oppdateringssjekk ved oppstart (kan slås av i ⚙ Innstillinger) spør bare GitHub om det finnes en ny versjon. Ingenting lastes ned eller installeres før du selv trykker på knappen for det. Uten internett hoppes sjekken bare over.",
	"en": "• The automatic update check at startup (can be turned off in ⚙ Settings) only asks GitHub whether there is a new version. Nothing is downloaded or installed until you press the button for it yourself. Without internet, the check is simply skipped.",
}
