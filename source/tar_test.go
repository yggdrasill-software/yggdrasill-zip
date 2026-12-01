package main

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/klauspost/compress/zstd"
	"github.com/ulikunitz/xz"
)

// makeTar lager en tar-strøm av mappen src (med mappenavnet øverst), slik tar gjør det.
func makeTar(t *testing.T, src string) []byte {
	t.Helper()
	var buf bytes.Buffer
	tw := tar.NewWriter(&buf)
	root := filepath.Base(src)
	filepath.WalkDir(src, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			t.Fatal(err)
		}
		info, _ := d.Info()
		rel, _ := filepath.Rel(src, p)
		name := root
		if rel != "." {
			name = root + "/" + filepath.ToSlash(rel)
		}
		h, _ := tar.FileInfoHeader(info, "")
		h.Name = name
		if d.IsDir() {
			h.Name += "/"
		}
		tw.WriteHeader(h)
		if !d.IsDir() {
			b, _ := os.ReadFile(p)
			tw.Write(b)
		}
		return nil
	})
	tw.Close()
	return buf.Bytes()
}

func compressWith(t *testing.T, kind string, data []byte) []byte {
	t.Helper()
	var buf bytes.Buffer
	var w io.WriteCloser
	var err error
	switch kind {
	case "gz":
		w = gzip.NewWriter(&buf)
	case "xz":
		w, err = xz.NewWriter(&buf)
	case "zst":
		w, err = zstd.NewWriter(&buf)
	default:
		return data
	}
	if err != nil {
		t.Fatal(err)
	}
	w.Write(data)
	w.Close()
	return buf.Bytes()
}

func TestTarFormats(t *testing.T) {
	for _, c := range []struct{ kind, name string }{
		{"", "Hemmelig.tar"}, {"gz", "Hemmelig.tar.gz"}, {"gz", "Hemmelig.tgz"},
		{"xz", "Hemmelig.tar.xz"}, {"zst", "Hemmelig.tar.zst"},
	} {
		t.Run(c.name, func(t *testing.T) {
			d := t.TempDir()
			src := makeSrc(t, d)
			a := filepath.Join(d, c.name)
			if err := os.WriteFile(a, compressWith(t, c.kind, makeTar(t, src)), 0o644); err != nil {
				t.Fatal(err)
			}
			if !IsArchiveName(a) {
				t.Fatal("ikke arkiv?")
			}
			if ArchiveBaseName(a) != "Hemmelig" {
				t.Fatal(ArchiveBaseName(a))
			}
			if n, err := ZipNeedsPassword(a); err != nil || n {
				t.Fatalf("passord? %v %v", n, err)
			}
			entries, err := ListArchive(a, "")
			if err != nil || len(entries) != 5 { // 2 mapper + 3 filer
				t.Fatalf("liste: %v %v", entries, err)
			}
			// Hele arkivet: «Hemmelig\Hemmelig\…» skal bli til «Hemmelig\…».
			os.Mkdir(filepath.Join(d, "x"), 0o755)
			out := UnzipDefaultDir(filepath.Join(d, "x", c.name))
			if filepath.Base(out) != "Hemmelig" {
				t.Fatal(out)
			}
			var last int64
			if err := Unzip(a, out, "", func(done, total int64) bool { last = done; return true }); err != nil {
				t.Fatal(err)
			}
			if last == 0 {
				t.Fatal("ingen fremdrift")
			}
			b, err := os.ReadFile(filepath.Join(out, "blåbær.txt"))
			if err != nil || string(b) != "æøå hemmelig" {
				t.Fatalf("innhold: %q %v", b, err)
			}
			if st, err := os.Stat(filepath.Join(out, "under", "stor.txt")); err != nil || st.Size() != 7*400000 {
				t.Fatal("stor.txt", err)
			}
			if st, err := os.Stat(filepath.Join(out, "tom.txt")); err != nil || st.Size() != 0 {
				t.Fatal("tom.txt", err)
			}
			// Bare noen filer, i omvendt rekkefølge (må lese tar-filen på nytt).
			o2 := filepath.Join(d, "valgt")
			if err := ExtractArchive(a, o2, "", []string{"Hemmelig/under/stor.txt", "Hemmelig/blåbær.txt"}, nil); err != nil {
				t.Fatal(err)
			}
			checkOut(t, o2)
			if _, err := os.Stat(filepath.Join(o2, "Hemmelig", "tom.txt")); err == nil {
				t.Fatal("tom.txt skulle ikke vært med")
			}
			ar, _ := OpenArchive(a, "")
			defer ar.Close()
			var stor, blb ArchiveEntry
			for _, e := range ar.Entries() {
				switch e.Name {
				case "Hemmelig/under/stor.txt":
					stor = e
				case "Hemmelig/blåbær.txt":
					blb = e
				}
			}
			for _, e := range []ArchiveEntry{stor, blb, stor} {
				if err := readEntry(ar, e); err != nil {
					t.Fatal(e.Name, err)
				}
			}
		})
	}
}

func TestTarBz2With7z(t *testing.T) {
	need7z(t)
	d := t.TempDir()
	src := makeSrc(t, d)
	tarPath := filepath.Join(d, "x.tar")
	os.WriteFile(tarPath, makeTar(t, src), 0o644)
	a := filepath.Join(d, "x.tar.bz2")
	if out, err := exec.Command("7z", "a", "-tbzip2", a, tarPath).CombinedOutput(); err != nil {
		t.Fatal(string(out))
	}
	out := filepath.Join(d, "ut")
	if err := Unzip(a, out, "", nil); err != nil {
		t.Fatal(err)
	}
	checkOut(t, out)
}

func TestSingleCompressedFile(t *testing.T) {
	for _, kind := range []string{"gz", "xz", "zst"} {
		t.Run(kind, func(t *testing.T) {
			d := t.TempDir()
			data := []byte(strings.Repeat("rapport ", 10000))
			a := filepath.Join(d, "rapport.txt."+kind)
			os.WriteFile(a, compressWith(t, kind, data), 0o644)
			os.WriteFile(filepath.Join(d, "rapport.txt"), []byte("finnes fra før"), 0o644)
			out := UnzipDefaultDir(a)
			if filepath.Base(out) != "rapport (2).txt" {
				t.Fatal(out)
			}
			if err := Unzip(a, out, "", nil); err != nil {
				t.Fatal(err)
			}
			if b, _ := os.ReadFile(out); !bytes.Equal(b, data) {
				t.Fatal("feil innhold")
			}
			if b, _ := os.ReadFile(filepath.Join(d, "rapport.txt")); string(b) != "finnes fra før" {
				t.Fatal("overskrev filen som fantes fra før")
			}
			// «Pakk ut alle» til en mappe som finnes.
			dir := filepath.Join(d, "mappe")
			os.Mkdir(dir, 0o755)
			if err := Unzip(a, dir, "", nil); err != nil {
				t.Fatal(err)
			}
			if b, _ := os.ReadFile(filepath.Join(dir, "rapport.txt")); !bytes.Equal(b, data) {
				t.Fatal("feil innhold i mappe")
			}
			e, err := ListArchive(a, "")
			if err != nil || len(e) != 1 || e[0].Name != "rapport.txt" {
				t.Fatal(e, err)
			}
		})
	}
}

// Ondsinnede tar-filer skal ikke kunne skrive utenfor målmappen.
func TestTarEvilPaths(t *testing.T) {
	d := t.TempDir()
	var buf bytes.Buffer
	tw := tar.NewWriter(&buf)
	for _, n := range []string{"../ute.txt", "/abs.txt", "C:/win.txt", "ok/fil.txt"} {
		tw.WriteHeader(&tar.Header{Name: n, Mode: 0o644, Size: 2, Typeflag: tar.TypeReg, ModTime: time.Now()})
		tw.Write([]byte("hi"))
	}
	tw.WriteHeader(&tar.Header{Name: "ok/lenke", Linkname: "../../../etc/passwd", Typeflag: tar.TypeSymlink})
	tw.WriteHeader(&tar.Header{Name: "ok/hard.txt", Linkname: "ok/fil.txt", Typeflag: tar.TypeLink})
	tw.Close()
	a := filepath.Join(d, "x.tar")
	os.WriteFile(a, buf.Bytes(), 0o644)
	out := filepath.Join(d, "inni", "ut")
	if err := Unzip(a, out, "", nil); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(d, "inni", "ute.txt")); err == nil {
		t.Fatal("skrev utenfor")
	}
	for _, f := range []string{"ute.txt", "abs.txt", "C_/win.txt", "ok/fil.txt", "ok/hard.txt"} {
		if b, err := os.ReadFile(filepath.Join(out, f)); err != nil || string(b) != "hi" {
			t.Fatal(f, err)
		}
	}
	if _, err := os.Lstat(filepath.Join(out, "ok", "lenke")); err == nil {
		t.Fatal("snarvei ble laget")
	}
}

func TestTarSplitParts(t *testing.T) {
	d := t.TempDir()
	src := makeSrc(t, d)
	a := filepath.Join(d, "kode.tar.gz")
	os.WriteFile(a, compressWith(t, "gz", makeTar(t, src)), 0o644)
	parts, err := SplitFile(a, 4000)
	if err != nil || len(parts) < 2 {
		t.Fatal(parts, err)
	}
	os.Remove(a)
	if ArchiveBaseName(parts[0]) != "kode" {
		t.Fatal(ArchiveBaseName(parts[0]))
	}
	out := filepath.Join(d, "ut")
	if err := Unzip(parts[0], out, "", nil); err != nil {
		t.Fatal(err)
	}
	checkOut(t, out)
}

func TestNotAnArchive(t *testing.T) {
	d := t.TempDir()
	p := filepath.Join(d, "x.tar")
	os.WriteFile(p, []byte(strings.Repeat("ikke tar ", 100)), 0o644)
	if err := Unzip(p, filepath.Join(d, "ut"), "", nil); err == nil {
		t.Fatal("skulle feilet")
	}
}
