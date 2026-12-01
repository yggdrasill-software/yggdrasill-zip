package main

// Innstillinger som huskes mellom gangene: språk, lys/mørk modus, delestørrelse
// og om programmet skal se etter oppdateringer når det starter.
// Lagres i %APPDATA%\Yggdrasill\YggdrasillZip.json.

import (
	"encoding/json"
	"os"
	"path/filepath"
)

type settings struct {
	Language string `json:"language"` // "en", "nb", ...
	Theme    string `json:"theme"`    // "light", "dark" eller "system"
	SplitMB  int    `json:"split_mb"` // størrelse på hver del når zip-filer deles opp
	Format   string `json:"format"`   // "zip" eller "7z": hva det pakkes til
	// AutoUpdate: se etter oppdateringer når programmet starter. Av som standard.
	AutoUpdate bool `json:"auto_update"`

	// Hurtigtilgang (1.7): mappene brukeren har valgt, nylige filer og hva listen viser.
	Favorites    []string `json:"favorites"`
	FavoritesSet bool     `json:"favorites_set"` // Nedlastinger er foreslått én gang
	Recent       []string `json:"recent"`
	QuickView    string   `json:"quick_view"` // "" = nylige filer, ellers en av mappene
	// Utpakking: ExtractTo "" = ved siden av arkivet. ExtractAsk = spør hver gang.
	ExtractTo  string `json:"extract_to"`
	ExtractAsk bool   `json:"extract_ask"`
	// SetupDone: velkomstvinduet (førstegangsoppsettet) er vist og lukket.
	SetupDone bool `json:"setup_done"`
	// SeenVersion: siste versjon brukeren har sett «Hva er nytt» for (eller startet).
	SeenVersion string `json:"seen_version"`
}

var splitSizesMB = []int{10, 25, 50, 100, 700, 4000}

func defaultSettings() settings {
	return settings{Language: "en", Theme: "system", SplitMB: 25, Format: "zip"}
}

// settingsPath er %APPDATA%\Yggdrasill\YggdrasillZip.json: samme mappe som
// Yggdrasill PDF bruker, én fil per program. Ingenting lagres ved siden av programmet.
func settingsPath() string {
	dir, err := os.UserConfigDir()
	if err != nil {
		return ""
	}
	return filepath.Join(dir, "Yggdrasill", "YggdrasillZip.json")
}

// legacySettingsPaths er der eldre utgaver lagret innstillingene:
// %APPDATA%\Yggdrasill Zip\settings.json (til 1.6) og «Ygdrasil Zip» (1.2).
func legacySettingsPaths() []string {
	dir, err := os.UserConfigDir()
	if err != nil {
		return nil
	}
	return []string{
		filepath.Join(dir, "Yggdrasill Zip", "settings.json"),
		filepath.Join(dir, "Ygdrasil Zip", "settings.json"),
	}
}

// loadSettingsMigrating leser innstillingene. Finnes ikke den nye fila ennå, tas
// valgene med fra en eldre fil, som så slettes (og den gamle mappen, hvis den er tom).
func loadSettingsMigrating(path string, legacy []string) settings {
	if path == "" {
		return defaultSettings()
	}
	if _, err := os.Stat(path); err != nil {
		for _, old := range legacy {
			if old == "" || samePath(old, path) {
				continue
			}
			if _, err := os.Stat(old); err != nil {
				continue
			}
			s := loadSettings(old)
			if saveSettings(path, s) == nil {
				for _, o := range legacy {
					if o != "" && !samePath(o, path) && os.Remove(o) == nil {
						os.Remove(filepath.Dir(o)) // bare hvis mappen nå er tom
					}
				}
			}
			return s
		}
	}
	return loadSettings(path)
}
func loadSettings(path string) settings {
	s := defaultSettings()
	if path == "" {
		return s
	}
	b, err := os.ReadFile(path)
	if err != nil {
		return s
	}
	var f settings
	if json.Unmarshal(b, &f) != nil {
		return s
	}
	if _, ok := translations[f.Language]; ok {
		s.Language = f.Language
	}
	for _, m := range splitSizesMB {
		if f.SplitMB == m {
			s.SplitMB = m
		}
	}
	s.AutoUpdate = f.AutoUpdate
	for _, d := range f.Favorites {
		if filepath.IsAbs(d) {
			s.Favorites = addFavorite(s.Favorites, d)
		}
	}
	s.FavoritesSet = f.FavoritesSet
	for i := len(f.Recent) - 1; i >= 0; i-- {
		if filepath.IsAbs(f.Recent[i]) {
			s.Recent = addRecent(s.Recent, f.Recent[i])
		}
	}
	if f.QuickView == "" || filepath.IsAbs(f.QuickView) {
		s.QuickView = f.QuickView
	}
	if f.ExtractTo == "" || filepath.IsAbs(f.ExtractTo) {
		s.ExtractTo = f.ExtractTo
	}
	s.ExtractAsk = f.ExtractAsk
	s.SetupDone = f.SetupDone
	s.SeenVersion = f.SeenVersion
	if f.Format == "7z" {
		s.Format = "7z"
	}
	switch f.Theme {
	case "light", "dark", "system":
		s.Theme = f.Theme
	}
	return s
}

func saveSettings(path string, s settings) error {
	if path == "" {
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	b, _ := json.MarshalIndent(s, "", "  ")
	return os.WriteFile(path, b, 0o644)
}
