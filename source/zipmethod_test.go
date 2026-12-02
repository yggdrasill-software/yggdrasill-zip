package main

import (
	"archive/zip"
	"errors"
	"io"
	"os"
	"path/filepath"
	"testing"
)

type nopWriteCloser struct{ io.Writer }

func (nopWriteCloser) Close() error { return nil }

// Z5: zip-filer pakket med en metode vi ikke støtter (her BZip2 = 12) gir en
// vennlig melding med råd, ikke «unsupported compression algorithm».
func TestUnsupportedZipMethodMessage(t *testing.T) {
	d := t.TempDir()
	z := filepath.Join(d, "bzip2.zip")
	f, err := os.Create(z)
	if err != nil {
		t.Fatal(err)
	}
	zw := zip.NewWriter(f)
	zw.RegisterCompressor(12, func(w io.Writer) (io.WriteCloser, error) { return nopWriteCloser{w}, nil })
	w, err := zw.CreateHeader(&zip.FileHeader{Name: "a.txt", Method: 12})
	if err != nil {
		t.Fatal(err)
	}
	w.Write([]byte("hei"))
	zw.Close()
	f.Close()

	err = Unzip(z, filepath.Join(d, "ut"), "", nil)
	var le *locErr
	if !errors.As(err, &le) || le.key != "errZipMethod" {
		t.Fatalf("fikk %v", err)
	}
}
