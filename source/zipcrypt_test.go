package main

import (
	"golang.org/x/text/encoding"
	"golang.org/x/text/encoding/charmap"

	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func need7z(t *testing.T) {
	if _, err := exec.LookPath("7z"); err != nil {
		t.Skip("7z mangler")
	}
}

func run7z(t *testing.T, args ...string) (string, error) {
	out, err := exec.Command("7z", args...).CombinedOutput()
	return string(out), err
}

func makeSrc(t *testing.T, d string) string {
	src := filepath.Join(d, "Hemmelig")
	write(t, filepath.Join(src, "blåbær.txt"), "æøå hemmelig")
	write(t, filepath.Join(src, "under", "stor.txt"), strings.Repeat("abc123 ", 400000))
	write(t, filepath.Join(src, "tom.txt"), "")
	return src
}

func checkOut(t *testing.T, out string) {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(out, "Hemmelig", "blåbær.txt"))
	if err != nil || string(b) != "æøå hemmelig" {
		t.Fatalf("innhold: %q %v", b, err)
	}
	b, _ = os.ReadFile(filepath.Join(out, "Hemmelig", "under", "stor.txt"))
	if len(b) != 7*400000 {
		t.Fatalf("stor: %d", len(b))
	}
}

const pw = "Blåbær-syltetøy 42!"

func TestOurAESWith7z(t *testing.T) {
	need7z(t)
	d := t.TempDir()
	src := makeSrc(t, d)
	z := filepath.Join(d, "x.zip")
	if err := ZipItems([]string{src}, z, pw, nil); err != nil {
		t.Fatal(err)
	}
	if out, err := run7z(t, "t", "-p"+pw, z); err != nil {
		t.Fatalf("7z klarte ikke vår fil: %s", out)
	}
	if out, err := run7z(t, "t", "-pfeil", z); err == nil {
		t.Fatalf("7z godtok feil passord: %s", out)
	}
	if n, _ := ZipNeedsPassword(z); !n {
		t.Fatal("skulle trenge passord")
	}
	if err := CheckPassword(z, "feil"); !errors.Is(err, ErrWrongPassword) {
		t.Fatalf("feil passord: %v", err)
	}
	if err := CheckPassword(z, pw); err != nil {
		t.Fatal(err)
	}
	if err := Unzip(z, filepath.Join(d, "u0"), "", nil); !errors.Is(err, ErrWrongPassword) {
		t.Fatalf("uten passord: %v", err)
	}
	out := filepath.Join(d, "u1")
	if err := Unzip(z, out, pw, nil); err != nil {
		t.Fatal(err)
	}
	checkOut(t, out)
}

// 7-Zip nekter selv å lage zip med æøå i passordet, så her bruker vi bare ASCII.
const pwASCII = "Hemmelig-42!"

func Test7zFilesWeRead(t *testing.T) {
	need7z(t)
	for _, m := range []string{"AES256", "AES128", "ZipCrypto"} {
		t.Run(m, func(t *testing.T) {
			d := t.TempDir()
			src := makeSrc(t, d)
			z := filepath.Join(d, "y.zip")
			if out, err := exec.Command("7z", "a", "-tzip", "-p"+pwASCII, "-mem="+m, z, src).CombinedOutput(); err != nil {
				t.Fatal(string(out))
			}
			if err := CheckPassword(z, "galt passord"); !errors.Is(err, ErrWrongPassword) {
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

func TestChangePassword(t *testing.T) {
	need7z(t)
	d := t.TempDir()
	src := makeSrc(t, d)
	z := filepath.Join(d, "c.zip")
	if err := ZipItems([]string{src}, z, "", nil); err != nil {
		t.Fatal(err)
	}
	// legg til passord
	if err := ChangePassword(z, "", pw, nil); err != nil {
		t.Fatal(err)
	}
	if n, _ := ZipNeedsPassword(z); !n {
		t.Fatal("skulle ha passord nå")
	}
	if out, err := run7z(t, "t", "-p"+pw, z); err != nil {
		t.Fatal(out)
	}
	// feil gammelt passord skal ikke ødelegge noe
	if err := ChangePassword(z, "feil", "", nil); !errors.Is(err, ErrWrongPassword) {
		t.Fatalf("forventet feil passord: %v", err)
	}
	if _, err := os.Stat(z + ".yggdrasill-tmp"); err == nil {
		t.Fatal("tmp ble liggende")
	}
	// fjern passord
	if err := ChangePassword(z, pw, "", nil); err != nil {
		t.Fatal(err)
	}
	if n, _ := ZipNeedsPassword(z); n {
		t.Fatal("skulle være uten passord")
	}
	if out, err := run7z(t, "t", "-p", z); err != nil {
		t.Fatal(out)
	}
	out := filepath.Join(d, "u")
	if err := Unzip(z, out, "", nil); err != nil {
		t.Fatal(err)
	}
	checkOut(t, out)
	entries, _ := os.ReadDir(d)
	for _, e := range entries {
		if strings.HasSuffix(e.Name(), ".tmp") {
			t.Fatalf("tmp-fil ble liggende: %s", e.Name())
		}
	}
}

// Zip-passord med æøå skrives i Windows-tegnsettet (som 7-Zip venter), men
// filer laget av eldre utgaver (UTF-8) skal fortsatt kunne åpnes.
func TestZipPasswordEncoding(t *testing.T) {
	old := ansiEncoding
	defer func() { ansiEncoding = old }()
	ansiEncoding = charmap.Windows1252
	if got := zipWritePassword("Blåbær"); got != "Bl\xe5b\xe6r" {
		t.Fatalf("%q", got)
	}
	if got := zipWritePassword("hei 😀"); got != "hei 😀" {
		t.Fatalf("emoji: %q", got)
	}
	d := t.TempDir()
	src := makeSrc(t, d)
	// Som Yggdrasill Zip 1.5 gjorde det: passordet rett som UTF-8.
	ansiEncoding = encoding.Nop
	z := filepath.Join(d, "gammel.zip")
	if err := ZipItems([]string{src}, z, pw, nil); err != nil {
		t.Fatal(err)
	}
	ansiEncoding = charmap.Windows1252
	if err := CheckPassword(z, pw); err != nil {
		t.Fatal("gammel fil:", err)
	}
	out := filepath.Join(d, "u")
	if err := Unzip(z, out, pw, nil); err != nil {
		t.Fatal(err)
	}
	checkOut(t, out)
	// Ny fil åpnes også av oss selv.
	z2 := filepath.Join(d, "ny.zip")
	if err := ZipItems([]string{src}, z2, pw, nil); err != nil {
		t.Fatal(err)
	}
	if err := Unzip(z2, filepath.Join(d, "u2"), pw, nil); err != nil {
		t.Fatal(err)
	}
	checkOut(t, filepath.Join(d, "u2"))
}
