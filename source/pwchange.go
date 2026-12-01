package main

// «Passord…»-knappen: legg til, bytt eller fjern passord på en zip- eller 7z-fil.
// Zip lages på nytt fil for fil (ziplib.go). 7z kan ikke endres fil for fil,
// så den pakkes ut til en midlertidig mappe ved siden av og pakkes inn igjen.

import (
	"os"
	"path/filepath"
	"strings"
)

// CanChangePassword sier om vi kan endre passordet på filen: bare enkle
// .zip- og .7z-filer (ikke rar, tar eller oppdelte arkiver).
func CanChangePassword(p string) bool {
	switch strings.ToLower(filepath.Ext(p)) {
	case ".zip", ".7z":
		return true
	}
	return false
}

// ChangeArchivePassword setter nytt passord (tomt = fjern passordet).
// Originalen erstattes først når den nye filen er ferdig.
func ChangeArchivePassword(p, oldPw, newPw string, progress ProgressFunc) error {
	switch strings.ToLower(filepath.Ext(p)) {
	case ".zip":
		return ChangePassword(p, oldPw, newPw, progress)
	case ".7z":
		return change7zPassword(p, oldPw, newPw, progress)
	}
	return lerr("errPwZipOnly", nil)
}

func change7zPassword(p, oldPw, newPw string, progress ProgressFunc) (err error) {
	defer recoverArchive(p, &err)
	// Samme disk som arkivet, så det går raskt og ikke fyller opp C: unødig.
	tmp, err := os.MkdirTemp(filepath.Dir(p), ".yggdrasill-pw-")
	if err != nil {
		return lerr("errWrite", err, filepath.Dir(p))
	}
	defer os.RemoveAll(tmp)

	// Halve fremdriften er utpakking, andre halvdel innpakking.
	half := func(second bool) ProgressFunc {
		if progress == nil {
			return nil
		}
		return func(done, total int64) bool {
			if second {
				done += total
			}
			return progress(done, 2*total)
		}
	}
	if err = ExtractArchive(p, tmp, oldPw, nil, half(false)); err != nil {
		return err
	}
	ents, err := os.ReadDir(tmp)
	if err != nil {
		return lerr("errRead", err, tmp)
	}
	var items []string
	for _, e := range ents {
		items = append(items, filepath.Join(tmp, e.Name()))
	}
	if len(items) == 0 {
		return lerr("errNoFiles", nil)
	}
	return SevenZipItems(items, p, newPw, half(true))
}
