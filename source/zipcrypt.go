package main

// Passordbeskyttede zip-filer.
//
// Skriving: WinZip AES-256 (samme som 7-Zip og WinRAR bruker med "AES-256").
// Lesing:   WinZip AES (128/192/256) og den gamle "ZipCrypto"-metoden.

import (
	"archive/zip"
	"bytes"
	"compress/flate"
	"crypto/aes"
	"crypto/cipher"
	"crypto/hmac"
	"crypto/pbkdf2"
	"crypto/rand"
	"crypto/sha1"
	"crypto/subtle"
	"encoding/binary"
	"fmt"
	"hash"
	"hash/crc32"
	"io"
	"os"
	"time"

	"golang.org/x/text/encoding"
	"golang.org/x/text/encoding/charmap"
)

var ErrWrongPassword error = &locErr{key: "wrongPassword"}

const (
	aesExtraID   = 0x9901
	methodAES    = 99
	aesSaltLen   = 16 // AES-256
	aesKeyLen    = 32
	aesAuthLen   = 10
	pbkdf2Rounds = 1000
)

func isEncrypted(f *zip.File) bool { return f.Flags&0x1 != 0 }

// passwordVariants: nyere programmer bruker UTF-8 for passord, eldre Windows-
// programmer brukte DOS-tegnsettet. Vi prøver begge, så æ/ø/å i passord virker.
func passwordVariants(pw string) []string {
	out := []string{pw}
	if a, ok := ansiPassword(pw); ok && a != pw {
		out = append(out, a) // Windows-tegnsettet, slik 7-Zip og eldre programmer gjør det
	}
	var b []byte
	changed := false
	for _, r := range pw {
		if r < 0x80 {
			b = append(b, byte(r))
			continue
		}
		found := false
		for i, c := range cp865 {
			if c == r {
				b = append(b, byte(0x80+i))
				found, changed = true, true
				break
			}
		}
		if !found {
			return out
		}
	}
	if changed {
		out = append(out, string(b))
	}
	return out
}

// ansiEncoding er Windows' «ANSI»-tegnsett (Windows-1252 i Norge). Settes fra
// Windows ved oppstart (codepage_windows.go).
var ansiEncoding encoding.Encoding = charmap.Windows1252

// ansiPassword gjør passordet om til ANSI-tegnsettet. ok=false hvis det har tegn
// som ikke finnes der.
func ansiPassword(pw string) (string, bool) {
	s, err := ansiEncoding.NewEncoder().String(pw)
	if err != nil {
		return "", false
	}
	if back, err := ansiEncoding.NewDecoder().String(s); err != nil || back != pw {
		return "", false
	}
	return s, true
}

// zipWritePassword er passordet slik det brukes når vi lager en kryptert zip.
// 7-Zip og de fleste andre Windows-programmer bruker ANSI-tegnsettet for zip-
// passord, så æ, ø og å må skrives slik for at de skal kunne åpne filen.
// Tegn som ikke finnes i ANSI (f.eks. emoji), skrives som UTF-8.
func zipWritePassword(pw string) string {
	if a, ok := ansiPassword(pw); ok {
		return a
	}
	return pw
}

// ---------- WinZip AES ----------

type aesInfo struct {
	version  uint16 // 1 = AE-1 (med CRC), 2 = AE-2 (uten CRC)
	strength byte   // 1=128, 2=192, 3=256 bit
	method   uint16 // egentlig komprimering (0 eller 8)
}

func parseAESExtra(extra []byte) (aesInfo, bool) {
	for len(extra) >= 4 {
		id := binary.LittleEndian.Uint16(extra)
		n := int(binary.LittleEndian.Uint16(extra[2:]))
		if 4+n > len(extra) {
			break
		}
		d := extra[4 : 4+n]
		if id == aesExtraID && n >= 7 && d[2] == 'A' && d[3] == 'E' {
			return aesInfo{binary.LittleEndian.Uint16(d), d[4], binary.LittleEndian.Uint16(d[5:])}, true
		}
		extra = extra[4+n:]
	}
	return aesInfo{}, false
}

func aesKeys(pw string, salt []byte, keyLen int) (enc, auth, verify []byte) {
	k, _ := pbkdf2.Key(sha1.New, pw, salt, pbkdf2Rounds, 2*keyLen+2)
	return k[:keyLen], k[keyLen : 2*keyLen], k[2*keyLen:]
}

// winzipCTR er AES i CTR-modus med WinZips teller (little-endian, starter på 1).
type winzipCTR struct {
	block   cipher.Block
	counter uint64
	ks      [16]byte
	pos     int
}

func newWinzipCTR(key []byte) *winzipCTR {
	b, _ := aes.NewCipher(key)
	return &winzipCTR{block: b, pos: 16}
}

func (c *winzipCTR) xor(p []byte) {
	for i := range p {
		if c.pos == 16 {
			c.counter++
			var ctr [16]byte
			binary.LittleEndian.PutUint64(ctr[:], c.counter)
			c.block.Encrypt(c.ks[:], ctr[:])
			c.pos = 0
		}
		p[i] ^= c.ks[c.pos]
		c.pos++
	}
}

type aesWriter struct {
	w   io.Writer
	ctr *winzipCTR
	mac hash.Hash
	buf []byte
}

func (a *aesWriter) Write(p []byte) (int, error) {
	a.buf = append(a.buf[:0], p...)
	a.ctr.xor(a.buf)
	a.mac.Write(a.buf)
	if _, err := a.w.Write(a.buf); err != nil {
		return 0, err
	}
	return len(p), nil
}

type aesReader struct {
	r   io.Reader
	ctr *winzipCTR
	mac hash.Hash
}

func (a *aesReader) Read(p []byte) (int, error) {
	n, err := a.r.Read(p)
	if n > 0 {
		a.mac.Write(p[:n])
		a.ctr.xor(p[:n])
	}
	return n, err
}

// ---------- ZipCrypto (gammel metode, bare lesing) ----------

type zipCrypto struct{ k0, k1, k2 uint32 }

func crcUpdate(crc uint32, b byte) uint32 {
	return crc32.IEEETable[byte(crc)^b] ^ (crc >> 8)
}

func newZipCrypto(pw string) *zipCrypto {
	z := &zipCrypto{305419896, 591751049, 878082192}
	for i := 0; i < len(pw); i++ {
		z.update(pw[i])
	}
	return z
}

func (z *zipCrypto) update(b byte) {
	z.k0 = crcUpdate(z.k0, b)
	z.k1 = (z.k1+(z.k0&0xff))*134775813 + 1
	z.k2 = crcUpdate(z.k2, byte(z.k1>>24))
}

func (z *zipCrypto) decrypt(p []byte) {
	for i := range p {
		t := z.k2 | 2
		p[i] ^= byte((t * (t ^ 1)) >> 8)
		z.update(p[i])
	}
}

type zipCryptoReader struct {
	r io.Reader
	z *zipCrypto
}

func (c *zipCryptoReader) Read(p []byte) (int, error) {
	n, err := c.r.Read(p)
	c.z.decrypt(p[:n])
	return n, err
}

// ---------- Åpne en kryptert fil ----------

type decryptedFile struct {
	io.Reader
	check func() error // kalles etter at alt er lest: sjekker HMAC/CRC
}

// openEncrypted gir tilbake en leser med ukomprimert innhold. Returnerer
// ErrWrongPassword hvis passordet åpenbart er feil.
func openEncrypted(f *zip.File, pw string) (*decryptedFile, error) {
	raw, err := f.OpenRaw()
	if err != nil {
		return nil, err
	}
	var r io.Reader
	var method uint16
	var check func() error
	wantCRC := true

	if f.Method == methodAES {
		info, ok := parseAESExtra(f.Extra)
		if !ok || info.strength < 1 || info.strength > 3 {
			return nil, lerr("errUnsupported", nil, f.Name)
		}
		keyLen := 8 + 8*int(info.strength)
		saltLen := keyLen / 2
		head := make([]byte, saltLen+2)
		if _, err := io.ReadFull(raw, head); err != nil {
			return nil, err
		}
		dataLen := int64(f.CompressedSize64) - int64(saltLen+2+aesAuthLen)
		if dataLen < 0 {
			return nil, lerr("errCorrupt", nil, f.Name)
		}
		var enc, auth []byte
		ok = false
		for _, v := range passwordVariants(pw) {
			e, a, ver := aesKeys(v, head[:saltLen], keyLen)
			if subtle.ConstantTimeCompare(ver, head[saltLen:]) == 1 {
				enc, auth, ok = e, a, true
				break
			}
		}
		if !ok {
			return nil, ErrWrongPassword
		}
		ar := &aesReader{r: io.LimitReader(raw, dataLen), ctr: newWinzipCTR(enc), mac: hmac.New(sha1.New, auth)}
		r = ar
		method = info.method
		wantCRC = info.version != 2
		check = func() error {
			code := make([]byte, aesAuthLen)
			if _, err := io.ReadFull(raw, code); err != nil {
				return lerr("errCorrupt", nil, f.Name)
			}
			if !hmac.Equal(code, ar.mac.Sum(nil)[:aesAuthLen]) {
				return lerr("errWrongPwOrCorrupt", nil, f.Name)
			}
			return nil
		}
	} else {
		head := make([]byte, 12)
		if _, err := io.ReadFull(raw, head); err != nil {
			return nil, err
		}
		want := byte(f.CRC32 >> 24)
		if f.Flags&0x8 != 0 {
			want = byte(f.ModifiedTime >> 8)
		}
		var z *zipCrypto
		for _, v := range passwordVariants(pw) {
			c := newZipCrypto(v)
			h := append([]byte(nil), head...)
			c.decrypt(h)
			if h[11] == want {
				z = c
				break
			}
		}
		if z == nil {
			return nil, ErrWrongPassword
		}
		r = &zipCryptoReader{raw, z}
		method = f.Method
	}

	switch method {
	case zip.Store:
	case zip.Deflate:
		r = flate.NewReader(r)
	default:
		return nil, lerr("errUnsupported", fmt.Errorf("method %d", method), f.Name)
	}
	crc := crc32.NewIEEE()
	out := &decryptedFile{Reader: io.TeeReader(r, crc)}
	out.check = func() error {
		if check != nil {
			if err := check(); err != nil {
				return err
			}
		}
		if wantCRC && crc.Sum32() != f.CRC32 {
			return lerr("errWrongPwOrCorrupt", nil, f.Name)
		}
		return nil
	}
	return out, nil
}

// ---------- Skrive kryptert ----------

func msDosTime(t time.Time) (date, tm uint16) {
	if t.Year() < 1980 {
		t = time.Date(1980, 1, 1, 0, 0, 0, 0, time.Local)
	}
	date = uint16(t.Day() + int(t.Month())<<5 + (t.Year()-1980)<<9)
	tm = uint16(t.Second()/2 + t.Minute()<<5 + t.Hour()<<11)
	return
}

func hasNonASCII(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] >= 0x80 {
			return true
		}
	}
	return false
}

// writeAESEntry komprimerer og krypterer src med AES-256 og legger det inn i zw.
// Dataene mellomlagres i en midlertidig fil i tmpDir (zip-formatet krever at
// størrelsen står foran dataene).
func writeAESEntry(zw *zip.Writer, h *zip.FileHeader, src io.Reader, pw, tmpDir string, c *counter) error {
	tmp, err := os.CreateTemp(tmpDir, "yggdrasill-*.tmp")
	if err != nil {
		return err
	}
	defer func() { tmp.Close(); os.Remove(tmp.Name()) }()

	salt := make([]byte, aesSaltLen)
	if _, err := rand.Read(salt); err != nil {
		return err
	}
	enc, auth, ver := aesKeys(zipWritePassword(pw), salt, aesKeyLen)
	tmp.Write(salt)
	tmp.Write(ver)
	aw := &aesWriter{w: tmp, ctr: newWinzipCTR(enc), mac: hmac.New(sha1.New, auth)}
	fw, _ := flate.NewWriter(aw, flate.DefaultCompression)
	crc := &lengthHash{Hash32: crc32.NewIEEE()}
	cw := io.MultiWriter(fw, crc)
	if err := copyCounted(cw, src, c); err != nil {
		return err
	}
	if err := fw.Close(); err != nil {
		return err
	}
	if _, err := tmp.Write(aw.mac.Sum(nil)[:aesAuthLen]); err != nil {
		return err
	}
	size, err := tmp.Seek(0, io.SeekCurrent)
	if err != nil {
		return err
	}

	var extra bytes.Buffer
	binary.Write(&extra, binary.LittleEndian, []uint16{aesExtraID, 7, 1}) // id, lengde, AE-1
	extra.WriteString("AE")
	extra.WriteByte(3) // AES-256
	binary.Write(&extra, binary.LittleEndian, uint16(zip.Deflate))

	h.Method = methodAES
	h.Flags |= 0x1
	if hasNonASCII(h.Name) {
		h.Flags |= 0x800
	}
	h.CRC32 = crc.Sum32()
	h.CompressedSize64 = uint64(size)
	h.UncompressedSize64 = uint64(crc.n)
	h.Extra = append(h.Extra, extra.Bytes()...)
	h.ModifiedDate, h.ModifiedTime = msDosTime(h.Modified)
	h.Modified = time.Time{}

	w, err := zw.CreateRaw(h)
	if err != nil {
		return err
	}
	if _, err := tmp.Seek(0, io.SeekStart); err != nil {
		return err
	}
	_, err = io.Copy(w, tmp)
	return err
}

type lengthHash struct {
	hash.Hash32
	n int64
}

func (l *lengthHash) Write(p []byte) (int, error) {
	l.n += int64(len(p))
	return l.Hash32.Write(p)
}
