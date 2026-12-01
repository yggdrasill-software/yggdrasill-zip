package main

import (
	"bytes"
	"errors"
	"fmt"
	"math/rand"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// make7zSrc: makeSrc + en fil som ikke kan komprimeres, et bilde, og en tom mappe.
func make7zSrc(t *testing.T, d string) (string, []byte) {
	src := makeSrc(t, d)
	rnd := make([]byte, 300000)
	rand.New(rand.NewSource(1)).Read(rnd)
	os.WriteFile(filepath.Join(src, "støy.bin"), rnd, 0o644)
	os.WriteFile(filepath.Join(src, "bilde.jpg"), rnd[:5000], 0o644)
	os.MkdirAll(filepath.Join(src, "tom mappe"), 0o755)
	return src, rnd
}

func check7zOut(t *testing.T, out string, rnd []byte) {
	t.Helper()
	checkOut(t, out)
	if b, _ := os.ReadFile(filepath.Join(out, "Hemmelig", "støy.bin")); !bytes.Equal(b, rnd) {
		t.Fatal("støy.bin er feil")
	}
	if b, _ := os.ReadFile(filepath.Join(out, "Hemmelig", "bilde.jpg")); !bytes.Equal(b, rnd[:5000]) {
		t.Fatal("bilde.jpg er feil")
	}
	if st, err := os.Stat(filepath.Join(out, "Hemmelig", "tom.txt")); err != nil || st.Size() != 0 {
		t.Fatal("tom.txt", err)
	}
	if st, err := os.Stat(filepath.Join(out, "Hemmelig", "tom mappe")); err != nil || !st.IsDir() {
		t.Fatal("tom mappe", err)
	}
}

func have7z() bool {
	_, err := exec.LookPath("7z")
	return err == nil
}

func Test7zCreate(t *testing.T) {
	for _, pw := range []string{"", pwASCII, pw} {
		t.Run(fmt.Sprintf("pw=%q", pw), func(t *testing.T) {
			d := t.TempDir()
			src, rnd := make7zSrc(t, d)
			z := filepath.Join(d, "x.7z")
			parts, err := ZipItemsSplit([]string{src}, z, pw, 0, nil)
			if err != nil || len(parts) != 1 || parts[0] != z {
				t.Fatal(parts, err)
			}
			if _, err := os.Stat(z + ".yggdrasill-tmp"); err == nil {
				t.Fatal("tmp-fil ligger igjen")
			}
			needs, err := ZipNeedsPassword(z)
			if err != nil || needs != (pw != "") {
				t.Fatalf("passord? %v %v", needs, err)
			}
			if pw != "" {
				if err := CheckPassword(z, "feil"); !errors.Is(err, ErrWrongPassword) {
					t.Fatalf("feil passord godtatt: %v", err)
				}
				if err := CheckPassword(z, pw); err != nil {
					t.Fatal(err)
				}
			}
			entries, err := ListArchive(z, pw)
			if err != nil || len(entries) != 8 {
				t.Fatalf("liste: %d %v", len(entries), err)
			}
			out := filepath.Join(d, "ut")
			if err := Unzip(z, out, pw, nil); err != nil {
				t.Fatal(err)
			}
			check7zOut(t, out, rnd)

			if have7z() {
				args := []string{"t", z}
				if pw != "" {
					args = []string{"t", "-p" + pw, z}
				}
				if o, err := exec.Command("7z", args...).CombinedOutput(); err != nil {
					t.Fatalf("7-Zip godtok ikke filen: %s", o)
				}
				if pw != "" {
					if o, err := exec.Command("7z", "l", "-pfeil", z).CombinedOutput(); err == nil {
						t.Fatalf("7-Zip viste fillisten med feil passord: %s", o)
					}
				}
				o7 := filepath.Join(d, "ut7")
				args = []string{"x", "-o" + o7, z}
				if pw != "" {
					args = []string{"x", "-p" + pw, "-o" + o7, z}
				}
				if o, err := exec.Command("7z", args...).CombinedOutput(); err != nil {
					t.Fatalf("7-Zip klarte ikke å pakke ut: %s", o)
				}
				check7zOut(t, o7, rnd)
			}
		})
	}
}

// Mer enn én blokk: blokkene komprimeres hver for seg og settes sammen.
func Test7zManyBlocks(t *testing.T) {
	d := t.TempDir()
	src := filepath.Join(d, "Stor")
	r := rand.New(rand.NewSource(2))
	words := []string{"Yggdrasill ", "ask ", "eik ", "bjørk ", "gran ", "furu ", "123 ", "\n"}
	var want [][]byte
	for i := 0; i < 3; i++ {
		var sb strings.Builder
		for sb.Len() < 14<<20 {
			sb.WriteString(words[r.Intn(len(words))])
		}
		b := []byte(sb.String())
		want = append(want, b)
		write(t, filepath.Join(src, fmt.Sprintf("del%d.txt", i)), string(b))
	}
	z := filepath.Join(d, "stor.7z")
	if err := SevenZipItems([]string{src}, z, "", nil); err != nil {
		t.Fatal(err)
	}
	st, _ := os.Stat(z)
	t.Logf("%d MB -> %.1f MB", 42, float64(st.Size())/1e6)
	if st.Size() > 20<<20 {
		t.Fatal("ble ikke komprimert")
	}
	out := filepath.Join(d, "ut")
	if err := Unzip(z, out, "", nil); err != nil {
		t.Fatal(err)
	}
	for i, w := range want {
		if b, _ := os.ReadFile(filepath.Join(out, "Stor", fmt.Sprintf("del%d.txt", i))); !bytes.Equal(b, w) {
			t.Fatalf("del%d er feil", i)
		}
	}
	if have7z() {
		if o, err := exec.Command("7z", "t", z).CombinedOutput(); err != nil {
			t.Fatalf("7-Zip godtok ikke filen: %s", o)
		}
	}
}

func Test7zSplitAndCancel(t *testing.T) {
	d := t.TempDir()
	src, rnd := make7zSrc(t, d)
	z := filepath.Join(d, "x.7z")
	parts, err := ZipItemsSplit([]string{src}, z, pwASCII, 100000, nil)
	if err != nil || len(parts) < 3 || !strings.HasSuffix(parts[0], ".7z.001") {
		t.Fatal(parts, err)
	}
	if ArchiveBaseName(parts[0]) != "x" {
		t.Fatal(ArchiveBaseName(parts[0]))
	}
	out := filepath.Join(d, "ut")
	if err := Unzip(parts[0], out, pwASCII, nil); err != nil {
		t.Fatal(err)
	}
	check7zOut(t, out, rnd)
	if have7z() {
		if o, err := exec.Command("7z", "t", "-p"+pwASCII, parts[0]).CombinedOutput(); err != nil {
			t.Fatalf("7-Zip klarte ikke delene: %s", o)
		}
	}

	z2 := filepath.Join(d, "avbrutt.7z")
	err = SevenZipItems([]string{src}, z2, "", func(done, total int64) bool { return done == 0 })
	if !errors.Is(err, ErrCanceled) {
		t.Fatalf("ikke avbrutt: %v", err)
	}
	for _, p := range []string{z2, z2 + ".yggdrasill-tmp"} {
		if _, err := os.Stat(p); err == nil {
			t.Fatal("ligger igjen:", p)
		}
	}
}

func TestSzNumber(t *testing.T) {
	for _, c := range []struct {
		v    uint64
		want []byte
	}{
		{0, []byte{0}}, {0x7F, []byte{0x7F}}, {0x80, []byte{0x80, 0x80}}, {0x3FFF, []byte{0xBF, 0xFF}},
		{0x4000, []byte{0xC0, 0x00, 0x40}}, {1 << 56, []byte{0xFF, 0, 0, 0, 0, 0, 0, 0, 1}},
	} {
		var b bytes.Buffer
		szNumber(&b, c.v)
		if !bytes.Equal(b.Bytes(), c.want) {
			t.Errorf("%#x: % x, ville ha % x", c.v, b.Bytes(), c.want)
		}
	}
	if p := lzma2DictProp(16 << 20); p != 24 {
		t.Fatal(p)
	}
	if p := lzma2DictProp(4096); p != 0 {
		t.Fatal(p)
	}
}

func TestDefaultArchiveName(t *testing.T) {
	d := t.TempDir()
	f := filepath.Join(d, "rapport.docx")
	os.WriteFile(f, []byte("x"), 0o644)
	if got := DefaultArchiveName(f, "7z"); filepath.Base(got) != "rapport.7z" {
		t.Fatal(got)
	}
	if got := DefaultArchiveName(d, "zip"); filepath.Base(got) != filepath.Base(d)+".zip" {
		t.Fatal(got)
	}
	if got := DefaultArchiveName(f, "tull"); filepath.Base(got) != "rapport.zip" {
		t.Fatal(got)
	}
}
