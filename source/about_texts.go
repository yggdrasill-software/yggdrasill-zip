package main

// Tekstene i «Om»-vinduet, på alle språk. Holdes for seg selv fordi de er
// lange; de legges inn i translations når programmet starter.
// Den norske teksten om Yggdrasill er Tors original; de andre er oversatt fra den.

func init() {
	for lang, m := range aboutTranslations {
		if translations[lang] == nil {
			translations[lang] = map[string]string{}
		}
		for k, v := range m {
			translations[lang][k] = v
		}
	}
}

var aboutTranslations = map[string]map[string]string{
	"en": {
		"btnAbout":      "ⓘ About",
		"aboutTitle":    "About Yggdrasill Zip",
		"aboutVersion":  "Version %s · %s",
		"aboutFeatHead": "What Yggdrasill Zip can do",
		"aboutFeatures": "• Zip files and folders to zip or 7z, just by dragging them in\n• Extract zip, 7z, rar, tar, tar.gz and more\n• See what is inside an archive and extract only what you want\n• Passwords with strong AES-256 encryption\n• Split large files into parts (for example for email)\n• Explorer right-click menu, English and Norwegian, light and dark mode",
		"aboutYggHead":  "About Yggdrasill",
		"aboutP1":       "Yggdrasill is a small family of simple programs for Windows. No ads, no sign-in, no subscription and no watermarks. Everything happens on your own PC.",
		"aboutP2":       "The name comes from Yggdrasill, the world tree in Norse mythology, which stretches its branches over the whole earth and gives life and health. The Bible has a similar picture: the tree of life, with leaves “for the healing of the nations”, and the tree where the birds of the air make their nests. That is how I want these programs to be: something useful that everyone can use.",
		"aboutP3":       "Today a lot of software is about subscriptions, ads and collecting data. I want to offer a cleaner and less greedy alternative to the tools most people use every day. Most Yggdrasill programs are free. If a program is ever going to cost something, it will be very affordable: you pay once and own the program forever, with all updates.",
		"aboutMadeBy":   "Made by Yggdrasill Software, Norway (independent developer), with help from AI (Claude).",
	},
	"nb": {
		"btnAbout":      "ⓘ Om",
		"aboutTitle":    "Om Yggdrasill Zip",
		"aboutVersion":  "Versjon %s · %s",
		"aboutFeatHead": "Dette kan Yggdrasill Zip",
		"aboutFeatures": "• Pakk filer og mapper til zip eller 7z, bare ved å dra dem inn\n• Pakk ut zip, 7z, rar, tar, tar.gz og flere\n• Se hva som ligger i et arkiv, og pakk ut bare det du vil\n• Passord med sterk AES-256-kryptering\n• Del opp store filer i biter (f.eks. for e-post)\n• Høyreklikk-meny i Utforsker, norsk og engelsk, lys og mørk modus",
		"aboutYggHead":  "Om Yggdrasill",
		"aboutP1":       "Yggdrasill er en liten familie med enkle programmer for Windows. Ingen reklame, ingen innlogging, ingen abonnement og ingen vannmerker. Alt skjer på din egen PC.",
		"aboutP2":       "Navnet kommer fra Yggdrasill, verdenstreet i norrøn mytologi, som strekker greinene sine over hele jorden og gir liv og helse. Bibelen har et lignende bilde: livets tre, med blader «til legedom for folkene», og treet der himmelens fugler bygger rede. Slik ønsker jeg at disse programmene skal være: noe nyttig som alle kan bruke.",
		"aboutP3":       "I dag handler mye programvare om abonnementer, reklame og å samle inn data. Jeg vil bidra med et renere og mindre grådig alternativ til de verktøyene folk flest bruker hver dag. De fleste Yggdrasill-programmene er gratis. Hvis et program en gang skal koste noe, blir det svært rimelig: du betaler én gang og eier programmet for alltid, med alle oppdateringer.",
		"aboutMadeBy":   "Laget av Yggdrasill Software, Norge (uavhengig utvikler), med hjelp av AI (Claude).",
	},
}
