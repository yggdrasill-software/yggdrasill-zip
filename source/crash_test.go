package main

import (
	"os"
	"path/filepath"
	"runtime/debug"
	"strings"
	"testing"
)

func TestSanitizeCrash(t *testing.T) {
	report := `panic: open C:\Users\Kari Nordmann\Documents\Hemmelig rapport.zip: access denied

goroutine 1 [running]:
main.extractEntry(0xc000123456, 0x1)
	yggdrasillzip/archive.go:601 +0x1a5
created by \\server\share\x.zip for user kari.n`
	got := SanitizeCrash(report, `C:\Users\Kari Nordmann`, "kari.n")
	for _, bad := range []string{"Kari", "Hemmelig", "server", "kari.n", "0xc000123456"} {
		if strings.Contains(got, bad) {
			t.Errorf("%q er ikke fjernet:\n%s", bad, got)
		}
	}
	for _, keep := range []string{"panic: open", "archive.go:601", "goroutine 1"} {
		if !strings.Contains(got, keep) {
			t.Errorf("%q mangler:\n%s", keep, got)
		}
	}
	long := SanitizeCrash(strings.Repeat("x", maxCrashReport*2), "", "")
	if len([]rune(long)) > maxCrashReport+2 {
		t.Fatal("for lang rapport ble ikke kortet ned")
	}
}

func TestStartCrashCapture(t *testing.T) {
	p := filepath.Join(t.TempDir(), "Yggdrasill", crashFileNameForTest())
	t.Cleanup(func() { debug.SetCrashOutput(nil, debug.CrashOptions{}) }) // slipp fila
	if prev := startCrashCapture(p); prev != "" {
		t.Fatal("ingen rapport første gang")
	}
	os.WriteFile(p, []byte("panic: test\n"), 0o644)
	if prev := startCrashCapture(p); !strings.Contains(prev, "panic: test") {
		t.Fatalf("rapporten ble ikke lest: %q", prev)
	}
	if b, _ := os.ReadFile(p); len(b) != 0 {
		t.Fatal("fila skal tømmes etter at rapporten er lest")
	}
}

func crashFileNameForTest() string { return filepath.Base(crashFile("x", "Test")) }
