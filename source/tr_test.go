package main

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func verbs(s string) string {
	var out []string
	for i := 0; i+1 < len(s); i++ {
		if s[i] == '%' {
			out = append(out, s[i:i+2])
			i++
		}
	}
	return strings.Join(out, ",")
}

func TestTranslationsComplete(t *testing.T) {
	en := translations["en"]
	for _, l := range languages {
		tr, ok := translations[l.Code]
		if !ok {
			t.Errorf("%s mangler helt", l.Code)
			continue
		}
		for k, v := range en {
			got, ok := tr[k]
			if !ok {
				t.Errorf("%s mangler %s", l.Code, k)
				continue
			}
			if verbs(got) != verbs(v) {
				t.Errorf("%s/%s: %q har andre %%-felt enn engelsk", l.Code, k, got)
			}
		}
		for k := range tr {
			if _, ok := en[k]; !ok {
				t.Errorf("%s har ukjent nøkkel %s", l.Code, k)
			}
		}
		if _, ok := flagPainters[l.Flag]; !ok {
			t.Errorf("mangler flagg %s", l.Flag)
		}
	}
	if len(translations) != len(languages) {
		t.Errorf("%d oversettelser, %d språk", len(translations), len(languages))
	}
}

func TestLocalizedErrors(t *testing.T) {
	defer setLanguage("en")
	setLanguage("nb")
	if ErrWrongPassword.Error() != "Feil passord." {
		t.Fatal(ErrWrongPassword.Error())
	}
	setLanguage("de")
	e := lerr("errRead", errors.New("x"), "a.txt")
	if !strings.HasPrefix(e.Error(), "a.txt kann nicht gelesen werden") {
		t.Fatal(e.Error())
	}
	setLanguage("xx") // ukjent: beholder forrige
	if langCode() != "de" {
		t.Fatal(langCode())
	}
}

func TestSettings(t *testing.T) {
	p := t.TempDir() + "/sub/settings.json"
	if s := loadSettings(p); s.Language != "en" || s.Theme != "system" {
		t.Fatalf("standard: %+v", s)
	}
	if err := saveSettings(p, settings{Language: "nb", Theme: "dark"}); err != nil {
		t.Fatal(err)
	}
	if s := loadSettings(p); s.Language != "nb" || s.Theme != "dark" {
		t.Fatalf("lest: %+v", s)
	}
	saveSettings(p, settings{Language: "klingon", Theme: "rosa"})
	if s := loadSettings(p); s.Language != "en" || s.Theme != "system" {
		t.Fatalf("ugyldig: %+v", s)
	}
}

func TestSettingsMigration(t *testing.T) {
	d := t.TempDir()
	old, nu := filepath.Join(d, "Yggdrasill Zip", "settings.json"), filepath.Join(d, "Yggdrasill", "YggdrasillZip.json")
	saveSettings(old, settings{Language: "nb", Theme: "dark"})
	if s := loadSettingsMigrating(nu, []string{old}); s.Language != "nb" || s.Theme != "dark" {
		t.Fatalf("%+v", s)
	}
	if s := loadSettings(nu); s.Language != "nb" {
		t.Fatal("ble ikke kopiert til ny fil")
	}
	if _, err := os.Stat(filepath.Dir(old)); !os.IsNotExist(err) {
		t.Error("den gamle fila/mappen ble ikke ryddet bort")
	}
}
