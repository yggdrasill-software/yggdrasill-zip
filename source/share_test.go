package main

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestArchiveParts(t *testing.T) {
	d := t.TempDir()
	for _, n := range []string{"a.zip.001", "a.zip.002", "a.zip.003", "b.zip"} {
		os.WriteFile(filepath.Join(d, n), []byte("x"), 0o644)
	}
	got := archiveParts(filepath.Join(d, "a.zip.001"))
	want := []string{filepath.Join(d, "a.zip.001"), filepath.Join(d, "a.zip.002"), filepath.Join(d, "a.zip.003")}
	if !reflect.DeepEqual(got, want) {
		t.Fatal(got)
	}
	if got := archiveParts(filepath.Join(d, "b.zip")); len(got) != 1 {
		t.Fatal(got)
	}
}
