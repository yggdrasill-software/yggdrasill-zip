//go:build windows

package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// Et arkiv lastet ned fra nettet gir «merket fra nettet» videre til filene inni.
func TestMarkOfTheWebIsCopied(t *testing.T) {
	dir := t.TempDir()
	z := filepath.Join(dir, "nedlastet.zip")
	makeZip(t, z, map[string]string{"program.exe": "MZ", "mappe/dok.txt": "hei"})
	zone := "[ZoneTransfer]\r\nZoneId=3\r\n"
	if err := os.WriteFile(z+":Zone.Identifier", []byte(zone), 0o644); err != nil {
		t.Skipf("filsystemet støtter ikke strømmer: %v", err)
	}
	dest := filepath.Join(dir, "ut")
	if err := ExtractArchive(z, dest, "", nil, nil); err != nil {
		t.Fatal(err)
	}
	for _, f := range []string{"program.exe", "mappe/dok.txt"} {
		b, err := os.ReadFile(filepath.Join(dest, f) + ":Zone.Identifier")
		if err != nil || !strings.Contains(string(b), "ZoneId=3") {
			t.Errorf("%s fikk ikke merket: %v", f, err)
		}
	}
	// Uten merke på arkivet får filene heller ikke noe merke.
	z2 := filepath.Join(dir, "lokal.zip")
	makeZip(t, z2, map[string]string{"a.txt": "x"})
	d2 := filepath.Join(dir, "ut2")
	ExtractArchive(z2, d2, "", nil, nil)
	if _, err := os.Stat(filepath.Join(d2, "a.txt") + ":Zone.Identifier"); err == nil {
		t.Error("lokal fil fikk merke")
	}
}

// runMklinkJ lager et koblingspunkt (junction), som vanlige brukere kan lage uten utviklermodus.
func runMklinkJ(link, target string) (string, error) {
	out, err := exec.Command("cmd", "/c", "mklink", "/J", link, target).CombinedOutput()
	return string(out), err
}
