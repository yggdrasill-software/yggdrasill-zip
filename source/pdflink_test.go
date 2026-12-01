package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestFindPDFExe(t *testing.T) {
	root := t.TempDir()
	zipDir := filepath.Join(root, "Yggdrasill Zip")
	os.MkdirAll(zipDir, 0o755)
	if got := FindPDFExe(zipDir); got != "" {
		t.Fatal("fant noe som ikke finnes:", got)
	}
	sister := filepath.Join(root, "Yggdrasill PDF", PDFExeName)
	os.MkdirAll(filepath.Dir(sister), 0o755)
	os.WriteFile(sister, []byte("x"), 0o644)
	if got := FindPDFExe(zipDir); got != sister {
		t.Fatal(got)
	}
	sub := filepath.Join(zipDir, "Yggdrasill PDF", PDFExeName)
	os.MkdirAll(filepath.Dir(sub), 0o755)
	os.WriteFile(sub, []byte("x"), 0o644)
	if got := FindPDFExe(zipDir); got != sub {
		t.Fatal(got)
	}
	next := filepath.Join(zipDir, PDFExeName)
	os.WriteFile(next, []byte("x"), 0o644)
	if got := FindPDFExe(zipDir); got != next {
		t.Fatal(got)
	}
	for n, want := range map[string]bool{"a/Rapport.PDF": true, "x.pdf.zip": false, "pdf": false, "mappe.pdf/": true} {
		if IsPDFName(n) != want {
			t.Errorf("%s: %v", n, !want)
		}
	}
}
