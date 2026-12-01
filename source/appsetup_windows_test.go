//go:build windows

package main

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestCommandExe(t *testing.T) {
	for in, want := range map[string]string{
		`"C:\Program Files\Y\YggdrasillPDF.exe" "%1"`: `C:\Program Files\Y\YggdrasillPDF.exe`,
		`"C:\a b\Y.exe" --open "%1"`:                  `C:\a b\Y.exe`,
		`C:\x\Y.exe "%1"`:                             `C:\x\Y.exe`,
		`C:\x\Y.exe`:                                  `C:\x\Y.exe`,
	} {
		if got := commandExe(in); got != want {
			t.Errorf("commandExe(%q) = %q, want %q", in, got, want)
		}
	}
}

// Registreringen skal bare melde programmet inn (Capabilities, OpenWithProgids),
// aldri overta standardvalget direkte (ingen UserChoice og ingen standardverdi på .ext).
func TestFileTypeKeys(t *testing.T) {
	a := appIdentity{Name: "Yggdrasill Test", Key: "YggdrasillTest", ProgID: "YggdrasillTest.File",
		TypeName: "Test", Desc: "Test", Exts: []string{".abc", ".def"}, OpenArgs: `"%1"`}
	keys := fileTypeKeys(a, `C:\p\YggdrasillTest.exe`)
	var reg, assoc, openWith int
	for _, k := range keys {
		if strings.Contains(k.path, "UserChoice") {
			t.Fatalf("rører UserChoice: %s", k.path)
		}
		if strings.HasPrefix(k.path, `Software\Classes\.`) && !strings.HasSuffix(k.path, `\OpenWithProgids`) {
			t.Fatalf("endrer filtypen direkte: %s", k.path)
		}
		if k.path == `Software\RegisteredApplications` && k.values["YggdrasillTest"] == `Software\Yggdrasill\YggdrasillTest\Capabilities` {
			reg++
		}
		if strings.HasSuffix(k.path, `\Capabilities\FileAssociations`) {
			assoc = len(k.values)
		}
		if strings.HasSuffix(k.path, `\OpenWithProgids`) {
			openWith++
		}
		if strings.HasSuffix(k.path, `\shell\open\command`) && k.values[""] != `"C:\p\YggdrasillTest.exe" "%1"` {
			t.Fatalf("feil kommando: %q", k.values[""])
		}
	}
	if reg != 1 || assoc != 2 || openWith != 2 {
		t.Fatalf("reg=%d assoc=%d openWith=%d", reg, assoc, openWith)
	}
}

// En snarvei lagres og leses tilbake (i en midlertidig mappe, ikke Start-menyen).
func TestShortcutRoundTrip(t *testing.T) {
	p := filepath.Join(t.TempDir(), "Test.lnk")
	exe := asExe()
	if err := saveShortcut(p, exe, "Test"); err != nil {
		t.Fatal(err)
	}
	if got := shortcutTarget(p); !strings.EqualFold(got, exe) {
		t.Fatalf("snarveien peker på %q, ikke %q", got, exe)
	}
}
