package main

// Utpakking av tar-arkiver (.tar, .tar.gz/.tgz, .tar.bz2, .tar.xz, .tar.zst)
// og enkeltfiler som bare er komprimert (.gz, .bz2, .xz, .zst).
// Alt er rent Go: archive/tar, compress/gzip og compress/bzip2 fra Go selv,
// xz fra github.com/ulikunitz/xz (BSD) og zstd fra github.com/klauspost/compress (BSD).

import (
	"archive/tar"
	"bufio"
	"bytes"
	"compress/bzip2"
	"compress/gzip"
	"encoding/binary"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/klauspost/compress/zstd"
	"github.com/ulikunitz/xz"
)

// Komprimering vi kjenner igjen på de første bytene.
const (
	compNone = ""
	compGzip = "gz"
	compBz2  = "bz2"
	compXz   = "xz"
	compZstd = "zst"
)

func detectCompression(head []byte) string {
	switch {
	case bytes.HasPrefix(head, []byte{0x1F, 0x8B}):
		return compGzip
	case bytes.HasPrefix(head, []byte("BZh")) && len(head) > 3 && head[3] >= '1' && head[3] <= '9':
		return compBz2
	case bytes.HasPrefix(head, []byte{0xFD, '7', 'z', 'X', 'Z', 0x00}):
		return compXz
	case bytes.HasPrefix(head, []byte{0x28, 0xB5, 0x2F, 0xFD}):
		return compZstd
	}
	return compNone
}

// isTarHeader sjekker om de første 512 bytene ser ut som et tar-hode:
// enten «ustar» på riktig plass, eller riktig kontrollsum (gamle tar-filer).
func isTarHeader(b []byte) bool {
	if len(b) < 512 {
		return false
	}
	if bytes.Equal(b[257:262], []byte("ustar")) {
		return true
	}
	field := strings.Trim(string(b[148:156]), " \x00")
	if field == "" || b[0] == 0 {
		return false
	}
	var want int64
	for _, c := range field {
		if c < '0' || c > '7' {
			return false
		}
		want = want*8 + int64(c-'0')
	}
	var sum int64
	for i, c := range b[:512] {
		if i >= 148 && i < 156 {
			c = ' '
		}
		sum += int64(c)
	}
	return sum == want
}

// decompress pakker ut en komprimert strøm. close må kalles etterpå.
func decompress(r io.Reader, kind string) (io.Reader, func(), error) {
	switch kind {
	case compGzip:
		g, err := gzip.NewReader(r)
		if err != nil {
			return nil, nil, err
		}
		return g, func() { g.Close() }, nil
	case compBz2:
		return bzip2.NewReader(r), func() {}, nil
	case compXz:
		x, err := xz.NewReader(r)
		if err != nil {
			return nil, nil, err
		}
		return x, func() {}, nil
	case compZstd:
		z, err := zstd.NewReader(r, zstd.WithDecoderConcurrency(1), zstd.WithDecoderMaxWindow(1<<30))
		if err != nil {
			return nil, nil, err
		}
		return z, z.Close, nil
	}
	return r, func() {}, nil
}

// streamSource gir en ny, utpakket strøm fra starten av filen hver gang den kalles.
type streamSource struct {
	ra   io.ReaderAt
	size int64
	comp string
	// count får vite hvor mange (komprimerte) byte som er lest. Kan være nil.
	count func(n int) error
}

func (s *streamSource) open() (io.Reader, func(), error) {
	var raw io.Reader = io.NewSectionReader(s.ra, 0, s.size)
	if s.count != nil {
		raw = &countingReader{r: raw, f: s.count}
	}
	return decompress(bufio.NewReaderSize(raw, 256*1024), s.comp)
}

type countingReader struct {
	r io.Reader
	f func(n int) error
}

func (c *countingReader) Read(p []byte) (int, error) {
	n, err := c.r.Read(p)
	if n > 0 {
		if cerr := c.f(n); cerr != nil {
			return n, cerr
		}
	}
	return n, err
}

// sniffStream sier hva slags strøm det er: tar (eventuelt komprimert), en
// komprimert enkeltfil, eller ingen av delene (ok=false).
func sniffStream(ra io.ReaderAt, size int64) (comp string, isTar, ok bool) {
	head := make([]byte, 512)
	n, _ := ra.ReadAt(head, 0)
	head = head[:n]
	comp = detectCompression(head)
	if comp == compNone {
		return comp, isTarHeader(head), isTarHeader(head)
	}
	s := &streamSource{ra: ra, size: size, comp: comp}
	r, closeFn, err := s.open()
	if err != nil {
		return comp, false, false
	}
	defer closeFn()
	inner := make([]byte, 512)
	m, _ := io.ReadFull(r, inner)
	return comp, isTarHeader(inner[:m]), true
}

// ---------- tar som Archive (til visning og utpakking av enkeltfiler) ----------

// tarArchive leser tar-filen fra start på nytt bare når det trengs: filene
// pakkes ut i samme rekkefølge som de ligger, så vanligvis går det i ett løp.
type tarArchive struct {
	src     *streamSource
	c       io.Closer
	entries []ArchiveEntry
	tr      *tar.Reader
	closeTr func()
	next    int // nummeret på hodet tr.Next() gir neste gang
}

func openTar(src *streamSource, c io.Closer) (*tarArchive, error) {
	t := &tarArchive{src: src, c: c}
	r, closeFn, err := src.open()
	if err != nil {
		return nil, err
	}
	defer closeFn()
	tr := tar.NewReader(r)
	for i := 0; ; i++ {
		h, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			if i == 0 {
				return nil, err
			}
			return nil, err
		}
		if i >= maxEntries {
			return nil, errBomb("tar")
		}
		isDir := h.Typeflag == tar.TypeDir
		if !isDir && !isRegularTar(h) {
			continue // snarveier, enheter o.l. hoppes over
		}
		name := strings.ReplaceAll(h.Name, "\\", "/")
		if isDir && !strings.HasSuffix(name, "/") {
			name += "/"
		}
		t.entries = append(t.entries, ArchiveEntry{Name: name, Size: h.Size, Modified: h.ModTime, IsDir: isDir, idx: i})
	}
	return t, nil
}

func isRegularTar(h *tar.Header) bool {
	return h.Typeflag == tar.TypeReg || h.Typeflag == tar.TypeRegA || h.Typeflag == tar.TypeGNUSparse
}

func (t *tarArchive) Entries() []ArchiveEntry { return t.entries }

func (t *tarArchive) Open(e ArchiveEntry) (io.Reader, func() error, func(), error) {
	if t.tr == nil || e.idx < t.next {
		t.closeCur()
		r, closeFn, err := t.src.open()
		if err != nil {
			return nil, nil, nil, err
		}
		t.tr, t.closeTr, t.next = tar.NewReader(r), closeFn, 0
	}
	for {
		_, err := t.tr.Next()
		if err != nil {
			t.closeCur()
			if err == io.EOF {
				err = io.ErrUnexpectedEOF
			}
			return nil, nil, nil, err
		}
		t.next++
		if t.next-1 == e.idx {
			return t.tr, func() error { return nil }, func() {}, nil
		}
	}
}

func (t *tarArchive) closeCur() {
	if t.closeTr != nil {
		t.closeTr()
	}
	t.tr, t.closeTr, t.next = nil, nil, 0
}

func (t *tarArchive) Close() error {
	t.closeCur()
	return t.c.Close()
}

// ---------- komprimert enkeltfil (.gz, .bz2, .xz, .zst) ----------

type singleArchive struct {
	src   *streamSource
	c     io.Closer
	entry ArchiveEntry
}

// singleName: "rapport.pdf.gz" -> "rapport.pdf".
func singleName(p string) string {
	b := partRe.ReplaceAllString(filepath.Base(p), "")
	l := strings.ToLower(b)
	for _, ext := range []string{".gz", ".gzip", ".bz2", ".xz", ".zst", ".tgz", ".tbz2", ".tbz", ".txz", ".tzst"} {
		if strings.HasSuffix(l, ext) {
			b = b[:len(b)-len(ext)]
			break
		}
	}
	if b == "" {
		b = "file"
	}
	return b
}

func openSingle(p string, src *streamSource, c io.Closer) *singleArchive {
	e := ArchiveEntry{Name: singleName(p)}
	if src.comp == compGzip && src.size >= 18 {
		// Gzip har størrelsen (mod 4 GB) i de fire siste bytene.
		var tail [4]byte
		if _, err := src.ra.ReadAt(tail[:], src.size-4); err == nil {
			e.Size = int64(binary.LittleEndian.Uint32(tail[:]))
		}
	}
	if st, err := os.Stat(p); err == nil {
		e.Modified = st.ModTime()
	}
	return &singleArchive{src: src, c: c, entry: e}
}

func (s *singleArchive) Entries() []ArchiveEntry { return []ArchiveEntry{s.entry} }

func (s *singleArchive) Open(e ArchiveEntry) (io.Reader, func() error, func(), error) {
	r, closeFn, err := s.src.open()
	if err != nil {
		return nil, nil, nil, err
	}
	return r, func() error { return nil }, closeFn, nil
}

func (s *singleArchive) Close() error { return s.c.Close() }

// ---------- Utpakking i ett løp ----------

// extractStream pakker ut en tar-fil (eller komprimert enkeltfil) ved å lese
// den én gang fra start til slutt. Fremdriften regnes i komprimerte byte.
// For en enkeltfil er destDir stien til filen som skal lages, eller en
// mappe som finnes fra før (da havner filen i den).
func extractStream(p, destDir string, progress ProgressFunc) (err error) {
	defer recoverArchive(p, &err)
	ra, size, err := openRaw(p)
	if err != nil {
		return lerr("errNotFound", err, filepath.Base(p))
	}
	defer ra.Close()
	comp, isTar, ok := sniffStream(ra, size)
	if !ok {
		return lerr("errNotZip", nil, filepath.Base(p))
	}
	c := &counter{total: size, progress: progress}
	if progress != nil {
		progress(0, size)
	}
	src := &streamSource{ra: ra, size: size, comp: comp, count: func(n int) error { return c.add(int64(n)) }}
	r, closeFn, err := src.open()
	if err != nil {
		return lerr("errNotZip", err, filepath.Base(p))
	}
	defer closeFn()

	if !isTar {
		target := destDir
		if st, err := os.Stat(destDir); err == nil && st.IsDir() {
			target = filepath.Join(destDir, safeFileName(singleName(p)))
		}
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			return lerr("errWrite", err, filepath.Dir(target))
		}
		x := newExtractCtx(p, filepath.Dir(target))
		_, err := writeStreamFile(target, r, time.Time{}, p, x)
		return err
	}

	if err := os.MkdirAll(destDir, 0o755); err != nil {
		return lerr("errWrite", err, destDir)
	}
	absDest, _ := filepath.Abs(destDir)
	x := newExtractCtx(p, absDest)
	entries := 0
	type dirTime struct {
		path string
		t    time.Time
	}
	var dirs []dirTime
	written := map[string]string{} // navn i arkivet -> fil på disk (til harde lenker)
	tr := tar.NewReader(r)
	for {
		h, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			if errors.Is(err, ErrCanceled) {
				return err
			}
			return lerr("errCorrupt", err, filepath.Base(p))
		}
		if entries++; entries > maxEntries {
			return errBomb(filepath.Base(p))
		}
		parts := safeParts(h.Name)
		if len(parts) == 0 {
			continue
		}
		target := filepath.Join(append([]string{absDest}, parts...)...)
		if !inside(absDest, target) || !x.links.safe(target) {
			continue
		}
		switch {
		case h.Typeflag == tar.TypeDir:
			if err := os.MkdirAll(target, 0o755); err != nil {
				return lerr("errWrite", err, target)
			}
			dirs = append(dirs, dirTime{target, h.ModTime})
		case isRegularTar(h):
			if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
				return lerr("errWrite", err, filepath.Dir(target))
			}
			made, err := writeStreamFile(target, tr, h.ModTime, h.Name, x)
			if err != nil {
				return err
			}
			written[strings.Join(safeParts(h.Name), "/")] = made
		case h.Typeflag == tar.TypeLink:
			// Hard lenke: en kopi av en fil som allerede er pakket ut.
			from, ok := written[strings.Join(safeParts(h.Linkname), "/")]
			if !ok {
				continue
			}
			if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
				return lerr("errWrite", err, filepath.Dir(target))
			}
			// Kopiene teller med i vakta mot zip-bomber (tusen lenker til én stor fil).
			if err := copyFile(from, target, x); err != nil {
				return err
			}
		}
	}
	for _, d := range dirs {
		if !d.t.IsZero() {
			os.Chtimes(d.path, d.t, d.t)
		}
	}
	return stripSameNameFolder(destDir)
}

// writeStreamFile skriver r til en ny fil. Finnes target fra før, skrives det
// ikke over; fila får «navn (2).ext» osv. Svarer med stien som ble brukt.
func writeStreamFile(target string, r io.Reader, mod time.Time, name string, x *extractCtx) (string, error) {
	out, target, err := createNew(target)
	if err != nil {
		return target, lerr("errWrite", err, target)
	}
	_, err = io.Copy(guardWriter{out, x.guard}, r)
	if cerr := out.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		os.Remove(target)
		var le *locErr
		if errors.Is(err, ErrCanceled) || errors.As(err, &le) {
			return target, err
		}
		return target, lerr("errRead", err, name)
	}
	writeZoneID(target, x.zone)
	if !mod.IsZero() {
		os.Chtimes(target, mod, mod)
	}
	return target, nil
}

func copyFile(from, to string, x *extractCtx) error {
	in, err := os.Open(from)
	if err != nil {
		return lerr("errRead", err, from)
	}
	defer in.Close()
	st, _ := in.Stat()
	mod := time.Time{}
	if st != nil {
		mod = st.ModTime()
	}
	_, err = writeStreamFile(to, in, mod, from, x)
	return err
}

// safeFileName gjør et enkelt filnavn trygt (samme regler som for navn i arkiver).
func safeFileName(name string) string {
	parts := safeParts(name)
	if len(parts) == 0 {
		return "file"
	}
	return parts[len(parts)-1]
}

// stripSameNameFolder: ligger alt inni én mappe med samme navn som destDir
// ("Bilder\Bilder\…"), flyttes innholdet ett nivå opp.
func stripSameNameFolder(destDir string) error {
	list, err := os.ReadDir(destDir)
	if err != nil || len(list) != 1 || !list[0].IsDir() || !strings.EqualFold(list[0].Name(), filepath.Base(destDir)) {
		return nil
	}
	inner := filepath.Join(destDir, list[0].Name())
	tmp := UniquePath(filepath.Join(destDir, ".yggdrasill-tmp"), true)
	if err := os.Rename(inner, tmp); err != nil {
		return nil // ikke så farlig, da blir det bare et nivå ekstra
	}
	children, err := os.ReadDir(tmp)
	if err != nil {
		return lerr("errRead", err, tmp)
	}
	for _, ch := range children {
		if err := os.Rename(filepath.Join(tmp, ch.Name()), filepath.Join(destDir, ch.Name())); err != nil {
			return lerr("errWrite", err, filepath.Join(destDir, ch.Name()))
		}
	}
	st, _ := os.Stat(tmp)
	os.Remove(tmp)
	if st != nil {
		os.Chtimes(destDir, st.ModTime(), st.ModTime())
	}
	return nil
}
