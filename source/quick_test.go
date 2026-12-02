package main

import (
	"archive/zip"
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestRecentList(t *testing.T) {
	var l []string
	for i := 0; i < maxRecent+5; i++ {
		l = addRecent(l, fmt.Sprintf(`C:\a\%d.zip`, i))
	}
	if len(l) != maxRecent || l[0] != fmt.Sprintf(`C:\a\%d.zip`, maxRecent+4) {
		t.Fatalf("%d %v", len(l), l[:2])
	}
	l = addRecent(l, `c:\A\20.ZIP`) // samme fil, andre bokstaver: flyttes først, ikke dobbel
	if len(l) != maxRecent || l[0] != `c:\A\20.ZIP` || l[1] != `C:\a\19.zip` {
		t.Fatal(l[:3])
	}
	if got := addRecent(nil, ""); got != nil {
		t.Fatal(got)
	}
}

func TestRecentMissingFilesHidden(t *testing.T) {
	d := t.TempDir()
	a, b := filepath.Join(d, "a.zip"), filepath.Join(d, "borte.zip")
	os.WriteFile(a, []byte("x"), 0o644)
	files := recentFiles([]string{b, a})
	if len(files) != 1 || files[0].Path != a || files[0].Size != 1 {
		t.Fatalf("%+v", files)
	}
	if got := pruneMissing([]string{b, a, d}); len(got) != 1 || got[0] != a {
		t.Fatal(got)
	}
}

func TestFavorites(t *testing.T) {
	l := addFavorite(nil, `C:\Users\x\Downloads`)
	l = addFavorite(l, `c:\users\x\downloads\`) // samme mappe
	l = addFavorite(l, `D:\Arkiv`)
	if len(l) != 2 {
		t.Fatal(l)
	}
	l = removeFavorite(l, `c:\USERS\x\Downloads`)
	if len(l) != 1 || l[0] != `D:\Arkiv` {
		t.Fatal(l)
	}
}

func TestEnsureFavoritesOnlyOnce(t *testing.T) {
	d := t.TempDir()
	old := downloadsDir
	defer func() { downloadsDir = old }()
	downloadsDir = func() string { return d }
	s := defaultSettings()
	ensureFavorites(&s)
	if len(s.Favorites) != 1 || s.Favorites[0] != d || !s.FavoritesSet {
		t.Fatalf("%+v", s)
	}
	s.Favorites = nil // brukeren fjernet den
	ensureFavorites(&s)
	if len(s.Favorites) != 0 {
		t.Fatal("Nedlastinger kom tilbake etter at den var fjernet")
	}
	// Mappen finnes ikke: ingen forslag.
	downloadsDir = func() string { return filepath.Join(d, "finnes-ikke") }
	s2 := defaultSettings()
	ensureFavorites(&s2)
	if len(s2.Favorites) != 0 || !s2.FavoritesSet {
		t.Fatalf("%+v", s2)
	}
}

func TestListArchivesIn(t *testing.T) {
	d := t.TempDir()
	now := time.Now()
	files := map[string]time.Duration{
		"gammel.zip": -3 * time.Hour, "ny.7z": -1 * time.Minute, "midt.tar.gz": -1 * time.Hour,
		"del.zip.001": -2 * time.Hour, "del.zip.002": -2 * time.Hour, "x.part1.rar": -4 * time.Hour,
		"x.part2.rar": -4 * time.Hour, "notat.txt": 0, "rester.zip.yggdrasill-tmp": 0,
	}
	for n, age := range files {
		p := filepath.Join(d, n)
		os.WriteFile(p, []byte(n), 0o644)
		os.Chtimes(p, now.Add(age), now.Add(age))
	}
	os.Mkdir(filepath.Join(d, "mappe.zip"), 0o755) // en mappe er ikke et arkiv
	got, err := listArchivesIn(d)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"ny.7z", "midt.tar.gz", "del.zip.001", "gammel.zip", "x.part1.rar"}
	if len(got) != len(want) {
		t.Fatalf("%+v", got)
	}
	for i, w := range want {
		if filepath.Base(got[i].Path) != w {
			t.Fatalf("plass %d: %s, ville ha %s", i, filepath.Base(got[i].Path), w)
		}
	}
	if _, err := listArchivesIn(filepath.Join(d, "borte")); err == nil {
		t.Fatal("ventet feil for mappe som ikke finnes")
	}
}

func TestIsLaterPart(t *testing.T) {
	for n, want := range map[string]bool{
		"a.zip.001": false, "a.zip.002": true, "a.7z.010": true, "a.part1.rar": false,
		"a.part01.rar": false, "a.part2.rar": true, "a.zip": false, "a.rar": false,
	} {
		if isLaterPart(n) != want {
			t.Errorf("%s: ville ha %v", n, want)
		}
	}
}

func TestExtractDestination(t *testing.T) {
	d := t.TempDir()
	src, _ := make7zSrc(t, d)
	z := filepath.Join(d, "pakke.zip")
	if err := ZipItems([]string{src}, z, "", nil); err != nil {
		t.Fatal(err)
	}
	target := filepath.Join(d, "Mine utpakkinger", "ny undermappe")
	base := extractBase(z, target) // lages hvis den ikke finnes
	if base != target {
		t.Fatal(base)
	}
	out := UnzipDirIn(z, base)
	if out != filepath.Join(target, "pakke") {
		t.Fatal(out)
	}
	if err := Unzip(z, out, "", nil); err != nil {
		t.Fatal(err)
	}
	checkOut(t, out)
	if out2 := UnzipDirIn(z, base); out2 != filepath.Join(target, "pakke (2)") {
		t.Fatal("pakker ikke ut oppå forrige gang:", out2)
	}
	if got := extractBase(z, ""); got != d {
		t.Fatal("tomt valg skal gi mappen ved siden av arkivet:", got)
	}
	if UnzipDefaultDir(z) != filepath.Join(d, "pakke") {
		t.Fatal(UnzipDefaultDir(z))
	}
}

func TestSettingsQuick(t *testing.T) {
	p := filepath.Join(t.TempDir(), "s.json")
	in := defaultSettings()
	in.Favorites = []string{`C:\A`, `c:\a`, `relativ\sti`, `D:\B`}
	in.FavoritesSet = true
	in.Recent = []string{`C:\x.zip`, `C:\X.ZIP`, `y.zip`}
	in.QuickView = `D:\B`
	in.ExtractTo = `E:\Ut`
	in.ExtractAsk = true
	saveSettings(p, in)
	s := loadSettings(p)
	if len(s.Favorites) != 2 || !s.FavoritesSet || s.QuickView != `D:\B` || s.ExtractTo != `E:\Ut` || !s.ExtractAsk {
		t.Fatalf("%+v", s)
	}
	if len(s.Recent) != 1 || s.Recent[0] != `C:\x.zip` {
		t.Fatalf("nylige: %v", s.Recent)
	}
	if d := loadSettings(filepath.Join(t.TempDir(), "ingen.json")); d.FavoritesSet || d.ExtractTo != "" || d.ExtractAsk {
		t.Fatalf("standard: %+v", d)
	}
}

func Test7zChangePassword(t *testing.T) {
	d := t.TempDir()
	src, rnd := make7zSrc(t, d)
	z := filepath.Join(d, "x.7z")
	if err := SevenZipItems([]string{src}, z, "", nil); err != nil {
		t.Fatal(err)
	}
	steps := []struct{ old, nu string }{{"", pw}, {pw, pwASCII}, {pwASCII, ""}}
	for _, s := range steps {
		var last, total int64
		err := ChangeArchivePassword(z, s.old, s.nu, func(done, tot int64) bool {
			if done < last {
				t.Errorf("fremdriften gikk bakover: %d < %d", done, last)
			}
			last, total = done, tot
			return true
		})
		if err != nil {
			t.Fatalf("%q -> %q: %v", s.old, s.nu, err)
		}
		if last != total {
			t.Errorf("fremdriften endte på %d av %d", last, total)
		}
		needs, err := ZipNeedsPassword(z)
		if err != nil || needs != (s.nu != "") {
			t.Fatalf("passord etter %q: %v %v", s.nu, needs, err)
		}
		if s.nu != "" && !errors.Is(CheckPassword(z, s.old+"feil"), ErrWrongPassword) {
			t.Fatal("feil passord godtatt")
		}
		out := filepath.Join(d, "ut-"+s.nu)
		if err := Unzip(z, out, s.nu, nil); err != nil {
			t.Fatal(err)
		}
		check7zOut(t, out, rnd)
	}
	// Den ukrypterte kopien skal aldri lages ved siden av arkivet (Z6), og
	// ingen midlertidige mapper skal ligge igjen.
	ents, _ := os.ReadDir(d)
	for _, e := range ents {
		if strings.Contains(strings.ToLower(e.Name()), "yggdrasill-pw-") {
			t.Fatal("midlertidig mappe ved siden av arkivet:", e.Name())
		}
	}
	if left, _ := filepath.Glob(filepath.Join(os.TempDir(), "Yggdrasill-pw-*")); len(left) > 0 {
		t.Fatal("midlertidig mappe ligger igjen i TEMP:", left)
	}
	// Feil gammelt passord: arkivet er uendret.
	ChangeArchivePassword(z, "", "nytt", nil)
	before, _ := os.ReadFile(z)
	if err := ChangeArchivePassword(z, "galt", "", nil); err == nil {
		t.Fatal("feil gammelt passord ble godtatt")
	}
	if after, _ := os.ReadFile(z); string(after) != string(before) {
		t.Fatal("arkivet ble endret selv om passordet var feil")
	}
}

func TestCanChangePassword(t *testing.T) {
	for n, want := range map[string]bool{"a.zip": true, "A.7Z": true, "a.rar": false, "a.7z.001": false, "a.tar.gz": false} {
		if CanChangePassword(n) != want {
			t.Errorf("%s: ville ha %v", n, want)
		}
	}
	if err := ChangeArchivePassword("a.rar", "", "x", nil); err == nil {
		t.Fatal("rar skal gi feil")
	}
}

// Z7: avbrutt utpakking skal ikke etterlate en halvferdig mappe.
func TestExtractToNewCleansUpOnCancel(t *testing.T) {
	d := t.TempDir()
	z := filepath.Join(d, "arkiv.zip")
	f, err := os.Create(z)
	if err != nil {
		t.Fatal(err)
	}
	zw := zip.NewWriter(f)
	for i := 0; i < 3; i++ {
		w, _ := zw.Create(fmt.Sprintf("mappe/fil%d.txt", i))
		w.Write(bytes.Repeat([]byte("x"), 200_000))
	}
	zw.Close()
	f.Close()

	out := UnzipDirIn(z, d)
	calls := 0
	err = ExtractToNew(z, out, "", func(done, total int64) bool {
		calls++
		return calls < 2 // avbryt underveis
	})
	if err == nil {
		t.Fatal("utpakkingen ble ikke avbrutt")
	}
	if _, serr := os.Stat(out); !os.IsNotExist(serr) {
		t.Fatal("halvferdig mappe ble liggende:", out)
	}
	// Vellykket utpakking beholdes.
	if err := ExtractToNew(z, out, "", nil); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(out, "fil2.txt")); err != nil {
		if _, err2 := os.Stat(filepath.Join(out, "mappe", "fil2.txt")); err2 != nil {
			t.Fatal("utpakket fil mangler:", err)
		}
	}
}
