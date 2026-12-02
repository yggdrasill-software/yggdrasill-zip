package main

// Kjernen i Yggdrasill Zip: pakking og utpakking. Ingen Windows-avhengigheter her,
// slik at logikken kan testes på alle plattformer (se ziplib_test.go).

import (
	"archive/zip"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"unicode/utf8"

	"golang.org/x/text/encoding"
)

// ProgressFunc får vite hvor mange byte som er ferdige av totalen.
// Returnerer den false, avbrytes jobben.
type ProgressFunc func(done, total int64) bool

var ErrCanceled error = &locErr{key: "canceled"}

type entry struct {
	path string // full sti på disk
	name string // navn inne i zip-filen (med /)
	info fs.FileInfo
}

// samePath sammenligner stier uten å bry seg om store/små bokstaver (som Windows).
func samePath(a, b string) bool {
	return strings.EqualFold(filepath.Clean(a), filepath.Clean(b))
}

// UniquePath gir p tilbake hvis den ikke finnes, ellers "navn (2).ext", "navn (3).ext" osv.
func UniquePath(p string, isDir bool) string {
	if _, err := os.Lstat(p); errors.Is(err, fs.ErrNotExist) {
		return p
	}
	ext := ""
	if !isDir {
		ext = filepath.Ext(p)
	}
	stem := strings.TrimSuffix(p, ext)
	for i := 2; ; i++ {
		c := fmt.Sprintf("%s (%d)%s", stem, i, ext)
		if _, err := os.Lstat(c); errors.Is(err, fs.ErrNotExist) {
			return c
		}
	}
}

// DefaultZipName foreslår et navn på zip-filen ut fra det første elementet.
// "rapport.docx" -> "rapport.zip", mappen "Bilder" -> "Bilder.zip".
func DefaultZipName(first string) string { return DefaultArchiveName(first, "zip") }

// DefaultArchiveName er som DefaultZipName, men med valgt format ("zip" eller "7z").
func DefaultArchiveName(first, format string) string {
	base := filepath.Base(first)
	if st, err := os.Stat(first); err == nil && !st.IsDir() {
		if ext := filepath.Ext(base); ext != "" && ext != base {
			base = strings.TrimSuffix(base, ext)
		}
	}
	if format != "7z" {
		format = "zip"
	}
	return filepath.Join(filepath.Dir(first), base+"."+format)
}

func collect(items []string, skip ...string) ([]entry, int64, error) {
	var list []entry
	var total int64
	shouldSkip := func(p string) bool {
		for _, s := range skip {
			if samePath(p, s) {
				return true
			}
			// Deler av en oppdelt zip vi selv lager (navn.zip.001 osv.)
			if m := partRe.FindStringIndex(p); m != nil && samePath(p[:m[0]], s) {
				return true
			}
		}
		return false
	}
	for _, item := range items {
		item = filepath.Clean(item)
		st, err := os.Stat(item)
		if err != nil {
			return nil, 0, lerr("errNotFound", nil, item)
		}
		root := filepath.Base(item)
		if !st.IsDir() {
			list = append(list, entry{item, root, st})
			total += st.Size()
			continue
		}
		err = filepath.WalkDir(item, func(p string, d fs.DirEntry, err error) error {
			if err != nil {
				return lerr("errRead", err, p)
			}
			if shouldSkip(p) {
				return nil
			}
			rel, _ := filepath.Rel(item, p)
			name := root
			if rel != "." {
				name = root + "/" + filepath.ToSlash(rel)
			}
			info, err := d.Info()
			if err != nil {
				return lerr("errRead", err, p)
			}
			if info.Mode()&fs.ModeSymlink != 0 {
				// Følg snarveier til filer, men ikke til mapper (unngår evige løkker).
				t, err := os.Stat(p)
				if err != nil || t.IsDir() {
					return nil
				}
				info = t
			}
			if info.IsDir() {
				list = append(list, entry{p, name + "/", info})
				return nil
			}
			if !info.Mode().IsRegular() {
				return nil
			}
			list = append(list, entry{p, name, info})
			total += info.Size()
			return nil
		})
		if err != nil {
			return nil, 0, err
		}
	}
	return list, total, nil
}

type counter struct {
	done, total int64
	progress    ProgressFunc
}

func (c *counter) add(n int64) error {
	if c == nil {
		return nil
	}
	c.done += n
	if c.progress != nil && !c.progress(c.done, c.total) {
		return ErrCanceled
	}
	return nil
}

func copyCounted(dst io.Writer, src io.Reader, c *counter) error {
	buf := make([]byte, 256*1024)
	for {
		n, err := src.Read(buf)
		if n > 0 {
			if _, werr := dst.Write(buf[:n]); werr != nil {
				return werr
			}
			if cerr := c.add(int64(n)); cerr != nil {
				return cerr
			}
		}
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return err
		}
	}
}

// ZipItems pakker filer og mapper inn i dest. Mapper tas med med navnet sitt
// øverst, slik Windows Utforsker også gjør det.
func ZipItems(items []string, dest string, password string, progress ProgressFunc) (err error) {
	if len(items) == 0 {
		return lerr("errNoFiles", nil)
	}
	tmp := dest + ".yggdrasill-tmp"
	list, total, err := collect(items, dest, tmp)
	if err != nil {
		return err
	}
	f, err := os.Create(tmp)
	if err != nil {
		return lerr("errWrite", err, dest)
	}
	defer func() {
		if err != nil {
			f.Close()
			os.Remove(tmp)
		}
	}()
	zw := zip.NewWriter(f)
	c := &counter{total: total, progress: progress}
	if progress != nil {
		progress(0, total)
	}
	for _, e := range list {
		h, herr := zip.FileInfoHeader(e.info)
		if herr != nil {
			return herr
		}
		h.Name = e.name
		h.Modified = e.info.ModTime()
		if e.info.IsDir() {
			h.Method = zip.Store
			if _, err = zw.CreateHeader(h); err != nil {
				return err
			}
			continue
		}
		src, oerr := os.Open(e.path)
		if oerr != nil {
			return lerr("errRead", oerr, e.path)
		}
		if password != "" {
			err = writeAESEntry(zw, h, src, password, filepath.Dir(dest), c)
		} else {
			h.Method = zip.Deflate
			w, werr := zw.CreateHeader(h)
			if werr != nil {
				src.Close()
				return werr
			}
			err = copyCounted(w, src, c)
		}
		src.Close()
		if err != nil {
			if errors.Is(err, ErrCanceled) {
				return err
			}
			return lerr("errRead", err, e.path)
		}
	}
	if err = zw.Close(); err != nil {
		return err
	}
	if err = f.Close(); err != nil {
		return err
	}
	if err = os.Rename(tmp, dest); err != nil {
		return lerr("errWrite", err, dest)
	}
	return nil
}

// oemEncoding er Windows' «OEM»-tegnsett (GetOEMCP), som Windows' egen zip-funksjon
// og eldre zip-programmer brukte for filnavn. Settes i codepage_windows.go; nil = CP865.
var oemEncoding encoding.Encoding

// decodeName gjør om gamle zip-navn (lagd uten UTF-8-merke) til vanlig tekst.
// Vi bruker PC-ens eget OEM-tegnsett, slik at også kinesiske, japanske, koreanske,
// russiske og polske navn blir riktige (funn Z4). Nordisk CP865 er reserve.
func decodeName(f *zip.File) string {
	if f.Flags&0x800 != 0 || utf8.ValidString(f.Name) {
		return f.Name
	}
	if oemEncoding != nil {
		if s, err := oemEncoding.NewDecoder().String(f.Name); err == nil && utf8.ValidString(s) && !strings.ContainsRune(s, utf8.RuneError) {
			return s
		}
	}
	var sb strings.Builder
	for i := 0; i < len(f.Name); i++ {
		b := f.Name[i]
		if b < 0x80 {
			sb.WriteByte(b)
		} else {
			sb.WriteRune(cp865[b-0x80])
		}
	}
	return sb.String()
}

var reservedNames = map[string]bool{
	"CON": true, "PRN": true, "AUX": true, "NUL": true,
	"COM1": true, "COM2": true, "COM3": true, "COM4": true, "COM5": true, "COM6": true, "COM7": true, "COM8": true, "COM9": true,
	"LPT1": true, "LPT2": true, "LPT3": true, "LPT4": true, "LPT5": true, "LPT6": true, "LPT7": true, "LPT8": true, "LPT9": true,
	"COM¹": true, "COM²": true, "COM³": true, "LPT¹": true, "LPT²": true, "LPT³": true,
	"CONIN$": true, "CONOUT$": true, "CLOCK$": true,
}

// safeParts deler opp et navn fra zip-filen og fjerner alt som kunne ha
// skrevet utenfor målmappen (f.eks. "../" eller "C:\") eller som Windows ikke tåler.
func safeParts(name string) []string {
	name = strings.ReplaceAll(name, "\\", "/")
	var out []string
	for _, p := range strings.Split(name, "/") {
		if p == "" || p == "." || p == ".." {
			continue
		}
		p = strings.Map(func(r rune) rune {
			if r < 32 || r == 0x7F || isBidiControl(r) || strings.ContainsRune(`<>:"|?*`, r) {
				return '_'
			}
			return r
		}, p)
		p = strings.TrimRight(p, " .")
		if p == "" {
			p = "_"
		}
		stem := strings.TrimRight(strings.ToUpper(strings.SplitN(p, ".", 2)[0]), " ")
		if reservedNames[stem] {
			p = "_" + p
		}
		out = append(out, p)
	}
	return out
}

// openEntry åpner en fil i zip-filen, kryptert eller ikke. check() må kalles
// etter at alt er lest; den sjekker at innholdet er riktig.
func openEntry(f *zip.File, password string) (io.Reader, func() error, func(), error) {
	if isEncrypted(f) {
		d, err := openEncrypted(f, password)
		if err != nil {
			return nil, nil, nil, err
		}
		return d, d.check, func() {}, nil
	}
	rc, err := f.Open()
	if err != nil {
		return nil, nil, nil, err
	}
	return rc, func() error { return nil }, func() { rc.Close() }, nil
}

// cp865 er den nordiske DOS-tegntabellen (øvre halvdel, 0x80–0xFF).
var cp865 = [128]rune{
	'Ç', 'ü', 'é', 'â', 'ä', 'à', 'å', 'ç', 'ê', 'ë', 'è', 'ï', 'î', 'ì', 'Ä', 'Å',
	'É', 'æ', 'Æ', 'ô', 'ö', 'ò', 'û', 'ù', 'ÿ', 'Ö', 'Ü', 'ø', '£', 'Ø', '₧', 'ƒ',
	'á', 'í', 'ó', 'ú', 'ñ', 'Ñ', 'ª', 'º', '¿', '⌐', '¬', '½', '¼', '¡', '«', '¤',
	'░', '▒', '▓', '│', '┤', '╡', '╢', '╖', '╕', '╣', '║', '╗', '╝', '╜', '╛', '┐',
	'└', '┴', '┬', '├', '─', '┼', '╞', '╟', '╚', '╔', '╩', '╦', '╠', '═', '╬', '╧',
	'╨', '╤', '╥', '╙', '╘', '╒', '╓', '╫', '╪', '┘', '┌', '█', '▄', '▌', '▐', '▀',
	'α', 'ß', 'Γ', 'π', 'Σ', 'σ', 'µ', 'τ', 'Φ', 'Θ', 'Ω', 'δ', '∞', 'φ', 'ε', '∩',
	'≡', '±', '≥', '≤', '⌠', '⌡', '÷', '≈', '°', '∙', '·', '√', 'ⁿ', '²', '■', '\u00a0',
}

// ChangePassword lager zip-filen på nytt med nytt passord (eller uten passord
// hvis newPw er tom), og erstatter originalen først når alt har gått bra.
func ChangePassword(zipPath, oldPw, newPw string, progress ProgressFunc) (err error) {
	defer recoverArchive(zipPath, &err)
	r, err := zip.OpenReader(zipPath)
	if err != nil {
		return lerr("errNotZip", err, filepath.Base(zipPath))
	}
	defer r.Close()
	var total int64
	for _, f := range r.File {
		total += int64(f.UncompressedSize64)
	}
	if len(r.File) > maxEntries || total < 0 || looksLikeBomb(archiveSize(zipPath), total) {
		return errBomb(filepath.Base(zipPath))
	}
	tmp := zipPath + ".yggdrasill-tmp"
	out, err := os.Create(tmp)
	if err != nil {
		return lerr("errWrite", err, filepath.Dir(zipPath))
	}
	defer func() {
		if err != nil {
			out.Close()
			os.Remove(tmp)
		}
	}()
	zw := zip.NewWriter(out)
	zw.SetComment(r.Comment)
	c := &counter{total: total, progress: progress}
	for _, f := range r.File {
		h := &zip.FileHeader{
			Name:          decodeName(f),
			Comment:       f.Comment,
			Modified:      f.Modified,
			ExternalAttrs: f.ExternalAttrs,
		}
		h.CreatorVersion = f.CreatorVersion
		if f.FileInfo().IsDir() || strings.HasSuffix(h.Name, "/") {
			h.Method = zip.Store
			if _, err = zw.CreateHeader(h); err != nil {
				return err
			}
			continue
		}
		src, check, closeFn, oerr := openEntry(f, oldPw)
		if oerr != nil {
			if errors.Is(oerr, ErrWrongPassword) {
				return oerr
			}
			return lerr("errRead", oerr, f.Name)
		}
		if newPw != "" {
			err = writeAESEntry(zw, h, src, newPw, filepath.Dir(zipPath), c)
		} else {
			h.Method = zip.Deflate
			w, werr := zw.CreateHeader(h)
			if werr != nil {
				closeFn()
				return werr
			}
			err = copyCounted(w, src, c)
		}
		if err == nil {
			err = check()
		}
		closeFn()
		if err != nil {
			return err
		}
	}
	if err = zw.Close(); err != nil {
		return err
	}
	if err = out.Close(); err != nil {
		return err
	}
	r.Close()
	if err = os.Rename(tmp, zipPath); err != nil {
		return lerr("errWrite", err, zipPath)
	}
	return nil
}

// ZipItemsSplit er som ZipItems, men deler zip-filen opp i biter på høyst
// partSize byte (navn.zip.001, navn.zip.002 …) hvis den blir større enn det.
// Bitene kan settes sammen igjen av Yggdrasill Zip og 7-Zip.
// Returnerer filene som ble laget.
// Slutter dest på .7z, lages en 7z-fil i stedet for zip.
func ZipItemsSplit(items []string, dest, password string, partSize int64, progress ProgressFunc) ([]string, error) {
	pack := ZipItems
	if strings.EqualFold(filepath.Ext(dest), ".7z") {
		pack = SevenZipItems
	}
	if err := pack(items, dest, password, progress); err != nil {
		return nil, err
	}
	st, err := os.Stat(dest)
	if err != nil {
		return nil, lerr("errWrite", err, dest)
	}
	if partSize <= 0 || st.Size() <= partSize {
		return []string{dest}, nil
	}
	parts, err := SplitFile(dest, partSize)
	if err != nil {
		return nil, err
	}
	os.Remove(dest)
	return parts, nil
}

// SplitFile deler path opp i path.001, path.002 … på høyst size byte.
func SplitFile(path string, size int64) (parts []string, err error) {
	in, err := os.Open(path)
	if err != nil {
		return nil, lerr("errRead", err, path)
	}
	defer in.Close()
	defer func() {
		if err != nil {
			for _, p := range parts {
				os.Remove(p)
			}
			parts = nil
		}
	}()
	for i := 1; ; i++ {
		name := fmt.Sprintf("%s.%03d", path, i)
		out, cerr := os.Create(name)
		if cerr != nil {
			return parts, lerr("errWrite", cerr, name)
		}
		parts = append(parts, name)
		n, cerr := io.CopyN(out, in, size)
		werr := out.Close()
		if cerr != nil && cerr != io.EOF {
			return parts, lerr("errWrite", cerr, name)
		}
		if werr != nil {
			return parts, lerr("errWrite", werr, name)
		}
		if n == 0 { // akkurat delelig: siste del ble tom
			os.Remove(name)
			parts = parts[:len(parts)-1]
			break
		}
		if n < size {
			break
		}
		if i >= 999 {
			return parts, lerr("errWrite", nil, name)
		}
	}
	// Fjern eventuelle gamle deler med høyere nummer fra en tidligere oppdeling
	// med samme navn, så de ikke blir satt sammen med de nye.
	for i := len(parts) + 1; ; i++ {
		old := fmt.Sprintf("%s.%03d", path, i)
		if _, err := os.Stat(old); err != nil {
			break
		}
		os.Remove(old)
	}
	return parts, nil
}

// UniqueZipDest gir et zip-navn der verken navnet eller navn.001 finnes fra før.
func UniqueZipDest(p string) string {
	ext := filepath.Ext(p)
	stem := strings.TrimSuffix(p, ext)
	cand := p
	for i := 2; ; i++ {
		_, e1 := os.Lstat(cand)
		_, e2 := os.Lstat(cand + ".001")
		if errors.Is(e1, fs.ErrNotExist) && errors.Is(e2, fs.ErrNotExist) {
			return cand
		}
		cand = fmt.Sprintf("%s (%d)%s", stem, i, ext)
	}
}
