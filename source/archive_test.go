package main

import (
	"errors"
	"math/rand"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func make7z(t *testing.T, d string, args ...string) string {
	t.Helper()
	need7z(t)
	src := makeSrc(t, d)
	z := filepath.Join(d, "arkiv.7z")
	all := append([]string{"a", "-t7z"}, args...)
	all = append(all, z, src)
	if out, err := exec.Command("7z", all...).CombinedOutput(); err != nil {
		t.Fatal(string(out))
	}
	return z
}

func Test7zPlain(t *testing.T) {
	d := t.TempDir()
	z := make7z(t, d)
	if n, err := ZipNeedsPassword(z); err != nil || n {
		t.Fatalf("passord? %v %v", n, err)
	}
	out := UnzipDefaultDir(z)
	if filepath.Base(out) != "arkiv" {
		t.Fatal(out)
	}
	if err := Unzip(z, out, "", nil); err != nil {
		t.Fatal(err)
	}
	checkOut(t, out)
}

func Test7zPassword(t *testing.T) {
	for _, he := range []string{"off", "on"} {
		t.Run("mhe="+he, func(t *testing.T) {
			d := t.TempDir()
			z := make7z(t, d, "-p"+pwASCII, "-mhe="+he)
			if n, err := ZipNeedsPassword(z); err != nil || !n {
				t.Fatalf("skulle trenge passord: %v %v", n, err)
			}
			if err := CheckPassword(z, "feil"); !errors.Is(err, ErrWrongPassword) {
				t.Fatalf("feil passord godtatt: %v", err)
			}
			if err := CheckPassword(z, pwASCII); err != nil {
				t.Fatal(err)
			}
			out := filepath.Join(d, "u")
			if err := Unzip(z, out, pwASCII, nil); err != nil {
				t.Fatal(err)
			}
			checkOut(t, out)
		})
	}
}

func Test7zSplitVolumes(t *testing.T) {
	d := t.TempDir()
	z := make7z(t, d, "-v300k", "-mx0")
	parts, _ := filepath.Glob(z + ".*")
	if len(parts) < 3 {
		t.Fatalf("for få deler: %v", parts)
	}
	if !IsArchiveName(z + ".002") {
		t.Fatal("002 ikke gjenkjent")
	}
	out := filepath.Join(d, "u")
	// Start fra en midtre del: skal finne alle.
	if err := Unzip(z+".002", out, "", nil); err != nil {
		t.Fatal(err)
	}
	checkOut(t, out)
	if ArchiveBaseName(z+".002") != "arkiv" {
		t.Fatal(ArchiveBaseName(z + ".002"))
	}
}

func TestRar(t *testing.T) {
	td := "testdata"
	out := filepath.Join(t.TempDir(), "u")
	if err := Unzip(filepath.Join(td, "rar3-subdirs.rar"), out, "", nil); err != nil {
		t.Fatal(err)
	}
	for _, p := range []string{"sub/dir1/file1.txt", "sub/with space/long fn.txt", "sub/üȵĩöḋè/file.txt"} {
		if _, err := os.Stat(filepath.Join(out, p)); err != nil {
			t.Errorf("mangler %s", p)
		}
	}
	if _, err := os.Stat(filepath.Join(out, "sub/empty")); err != nil {
		t.Error("tom mappe mangler")
	}

	// rar3-comment-psw.rar har bare tomme filer, så passordet kan ikke sjekkes der.
	if n, _ := ZipNeedsPassword(filepath.Join(td, "rar3-comment-psw.rar")); !n {
		t.Error("rar3 skulle trenge passord")
	}
	for _, f := range []string{"rar5-psw.rar", "rar5-hpsw.rar"} {
		t.Run(f, func(t *testing.T) {
			p := filepath.Join(td, f)
			if n, err := ZipNeedsPassword(p); err != nil || !n {
				t.Fatalf("skulle trenge passord: %v %v", n, err)
			}
			if err := CheckPassword(p, "feil"); !errors.Is(err, ErrWrongPassword) {
				t.Fatalf("feil passord: %v", err)
			}
			if err := CheckPassword(p, "password"); err != nil {
				t.Fatal(err)
			}
			o := filepath.Join(t.TempDir(), "u")
			if err := Unzip(p, o, "password", nil); err != nil {
				t.Fatal(err)
			}
			entries, _ := os.ReadDir(o)
			if len(entries) == 0 {
				t.Fatal("ingenting pakket ut")
			}
		})
	}

	o := filepath.Join(t.TempDir(), "u")
	if err := Unzip(filepath.Join(td, "rar5-vols.part1.rar"), o, "", nil); err != nil {
		t.Fatal(err)
	}
	if st, err := os.Stat(filepath.Join(o, "vols", "bigfile.txt")); err != nil || st.Size() != 205000 {
		t.Fatalf("flerdelt rar: %v", err)
	}
	if ArchiveBaseName("x/rar5-vols.part1.rar") != "rar5-vols" {
		t.Fatal(ArchiveBaseName("x/rar5-vols.part1.rar"))
	}
}

func TestExtractSelected(t *testing.T) {
	d := t.TempDir()
	src := makeSrc(t, d)
	z := filepath.Join(d, "s.zip")
	if err := ZipItems([]string{src}, z, "", nil); err != nil {
		t.Fatal(err)
	}
	entries, err := ListArchive(z, "")
	if err != nil || len(entries) < 4 {
		t.Fatalf("%v %v", entries, err)
	}
	out := filepath.Join(d, "valgt")
	if err := ExtractArchive(z, out, "", []string{"Hemmelig/under/"}, nil); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(out, "Hemmelig", "under", "stor.txt")); err != nil {
		t.Fatal("valgt mappe mangler")
	}
	if _, err := os.Stat(filepath.Join(out, "Hemmelig", "blåbær.txt")); err == nil {
		t.Fatal("tok med for mye")
	}
	_ = strings.ToLower
}

func TestSplitZip(t *testing.T) {
	d := t.TempDir()
	src := filepath.Join(d, "Stor")
	rnd := make([]byte, 2_500_000)
	rand.New(rand.NewSource(1)).Read(rnd)
	os.MkdirAll(src, 0o755)
	os.WriteFile(filepath.Join(src, "data.bin"), rnd, 0o644)
	write(t, filepath.Join(src, "liten.txt"), "hei")
	dest := UniqueZipDest(filepath.Join(d, "Stor.zip"))
	// gammel del 9 fra før skal ikke bli med
	write(t, dest+".009", "gammelt")
	parts, err := ZipItemsSplit([]string{src}, dest, pwASCII, 500_000, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(parts) < 3 {
		t.Fatalf("deler: %v", parts)
	}
	if _, err := os.Stat(dest); err == nil {
		t.Fatal("hel zip skulle vært fjernet")
	}
	for _, p := range parts[:len(parts)-1] {
		st, _ := os.Stat(p)
		if st.Size() != 500_000 {
			t.Fatalf("%s er %d byte", p, st.Size())
		}
	}
	if UniqueZipDest(dest) == dest {
		t.Fatal("UniqueZipDest så ikke .001")
	}
	out := filepath.Join(d, "u")
	if err := Unzip(parts[1], out, pwASCII, nil); err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(filepath.Join(out, "Stor", "data.bin"))
	if len(b) != len(rnd) || string(b[:1000]) != string(rnd[:1000]) {
		t.Fatal("innhold feil")
	}
	if _, err := exec.LookPath("7z"); err == nil { // sjekkes mot 7-Zip når det er installert
		if o, err := exec.Command("7z", "t", "-p"+pwASCII, parts[0]).CombinedOutput(); err != nil {
			t.Fatalf("7z klarte ikke delene: %s", o)
		}
	}
	// Ikke større enn grensen: ingen oppdeling.
	small := filepath.Join(d, "liten.zip")
	parts, err = ZipItemsSplit([]string{filepath.Join(src, "liten.txt")}, small, "", 500_000, nil)
	if err != nil || len(parts) != 1 || parts[0] != small {
		t.Fatalf("%v %v", parts, err)
	}
	// Akkurat delelig størrelse.
	f := filepath.Join(d, "eksakt.bin")
	os.WriteFile(f, make([]byte, 300), 0o644)
	p2, err := SplitFile(f, 100)
	if err != nil || len(p2) != 3 {
		t.Fatalf("eksakt: %v %v", p2, err)
	}
}
