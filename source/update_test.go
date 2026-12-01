package main

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestCompareVersions(t *testing.T) {
	cases := []struct {
		a, b string
		want int
	}{
		{"1.8", "1.7", 1}, {"v1.8", "1.8", 0}, {"1.7", "v1.8", -1},
		{"1.10", "1.9", 1}, // tall, ikke tekst
		{"1.8.1", "1.8", 1}, {"1.8.0", "1.8", 0}, {"2.0", "1.99", 1},
		{"V1.8-beta", "1.8", 0}, {"", "1.0", -1},
	}
	for _, c := range cases {
		if got := CompareVersions(c.a, c.b); got != c.want {
			t.Errorf("CompareVersions(%q, %q) = %d, ville ha %d", c.a, c.b, got, c.want)
		}
	}
}

// fakeGitHub later som GitHub: /latest svarer med en release, /dl gir exe-fila.
func fakeGitHub(t *testing.T, tag string, exe []byte, status int) *httptest.Server {
	t.Helper()
	var srv *httptest.Server
	srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if ua := r.Header.Get("User-Agent"); !strings.HasPrefix(ua, "Yggdrasill Zip/") {
			t.Errorf("User-Agent %q", ua)
		}
		switch r.URL.Path {
		case "/latest":
			if status != 0 {
				w.WriteHeader(status)
				return
			}
			fmt.Fprintf(w, `{"tag_name":%q,"body":"- Ny knapp\n- Raskere","html_url":"%s/side",
				"assets":[{"name":"LESMEG.md","browser_download_url":"%s/dl/LESMEG.md","size":5},
				          {"name":"YggdrasillZip.exe","browser_download_url":"%s/dl/YggdrasillZip.exe","size":%d,"digest":"sha256:%s"}]}`,
				tag, srv.URL, srv.URL, srv.URL, len(exe), shaHex(exe))
		case "/dl/YggdrasillZip.exe":
			w.Write(exe)
		default:
			http.NotFound(w, r)
		}
	}))
	return srv
}

func TestCheckLatest(t *testing.T) {
	exe := append([]byte("MZ"), make([]byte, 1000)...)
	srv := fakeGitHub(t, "v9.9", exe, 0)
	defer srv.Close()
	rel, err := CheckLatest(context.Background(), srv.URL+"/latest", srv.URL+"/dl/")
	if err != nil {
		t.Fatal(err)
	}
	if rel.Version() != "9.9" || !rel.IsNewer() {
		t.Errorf("versjon %q, nyere=%v", rel.Version(), rel.IsNewer())
	}
	if rel.AssetURL != srv.URL+"/dl/YggdrasillZip.exe" || rel.AssetSize != int64(len(exe)) {
		t.Errorf("fikk %q (%d)", rel.AssetURL, rel.AssetSize)
	}
	if !strings.Contains(rel.Notes, "Ny knapp") || rel.Page != srv.URL+"/side" {
		t.Errorf("notater/side: %q %q", rel.Notes, rel.Page)
	}

	// Nedlasting fra et annet sted enn vårt eget repo godtas ikke.
	rel, err = CheckLatest(context.Background(), srv.URL+"/latest", "https://github.com/yggdrasill-software/yggdrasill-zip/releases/download/")
	if err != nil || rel.AssetURL != "" {
		t.Errorf("fremmed nedlasting ble godtatt: %q %v", rel.AssetURL, err)
	}

	// Samme versjon som programmet: ikke nyere.
	same := fakeGitHub(t, "v"+AppVersion, exe, 0)
	defer same.Close()
	if rel, _ := CheckLatest(context.Background(), same.URL+"/latest", same.URL+"/dl/"); rel.IsNewer() {
		t.Error("samme versjon regnet som nyere")
	}
}

func TestCheckLatestNoReleases(t *testing.T) {
	srv := fakeGitHub(t, "", nil, http.StatusNotFound)
	defer srv.Close()
	if _, err := CheckLatest(context.Background(), srv.URL+"/latest", srv.URL+"/dl/"); !errors.Is(err, ErrNoReleases) {
		t.Errorf("fikk %v", err)
	}
	bad := fakeGitHub(t, "", nil, http.StatusInternalServerError)
	defer bad.Close()
	if _, err := CheckLatest(context.Background(), bad.URL+"/latest", bad.URL+"/dl/"); err == nil || errors.Is(err, ErrNoReleases) {
		t.Errorf("fikk %v", err)
	}
}

func TestDownloadAndReplace(t *testing.T) {
	exe := append([]byte("MZ ny versjon"), make([]byte, 300000)...)
	srv := fakeGitHub(t, "v9.9", exe, 0)
	defer srv.Close()
	dir := t.TempDir()
	cur := filepath.Join(dir, "YggdrasillZip.exe")
	os.WriteFile(cur, []byte("MZ gammel"), 0o644)

	var steps []int
	newFile := cur + ".new"
	if err := DownloadUpdate(context.Background(), srv.URL+"/dl/YggdrasillZip.exe", int64(len(exe)), shaHex(exe), newFile, func(p int) { steps = append(steps, p) }); err != nil {
		t.Fatal(err)
	}
	if len(steps) == 0 || steps[len(steps)-1] != 100 {
		t.Errorf("fremdrift %v", steps)
	}
	if err := ReplaceSelf(cur, newFile); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(cur); string(b) != string(exe) {
		t.Error("programfila ble ikke byttet ut")
	}
	if b, _ := os.ReadFile(cur + ".old"); string(b) != "MZ gammel" {
		t.Error("den gamle fila mangler")
	}
	CleanupOld(cur)
	if _, err := os.Stat(cur + ".old"); !os.IsNotExist(err) {
		t.Error("den gamle fila ble ikke ryddet bort")
	}
}

func TestDownloadRejectsBadFiles(t *testing.T) {
	dir := t.TempDir()
	// Ikke et Windows-program.
	srv := fakeGitHub(t, "v9.9", []byte("<html>feil</html>"), 0)
	defer srv.Close()
	dest := filepath.Join(dir, "ny.exe")
	if err := DownloadUpdate(context.Background(), srv.URL+"/dl/YggdrasillZip.exe", 0, "", dest, nil); err == nil {
		t.Error("godtok fil som ikke er et program")
	}
	if _, err := os.Stat(dest); !os.IsNotExist(err) {
		t.Error("ugyldig fil ble liggende igjen")
	}
	// Feil størrelse (avbrutt nedlasting).
	exe := append([]byte("MZ"), make([]byte, 100)...)
	srv2 := fakeGitHub(t, "v9.9", exe, 0)
	defer srv2.Close()
	if err := DownloadUpdate(context.Background(), srv2.URL+"/dl/YggdrasillZip.exe", 999, "", dest, nil); err == nil {
		t.Error("godtok feil størrelse")
	}
}

// Går byttet galt, skal den gamle programfila være på plass igjen.
func TestReplaceSelfRollsBack(t *testing.T) {
	dir := t.TempDir()
	cur := filepath.Join(dir, "YggdrasillZip.exe")
	os.WriteFile(cur, []byte("MZ gammel"), 0o644)
	if err := ReplaceSelf(cur, filepath.Join(dir, "finnes-ikke.new")); err == nil {
		t.Fatal("ventet feil")
	}
	if b, _ := os.ReadFile(cur); string(b) != "MZ gammel" {
		t.Error("den gamle programfila ble ikke satt tilbake")
	}
}

func TestSettingsAutoUpdate(t *testing.T) {
	p := filepath.Join(t.TempDir(), "settings.json")
	if loadSettings(p).AutoUpdate {
		t.Error("automatisk sjekk skal være av som standard")
	}
	st := defaultSettings()
	st.AutoUpdate = true
	if err := saveSettings(p, st); err != nil {
		t.Fatal(err)
	}
	if got := loadSettings(p); !reflect.DeepEqual(got, st) {
		t.Errorf("fikk %+v", got)
	}
	os.WriteFile(p, []byte(`{"language":"nb"}`), 0o644)
	if loadSettings(p).AutoUpdate {
		t.Error("gamle innstillinger uten valget skal gi av")
	}
}

// Kunne ikke den nye utgaven starte, settes den gamle tilbake.
func TestRestoreOld(t *testing.T) {
	dir := t.TempDir()
	cur := filepath.Join(dir, "YggdrasillZip.exe")
	os.WriteFile(cur, []byte("MZ gammel"), 0o644)
	os.WriteFile(cur+".new", []byte("MZ ny"), 0o644)
	if err := ReplaceSelf(cur, cur+".new"); err != nil {
		t.Fatal(err)
	}
	if err := RestoreOld(cur); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(cur); string(b) != "MZ gammel" {
		t.Errorf("fikk %q", b)
	}
	for _, x := range []string{".old", ".failed", ".new"} {
		if _, err := os.Stat(cur + x); !os.IsNotExist(err) {
			t.Errorf("%s ble liggende igjen", x)
		}
	}
	// Uten noen gammel fil skal ingenting røres.
	if err := RestoreOld(cur); err == nil {
		t.Error("ventet feil uten gammel fil")
	}
	if b, _ := os.ReadFile(cur); string(b) != "MZ gammel" {
		t.Error("programfila ble endret")
	}
}

func TestBadDownloadIsTranslated(t *testing.T) {
	defer setLanguage("en")
	setLanguage("nb")
	if ErrBadDownload.Error() != "Nedlastingen ble ikke riktig. Prøv igjen senere." {
		t.Errorf("fikk %q", ErrBadDownload.Error())
	}
}

func TestUpdateTranslations(t *testing.T) {
	defer setLanguage("en")
	for _, l := range languages {
		setLanguage(l.Code)
		if !strings.Contains(T("btnUpdate"), "⟳") || !strings.Contains(T("btnUpdateNew", "9.9"), "9.9") {
			t.Errorf("%s: knappetekst", l.Code)
		}
		if !strings.Contains(T("updCurrent", AppVersion), "Yggdrasill Zip "+AppVersion) {
			t.Errorf("%s: updCurrent %q", l.Code, T("updCurrent", AppVersion))
		}
		info := T("updInfo")
		if !strings.Contains(info, "Yggdrasill Zip") || !strings.Contains(info, "GitHub") || strings.Contains(info, "PDF") {
			t.Errorf("%s: updInfo %q", l.Code, info)
		}
		if !strings.Contains(T("updDownloading", 42), "42 %") {
			t.Errorf("%s: updDownloading %q", l.Code, T("updDownloading", 42))
		}
	}
	setLanguage("nb")
	if T("btnUpdate") != "⟳ Se etter oppdateringer" || T("updAuto") != "Sjekk automatisk ved oppstart" || T("updInstall") != "Last ned og oppdater" {
		t.Error("norske tekster stemmer ikke med det Tor ba om")
	}
}

func TestUpdateURLs(t *testing.T) {
	for _, u := range []string{UpdateAPI, UpdatePage, downloadPrefix} {
		if !strings.HasPrefix(u, "https://") || !strings.Contains(u, "yggdrasill-software/yggdrasill-zip") {
			t.Errorf("rar adresse %s", u)
		}
	}
}
