package main

// Felles lesing av arkiver: zip, 7z og rar, også oppdelte arkiver (.001, .002 …).

import (
	"archive/zip"
	"bytes"
	"errors"
	"fmt"
	"hash/crc32"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/bodgit/sevenzip"
	"github.com/nwaples/rardecode/v2"
)

type ArchiveEntry struct {
	Name      string // sti inne i arkivet, med /
	Size      int64
	Modified  time.Time
	IsDir     bool
	Encrypted bool
	idx       int
}

type Archive interface {
	Entries() []ArchiveEntry
	// Open gir innholdet. check() kalles når alt er lest, og sjekker at det stemmer.
	Open(e ArchiveEntry) (r io.Reader, check func() error, closeFn func(), err error)
	Close() error
}

// archiveExts er endelsene vi kan pakke ut, de lengste først.
var archiveExtList = []string{
	".tar.gz", ".tar.bz2", ".tar.xz", ".tar.zst", ".tgz", ".tbz2", ".tbz", ".txz", ".tzst", ".tar",
	".zip", ".7z", ".rar", ".gz", ".bz2", ".xz", ".zst",
}

// IsArchiveName sier om filnavnet ser ut som et arkiv vi kan åpne.
func IsArchiveName(p string) bool {
	l := strings.ToLower(p)
	for _, ext := range archiveExtList {
		if strings.HasSuffix(l, ext) {
			return true
		}
	}
	return partRe.MatchString(l)
}

var partRe = regexp.MustCompile(`\.(\d{3})$`)

// ArchiveBaseName: "Bilder.zip" -> "Bilder", "Bilder.zip.001" -> "Bilder", "x.part1.rar" -> "x",
// "kode.tar.gz" -> "kode".
func ArchiveBaseName(p string) string {
	b := filepath.Base(p)
	b = partRe.ReplaceAllString(b, "")
	for _, ext := range archiveExtList {
		if strings.HasSuffix(strings.ToLower(b), ext) {
			b = b[:len(b)-len(ext)]
			break
		}
	}
	if m := regexp.MustCompile(`(?i)\.part\d+$`).FindStringIndex(b); m != nil {
		b = b[:m[0]]
	}
	if b == "" {
		b = "archive"
	}
	return b
}

// ---------- Oppdelte filer (.001, .002 …) ----------

type multiPart struct {
	files []*os.File
	sizes []int64
	total int64
}

// openParts åpner alle delene i rekkefølge. p kan være hvilken som helst av delene.
func openParts(p string) (*multiPart, error) {
	m := partRe.FindStringIndex(p)
	if m == nil {
		return nil, errors.New("not a part")
	}
	base := p[:m[0]]
	mp := &multiPart{}
	for i := 1; ; i++ {
		f, err := os.Open(fmt.Sprintf("%s.%03d", base, i))
		if err != nil {
			if i == 1 {
				return nil, err
			}
			break
		}
		st, err := f.Stat()
		if err != nil {
			f.Close()
			mp.Close()
			return nil, err
		}
		mp.files = append(mp.files, f)
		mp.sizes = append(mp.sizes, st.Size())
		mp.total += st.Size()
	}
	return mp, nil
}

func (m *multiPart) ReadAt(p []byte, off int64) (int, error) {
	n := 0
	for i, f := range m.files {
		if off >= m.sizes[i] {
			off -= m.sizes[i]
			continue
		}
		for n < len(p) && off < m.sizes[i] {
			k, err := f.ReadAt(p[n:min(len(p), n+int(m.sizes[i]-off))], off)
			n += k
			off += int64(k)
			if err != nil && err != io.EOF {
				return n, err
			}
			if k == 0 {
				break
			}
		}
		if n == len(p) {
			return n, nil
		}
		off = 0
	}
	return n, io.EOF
}

func (m *multiPart) Close() error {
	for _, f := range m.files {
		f.Close()
	}
	return nil
}

// ---------- Åpning ----------

type readerAtCloser interface {
	io.ReaderAt
	io.Closer
}

func openRaw(p string) (readerAtCloser, int64, error) {
	if partRe.MatchString(strings.ToLower(p)) {
		mp, err := openParts(p)
		if err != nil {
			return nil, 0, err
		}
		return mp, mp.total, nil
	}
	f, err := os.Open(p)
	if err != nil {
		return nil, 0, err
	}
	st, err := f.Stat()
	if err != nil {
		f.Close()
		return nil, 0, err
	}
	return f, st.Size(), nil
}

// OpenArchive åpner et arkiv. Passordet trengs bare for krypterte filer
// (og for 7z/rar der også fillisten er kryptert).
func OpenArchive(p, password string) (a Archive, err error) {
	defer recoverArchive(p, &err)
	ra, size, err := openRaw(p)
	if err != nil {
		return nil, lerr("errNotFound", err, filepath.Base(p))
	}
	head := make([]byte, 8)
	ra.ReadAt(head, 0)
	if !bytes.HasPrefix(head, []byte("PK")) {
		if comp, isTar, ok := sniffStream(ra, size); ok {
			src := &streamSource{ra: ra, size: size, comp: comp}
			if !isTar {
				return openSingle(p, src, ra), nil
			}
			t, err := openTar(src, ra)
			if err != nil {
				ra.Close()
				return nil, lerr("errNotZip", err, filepath.Base(p))
			}
			return t, nil
		}
	}
	switch {
	case bytes.HasPrefix(head, []byte("7z\xBC\xAF\x27\x1C")):
		r, err := sevenzip.NewReaderWithPassword(ra, size, password)
		if err != nil {
			ra.Close()
			if isEncryptedErr(err) {
				return nil, ErrWrongPassword
			}
			return nil, lerr("errNotZip", err, filepath.Base(p))
		}
		return &sevenArchive{r: r, c: ra, password: password}, nil
	case bytes.HasPrefix(head, []byte("Rar!")):
		ra.Close()
		opts := []rardecode.Option{}
		if password != "" {
			opts = append(opts, rardecode.Password(password))
		}
		files, err := rardecode.List(p, opts...)
		if err != nil {
			if errors.Is(err, rardecode.ErrBadPassword) || strings.Contains(err.Error(), "password") {
				return nil, ErrWrongPassword
			}
			return nil, lerr("errNotZip", err, filepath.Base(p))
		}
		return &rarArchive{files: files}, nil
	default:
		r, err := zip.NewReader(ra, size)
		if err != nil {
			ra.Close()
			return nil, lerr("errNotZip", err, filepath.Base(p))
		}
		return &zipArchive{r: r, c: ra, password: password}, nil
	}
}

func isEncryptedErr(err error) bool {
	var re sevenzip.ReadError
	if errors.As(err, &re) && re.Encrypted {
		return true
	}
	var rp *sevenzip.ReadError
	if errors.As(err, &rp) && rp.Encrypted {
		return true
	}
	s := strings.ToLower(err.Error())
	return strings.Contains(s, "password") || strings.Contains(s, "encrypt")
}

// ---------- zip ----------

type zipArchive struct {
	r        *zip.Reader
	c        io.Closer
	password string
}

func (z *zipArchive) Entries() []ArchiveEntry {
	var out []ArchiveEntry
	for i, f := range z.r.File {
		name := strings.ReplaceAll(decodeName(f), "\\", "/")
		out = append(out, ArchiveEntry{
			Name: name, Size: int64(f.UncompressedSize64), Modified: f.Modified,
			IsDir: strings.HasSuffix(name, "/") || f.FileInfo().IsDir(), Encrypted: isEncrypted(f), idx: i,
		})
	}
	return out
}

func (z *zipArchive) Open(e ArchiveEntry) (io.Reader, func() error, func(), error) {
	return openEntry(z.r.File[e.idx], z.password)
}

func (z *zipArchive) Close() error { return z.c.Close() }

// ---------- 7z ----------

type sevenArchive struct {
	r        *sevenzip.Reader
	c        io.Closer
	password string
}

func (s *sevenArchive) Entries() []ArchiveEntry {
	var out []ArchiveEntry
	for i, f := range s.r.File {
		out = append(out, ArchiveEntry{
			Name: strings.ReplaceAll(f.Name, "\\", "/"), Size: int64(f.UncompressedSize),
			Modified: f.Modified, IsDir: f.FileInfo().IsDir(), idx: i,
		})
	}
	return out
}

func (s *sevenArchive) Open(e ArchiveEntry) (io.Reader, func() error, func(), error) {
	f := s.r.File[e.idx]
	rc, err := f.Open()
	if err != nil {
		if isEncryptedErr(err) {
			return nil, nil, nil, ErrWrongPassword
		}
		return nil, nil, nil, err
	}
	crc := crc32.NewIEEE()
	check := func() error {
		if f.CRC32 != 0 && crc.Sum32() != f.CRC32 {
			return lerr("errWrongPwOrCorrupt", nil, e.Name)
		}
		return nil
	}
	return &errMapReader{io.TeeReader(rc, crc), e.Name}, check, func() { rc.Close() }, nil
}

func (s *sevenArchive) Close() error { return s.c.Close() }

// errMapReader gjør om krypteringsfeil underveis til «feil passord».
type errMapReader struct {
	r    io.Reader
	name string
}

func (m *errMapReader) Read(p []byte) (int, error) {
	n, err := m.r.Read(p)
	if err != nil && err != io.EOF && (isEncryptedErr(err) || errors.Is(err, rardecode.ErrBadPassword)) {
		err = lerr("errWrongPwOrCorrupt", nil, m.name)
	}
	return n, err
}

// ---------- rar ----------

type rarArchive struct{ files []*rardecode.File }

func (r *rarArchive) Entries() []ArchiveEntry {
	var out []ArchiveEntry
	for i, f := range r.files {
		out = append(out, ArchiveEntry{
			Name: f.Name, Size: f.UnPackedSize, Modified: f.ModificationTime,
			IsDir: f.IsDir, Encrypted: f.Encrypted, idx: i,
		})
	}
	return out
}

func (r *rarArchive) Open(e ArchiveEntry) (io.Reader, func() error, func(), error) {
	rc, err := r.files[e.idx].Open()
	if err != nil {
		if errors.Is(err, rardecode.ErrBadPassword) {
			return nil, nil, nil, ErrWrongPassword
		}
		return nil, nil, nil, err
	}
	return &errMapReader{rc, e.Name}, func() error { return nil }, func() { rc.Close() }, nil
}

func (r *rarArchive) Close() error { return nil }

// ---------- Passord ----------

// ZipNeedsPassword sier om arkivet (zip, 7z eller rar) trenger passord.
func ZipNeedsPassword(p string) (needs bool, err error) {
	defer recoverArchive(p, &err)
	if isStreamArchive(p) {
		return false, nil // tar og gz o.l. har aldri passord
	}
	a, err := OpenArchive(p, "")
	if err == ErrWrongPassword {
		return true, nil // selve fillisten er kryptert
	}
	if err != nil {
		return false, err
	}
	defer a.Close()
	entries := a.Entries()
	for _, e := range entries {
		if e.Encrypted {
			return true, nil
		}
	}
	if _, ok := a.(*sevenArchive); ok {
		// 7z sier ikke fra på forhånd; prøv å lese den minste filen.
		if e, ok := smallestFile(entries, false); ok {
			if err := readEntry(a, e); err != nil {
				var le *locErr
				if err == ErrWrongPassword || (errors.As(err, &le) && le.key == "errWrongPwOrCorrupt") || isEncryptedErr(err) {
					return true, nil
				}
			}
		}
	}
	return false, nil
}

// CheckPassword prøver passordet på den minste krypterte filen og leser den helt.
func CheckPassword(p, pw string) (err error) {
	defer recoverArchive(p, &err)
	a, err := OpenArchive(p, pw)
	if err != nil {
		return err
	}
	defer a.Close()
	_, seven := a.(*sevenArchive)
	e, ok := smallestFile(a.Entries(), !seven)
	if !ok {
		return nil
	}
	if err := readEntry(a, e); err != nil {
		return ErrWrongPassword
	}
	return nil
}

func smallestFile(entries []ArchiveEntry, encryptedOnly bool) (ArchiveEntry, bool) {
	var best ArchiveEntry
	found := false
	for _, e := range entries {
		if e.IsDir || e.Size == 0 || (encryptedOnly && !e.Encrypted) {
			continue
		}
		if !found || e.Size < best.Size {
			best, found = e, true
		}
	}
	return best, found
}

func readEntry(a Archive, e ArchiveEntry) error {
	r, check, closeFn, err := a.Open(e)
	if err != nil {
		return err
	}
	defer closeFn()
	if _, err := io.Copy(io.Discard, r); err != nil {
		return err
	}
	return check()
}

// ---------- Utpakking ----------

// isStreamArchive sier om filen er tar eller en komprimert enkeltfil (gz, bz2, xz, zst).
func isStreamArchive(p string) bool {
	ok, _ := streamKind(p)
	return ok
}

// streamKind: er det tar/gz o.l., og er det i så fall en komprimert enkeltfil?
func streamKind(p string) (stream, single bool) {
	ra, size, err := openRaw(p)
	if err != nil {
		return false, false
	}
	defer ra.Close()
	head := make([]byte, 2)
	ra.ReadAt(head, 0)
	if bytes.Equal(head, []byte("PK")) {
		return false, false
	}
	_, isTar, ok := sniffStream(ra, size)
	return ok, ok && !isTar
}

// UnzipDefaultDir er mappen vi pakker ut til: ved siden av arkivet, med samme navn.
// For en komprimert enkeltfil ("rapport.pdf.gz") er det filen som lages ("rapport.pdf").
func UnzipDefaultDir(p string) string { return UnzipDirIn(p, filepath.Dir(p)) }

// Unzip pakker ut hele arkivet (zip, 7z eller rar) til destDir.
func Unzip(p, destDir, password string, progress ProgressFunc) error {
	return ExtractArchive(p, destDir, password, nil, progress)
}

// ExtractArchive pakker ut arkivet til destDir. only = navnene som skal med
// (mapper tar med alt under seg); nil betyr alt. Ligger alt inni én mappe med
// samme navn som destDir, hoppes den over, så man slipper "Bilder\Bilder\…".
func ExtractArchive(p, destDir, password string, only []string, progress ProgressFunc) (err error) {
	defer recoverArchive(p, &err)
	if only == nil && isStreamArchive(p) {
		// tar o.l. leses best i ett løp fra start til slutt.
		return extractStream(p, destDir, progress)
	}
	a, err := OpenArchive(p, password)
	if err != nil {
		return err
	}
	defer a.Close()

	wanted := func(name string) bool {
		if only == nil {
			return true
		}
		for _, o := range only {
			o = strings.TrimSuffix(o, "/")
			if name == o || strings.HasPrefix(name, o+"/") {
				return true
			}
		}
		return false
	}

	type item struct {
		e     ArchiveEntry
		parts []string
	}
	var items []item
	var total int64
	all := a.Entries()
	if len(all) > maxEntries {
		return errBomb(filepath.Base(p))
	}
	for _, e := range all {
		if !wanted(strings.TrimSuffix(e.Name, "/")) {
			continue
		}
		parts := safeParts(e.Name)
		if len(parts) == 0 {
			continue
		}
		if e.Encrypted && password == "" {
			return ErrWrongPassword
		}
		items = append(items, item{e, parts})
		if !e.IsDir && e.Size > 0 {
			total += e.Size
		}
	}
	// Sier arkivet selv at det blir enormt i forhold til størrelsen, stopper vi før start.
	// (Størrelsene i arkivet kan lyve, så vakta under utpakkingen teller også.)
	if total < 0 || looksLikeBomb(archiveSize(p), total) {
		return errBomb(filepath.Base(p))
	}

	strip := false
	if only == nil && len(items) > 0 {
		top := items[0].parts[0]
		if strings.EqualFold(top, filepath.Base(destDir)) {
			strip = true
			for _, it := range items {
				if !strings.EqualFold(it.parts[0], top) || (len(it.parts) == 1 && !it.e.IsDir) {
					strip = false
					break
				}
			}
		}
	}

	if err := os.MkdirAll(destDir, 0o755); err != nil {
		return lerr("errWrite", err, destDir)
	}
	absDest, _ := filepath.Abs(destDir)
	x := newExtractCtx(p, absDest)
	c := &counter{total: total, progress: progress}
	if progress != nil {
		progress(0, total)
	}
	type dirTime struct {
		path string
		t    time.Time
	}
	var dirs []dirTime
	// Sorter etter navn for 7z/rar sin del er rekkefølgen viktig for fart
	// (faste blokker), så vi beholder arkivets rekkefølge.
	for _, it := range items {
		parts := it.parts
		if strip {
			parts = parts[1:]
		}
		if len(parts) == 0 {
			continue
		}
		target := filepath.Join(append([]string{absDest}, parts...)...)
		if !inside(absDest, target) || !x.links.safe(target) {
			continue
		}
		if it.e.IsDir {
			if err := os.MkdirAll(target, 0o755); err != nil {
				return lerr("errWrite", err, target)
			}
			dirs = append(dirs, dirTime{target, it.e.Modified})
			continue
		}
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			return lerr("errWrite", err, filepath.Dir(target))
		}
		if err := extractEntry(a, it.e, target, c, x); err != nil {
			return err
		}
	}
	for _, d := range dirs {
		if !d.t.IsZero() {
			os.Chtimes(d.path, d.t, d.t)
		}
	}
	return nil
}

// extractEntry pakker ut én fil. Finnes target fra før, skrives det ikke over:
// fila får i stedet navnet «navn (2).ext» osv.
func extractEntry(a Archive, e ArchiveEntry, target string, c *counter, x *extractCtx) error {
	r, check, closeFn, err := a.Open(e)
	if errors.Is(err, ErrWrongPassword) {
		return err
	}
	if errors.Is(err, zip.ErrAlgorithm) {
		return lerr("errZipMethod", nil, e.Name) // Deflate64, BZip2, LZMA … (funn Z5)
	}
	var le *locErr
	if errors.As(err, &le) {
		return err
	}
	if err != nil {
		return lerr("errRead", err, e.Name)
	}
	defer closeFn()
	out, target, err := createNew(target)
	if err != nil {
		return lerr("errWrite", err, target)
	}
	err = copyCounted(guardWriter{out, x.guard}, r, c)
	if err == nil {
		err = check()
	}
	if cerr := out.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		os.Remove(target)
		if errors.Is(err, ErrCanceled) || errors.As(err, &le) {
			return err
		}
		return lerr("errRead", err, e.Name)
	}
	writeZoneID(target, x.zone)
	if !e.Modified.IsZero() {
		os.Chtimes(target, e.Modified, e.Modified)
	}
	return nil
}

// ListArchive gir innholdet sortert etter navn (til visningen).
func ListArchive(p, password string) (list []ArchiveEntry, err error) {
	defer recoverArchive(p, &err)
	a, err := OpenArchive(p, password)
	if err != nil {
		return nil, err
	}
	defer a.Close()
	e := a.Entries()
	if len(e) > maxEntries {
		return nil, errBomb(filepath.Base(p))
	}
	sort.SliceStable(e, func(i, j int) bool { return strings.ToLower(e[i].Name) < strings.ToLower(e[j].Name) })
	return e, nil
}
