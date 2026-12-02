package main

// Tester med ondsinnede og ødelagte arkiver. Alle lages i testen, så ingen
// farlige filer ligger i kildekoden.

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	hexenc "encoding/hex"
	"errors"
	"io"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func shaHex(b []byte) string {
	s := sha256.Sum256(b)
	return hexenc.EncodeToString(s[:])
}

// makeZip lager en zip-fil med de gitte navnene og innholdet (rå navn, ingen vask).
func makeZip(t *testing.T, path string, files map[string]string) {
	t.Helper()
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for name, body := range files {
		w, err := zw.CreateHeader(&zip.FileHeader{Name: name, Method: zip.Deflate})
		if err != nil {
			t.Fatal(err)
		}
		io.WriteString(w, body)
	}
	zw.Close()
	if err := os.WriteFile(path, buf.Bytes(), 0o644); err != nil {
		t.Fatal(err)
	}
}

// listFiles gir alle filer under dir (relative stier med /).
func listFiles(t *testing.T, dir string) []string {
	var out []string
	filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() {
			rel, _ := filepath.Rel(dir, p)
			out = append(out, filepath.ToSlash(rel))
		}
		return nil
	})
	return out
}

// Zip-slip: ingen navn i arkivet skal kunne skrive utenfor målmappen.
func TestZipSlipNames(t *testing.T) {
	dir := t.TempDir()
	outside := filepath.Join(dir, "utenfor.txt")
	z := filepath.Join(dir, "ond.zip")
	makeZip(t, z, map[string]string{
		"../utenfor.txt":             "1",
		"..\\..\\utenfor.txt":        "2",
		"/abs/rot.txt":               "3",
		"C:\\Windows\\ond.txt":       "4",
		"C:ond2.txt":                 "5",
		"\\\\server\\share\\unc.txt": "6",
		"a/../../utenfor.txt":        "7",
		"ok/fil.txt":                 "8",
		"CON":                        "9",
		"nul.txt":                    "10",
		"fil.txt:skjult":             "11",
		"punktum. . .":               "12",
		"faktura\u202Efdp.exe":       "13",
	})
	dest := filepath.Join(dir, "ut")
	if err := ExtractArchive(z, dest, "", nil, nil); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(outside); !os.IsNotExist(err) {
		t.Fatal("en fil havnet utenfor målmappen")
	}
	files := listFiles(t, dest)
	if len(files) != 13 {
		t.Errorf("ventet 13 filer, fikk %d: %v", len(files), files)
	}
	for _, f := range files {
		if strings.Contains(f, "..") || strings.ContainsAny(f, ":\u202E") {
			t.Errorf("farlig navn slapp gjennom: %q", f)
		}
		base := strings.ToUpper(strings.SplitN(filepath.Base(f), ".", 2)[0])
		if reservedNames[base] {
			t.Errorf("reservert Windows-navn slapp gjennom: %q", f)
		}
	}
}

// Det samme for tar, som også kan ha snarveier og harde lenker.
func TestTarSlipAndLinks(t *testing.T) {
	dir := t.TempDir()
	var buf bytes.Buffer
	tw := tar.NewWriter(&buf)
	add := func(h *tar.Header, body string) {
		h.Size = int64(len(body))
		if h.Typeflag == 0 {
			h.Typeflag = tar.TypeReg
		}
		h.Mode = 0o644
		tw.WriteHeader(h)
		io.WriteString(tw, body)
	}
	add(&tar.Header{Name: "../utenfor.txt"}, "slip")
	add(&tar.Header{Name: "/etc/passwd"}, "abs")
	add(&tar.Header{Name: "lenke", Typeflag: tar.TypeSymlink, Linkname: "../../"}, "")
	add(&tar.Header{Name: "lenke/via.txt"}, "gjennom lenke")
	add(&tar.Header{Name: "hard", Typeflag: tar.TypeLink, Linkname: "../../../windows/win.ini"}, "")
	add(&tar.Header{Name: "vanlig.txt"}, "hei")
	add(&tar.Header{Name: "kopi", Typeflag: tar.TypeLink, Linkname: "vanlig.txt"}, "")
	tw.Close()
	p := filepath.Join(dir, "ond.tar")
	os.WriteFile(p, buf.Bytes(), 0o644)

	dest := filepath.Join(dir, "ut")
	if err := ExtractArchive(p, dest, "", nil, nil); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, "utenfor.txt")); !os.IsNotExist(err) {
		t.Fatal("tar-fil havnet utenfor målmappen")
	}
	if st, err := os.Lstat(filepath.Join(dest, "lenke")); err == nil && st.Mode()&fs.ModeSymlink != 0 {
		t.Error("snarvei ble laget")
	}
	if _, err := os.Stat(filepath.Join(dest, "hard")); !os.IsNotExist(err) {
		t.Error("hard lenke til en fil utenfor arkivet ble laget")
	}
	if b, _ := os.ReadFile(filepath.Join(dest, "kopi")); string(b) != "hei" {
		t.Errorf("hard lenke inni arkivet: %q", b)
	}
}

// En koblingspunkt/snarvei i målmappen fra før skal ikke følges.
func TestExistingLinkInDestIsNotFollowed(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "hemmelig")
	os.MkdirAll(target, 0o755)
	dest := filepath.Join(dir, "ut")
	os.MkdirAll(dest, 0o755)
	link := filepath.Join(dest, "mappe")
	if err := os.Symlink(target, link); err != nil {
		if runtime.GOOS == "windows" {
			// Uten utviklermodus kan ikke vanlige brukere lage snarveier; prøv et koblingspunkt.
			if out, err := runMklinkJ(link, target); err != nil {
				t.Skipf("kan ikke lage lenke her: %v %s", err, out)
			}
		} else {
			t.Skip(err)
		}
	}
	z := filepath.Join(dir, "a.zip")
	makeZip(t, z, map[string]string{"mappe/inn.txt": "x", "annet.txt": "y"})
	if err := ExtractArchive(z, dest, "", []string{"mappe", "annet.txt"}, nil); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(target, "inn.txt")); err == nil {
		t.Fatal("fila gikk gjennom lenken og havnet utenfor målmappen")
	}
	if _, err := os.Stat(filepath.Join(dest, "annet.txt")); err != nil {
		t.Error("vanlig fil ble ikke pakket ut")
	}
}

// Ingenting som finnes fra før, skal skrives over.
func TestNoOverwrite(t *testing.T) {
	dir := t.TempDir()
	dest := filepath.Join(dir, "ut")
	os.MkdirAll(dest, 0o755)
	os.WriteFile(filepath.Join(dest, "viktig.txt"), []byte("original"), 0o644)
	z := filepath.Join(dir, "a.zip")
	makeZip(t, z, map[string]string{"viktig.txt": "ny"})
	if err := ExtractArchive(z, dest, "", []string{"viktig.txt"}, nil); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(filepath.Join(dest, "viktig.txt")); string(b) != "original" {
		t.Error("fila ble skrevet over")
	}
	if b, _ := os.ReadFile(filepath.Join(dest, "viktig (2).txt")); string(b) != "ny" {
		t.Errorf("den nye fila fikk ikke eget navn: %q", b)
	}
	// To filer med samme navn (bare store/små bokstaver) i samme arkiv.
	z2 := filepath.Join(dir, "b.zip")
	makeZip(t, z2, map[string]string{"Navn.txt": "1", "navn.txt": "2"})
	d2 := filepath.Join(dir, "ut2")
	if err := ExtractArchive(z2, d2, "", nil, nil); err != nil {
		t.Fatal(err)
	}
	if n := len(listFiles(t, d2)); n != 2 {
		t.Errorf("ventet 2 filer, fikk %d", n)
	}
}

// zipBomb lager en zip der én fil sier den er size byte, laget av nuller.
func zipBomb(t *testing.T, path string, size int64) {
	t.Helper()
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	zw := zip.NewWriter(f)
	w, _ := zw.CreateHeader(&zip.FileHeader{Name: "nuller.bin", Method: zip.Deflate})
	zero := make([]byte, 1<<20)
	n := size
	for ; n > 0; n -= int64(len(zero)) {
		w.Write(zero[:min(int64(len(zero)), n)])
	}
	zw.Close()
	f.Close()
}

func TestZipBombStopped(t *testing.T) {
	if testing.Short() {
		t.Skip("lager en stor testfil")
	}
	dir := t.TempDir()
	z := filepath.Join(dir, "bombe.zip")
	zipBomb(t, z, 3<<30) // 3 GB nuller blir noen få MB
	dest := filepath.Join(dir, "ut")
	err := ExtractArchive(z, dest, "", nil, nil)
	var le *locErr
	if !errors.As(err, &le) || le.key != "errBomb" {
		t.Fatalf("zip-bomben ble ikke stoppet: %v", err)
	}
	if files := listFiles(t, dest); len(files) != 0 {
		t.Errorf("noe ble pakket ut likevel: %v", files)
	}
	// Feilmeldingen skal finnes på norsk.
	defer setLanguage("en")
	setLanguage("nb")
	if !strings.Contains(err.Error(), "zip-bombe") {
		t.Errorf("melding: %q", err.Error())
	}
}

// Vakta under utpakkingen fanger også arkiver der størrelsene i hodet lyver.
func TestBombGuardCountsRealBytes(t *testing.T) {
	g := &bombGuard{name: "x", compressed: 1000}
	var err error
	for i := 0; i < 2000 && err == nil; i++ {
		err = g.add(1 << 20)
	}
	if err == nil {
		t.Fatal("vakta stoppet ikke 2 GB fra 1 kB")
	}
	ok := &bombGuard{name: "y", compressed: 100 << 20} // 100 MB arkiv
	for i := 0; i < 2000; i++ {
		if err := ok.add(1 << 20); err != nil {
			t.Fatalf("vanlig arkiv (2 GB fra 100 MB) ble stoppet: %v", err)
		}
	}
}

// En .gz-bombe (én komprimert fil) stoppes også.
func TestGzipBombStopped(t *testing.T) {
	if testing.Short() {
		t.Skip("lager en stor testfil")
	}
	dir := t.TempDir()
	p := filepath.Join(dir, "bombe.bin.gz")
	f, _ := os.Create(p)
	gw, _ := gzip.NewWriterLevel(f, gzip.BestCompression)
	zero := make([]byte, 1<<20)
	for i := 0; i < 2100; i++ {
		gw.Write(zero)
	}
	gw.Close()
	f.Close()
	err := Unzip(p, UnzipDefaultDir(p), "", nil)
	var le *locErr
	if !errors.As(err, &le) || le.key != "errBomb" {
		t.Fatalf("gz-bomben ble ikke stoppet: %v", err)
	}
	if _, err := os.Stat(filepath.Join(dir, "bombe.bin")); !os.IsNotExist(err) {
		t.Error("halvferdig fil ble liggende igjen")
	}
}

// Ødelagte filer skal gi en feilmelding, aldri krasje eller henge.
func TestCorruptArchivesDoNotCrash(t *testing.T) {
	dir := t.TempDir()
	good := filepath.Join(dir, "god.zip")
	makeZip(t, good, map[string]string{"a.txt": strings.Repeat("hei ", 1000), "b/c.txt": "x"})
	data, _ := os.ReadFile(good)
	samples := map[string][]byte{
		"tom.zip":       {},
		"bare-pk.zip":   []byte("PK"),
		"kuttet.zip":    data[:len(data)/2],
		"søppel.7z":     append([]byte("7z\xBC\xAF\x27\x1C"), bytes.Repeat([]byte{0xFF}, 200)...),
		"søppel.rar":    append([]byte("Rar!\x1A\x07\x01\x00"), bytes.Repeat([]byte{0x41}, 200)...),
		"søppel.tar.gz": {0x1F, 0x8B, 8, 0, 0, 0, 0, 0, 0, 0xFF, 1, 2, 3},
		"søppel.xz":     {0xFD, '7', 'z', 'X', 'Z', 0, 0xFF, 0xFF, 0xFF},
		"søppel.zst":    {0x28, 0xB5, 0x2F, 0xFD, 0xFF, 0xFF, 0xFF},
	}
	// Én med en endret byte midt i dataene.
	flipped := bytes.Clone(data)
	flipped[40] ^= 0xFF
	samples["endret.zip"] = flipped
	for name, b := range samples {
		p := filepath.Join(dir, name)
		os.WriteFile(p, b, 0o644)
		func() {
			defer func() {
				if r := recover(); r != nil {
					t.Errorf("%s: krasj: %v", name, r)
				}
			}()
			ListArchive(p, "")
			ZipNeedsPassword(p)
			CheckPassword(p, "feil")
			ExtractArchive(p, filepath.Join(dir, "ut-"+name), "", nil, nil)
		}()
	}
}

func TestRecoverArchiveTurnsPanicIntoError(t *testing.T) {
	f := func() (err error) {
		defer recoverArchive("x.zip", &err)
		var m map[string]int
		m["boom"]++ // panikk
		return nil
	}
	var le *locErr
	if err := f(); !errors.As(err, &le) || le.key != "errCorrupt" {
		t.Errorf("fikk %v", err)
	}
}

func TestVisibleNameHidesTricks(t *testing.T) {
	if got := visibleName("faktura\u202Efdp.exe"); strings.ContainsRune(got, '\u202E') || !strings.HasSuffix(got, "fdp.exe") {
		t.Errorf("fikk %q", got)
	}
}

func TestSecurityTextsAllLanguages(t *testing.T) {
	defer setLanguage("en")
	for _, l := range languages {
		setLanguage(l.Code)
		for _, k := range []string{"errBomb", "openRunWarn"} {
			s, ok := translations[l.Code][k]
			if !ok || !strings.Contains(T(k, "X.zip"), "X.zip") {
				t.Errorf("%s: %s mangler eller er feil: %q", l.Code, k, s)
			}
		}
	}
}

// Nedlastinger der innholdet ikke stemmer med SHA-256 fra GitHub, avvises.
func TestDownloadChecksSHA256(t *testing.T) {
	exe := append([]byte("MZ"), make([]byte, 5000)...)
	srv := fakeGitHub(t, "v9.9", exe, 0)
	defer srv.Close()
	rel, err := CheckLatest(context.Background(), srv.URL+"/latest", srv.URL+"/dl/")
	if err != nil || rel.AssetSHA != shaHex(exe) {
		t.Fatalf("digest ble ikke lest: %q %v", rel.AssetSHA, err)
	}
	dest := filepath.Join(t.TempDir(), "ny.exe")
	wrong := strings.Repeat("0", 64)
	if err := DownloadUpdate(context.Background(), rel.AssetURL, rel.AssetSize, wrong, dest, nil); !errors.Is(err, ErrBadDownload) {
		t.Errorf("feil sjekksum ble godtatt: %v", err)
	}
	if _, err := os.Stat(dest); !os.IsNotExist(err) {
		t.Error("ugyldig fil ble liggende igjen")
	}
	if err := DownloadUpdate(context.Background(), rel.AssetURL, rel.AssetSize, rel.AssetSHA, dest, nil); err != nil {
		t.Errorf("riktig fil ble avvist: %v", err)
	}
}

// For stor nedlasting (serveren sender mer enn GitHub sa) avvises.
func TestDownloadTooLong(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write(append([]byte("MZ"), make([]byte, 10000)...))
	}))
	defer srv.Close()
	dest := filepath.Join(t.TempDir(), "ny.exe")
	if err := DownloadUpdate(context.Background(), srv.URL+"/x.exe", 100, "", dest, nil); !errors.Is(err, ErrBadDownload) {
		t.Errorf("for lang fil ble godtatt: %v", err)
	}
}

func TestRedirectsOnlyToGitHub(t *testing.T) {
	check := updateClient.CheckRedirect
	for u, ok := range map[string]bool{
		"https://objects.githubusercontent.com/x": true,
		"https://github.com/a":                    true,
		"http://github.com/a":                     false,
		"https://evil.example.com/a":              false,
		"https://github.com.evil.example/a":       false,
	} {
		req, _ := http.NewRequest("GET", u, nil)
		if err := check(req, nil); (err == nil) != ok {
			t.Errorf("%s: tillatt=%v", u, err == nil)
		}
	}
	if SafePage("file:///C:/Windows/System32/calc.exe") != UpdatePage || SafePage("https://github.com/yggdrasill-software/yggdrasill-zip/releases/tag/v9.9") == UpdatePage {
		t.Error("SafePage slipper gjennom feil adresse")
	}
}

// Z1: en 7z-fil på 41 byte som påstår at den har fire milliarder filer, stoppet
// tidligere hele programmet med «out of memory». Nå skal den gi en vanlig feil.
func Test7zHugeFileCountIsRejected(t *testing.T) {
	data := []byte{0x37, 0x7a, 0xbc, 0xaf, 0x27, 0x1c, 0x00, 0x04, 0xf2, 0x66, 0xcf, 0x6c, 0x00, 0x00,
		0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x09, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x0c, 0x6a,
		0xd1, 0x93, 0x01, 0x05, 0xf0, 0xff, 0xff, 0xff, 0xff, 0x00, 0x00}
	p := filepath.Join(t.TempDir(), "krasj.7z")
	if err := os.WriteFile(p, data, 0o644); err != nil {
		t.Fatal(err)
	}
	a, err := OpenArchive(p, "")
	if err == nil {
		a.Close()
		t.Fatal("den skadede 7z-fila ble godtatt")
	}
}
