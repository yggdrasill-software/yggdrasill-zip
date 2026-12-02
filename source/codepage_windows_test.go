//go:build windows

package main

import (
	"archive/zip"
	"testing"
)

// Z4: gamle zip-navn uten UTF-8-merke leses med PC-ens OEM-tegnsett.
func TestDecodeNameUsesOEMCodePage(t *testing.T) {
	old := oemEncoding
	defer func() { oemEncoding = old }()

	cases := []struct {
		cp   int
		raw  string
		want string
	}{
		{932, "\x93\xfa\x96\x7b.txt", "日本.txt"},             // japansk (Shift-JIS)
		{866, "\x8c\xae\xe1\xaa\xa2\xa0.txt", "Москва.txt"}, // russisk
		{852, "\xa5\xa4\xa8.txt", "ąĄĘ.txt"},                // polsk
		{850, "bl\x86b\x91r.txt", "blåbær.txt"},             // norsk Windows
	}
	for _, c := range cases {
		oemEncoding = oemCodePageEncoding(c.cp)
		if got := decodeName(&zip.File{FileHeader: zip.FileHeader{Name: c.raw}}); got != c.want {
			t.Errorf("tegnsett %d: fikk %q, ville ha %q", c.cp, got, c.want)
		}
	}
	// Ukjent tegnsett: nordisk CP865 som før.
	oemEncoding = oemCodePageEncoding(12345)
	if got := decodeName(&zip.File{FileHeader: zip.FileHeader{Name: "bl\x86b\x91r.txt"}}); got != "blåbær.txt" {
		t.Errorf("reserve CP865: %q", got)
	}
}
