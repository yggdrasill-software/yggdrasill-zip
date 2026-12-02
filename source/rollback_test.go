package main

// Tester for «Gå tilbake til en tidligere versjon» (samme fil i Yggdrasill PDF og Zip).

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestListReleases(t *testing.T) {
	var srv *httptest.Server
	srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		asset := func(tag, digest string) string {
			return fmt.Sprintf(`{"name":"Program.exe","browser_download_url":"%s/dl/%s/Program.exe","size":10,"digest":"%s"}`, srv.URL, tag, digest)
		}
		sha := "sha256:" + strings.Repeat("ab", 32)
		fmt.Fprintf(w, `[
			{"tag_name":"v1.10","published_at":"2026-12-03T10:00:00Z","assets":[%s]},
			{"tag_name":"v1.9","published_at":"2026-12-01T10:00:00Z","assets":[%s]},
			{"tag_name":"v1.9.1","published_at":"2026-12-02T10:00:00Z","assets":[%s]},
			{"tag_name":"v1.8","draft":true,"assets":[%s]},
			{"tag_name":"v1.7","assets":[%s]},
			{"tag_name":"v1.6","published_at":"2026-11-30T10:00:00Z","assets":[]}
		]`, asset("v1.10", sha), asset("v1.9", sha), asset("v1.9.1", sha), asset("v1.8", sha), asset("v1.7", ""))
	}))
	defer srv.Close()
	all, err := ListReleases(context.Background(), srv.URL, srv.URL+"/dl/")
	if err != nil {
		t.Fatal(err)
	}
	var tags []string
	for _, r := range all {
		tags = append(tags, r.Tag)
	}
	// Utkast, versjoner uten programfil og uten sjekksum tas ikke med; nyeste først.
	if got := strings.Join(tags, " "); got != "v1.10 v1.9.1 v1.9" {
		t.Fatalf("fikk %q", got)
	}
	if all[1].Date != "2026-12-02" || all[1].AssetSHA == "" {
		t.Fatalf("feil dato/sjekksum: %+v", all[1])
	}
	older := OlderReleases(all, "1.9.1")
	if len(older) != 1 || older[0].Tag != "v1.9" {
		t.Fatalf("eldre: %+v", older)
	}
	if len(OlderReleases(all, "1.9")) != 0 {
		t.Fatal("ingen versjon er eldre enn 1.9 her")
	}
}

func TestListReleasesRejectsForeignDownloads(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, `[{"tag_name":"v1.0","assets":[{"name":"Program.exe","browser_download_url":"https://evil.example/Program.exe","size":10,"digest":"sha256:%s"}]}]`, strings.Repeat("ab", 32))
	}))
	defer srv.Close()
	all, err := ListReleases(context.Background(), srv.URL, srv.URL+"/dl/")
	if err != nil || len(all) != 0 {
		t.Fatalf("fremmed nedlasting godtatt: %v %+v", err, all)
	}
}

func TestRollbackTextsComplete(t *testing.T) {
	if len(rollbackTexts) != len(languages) {
		t.Fatalf("%d språk", len(rollbackTexts))
	}
	for lang, v := range rollbackTexts {
		if len(v) != len(rollbackKeys) {
			t.Errorf("%s: %d tekster", lang, len(v))
		}
		for _, i := range []int{2, 3} { // spørsmålet og «ferdig» har versjonen med
			if strings.Count(v[i], "%s") != 1 {
				t.Errorf("%s: %q mangler %%s", lang, v[i])
			}
		}
	}
}
