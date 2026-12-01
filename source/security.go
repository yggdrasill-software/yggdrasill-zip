package main

// Vern mot ødelagte og ondsinnede arkiver:
//   - «zip-bomber»: små filer som pakkes ut til enorme mengder data,
//   - arkiver med absurd mange filer,
//   - feil i bibliotekene som ellers ville fått programmet til å krasje,
//   - snarveier/koblingspunkter i målmappen som kunne sendt filer et annet sted.
// Ingen Windows-avhengigheter her, så det kan testes overalt.

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

const (
	// maxEntries: flere filer enn dette i ett arkiv regnes som ondsinnet.
	maxEntries = 1_000_000
	// bombMinBytes og bombRatio: blir et arkiv mer enn 1 GB når det pakkes ut,
	// og samtidig mer enn 1000 ganger så stort som selve arkivet, stopper vi.
	// Vanlige filer krymper sjelden mer enn 10–20 ganger; en zip-bombe krymper
	// tusenvis eller millioner av ganger.
	bombMinBytes int64 = 1 << 30
	bombRatio    int64 = 1000
)

// errBomb sier at arkivet ser ut som en zip-bombe.
func errBomb(name string) error { return lerr("errBomb", nil, name) }

// looksLikeBomb: blir expanded byte urimelig mye i forhold til compressed?
func looksLikeBomb(compressed, expanded int64) bool {
	if expanded <= bombMinBytes {
		return false
	}
	if compressed < 1 {
		compressed = 1
	}
	return expanded/compressed > bombRatio
}

// archiveSize er størrelsen på arkivet på disk (alle delene for .001, .002 …).
func archiveSize(p string) int64 {
	ra, size, err := openRaw(p)
	if err != nil {
		return 0
	}
	ra.Close()
	return size
}

// bombGuard teller byte som skrives under utpakking og stopper hvis det blir
// en zip-bombe. Den gjelder hele arkivet, ikke bare én fil.
type bombGuard struct {
	name       string
	compressed int64
	written    int64
}

func (g *bombGuard) add(n int) error {
	if g == nil {
		return nil
	}
	g.written += int64(n)
	if looksLikeBomb(g.compressed, g.written) {
		return errBomb(g.name)
	}
	return nil
}

// guardWriter skriver til w og sier fra til vakta for hver bit.
type guardWriter struct {
	w io.Writer
	g *bombGuard
}

func (gw guardWriter) Write(p []byte) (int, error) {
	if err := gw.g.add(len(p)); err != nil {
		return 0, err
	}
	return gw.w.Write(p)
}

// recoverArchive gjør en panikk i et arkivbibliotek (typisk på grunn av en
// ødelagt eller ondsinnet fil) om til en vanlig feilmelding i stedet for krasj.
func recoverArchive(p string, err *error) {
	if r := recover(); r != nil {
		*err = lerr("errCorrupt", fmt.Errorf("%v", r), filepath.Base(p))
	}
}

// bidiControls er usynlige tegn som snur skriveretningen. De kan brukes til å
// få «faktura‮fdp.exe» til å se ut som «fakturaexe.pdf», så vi viser dem ikke.
func isBidiControl(r rune) bool {
	return (r >= 0x202A && r <= 0x202E) || (r >= 0x2066 && r <= 0x2069)
}

// visibleName bytter ut tegn som kan lure øyet når navnet vises i en liste.
func visibleName(s string) string {
	return strings.Map(func(r rune) rune {
		if isBidiControl(r) || r < 32 {
			return '_'
		}
		return r
	}, s)
}

// linkGuard sjekker at ingen mappe mellom målmappen og fila er en snarvei
// (symbolsk lenke) eller et koblingspunkt (junction). Arkivene vi pakker ut
// lager aldri slike selv, men målmappen kan ha dem fra før, og da kunne en fil
// havnet et helt annet sted på disken.
type linkGuard struct {
	root, real string // målmappen, og hvor den egentlig ligger
	ok         map[string]bool
}

func newLinkGuard(root string) *linkGuard {
	root = filepath.Clean(root)
	real, err := realPath(root)
	if err != nil {
		real = root
	}
	return &linkGuard{root: root, real: real, ok: map[string]bool{}}
}

// inside sier om p ligger i (eller er) mappen dir.
func inside(dir, p string) bool {
	rel, err := filepath.Rel(dir, p)
	return err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)) && !filepath.IsAbs(rel)
}

// safe sier om target kan skrives uten å gå gjennom en lenke under root.
func (l *linkGuard) safe(target string) bool {
	dir := filepath.Dir(filepath.Clean(target))
	var todo []string
	for {
		if samePath(dir, l.root) || l.ok[strings.ToLower(dir)] {
			break
		}
		if !inside(l.root, dir) {
			return false
		}
		todo = append(todo, dir)
		parent := filepath.Dir(dir)
		if parent == dir {
			return false
		}
		dir = parent
	}
	for _, d := range todo {
		if _, err := os.Lstat(d); errors.Is(err, fs.ErrNotExist) {
			continue // lages straks, som vanlig mappe
		}
		// Finn ut hvor mappen egentlig ligger (følger snarveier og koblingspunkter).
		real, err := realPath(d)
		if err != nil || !inside(l.real, real) {
			return false
		}
		l.ok[strings.ToLower(d)] = true
	}
	return true
}

// extractCtx er vernet som gjelder for én utpakking.
type extractCtx struct {
	guard *bombGuard
	links *linkGuard
	zone  []byte // «merket fra nettet» fra arkivet, gis videre til filene
}

func newExtractCtx(p, absDest string) *extractCtx {
	return &extractCtx{
		guard: &bombGuard{name: filepath.Base(p), compressed: archiveSize(p)},
		links: newLinkGuard(absDest),
		zone:  readZoneID(p),
	}
}

// createNew lager fila target uten å skrive over noe som finnes fra før.
// Finnes navnet, brukes «navn (2).ext» osv. Svarer med stien som faktisk ble brukt.
func createNew(target string) (*os.File, string, error) {
	for i := 0; i < 10; i++ {
		t := UniquePath(target, false)
		f, err := os.OpenFile(t, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o644)
		if err == nil {
			return f, t, nil
		}
		if !errors.Is(err, fs.ErrExist) {
			return nil, t, err
		}
	}
	return nil, target, fs.ErrExist
}
