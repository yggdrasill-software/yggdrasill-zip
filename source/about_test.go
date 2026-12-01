package main

import (
	"strings"
	"testing"
	"time"
)

func TestAboutText(t *testing.T) {
	defer setLanguage("en")
	for _, l := range languages {
		setLanguage(l.Code)
		s := AboutText()
		if strings.Count(s, "•") != 11 {
			t.Errorf("%s: %d punkter i funksjonslisten", l.Code, strings.Count(s, "•"))
		}
		if !strings.Contains(s, "Yggdrasill") && !strings.Contains(s, "Yggdrasil") {
			t.Errorf("%s: mangler navnet", l.Code)
		}
		if strings.Contains(strings.ReplaceAll(s, "\r\n", ""), "\n") {
			t.Errorf("%s: linjeskift uten \\r", l.Code)
		}
		if v := VersionLine(); !strings.Contains(v, AppVersion) || !strings.Contains(v, "2026") || strings.Contains(v, "%!") {
			t.Errorf("%s: versjonen vises ikke", l.Code)
		}
	}
	setLanguage("nb")
	if !strings.Contains(AboutText(), "Yggdrasill Zip samler ikke inn noe om deg") || !strings.Contains(AboutText(), `%APPDATA%\Yggdrasill`) {
		t.Fatal("personvern-teksten mangler eller er feil")
	}
	if v := VersionLine(); v != "Versjon "+AppVersion+" · 1. desember 2026" && BuildDate == "2026-12-01" {
		t.Fatal(v)
	}
	if !strings.Contains(AboutText(), "(uavhengig utvikler), med hjelp av AI (Claude).") {
		t.Fatal("mangler linjen om hvem som har laget programmet")
	}
	if !strings.Contains(AboutText(), "du betaler én gang og eier programmet for alltid, med alle oppdateringer") {
		t.Fatal("Tors tekst om pris er endret")
	}
	if !strings.HasPrefix(UpdatePage, RepoPage+"/") {
		t.Fatal("GitHub-lenkene peker ulike steder")
	}
}

func TestFormatDate(t *testing.T) {
	d := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	for lang, want := range map[string]string{
		"en": "December 1, 2026", "nb": "1. desember 2026", "sv": "1 december 2026",
		"fr": "1er décembre 2026", "es": "1 de diciembre de 2026", "pl": "1 grudnia 2026",
		"ja": "2026年12月1日", "ko": "2026년 12월 1일", "xx": "December 1, 2026",
	} {
		if got := FormatDate(lang, d); got != want {
			t.Errorf("%s: %q, ville ha %q", lang, got, want)
		}
	}
	for _, l := range languages {
		if l.Code != "zh" && l.Code != "ja" && l.Code != "ko" && len(strings.Fields(monthNames[l.Code])) != 12 {
			t.Errorf("%s mangler månedsnavn", l.Code)
		}
	}
	if _, err := time.Parse("2006-01-02", BuildDate); err != nil {
		t.Fatal("BuildDate er ikke en dato:", BuildDate)
	}
}
