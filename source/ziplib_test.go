package main

import (
	"archive/zip"
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func write(t *testing.T, p, s string) {
	t.Helper()
	os.MkdirAll(filepath.Dir(p), 0o755)
	if err := os.WriteFile(p, []byte(s), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestRoundTrip(t *testing.T) {
	d := t.TempDir()
	src := filepath.Join(d, "Bilder fra hytta")
	write(t, filepath.Join(src, "blåbær.txt"), "æøå ÆØÅ")
	write(t, filepath.Join(src, "under", "stor.bin"), strings.Repeat("x", 3_000_000))
	os.MkdirAll(filepath.Join(src, "tom mappe"), 0o755)
	single := filepath.Join(d, "notat.txt")
	write(t, single, "hei")

	dest := DefaultZipName(src)
	if filepath.Base(dest) != "Bilder fra hytta.zip" {
		t.Fatalf("navn: %s", dest)
	}
	var last int64
	if err := ZipItems([]string{src, single}, dest, "", func(d, tot int64) bool { last = d; return true }); err != nil {
		t.Fatal(err)
	}
	if last != 3_000_000+int64(len("æøå ÆØÅ"))+3 {
		t.Fatalf("fremdrift: %d", last)
	}
	if _, err := os.Stat(dest + ".yggdrasill-tmp"); err == nil {
		t.Fatal("tmp-fil ble liggende")
	}

	out := UnzipDefaultDir(dest)
	if err := Unzip(dest, out, "", nil); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(filepath.Join(out, "Bilder fra hytta", "blåbær.txt"))
	if err != nil || string(b) != "æøå ÆØÅ" {
		t.Fatalf("innhold: %q %v", b, err)
	}
	if st, err := os.Stat(filepath.Join(out, "Bilder fra hytta", "tom mappe")); err != nil || !st.IsDir() {
		t.Fatal("tom mappe mangler")
	}
	if _, err := os.Stat(filepath.Join(out, "notat.txt")); err != nil {
		t.Fatal("notat mangler")
	}
	// Pakker vi ut én gang til, skal vi få en ny mappe, ikke overskrive.
	if out2 := UnzipDefaultDir(dest); filepath.Base(out2) != "Bilder fra hytta (3)" {
		t.Fatalf("unik mappe: %s", out2)
	}
}

func TestStripSameNameTopFolder(t *testing.T) {
	d := t.TempDir()
	src := filepath.Join(d, "Prosjekt")
	write(t, filepath.Join(src, "a.txt"), "a")
	dest := filepath.Join(d, "Prosjekt.zip")
	if err := ZipItems([]string{src}, dest, "", nil); err != nil {
		t.Fatal(err)
	}
	os.RemoveAll(src)
	out := UnzipDefaultDir(dest)
	if err := Unzip(dest, out, "", nil); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(d, "Prosjekt", "a.txt")); err != nil {
		t.Fatal("forventet Prosjekt\\a.txt uten dobbel mappe")
	}
}

func TestZipSlipAndCP865(t *testing.T) {
	d := t.TempDir()
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for _, n := range []string{"../../ond.txt", "/etc/ond2.txt", `C:\Windows\ond3.txt`, "con.txt"} {
		w, _ := zw.Create(n)
		w.Write([]byte("x"))
	}
	// Gammeldags navn i CP865: "bl\x86b\x91r.txt" = "blåbær.txt"
	w, _ := zw.CreateHeader(&zip.FileHeader{Name: "bl\x86b\x91r.txt", Method: zip.Deflate})
	w.Write([]byte("y"))
	zw.Close()
	zp := filepath.Join(d, "x.zip")
	os.WriteFile(zp, buf.Bytes(), 0o644)
	out := filepath.Join(d, "ut")
	if err := Unzip(zp, out, "", nil); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(d, "ond.txt")); err == nil {
		t.Fatal("zip slip!")
	}
	for _, p := range []string{"ond.txt", "etc/ond2.txt", "C_/Windows/ond3.txt", "_con.txt", "blåbær.txt"} {
		if _, err := os.Stat(filepath.Join(out, p)); err != nil {
			t.Errorf("mangler %s", p)
		}
	}
}

func TestDontZipIntoItself(t *testing.T) {
	d := t.TempDir()
	write(t, filepath.Join(d, "a.txt"), "a")
	dest := filepath.Join(d, "meg.zip")
	if err := ZipItems([]string{d}, dest, "", nil); err != nil {
		t.Fatal(err)
	}
	r, err := zip.OpenReader(dest)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	for _, f := range r.File {
		if strings.Contains(f.Name, ".zip") || strings.Contains(f.Name, "tmp") {
			t.Fatalf("pakket seg selv: %s", f.Name)
		}
	}
}

func TestCancel(t *testing.T) {
	d := t.TempDir()
	write(t, filepath.Join(d, "big.bin"), strings.Repeat("y", 2_000_000))
	dest := filepath.Join(d, "c.zip")
	err := ZipItems([]string{filepath.Join(d, "big.bin")}, dest, "", func(done, tot int64) bool { return done == 0 })
	if err != ErrCanceled {
		t.Fatalf("forventet avbrutt, fikk %v", err)
	}
	if _, err := os.Stat(dest); err == nil {
		t.Fatal("zip-fil skal ikke finnes etter avbrudd")
	}
	if _, err := os.Stat(dest + ".yggdrasill-tmp"); err == nil {
		t.Fatal("tmp-fil ble liggende")
	}
}
