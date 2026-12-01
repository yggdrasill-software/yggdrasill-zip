package main

// Krasjrapporter. Stopper programmet uventet, skriver Go selv feilmeldingen og
// hvor i koden det skjedde til en fil i %APPDATA%\Yggdrasill (bare på din PC).
// Neste gang programmet starter, spør det om rapporten skal sendes. Den vises
// først i tilbakemeldingsvinduet, og ingenting sendes uten at brukeren trykker
// «Send». Brukernavn og filstier fjernes fra rapporten. Samme kode i Zip og PDF.

import (
	"os"
	"path/filepath"
	"regexp"
	"runtime/debug"
	"strings"
)

const maxCrashReport = 12000 // tegn: nok til feilmelding og stakk, men ikke mer

// crashFile er fila Go skriver krasjen til.
func crashFile(settingsDir, app string) string {
	return filepath.Join(settingsDir, app+"-krasj.txt")
}

// startCrashCapture leser en eventuell rapport fra forrige gang (og tømmer fila),
// og ber Go skrive neste krasj dit. Gir rapporten (tom hvis forrige kjøring gikk bra).
func startCrashCapture(path string) (previous string) {
	if path == "" {
		return ""
	}
	if b, err := os.ReadFile(path); err == nil && len(strings.TrimSpace(string(b))) > 0 {
		previous = string(b)
	}
	os.MkdirAll(filepath.Dir(path), 0o755)
	f, err := os.Create(path) // tom fil: blir bare skrevet til hvis programmet krasjer
	if err != nil {
		return previous
	}
	debug.SetCrashOutput(f, debug.CrashOptions{})
	f.Close() // Go har sin egen kopi av filen
	return previous
}

var (
	reWinPath  = regexp.MustCompile(`(?i)(\b[a-z]:|%USERPROFILE%|\\\\[^\\\s]+)\\[^\n"<>|*?]*`)
	reAddrArgs = regexp.MustCompile(`\(0x[0-9a-fx, .…]+\)`)
)

// SanitizeCrash fjerner det som kan si noe om brukeren: brukernavn, hjemmemappe
// og alle filstier. Kortes ned hvis den er veldig lang.
func SanitizeCrash(report, home, user string) string {
	if home != "" {
		report = strings.ReplaceAll(report, home, "%USERPROFILE%")
	}
	// Stier på brukerens PC fjernes (de kan inneholde navn). En sti kan ha mellomrom,
	// så den regnes til «: » (slik Go skriver feil) eller linjeslutt.
	// Filnavn i Go-koden (som yggdrasillzip/archive.go:601) beholdes.
	report = reWinPath.ReplaceAllStringFunc(report, func(p string) string {
		if i := strings.Index(p, ": "); i >= 0 {
			return "<path>" + p[i:]
		}
		return "<path>"
	})
	if user != "" && len(user) >= 3 {
		report = regexp.MustCompile(`(?i)\b`+regexp.QuoteMeta(user)+`\b`).ReplaceAllString(report, "<user>")
	}
	report = reAddrArgs.ReplaceAllString(report, "(…)")
	report = strings.TrimSpace(report)
	if r := []rune(report); len(r) > maxCrashReport {
		report = string(r[:maxCrashReport]) + "\n…"
	}
	return report
}
