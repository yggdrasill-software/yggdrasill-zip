package main

// Hurtigtilgang: «Mine mapper» (favorittmapper, Nedlastinger som forslag),
// «Nylige filer» og hvor det skal pakkes ut. Bare logikken ligger her, så den
// kan testes; vinduet ligger i quick_windows.go.

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"
)

const (
	maxRecent      = 15  // så mange nylige filer huskes
	maxFolderFiles = 300 // så mange arkiver vises fra én mappe (de nyeste)
)

// quickFile er én linje i hurtiglisten.
type quickFile struct {
	Path     string
	Size     int64
	Modified time.Time
}

// samePathFold sammenligner stier slik Windows gjør (store/små bokstaver likt).
func samePathFold(a, b string) bool {
	return strings.EqualFold(filepath.Clean(a), filepath.Clean(b))
}

// addRecent legger p først i listen (uten dobbeltoppføringer) og kutter til maxRecent.
func addRecent(list []string, p string) []string {
	if p == "" {
		return list
	}
	out := []string{p}
	for _, q := range list {
		if !samePathFold(q, p) && len(out) < maxRecent {
			out = append(out, q)
		}
	}
	return out
}

// pruneMissing fjerner filer som ikke finnes lenger (slettet eller flyttet).
func pruneMissing(list []string) []string {
	var out []string
	for _, p := range list {
		if st, err := os.Stat(p); err == nil && !st.IsDir() {
			out = append(out, p)
		}
	}
	return out
}

// addFavorite legger til en mappe hvis den ikke er der fra før.
func addFavorite(list []string, dir string) []string {
	for _, d := range list {
		if samePathFold(d, dir) {
			return list
		}
	}
	return append(list, dir)
}

func removeFavorite(list []string, dir string) []string {
	var out []string
	for _, d := range list {
		if !samePathFold(d, dir) {
			out = append(out, d)
		}
	}
	return out
}

var laterPartRe = regexp.MustCompile(`(?i)(\.(\d{3})|\.part(\d+)\.rar)$`)

// isLaterPart: x.002, x.003 … og x.part2.rar osv. vises ikke; bare første del åpnes.
func isLaterPart(name string) bool {
	m := laterPartRe.FindStringSubmatch(name)
	if m == nil {
		return false
	}
	n := m[2]
	if n == "" {
		n = m[3]
	}
	return strings.TrimLeft(n, "0") != "1"
}

// listArchivesIn gir arkivene i mappen (ikke undermapper), nyeste først.
func listArchivesIn(dir string) ([]quickFile, error) {
	ents, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	var out []quickFile
	for _, e := range ents {
		if e.IsDir() || !IsArchiveName(e.Name()) || isLaterPart(e.Name()) ||
			strings.HasSuffix(e.Name(), ".yggdrasill-tmp") {
			continue
		}
		info, err := e.Info()
		if err != nil {
			continue
		}
		out = append(out, quickFile{Path: filepath.Join(dir, e.Name()), Size: info.Size(), Modified: info.ModTime()})
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Modified.After(out[j].Modified) })
	if len(out) > maxFolderFiles {
		out = out[:maxFolderFiles]
	}
	return out, nil
}

// recentFiles gir de nylige filene som fortsatt finnes, med størrelse og dato.
func recentFiles(list []string) []quickFile {
	var out []quickFile
	for _, p := range list {
		if st, err := os.Stat(p); err == nil && !st.IsDir() {
			out = append(out, quickFile{Path: p, Size: st.Size(), Modified: st.ModTime()})
		}
	}
	return out
}

// downloadsDir finner Nedlastinger-mappen. Windows-utgaven spør Windows
// (mappen kan være flyttet); dette er reserveløsningen.
var downloadsDir = func() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	return filepath.Join(home, "Downloads")
}

// ensureFavorites setter Nedlastinger som første forslag, bare første gang.
// Fjerner brukeren den senere, kommer den ikke tilbake av seg selv.
func ensureFavorites(s *settings) {
	if s.FavoritesSet {
		return
	}
	s.FavoritesSet = true
	if d := downloadsDir(); d != "" {
		if st, err := os.Stat(d); err == nil && st.IsDir() {
			s.Favorites = addFavorite(s.Favorites, d)
		}
	}
}

// UnzipDirIn er mappen arkivet pakkes ut til når det skal ligge i base:
// en ny mappe med arkivets navn (eller selve filen for «rapport.pdf.gz»).
func UnzipDirIn(p, base string) string {
	if _, single := streamKind(p); single {
		return UniquePath(filepath.Join(base, singleName(p)), false)
	}
	return UniquePath(filepath.Join(base, ArchiveBaseName(p)), true)
}

// ExtractToNew pakker ut hele arkivet til out, en ny mappe (eller fil) fra
// UnzipDirIn som ikke fantes fra før. Feiler eller avbrytes utpakkingen, fjernes
// det som ble laget, så ingen halvferdig mappe blir liggende (funn Z7).
func ExtractToNew(p, out, password string, progress ProgressFunc) error {
	err := Unzip(p, out, password, progress)
	if err != nil {
		os.RemoveAll(out)
	}
	return err
}

// extractBase er mappen det pakkes ut i etter innstillingene: valgt mappe hvis
// den finnes (eller kan lages), ellers ved siden av arkivet.
func extractBase(p, chosen string) string {
	if chosen != "" {
		if err := os.MkdirAll(chosen, 0o755); err == nil {
			return chosen
		}
	}
	return filepath.Dir(p)
}

// archiveParts gir alle delene av et oppdelt arkiv (x.zip.001, x.zip.002 …),
// eller bare fila selv. Brukes når et arkiv i listen skal deles.
func archiveParts(p string) []string {
	m := partRe.FindStringIndex(strings.ToLower(p))
	if m == nil {
		return []string{p}
	}
	base := p[:m[0]]
	var out []string
	for n := 1; n < 1000; n++ {
		q := fmt.Sprintf("%s.%03d", base, n)
		if _, err := os.Stat(q); err != nil {
			break
		}
		out = append(out, q)
	}
	if len(out) == 0 {
		return []string{p}
	}
	return out
}
