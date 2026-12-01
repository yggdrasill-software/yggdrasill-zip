package main

// «Om»-vinduet: teksten settes sammen her (uten Windows-kode, så den kan testes).

import "strings"

// RepoPage er GitHub-siden til programmet. Åpnes bare når brukeren trykker på knappen.
const RepoPage = "https://github.com/yggdrasill-software/yggdrasill-zip"

// AboutText er hele teksten i «Om»-vinduet på valgt språk, med Windows-linjeskift.
func AboutText() string {
	// Samme rekkefølge som i Yggdrasill PDF: først om Yggdrasill, så hva programmet kan.
	parts := []string{
		T("aboutYggHead"),
		T("aboutP1"),
		"",
		T("aboutP2"),
		"",
		T("aboutP3"),
		"",
		T("aboutMadeBy"),
		"",
		T("aboutPrivacy", "Yggdrasill Zip"),
		T("aboutPrivacyTech"),
		T("aboutPrivacyCrash"),
		strings.TrimPrefix(T("about.privacyUpd"), "• "), // (punktlisten i Om er bare for funksjonene)
		"",
		T("aboutFeatHead"),
		T("aboutFeatures"),
		T("aboutFeatQuick"),
		"",
		T("aboutLimits"),
	}
	return strings.ReplaceAll(strings.Join(parts, "\n"), "\n", "\r\n")
}
