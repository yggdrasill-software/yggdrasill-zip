package main

// Tilbakemelding og support (samme løsning som i Yggdrasill PDF). Dette er det
// ENESTE stedet programmet bruker internett, og bare når brukeren selv skriver
// en melding og trykker «Send». Meldingen går til Yggdrasill Software sitt
// Google-skjema. Virker ikke det (f.eks. uten nett), kan brukeren åpne sitt
// eget e-postprogram i stedet. Ingen SMTP og ingen passord i programmet.

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// AppVersion er versjonen som sendes med (og står i winres/winres.json).
const AppVersion = "1.8.1"

// FeedbackAddress er e-postadressen til Yggdrasill Software (reserve hvis sending feiler).
const FeedbackAddress = "yggdrasillsoftware@gmail.com"

// Google-skjemaet «Yggdrasill tilbakemelding» og ID-ene til feltene i det
// (de samme som Yggdrasill PDF bruker).
const (
	FeedbackFormURL = "https://docs.google.com/forms/d/e/1FAIpQLSeBUrift_gvsjIa1Zdk88dVeVd7aezqT7hMpbxWPbP_YXhd2g/formResponse"
	formMessage     = "entry.817282060"  // «Melding» (obligatorisk)
	formEmail       = "entry.841593020"  // «E-post (valgfritt)»
	formProgram     = "entry.1856839765" // «Program»
)

// ErrFeedbackEmpty betyr at meldingen er tom.
var ErrFeedbackEmpty error = &locErr{key: "fbEmpty"}

// AppName er programnavn og versjon, f.eks. «Yggdrasill Zip 1.4».
func AppName() string { return "Yggdrasill Zip " + AppVersion }

// ProgramInfo er det som sendes med i feltet «Program», så vi vet hva brukeren har:
// f.eks. «Yggdrasill Zip 1.4 · Windows 10.0.26100 · Norsk (nb)».
func ProgramInfo(windowsVersion string) string {
	l := langByCode(langCode())
	return fmt.Sprintf("%s · Windows %s · %s (%s)", AppName(), windowsVersion, l.Name, l.Code)
}

// SendFeedback sender meldingen til skjemaet på endpoint (FeedbackFormURL).
func SendFeedback(ctx context.Context, endpoint, message, email, program string) error {
	message = strings.TrimSpace(message)
	if message == "" {
		return ErrFeedbackEmpty
	}
	form := url.Values{
		formMessage: {message},
		formEmail:   {strings.TrimSpace(email)},
		formProgram: {program},
	}
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, strings.NewReader(form.Encode()))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("User-Agent", "Yggdrasill Zip/"+AppVersion)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	io.Copy(io.Discard, io.LimitReader(resp.Body, 1<<20))
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("skjemaet svarte %s", resp.Status)
	}
	return nil
}

// FeedbackSubject er emnet hvis brukeren må bruke e-post i stedet.
func FeedbackSubject() string { return T("fbSubject", AppName()) }

// FeedbackMailBody er e-postteksten (reserve): meldingen og programinfo nederst.
func FeedbackMailBody(message, email, program string) string {
	b := strings.TrimSpace(message) + "\n\n---\n" + program
	if e := strings.TrimSpace(email); e != "" {
		b += "\n" + e
	}
	return b
}

// MailtoURL lager en mailto:-lenke. Mellomrom og linjeskift kodes som %20 og %0D%0A,
// som er det e-postprogrammene forstår (ikke «+»).
func MailtoURL(to, subject, body string) string {
	enc := func(s string) string {
		s = strings.ReplaceAll(s, "\r\n", "\n")
		s = strings.ReplaceAll(s, "\n", "\r\n")
		return strings.ReplaceAll(url.QueryEscape(s), "+", "%20")
	}
	return "mailto:" + to + "?subject=" + enc(subject) + "&body=" + enc(body)
}
