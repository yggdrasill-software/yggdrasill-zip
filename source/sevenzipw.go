package main

// Pakking til 7z, skrevet fra bunnen etter den offentlige beskrivelsen av
// formatet (7zFormat.txt i LZMA SDK, som er «public domain»).
//
// - Filer som kan komprimeres, pakkes med LZMA2 (github.com/ulikunitz/xz, BSD).
//   Dataene deles i blokker som komprimeres på flere kjerner samtidig, og
//   settes sammen til én LZMA2-strøm (hver blokk starter med blank ordbok,
//   slik 7-Zip selv gjør det når den bruker flere kjerner).
// - Filer som ikke blir mindre (bilder, film, zip …), lagres som de er.
//   Det sparer mye tid og gir like liten fil.
// - Med passord brukes AES-256 akkurat som i 7-Zip, og da krypteres også
//   fillisten (filnavnene).

import (
	"bufio"
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"hash/crc32"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"runtime/debug"
	"strings"
	"time"
	"unicode/utf16"

	"github.com/klauspost/compress/flate"
	"github.com/ulikunitz/xz/lzma"
)

const (
	szBlockSize   = 8 << 20 // inndata per blokk som komprimeres for seg
	szDictSize    = 8 << 20
	szAESCycles   = 19 // 2^19 runder SHA-256, som 7-Zip
	szMaxWorkers  = 4  // nok fart uten å bruke altfor mye minne
	szSampleBytes = 128 << 10
	szMemLimit    = 300 << 20
)

var (
	szIDLZMA2 = []byte{0x21}
	szIDCopy  = []byte{0x00}
	szIDAES   = []byte{0x06, 0xF1, 0x07, 0x01}
)

// Filtyper som allerede er komprimert; de prøver vi ikke engang å pakke.
var storeExts = map[string]bool{
	".jpg": true, ".jpeg": true, ".png": true, ".gif": true, ".webp": true, ".heic": true, ".heif": true, ".avif": true,
	".mp3": true, ".m4a": true, ".aac": true, ".ogg": true, ".opus": true, ".flac": true, ".wma": true,
	".mp4": true, ".m4v": true, ".mov": true, ".mkv": true, ".avi": true, ".webm": true, ".wmv": true,
	".zip": true, ".7z": true, ".rar": true, ".gz": true, ".tgz": true, ".bz2": true, ".xz": true, ".zst": true,
	".docx": true, ".xlsx": true, ".pptx": true, ".odt": true, ".ods": true, ".odp": true, ".epub": true,
	".jar": true, ".apk": true, ".cab": true,
}

type szFile struct {
	e    entry
	size int64
	crc  uint32
}

type szFolder struct {
	store    bool // lagret som det er (Copy), ellers LZMA2
	files    []*szFile
	unpack   int64 // sum av filene
	coded    int64 // størrelse etter LZMA2 (før AES)
	packSize int64 // det som faktisk ligger i filen
	aes      *szAES
}

type szAES struct {
	key []byte
	iv  [16]byte
}

func newSzAES(password string) (*szAES, error) {
	a := &szAES{key: szKey(password)}
	if _, err := rand.Read(a.iv[:]); err != nil {
		return nil, err
	}
	return a, nil
}

// szKey lager AES-nøkkelen slik 7-Zip gjør: SHA-256 over passordet (UTF-16LE)
// og en teller, 2^19 ganger.
func szKey(password string) []byte {
	pw := utf16.Encode([]rune(password))
	b := make([]byte, 0, len(pw)*2+8)
	for _, c := range pw {
		b = binary.LittleEndian.AppendUint16(b, c)
	}
	n := len(b)
	b = append(b, make([]byte, 8)...)
	h := sha256.New()
	for i := uint64(0); i < 1<<szAESCycles; i++ {
		binary.LittleEndian.PutUint64(b[n:], i)
		h.Write(b)
	}
	return h.Sum(nil)
}

func (a *szAES) props() []byte {
	// Ingen salt, 16 byte IV.
	return append([]byte{szAESCycles | 0x40, 0x0F}, a.iv[:]...)
}

// szAESWriter krypterer med AES-256-CBC. Til slutt fylles opp med nuller til hel blokk.
type szAESWriter struct {
	w    io.Writer
	mode cipher.BlockMode
	buf  []byte
}

func newSzAESWriter(w io.Writer, a *szAES) *szAESWriter {
	b, _ := aes.NewCipher(a.key)
	return &szAESWriter{w: w, mode: cipher.NewCBCEncrypter(b, a.iv[:])}
}

func (w *szAESWriter) Write(p []byte) (int, error) {
	w.buf = append(w.buf, p...)
	n := len(w.buf) / 16 * 16
	if n >= 64*1024 {
		w.mode.CryptBlocks(w.buf[:n], w.buf[:n])
		if _, err := w.w.Write(w.buf[:n]); err != nil {
			return 0, err
		}
		w.buf = append(w.buf[:0], w.buf[n:]...)
	}
	return len(p), nil
}

func (w *szAESWriter) Close() error {
	if r := len(w.buf) % 16; r != 0 {
		w.buf = append(w.buf, make([]byte, 16-r)...)
	}
	if len(w.buf) > 0 {
		w.mode.CryptBlocks(w.buf, w.buf)
		if _, err := w.w.Write(w.buf); err != nil {
			return err
		}
	}
	w.buf = nil
	return nil
}

type countWriter struct {
	w io.Writer
	n int64
}

func (c *countWriter) Write(p []byte) (int, error) {
	n, err := c.w.Write(p)
	c.n += int64(n)
	return n, err
}

// looksCompressible prøver en rask komprimering på starten av filen.
func looksCompressible(e entry) bool {
	if e.info.Size() < 4096 {
		return true
	}
	if storeExts[strings.ToLower(filepath.Ext(e.path))] {
		return false
	}
	f, err := os.Open(e.path)
	if err != nil {
		return true // feilen kommer når filen skal pakkes
	}
	defer f.Close()
	sample, _ := io.ReadAll(io.LimitReader(f, szSampleBytes))
	cw := &countWriter{w: io.Discard}
	fw, _ := flate.NewWriter(cw, 1)
	fw.Write(sample)
	fw.Close()
	return float64(cw.n) < 0.97*float64(len(sample))
}

// SevenZipItems pakker filer og mapper inn i dest som 7z.
func SevenZipItems(items []string, dest, password string, progress ProgressFunc) (err error) {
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
	c := &counter{total: total, progress: progress}
	if progress != nil {
		progress(0, total)
	}

	// Del filene i de som skal komprimeres og de som lagres som de er.
	packFolder, storeFolder := &szFolder{}, &szFolder{store: true}
	var empty []entry // mapper og tomme filer
	for _, e := range list {
		if e.info.IsDir() || e.info.Size() == 0 {
			empty = append(empty, e)
			continue
		}
		if looksCompressible(e) {
			packFolder.files = append(packFolder.files, &szFile{e: e})
		} else {
			storeFolder.files = append(storeFolder.files, &szFile{e: e})
		}
	}
	var folders []*szFolder
	for _, fo := range []*szFolder{packFolder, storeFolder} {
		if len(fo.files) > 0 {
			folders = append(folders, fo)
		}
	}

	bw := bufio.NewWriterSize(f, 1<<20)
	out := &countWriter{w: bw}
	if _, err = out.Write(make([]byte, 32)); err != nil {
		return lerr("errWrite", err, dest)
	}
	for _, fo := range folders {
		start := out.n
		var w io.Writer = out
		var aw *szAESWriter
		if password != "" {
			if fo.aes, err = newSzAES(password); err != nil {
				return err
			}
			aw = newSzAESWriter(out, fo.aes)
			w = aw
		}
		cw := &countWriter{w: w}
		if fo.store {
			err = szWriteStored(fo, cw, c)
		} else {
			err = szWriteLZMA2(fo, cw, c)
		}
		if err != nil {
			return err
		}
		fo.coded = cw.n
		if aw != nil {
			if err = aw.Close(); err != nil {
				return lerr("errWrite", err, dest)
			}
		}
		fo.packSize = out.n - start
		for _, sf := range fo.files {
			fo.unpack += sf.size
		}
	}

	header := szBuildHeader(folders, empty)
	headerPos := out.n - 32
	if password != "" {
		// Krypter fillisten også, så filnavnene ikke kan leses uten passord.
		a, aerr := newSzAES(password)
		if aerr != nil {
			return aerr
		}
		aw := newSzAESWriter(out, a)
		aw.Write(header)
		if err = aw.Close(); err != nil {
			return lerr("errWrite", err, dest)
		}
		packed := out.n - 32 - headerPos
		var eh bytes.Buffer
		eh.WriteByte(0x17) // kEncodedHeader
		szPackInfo(&eh, uint64(headerPos), []int64{packed})
		eh.WriteByte(0x07) // kUnPackInfo
		eh.WriteByte(0x0B) // kFolder
		szNumber(&eh, 1)   // én mappe
		eh.WriteByte(0)    // ikke eksternt
		szNumber(&eh, 1)   // én koder
		szCoder(&eh, szIDAES, a.props())
		eh.WriteByte(0x0C) // kCodersUnPackSize
		szNumber(&eh, uint64(len(header)))
		eh.WriteByte(0x0A) // kCRC
		eh.WriteByte(1)
		binary.Write(&eh, binary.LittleEndian, crc32.ChecksumIEEE(header))
		eh.WriteByte(0x00) // slutt på UnPackInfo
		eh.WriteByte(0x00) // slutt på StreamsInfo
		header = eh.Bytes()
		headerPos = out.n - 32
	}
	if _, err = out.Write(header); err != nil {
		return lerr("errWrite", err, dest)
	}
	if err = bw.Flush(); err != nil {
		return lerr("errWrite", err, dest)
	}

	// Signaturhodet først i filen.
	sig := make([]byte, 32)
	copy(sig, "7z\xBC\xAF\x27\x1C")
	sig[6], sig[7] = 0, 4
	binary.LittleEndian.PutUint64(sig[12:], uint64(headerPos))
	binary.LittleEndian.PutUint64(sig[20:], uint64(len(header)))
	binary.LittleEndian.PutUint32(sig[28:], crc32.ChecksumIEEE(header))
	binary.LittleEndian.PutUint32(sig[8:], crc32.ChecksumIEEE(sig[12:32]))
	if _, err = f.WriteAt(sig, 0); err != nil {
		return lerr("errWrite", err, dest)
	}
	if err = f.Close(); err != nil {
		return lerr("errWrite", err, dest)
	}
	if err = os.Rename(tmp, dest); err != nil {
		return lerr("errWrite", err, dest)
	}
	return nil
}

// readFileInto leser hele filen gjennom fn, og husker størrelse og CRC.
func szReadFile(sf *szFile, fn func([]byte) error) error {
	in, err := os.Open(sf.e.path)
	if err != nil {
		return lerr("errRead", err, sf.e.path)
	}
	defer in.Close()
	h := crc32.NewIEEE()
	buf := make([]byte, 256*1024)
	var n int64
	for {
		k, rerr := in.Read(buf)
		if k > 0 {
			h.Write(buf[:k])
			n += int64(k)
			if err := fn(buf[:k]); err != nil {
				return err
			}
		}
		if rerr == io.EOF {
			break
		}
		if rerr != nil {
			return lerr("errRead", rerr, sf.e.path)
		}
	}
	sf.size, sf.crc = n, h.Sum32()
	return nil
}

func szWriteStored(fo *szFolder, w io.Writer, c *counter) error {
	for _, sf := range fo.files {
		err := szReadFile(sf, func(b []byte) error {
			if _, err := w.Write(b); err != nil {
				return lerr("errWrite", err, "")
			}
			return c.add(int64(len(b)))
		})
		if err != nil {
			return err
		}
	}
	return nil
}

type szJob struct {
	data []byte
	res  chan szResult
}

type szResult struct {
	out []byte
	n   int
	err error
}

// szWriteLZMA2 komprimerer alle filene i mappen som én LZMA2-strøm, i blokker
// på flere kjerner samtidig.
func szWriteLZMA2(fo *szFolder, w io.Writer, c *counter) error {
	// Hver koder bruker mye minne; be Go rydde oftere så vi holder oss nede.
	old := debug.SetMemoryLimit(szMemLimit)
	defer debug.SetMemoryLimit(old)
	workers := min(runtime.NumCPU(), szMaxWorkers)
	done := make(chan struct{})
	defer close(done)
	order := make(chan chan szResult, workers)
	jobs := make(chan szJob)
	var prodErr error

	go func() {
		defer close(order)
		defer close(jobs)
		buf := make([]byte, 0, szBlockSize)
		send := func() bool {
			res := make(chan szResult, 1)
			select {
			case order <- res:
			case <-done:
				return false
			}
			select {
			case jobs <- szJob{buf, res}:
			case <-done:
				return false
			}
			buf = make([]byte, 0, szBlockSize)
			return true
		}
		stopped := errors.New("stopp")
		for _, sf := range fo.files {
			err := szReadFile(sf, func(b []byte) error {
				for len(b) > 0 {
					k := min(len(b), cap(buf)-len(buf))
					buf = append(buf, b[:k]...)
					b = b[k:]
					if len(buf) == cap(buf) && !send() {
						return stopped
					}
				}
				return nil
			})
			if err != nil {
				if err != stopped {
					prodErr = err
				}
				return
			}
		}
		if len(buf) > 0 {
			send()
		}
	}()

	cfg := lzma.Writer2Config{DictCap: szDictSize}
	for i := 0; i < workers; i++ {
		go func() {
			for j := range jobs {
				var b bytes.Buffer
				b.Grow(len(j.data)/2 + 1024)
				lw, err := cfg.NewWriter2(&b)
				if err == nil {
					_, err = lw.Write(j.data)
				}
				if err == nil {
					err = lw.Close()
				}
				out := b.Bytes()
				if err == nil && (len(out) == 0 || out[len(out)-1] != 0) {
					err = errors.New("lzma2: mangler sluttmerke")
				}
				if err == nil {
					out = out[:len(out)-1] // sluttmerket skal bare stå helt til slutt
				}
				j.res <- szResult{out, len(j.data), err}
			}
		}()
	}

	for res := range order {
		r := <-res
		if r.err != nil {
			return r.err
		}
		if _, err := w.Write(r.out); err != nil {
			return lerr("errWrite", err, "")
		}
		if err := c.add(int64(r.n)); err != nil {
			return err
		}
	}
	if prodErr != nil {
		return prodErr
	}
	if _, err := w.Write([]byte{0}); err != nil { // slutt på LZMA2-strømmen
		return lerr("errWrite", err, "")
	}
	return nil
}

// ---------- Selve hodet (fillisten) ----------

// szNumber skriver et tall på 7z sin måte (1–9 byte).
func szNumber(b *bytes.Buffer, v uint64) {
	first := byte(0)
	mask := byte(0x80)
	i := 0
	for ; i < 8; i++ {
		if v < uint64(1)<<(7*(i+1)) {
			first |= byte(v >> (8 * i))
			break
		}
		first |= mask
		mask >>= 1
	}
	b.WriteByte(first)
	for ; i > 0; i-- {
		b.WriteByte(byte(v))
		v >>= 8
	}
}

func szCoder(b *bytes.Buffer, id, props []byte) {
	flags := byte(len(id))
	if len(props) > 0 {
		flags |= 0x20
	}
	b.WriteByte(flags)
	b.Write(id)
	if len(props) > 0 {
		szNumber(b, uint64(len(props)))
		b.Write(props)
	}
}

func szPackInfo(b *bytes.Buffer, pos uint64, sizes []int64) {
	b.WriteByte(0x06) // kPackInfo
	szNumber(b, pos)
	szNumber(b, uint64(len(sizes)))
	b.WriteByte(0x09) // kSize
	for _, s := range sizes {
		szNumber(b, uint64(s))
	}
	b.WriteByte(0x00)
}

// lzma2DictProp: minste p der ordboken (2|p&1) << (p/2+11) er stor nok.
func lzma2DictProp(size uint32) byte {
	for p := byte(0); p < 40; p++ {
		if uint64(2|uint64(p&1))<<(p/2+11) >= uint64(size) {
			return p
		}
	}
	return 40
}

func szFolderBytes(b *bytes.Buffer, fo *szFolder) {
	main, mainProps := szIDLZMA2, []byte{lzma2DictProp(szDictSize)}
	if fo.store {
		main, mainProps = szIDCopy, nil
	}
	if fo.aes == nil {
		szNumber(b, 1)
		szCoder(b, main, mainProps)
		return
	}
	if fo.store {
		// Bare AES.
		szNumber(b, 1)
		szCoder(b, szIDAES, fo.aes.props())
		return
	}
	// Samme oppsett som 7-Zip: AES (koder 0) leser det som ligger i filen,
	// og LZMA2 (koder 1) leser fra AES.
	szNumber(b, 2)
	szCoder(b, szIDAES, fo.aes.props())
	szCoder(b, main, mainProps)
	szNumber(b, 1) // InIndex: inngangen til LZMA2
	szNumber(b, 0) // OutIndex: utgangen fra AES
}

func szUnpackSizes(fo *szFolder) []int64 {
	if fo.aes != nil && !fo.store {
		return []int64{fo.coded, fo.unpack}
	}
	return []int64{fo.unpack}
}

func filetime(t time.Time) uint64 {
	return uint64(t.UnixNano()/100) + 116444736000000000
}

func bitVector(bits []bool) []byte {
	out := make([]byte, (len(bits)+7)/8)
	for i, on := range bits {
		if on {
			out[i/8] |= 0x80 >> (i % 8)
		}
	}
	return out
}

func szBuildHeader(folders []*szFolder, empty []entry) []byte {
	var b bytes.Buffer
	b.WriteByte(0x01) // kHeader
	if len(folders) > 0 {
		b.WriteByte(0x04) // kMainStreamsInfo
		var sizes []int64
		for _, fo := range folders {
			sizes = append(sizes, fo.packSize)
		}
		szPackInfo(&b, 0, sizes)

		b.WriteByte(0x07) // kUnPackInfo
		b.WriteByte(0x0B) // kFolder
		szNumber(&b, uint64(len(folders)))
		b.WriteByte(0) // External
		for _, fo := range folders {
			szFolderBytes(&b, fo)
		}
		b.WriteByte(0x0C) // kCodersUnPackSize
		for _, fo := range folders {
			for _, s := range szUnpackSizes(fo) {
				szNumber(&b, uint64(s))
			}
		}
		b.WriteByte(0x00)

		b.WriteByte(0x08) // kSubStreamsInfo
		b.WriteByte(0x0D) // kNumUnPackStream
		for _, fo := range folders {
			szNumber(&b, uint64(len(fo.files)))
		}
		b.WriteByte(0x09) // kSize
		for _, fo := range folders {
			for _, sf := range fo.files[:len(fo.files)-1] {
				szNumber(&b, uint64(sf.size))
			}
		}
		b.WriteByte(0x0A) // kCRC
		b.WriteByte(1)    // alle er med
		for _, fo := range folders {
			for _, sf := range fo.files {
				binary.Write(&b, binary.LittleEndian, sf.crc)
			}
		}
		b.WriteByte(0x00) // slutt på SubStreamsInfo
		b.WriteByte(0x00) // slutt på StreamsInfo
	}

	// Fillisten: først filene med innhold (i samme rekkefølge som dataene),
	// så mapper og tomme filer.
	type fileInfo struct {
		name       string
		mod        time.Time
		dir, empty bool
	}
	var files []fileInfo
	for _, fo := range folders {
		for _, sf := range fo.files {
			files = append(files, fileInfo{name: sf.e.name, mod: sf.e.info.ModTime()})
		}
	}
	for _, e := range empty {
		files = append(files, fileInfo{name: strings.TrimSuffix(e.name, "/"), mod: e.info.ModTime(), dir: e.info.IsDir(), empty: true})
	}

	b.WriteByte(0x05) // kFilesInfo
	szNumber(&b, uint64(len(files)))
	if len(empty) > 0 {
		var emptyStream, emptyFile []bool
		for _, fi := range files {
			emptyStream = append(emptyStream, fi.empty)
			if fi.empty {
				emptyFile = append(emptyFile, !fi.dir)
			}
		}
		v := bitVector(emptyStream)
		b.WriteByte(0x0E) // kEmptyStream
		szNumber(&b, uint64(len(v)))
		b.Write(v)
		anyFile := false
		for _, x := range emptyFile {
			anyFile = anyFile || x
		}
		if anyFile {
			v = bitVector(emptyFile)
			b.WriteByte(0x0F) // kEmptyFile
			szNumber(&b, uint64(len(v)))
			b.Write(v)
		}
	}

	var names bytes.Buffer
	names.WriteByte(0) // External
	for _, fi := range files {
		for _, c := range utf16.Encode([]rune(fi.name)) {
			binary.Write(&names, binary.LittleEndian, c)
		}
		names.Write([]byte{0, 0})
	}
	b.WriteByte(0x11) // kName
	szNumber(&b, uint64(names.Len()))
	b.Write(names.Bytes())

	b.WriteByte(0x14) // kMTime
	szNumber(&b, uint64(2+8*len(files)))
	b.Write([]byte{1, 0}) // alle er med, ikke eksternt
	for _, fi := range files {
		binary.Write(&b, binary.LittleEndian, filetime(fi.mod))
	}

	b.WriteByte(0x15) // kWinAttributes
	szNumber(&b, uint64(2+4*len(files)))
	b.Write([]byte{1, 0})
	for _, fi := range files {
		attr := uint32(0x20) // ARCHIVE
		if fi.dir {
			attr = 0x10 // DIRECTORY
		}
		binary.Write(&b, binary.LittleEndian, attr)
	}
	b.WriteByte(0x00) // slutt på FilesInfo
	b.WriteByte(0x00) // slutt på Header
	return b.Bytes()
}
