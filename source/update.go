package main

// Oppdateringer fra GitHub Releases. Programmet går bare på nett når brukeren
// trykker «Se etter oppdateringer», eller ved oppstart hvis brukeren selv har
// huket av for det (av som standard). Ingenting om brukeren eller filene sendes:
// det er bare et vanlig oppslag på den offentlige release-siden.

import (
	"context"
	"crypto/sha256"
	hexenc "encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"sort"
	"strconv"
	"strings"
	"time"
)

// UpdateAPI er GitHub-adressen til den nyeste releasen av Yggdrasill Zip.
// (Samme løsning som i Yggdrasill PDF.)
const (
	UpdateAPI      = "https://api.github.com/repos/yggdrasill-software/yggdrasill-zip/releases/latest"
	UpdatePage     = "https://github.com/yggdrasill-software/yggdrasill-zip/releases/latest"
	downloadPrefix = "https://github.com/yggdrasill-software/yggdrasill-zip/releases/download/"
	ReleasesAPI    = "https://api.github.com/repos/yggdrasill-software/yggdrasill-zip/releases?per_page=50"
)

// ErrNoReleases: repoet finnes, men ingen versjon er lagt ut ennå.
var ErrNoReleases = errors.New("ingen releaser ennå")

// ErrBadDownload: nedlastingen ble ikke hel, eller er ikke et Windows-program.
var ErrBadDownload error = &locErr{key: "updBadFile"}

// UpdateAsset er navnet på programfila i hver release.
const UpdateAsset = "YggdrasillZip.exe"

// Release er det vi trenger fra en GitHub-release.
type Release struct {
	Tag       string // f.eks. «v1.8»
	Notes     string // endringsnotatene
	Page      string // nettsiden til releasen
	AssetURL  string // nedlasting av YggdrasillZip.exe ("" hvis den mangler)
	AssetSize int64
	AssetSHA  string // SHA-256 av fila (heksadesimalt) slik GitHub oppgir den, "" hvis ukjent
	Date      string // publiseringsdato, «2026-12-01»
}

// maxUpdateBytes: en programfil større enn dette lastes aldri ned.
const maxUpdateBytes = 300 << 20

// updateClient brukes til alle oppslag om oppdateringer. Den følger bare
// videresendinger over https til GitHub sine egne adresser.
var updateClient = &http.Client{CheckRedirect: func(req *http.Request, via []*http.Request) error {
	if len(via) >= 10 {
		return errors.New("for mange videresendinger")
	}
	h := strings.ToLower(req.URL.Hostname())
	if req.URL.Scheme != "https" || !(h == "github.com" || strings.HasSuffix(h, ".github.com") ||
		strings.HasSuffix(h, ".githubusercontent.com")) {
		return fmt.Errorf("videresending til %s er ikke tillatt", req.URL.Host)
	}
	return nil
}}

// SafePage gir adressen til release-siden hvis den er på GitHub-siden vår,
// ellers den faste oversiktssiden. Hindrer at en rar adresse åpnes.
func SafePage(u string) string {
	if strings.HasPrefix(u, "https://github.com/yggdrasill-software/") && !strings.ContainsAny(u, " \"<>\\") {
		return u
	}
	return UpdatePage
}

// parseDigest henter SHA-256 fra GitHub sitt «digest»-felt («sha256:abc…»).
func parseDigest(d string) string {
	d = strings.ToLower(strings.TrimSpace(d))
	if !strings.HasPrefix(d, "sha256:") {
		return ""
	}
	h := d[len("sha256:"):]
	if _, err := hexenc.DecodeString(h); err != nil || len(h) != 64 {
		return ""
	}
	return h
}

// Version er taggen uten «v» foran, f.eks. «1.8».
func (r Release) Version() string { return strings.TrimLeft(strings.TrimSpace(r.Tag), "vV") }

// CompareVersions sammenligner to versjoner som «1.10», «v1.8» eller «1.8.1».
// Svarer -1, 0 eller 1. Manglende tall regnes som 0 (1.8 = 1.8.0), og alt etter
// en bindestrek ignoreres (1.8-beta = 1.8).
func CompareVersions(a, b string) int {
	parse := func(v string) []int {
		v = strings.TrimLeft(strings.TrimSpace(v), "vV")
		if i := strings.IndexAny(v, "-+ "); i >= 0 {
			v = v[:i]
		}
		var out []int
		for _, p := range strings.Split(v, ".") {
			n, _ := strconv.Atoi(p)
			out = append(out, n)
		}
		return out
	}
	x, y := parse(a), parse(b)
	for i := 0; i < max(len(x), len(y)); i++ {
		var p, q int
		if i < len(x) {
			p = x[i]
		}
		if i < len(y) {
			q = y[i]
		}
		if p != q {
			if p < q {
				return -1
			}
			return 1
		}
	}
	return 0
}

// IsNewer sier om releasen er nyere enn programmet som kjører.
func (r Release) IsNewer() bool { return CompareVersions(r.Tag, AppVersion) > 0 }

func httpGet(ctx context.Context, url string, timeout time.Duration) (*http.Response, context.CancelFunc, error) {
	ctx, cancel := context.WithTimeout(ctx, timeout)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		cancel()
		return nil, nil, err
	}
	req.Header.Set("User-Agent", "Yggdrasill Zip/"+AppVersion)
	req.Header.Set("Accept", "application/vnd.github+json")
	resp, err := updateClient.Do(req)
	if err != nil {
		cancel()
		return nil, nil, err
	}
	return resp, cancel, nil
}

// CheckLatest spør GitHub om den nyeste releasen. allowedPrefix er hvor
// nedlastingen må ligge (downloadPrefix; testene bruker en falsk server).
func CheckLatest(ctx context.Context, apiURL, allowedPrefix string) (Release, error) {
	resp, cancel, err := httpGet(ctx, apiURL, 20*time.Second)
	if err != nil {
		return Release{}, err
	}
	defer cancel()
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusNotFound {
		return Release{}, ErrNoReleases
	}
	if resp.StatusCode != http.StatusOK {
		return Release{}, fmt.Errorf("GitHub svarte %s", resp.Status)
	}
	var data ghRelease
	if err := json.NewDecoder(io.LimitReader(resp.Body, 4<<20)).Decode(&data); err != nil {
		return Release{}, err
	}
	if data.TagName == "" {
		return Release{}, ErrNoReleases
	}
	return data.toRelease(allowedPrefix), nil
}

// ghRelease er det GitHub svarer om én release.
type ghRelease struct {
	TagName     string `json:"tag_name"`
	Body        string `json:"body"`
	HTMLURL     string `json:"html_url"`
	PublishedAt string `json:"published_at"`
	Draft       bool   `json:"draft"`
	Prerelease  bool   `json:"prerelease"`
	Assets      []struct {
		Name   string `json:"name"`
		URL    string `json:"browser_download_url"`
		Size   int64  `json:"size"`
		Digest string `json:"digest"`
	} `json:"assets"`
}

// ListReleases henter alle publiserte versjoner (nyeste først), til «Gå tilbake til
// en tidligere versjon». Bare versjoner med programfil og SHA-256 tas med, så
// nedlastingen alltid kan kontrolleres.
func ListReleases(ctx context.Context, apiURL, allowedPrefix string) ([]Release, error) {
	resp, cancel, err := httpGet(ctx, apiURL, 20*time.Second)
	if err != nil {
		return nil, err
	}
	defer cancel()
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("GitHub svarte %s", resp.Status)
	}
	var data []ghRelease
	if err := json.NewDecoder(io.LimitReader(resp.Body, 8<<20)).Decode(&data); err != nil {
		return nil, err
	}
	var out []Release
	for _, d := range data {
		if d.Draft || d.Prerelease || d.TagName == "" {
			continue
		}
		if r := d.toRelease(allowedPrefix); r.AssetURL != "" && r.AssetSHA != "" {
			out = append(out, r)
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return CompareVersions(out[i].Tag, out[j].Tag) > 0 })
	return out, nil
}

// OlderReleases er versjonene som er eldre enn current.
func OlderReleases(all []Release, current string) []Release {
	var out []Release
	for _, r := range all {
		if CompareVersions(r.Tag, current) < 0 {
			out = append(out, r)
		}
	}
	return out
}

func (data ghRelease) toRelease(allowedPrefix string) Release {
	rel := Release{Tag: data.TagName, Notes: strings.TrimSpace(data.Body), Page: data.HTMLURL}
	if len(data.PublishedAt) >= 10 {
		rel.Date = data.PublishedAt[:10]
	}
	// Helst fila som heter akkurat YggdrasillZip.exe, ellers den første .exe-fila.
	for pass := 0; pass < 2 && rel.AssetURL == ""; pass++ {
		for _, a := range data.Assets {
			ok := strings.EqualFold(a.Name, UpdateAsset)
			if pass == 1 {
				ok = strings.HasSuffix(strings.ToLower(a.Name), ".exe")
			}
			if ok && strings.HasPrefix(a.URL, allowedPrefix) {
				rel.AssetURL, rel.AssetSize, rel.AssetSHA = a.URL, a.Size, parseDigest(a.Digest)
				break
			}
		}
	}
	return rel
}

// DownloadUpdate laster ned den nye exe-fila til dest. progress får prosent (0–100).
// Fila sjekkes: riktig størrelse, riktig SHA-256 (når GitHub oppgir den) og at
// det er et Windows-program (starter med «MZ»).
func DownloadUpdate(ctx context.Context, url string, size int64, sha string, dest string, progress func(int)) error {
	resp, cancel, err := httpGet(ctx, url, 10*time.Minute)
	if err != nil {
		return err
	}
	defer cancel()
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("nedlastingen svarte %s", resp.Status)
	}
	if size <= 0 {
		size = resp.ContentLength
	}
	if size > maxUpdateBytes {
		return ErrBadDownload
	}
	hash := sha256.New()
	f, err := os.Create(dest)
	if err != nil {
		return err
	}
	ok := false
	defer func() {
		f.Close()
		if !ok {
			os.Remove(dest)
		}
	}()
	buf := make([]byte, 64<<10)
	var done int64
	last := -1
	for {
		n, rerr := resp.Body.Read(buf)
		if n > 0 {
			if _, err := f.Write(buf[:n]); err != nil {
				return err
			}
			hash.Write(buf[:n])
			done += int64(n)
			if done > maxUpdateBytes || (size > 0 && done > size) {
				return ErrBadDownload
			}
			if size > 0 && progress != nil {
				if p := int(done * 100 / size); p != last {
					last = p
					progress(min(p, 100))
				}
			}
		}
		if rerr == io.EOF {
			break
		}
		if rerr != nil {
			return rerr
		}
	}
	if err := f.Close(); err != nil {
		return err
	}
	if size > 0 && done != size {
		return ErrBadDownload
	}
	if sha != "" && !strings.EqualFold(hexenc.EncodeToString(hash.Sum(nil)), sha) {
		return ErrBadDownload
	}
	head := make([]byte, 2)
	if r, err := os.Open(dest); err == nil {
		io.ReadFull(r, head)
		r.Close()
	}
	if string(head) != "MZ" {
		return ErrBadDownload
	}
	ok = true
	return nil
}

// ReplaceSelf bytter ut programfila exe med newFile (som må ligge i samme mappe).
// Den gamle fila får navnet «….exe.old» (et program som kjører, kan få nytt navn,
// men ikke slettes) og ryddes bort neste gang programmet starter. Går noe galt,
// settes den gamle fila tilbake.
func ReplaceSelf(exe, newFile string) error {
	old := exe + ".old"
	os.Remove(old)
	if err := os.Rename(exe, old); err != nil {
		return err
	}
	if err := os.Rename(newFile, exe); err != nil {
		os.Rename(old, exe)
		return err
	}
	return nil
}

// CleanupOld fjerner «….exe.old» etter en oppdatering. Den gamle utgaven kan
// fortsatt holde på å avslutte, så det prøves noen ganger.
func CleanupOld(exe string) {
	os.Remove(exe + ".new") // rester etter en nedlasting som ble avbrutt
	old := exe + ".old"
	for i := 0; i < 20; i++ {
		if err := os.Remove(old); err == nil || os.IsNotExist(err) {
			return
		}
		time.Sleep(500 * time.Millisecond)
	}
}

// RestoreOld setter den gamle programfila («….exe.old») tilbake, hvis den nye
// versjonen ikke kunne startes. Den nye fila legges til side som «….exe.failed».
func RestoreOld(exe string) error {
	old := exe + ".old"
	if _, err := os.Stat(old); err != nil {
		return err
	}
	failed := exe + ".failed"
	os.Remove(failed)
	if err := os.Rename(exe, failed); err != nil && !os.IsNotExist(err) {
		return err
	}
	if err := os.Rename(old, exe); err != nil {
		os.Rename(failed, exe)
		return err
	}
	os.Remove(failed)
	return nil
}
