package main

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"regexp"
	"strings"
	"testing"
)

// Meldingen skal sendes som et vanlig skjema-svar med riktige felt-ID-er.
// (Testen bruker en falsk server, så ingenting sendes til det ekte skjemaet.)
func TestSendFeedback(t *testing.T) {
	var got url.Values
	var agent string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("metode %s", r.Method)
		}
		agent = r.UserAgent()
		r.ParseForm()
		got = r.PostForm
	}))
	defer srv.Close()

	err := SendFeedback(context.Background(), srv.URL, "  Hei! Fant en feil & æøå\nlinje 2 ", " meg@example.com ", "Yggdrasill Zip 1.4 · Windows 10 · Norsk (nb)")
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]string{
		"entry.817282060":  "Hei! Fant en feil & æøå\nlinje 2",
		"entry.841593020":  "meg@example.com",
		"entry.1856839765": "Yggdrasill Zip 1.4 · Windows 10 · Norsk (nb)",
	}
	for k, v := range want {
		if got.Get(k) != v {
			t.Errorf("%s = %q, ville ha %q", k, got.Get(k), v)
		}
	}
	if agent != "Yggdrasill Zip/"+AppVersion {
		t.Errorf("User-Agent %q", agent)
	}
}

func TestSendFeedbackErrors(t *testing.T) {
	defer setLanguage("en")
	setLanguage("en")
	// Tom melding sendes ikke, og ingen forbindelse åpnes.
	err := SendFeedback(context.Background(), "http://127.0.0.1:1", "  \n ", "", "")
	if !errors.Is(err, ErrFeedbackEmpty) || err.Error() != "Write a message first." {
		t.Errorf("fikk %v", err)
	}
	// Skjemaet svarer med feil.
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
	}))
	defer srv.Close()
	if err := SendFeedback(context.Background(), srv.URL, "hei", "", ""); err == nil {
		t.Error("ventet feil ved 400")
	}
	// Ingen forbindelse (som uten nett).
	srv2 := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
	addr := srv2.URL
	srv2.Close()
	if err := SendFeedback(context.Background(), addr, "hei", "", ""); err == nil {
		t.Error("ventet feil uten forbindelse")
	}
}

// Det ekte skjemaet skal være det samme som Yggdrasill PDF bruker, og sendes med https.
func TestFeedbackFormURL(t *testing.T) {
	if FeedbackFormURL != "https://docs.google.com/forms/d/e/1FAIpQLSeBUrift_gvsjIa1Zdk88dVeVd7aezqT7hMpbxWPbP_YXhd2g/formResponse" {
		t.Errorf("feil adresse: %s", FeedbackFormURL)
	}
	if FeedbackAddress != "yggdrasillsoftware@gmail.com" {
		t.Errorf("feil e-post: %s", FeedbackAddress)
	}
}

func TestProgramInfo(t *testing.T) {
	defer setLanguage("en")
	for code, name := range map[string]string{"de": "Deutsch", "nb": "Norsk", "en": "English"} {
		setLanguage(code)
		want := "Yggdrasill Zip " + AppVersion + " · Windows 10.0.26100 · " + name + " (" + code + ")"
		if got := ProgramInfo("10.0.26100"); got != want {
			t.Errorf("fikk %q, ville ha %q", got, want)
		}
	}
}

// Reserve uten nett: e-post med meldingen fylt inn.
func TestMailtoURL(t *testing.T) {
	body := FeedbackMailBody(" Linje 1\nLinje 2: æøå & mer ", "meg@example.com", "Yggdrasill Zip 1.4")
	link := MailtoURL(FeedbackAddress, "Hei & hå", body)
	if !strings.HasPrefix(link, "mailto:yggdrasillsoftware@gmail.com?subject=") {
		t.Fatalf("feil start: %s", link)
	}
	if strings.Contains(link, "+") || strings.Contains(link, " ") {
		t.Errorf("mellomrom skal være %%20: %s", link)
	}
	u, err := url.Parse(link)
	if err != nil {
		t.Fatal(err)
	}
	q := u.Query()
	if q.Get("subject") != "Hei & hå" {
		t.Errorf("emne: %q", q.Get("subject"))
	}
	if q.Get("body") != "Linje 1\r\nLinje 2: æøå & mer\r\n\r\n---\r\nYggdrasill Zip 1.4\r\nmeg@example.com" {
		t.Errorf("tekst: %q", q.Get("body"))
	}
	// Uten e-post står bare programinfo nederst.
	if b := FeedbackMailBody("hei", "  ", "P"); b != "hei\n\n---\nP" {
		t.Errorf("uten e-post: %q", b)
	}
}

func TestFeedbackTranslations(t *testing.T) {
	defer setLanguage("en")
	for _, l := range languages {
		setLanguage(l.Code)
		if !strings.Contains(T("fbFailed", FeedbackAddress), FeedbackAddress) {
			t.Errorf("%s: reserveadressen vises ikke", l.Code)
		}
		if !strings.Contains(T("fbNoMail", FeedbackAddress), FeedbackAddress) {
			t.Errorf("%s: adressen vises ikke når e-postprogram mangler", l.Code)
		}
		if T("fbSend") == T("cancel") {
			t.Errorf("%s: Send og Avbryt har lik tekst", l.Code)
		}
		if !strings.Contains(T("fbSubject", AppName()), "Yggdrasill Zip") {
			t.Errorf("%s: emnet mangler programnavnet", l.Code)
		}
		intro := T("fbIntro")
		if !strings.Contains(intro, "Yggdrasill Zip") || strings.Contains(intro, "PDF") {
			t.Errorf("%s: innledningen skal nevne Yggdrasill Zip: %q", l.Code, intro)
		}
		if !strings.Contains(intro, T("fbSend")) {
			t.Errorf("%s: innledningen skal nevne knappen %q", l.Code, T("fbSend"))
		}
		if !strings.Contains(T("btnFeedback"), "✉") {
			t.Errorf("%s: knappen mangler ✉", l.Code)
		}
	}
}

// Versjonen som sendes skal være den samme som i exe-fila (winres.json).
func TestAppVersionMatchesWinres(t *testing.T) {
	b, err := os.ReadFile("winres/winres.json")
	if err != nil {
		t.Fatal(err)
	}
	m := regexp.MustCompile(`"ProductVersion": "([^"]+)"`).FindSubmatch(b)
	if m == nil || string(m[1]) != AppVersion {
		t.Errorf("winres.json har %q, AppVersion er %q", m, AppVersion)
	}
}
