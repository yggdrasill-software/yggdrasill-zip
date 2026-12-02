//go:build windows

package main

// Førstegangsoppsett og innstillinger som har med Windows å gjøre (samme fil i
// Yggdrasill PDF og Yggdrasill Zip):
//
//   - Standardprogram: programmet registrerer seg for brukeren selv (HKEY_CURRENT_USER,
//     ingen administrator) som et program som kan åpne filtypene sine, og åpner så
//     «Standardapper» i Windows. Selve valget må brukeren gjøre der: Windows 10 og 11
//     lar ikke programmer sette seg selv som standard (for å hindre misbruk).
//   - Snarveier i Start-menyen og på skrivebordet (vanlige .lnk-filer).
//   - Oppgavelinjen: Windows lar ikke programmer feste seg selv, så det forklares i teksten.
//
// Flyttes programmet, oppdateres registreringen og snarveiene neste gang det startes
// (bare hvis de pekte på en fil som ikke finnes lenger, så en testkopi et annet sted
// aldri tar over).

import (
	"golang.org/x/sys/windows"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"unsafe"
)

var (
	asAdvapi       = windows.NewLazySystemDLL("advapi32.dll")
	asShell        = windows.NewLazySystemDLL("shell32.dll")
	asOle          = windows.NewLazySystemDLL("ole32.dll")
	asRegCreate    = asAdvapi.NewProc("RegCreateKeyExW")
	asRegSet       = asAdvapi.NewProc("RegSetValueExW")
	asRegClose     = asAdvapi.NewProc("RegCloseKey")
	asRegGet       = asAdvapi.NewProc("RegGetValueW")
	asChangeNotify = asShell.NewProc("SHChangeNotify")
	asFolderPath   = asShell.NewProc("SHGetFolderPathW")
	asShellExec    = asShell.NewProc("ShellExecuteW")
	asCoInit       = asOle.NewProc("CoInitializeEx")
	asCoCreate     = asOle.NewProc("CoCreateInstance")
	asCoUninit     = asOle.NewProc("CoUninitialize")
)

const asHKCU = 0x80000001

// appIdentity beskriver programmet overfor Windows.
type appIdentity struct {
	Name     string   // «Yggdrasill PDF»
	Key      string   // «YggdrasillPDF» (navnet i RegisteredApplications)
	ProgID   string   // «YggdrasillPDF.Document»
	TypeName string   // filtypenavnet Windows viser, f.eks. «PDF-dokument»
	Desc     string   // kort beskrivelse
	Exts     []string // filtypene, med punktum
	OpenArgs string   // argumentene når en fil åpnes, f.eks. `"%1"`
}

func asExe() string {
	exe, _ := os.Executable()
	if p, err := filepath.EvalSymlinks(exe); err == nil {
		exe = p
	}
	return exe
}

// fileTypeKeys er alle registernøklene og verdiene for registreringen.
func fileTypeKeys(a appIdentity, exe string) []struct {
	path   string
	values map[string]string
} {
	q := `"` + exe + `"`
	capPath := `Software\Yggdrasill\` + a.Key + `\Capabilities`
	type kv = struct {
		path   string
		values map[string]string
	}
	keys := []kv{
		{`Software\Classes\` + a.ProgID, map[string]string{"": a.TypeName}},
		{`Software\Classes\` + a.ProgID + `\DefaultIcon`, map[string]string{"": exe + ",0"}},
		{`Software\Classes\` + a.ProgID + `\shell\open\command`, map[string]string{"": q + " " + a.OpenArgs}},
		{`Software\Classes\Applications\` + filepath.Base(exe), map[string]string{"FriendlyAppName": a.Name}},
		{`Software\Classes\Applications\` + filepath.Base(exe) + `\shell\open\command`, map[string]string{"": q + " " + a.OpenArgs}},
		{capPath, map[string]string{"ApplicationName": a.Name, "ApplicationDescription": a.Desc, "ApplicationIcon": exe + ",0"}},
		{`Software\RegisteredApplications`, map[string]string{a.Key: capPath}},
	}
	assoc := map[string]string{}
	supported := map[string]string{}
	for _, ext := range a.Exts {
		assoc[ext] = a.ProgID
		supported[ext] = ""
		keys = append(keys, kv{`Software\Classes\` + ext + `\OpenWithProgids`, map[string]string{a.ProgID: ""}})
	}
	keys = append(keys,
		kv{capPath + `\FileAssociations`, assoc},
		kv{`Software\Classes\Applications\` + filepath.Base(exe) + `\SupportedTypes`, supported})
	return keys
}

// registerFileTypes melder programmet inn som et program som kan åpne filtypene.
// Det endrer ikke hvilket program som er standard; det velger brukeren i Windows.
func registerFileTypes(a appIdentity) error {
	for _, k := range fileTypeKeys(a, asExe()) {
		var h uintptr
		r, _, _ := asRegCreate.Call(asHKCU, uintptr(unsafe.Pointer(u16(k.path))), 0, 0, 0, 0x20006 /* KEY_WRITE */, 0, uintptr(unsafe.Pointer(&h)), 0)
		if r != 0 {
			return syscall.Errno(r)
		}
		for name, val := range k.values {
			data, _ := syscall.UTF16FromString(val)
			var np uintptr
			if name != "" {
				np = uintptr(unsafe.Pointer(u16(name)))
			}
			r, _, _ = asRegSet.Call(h, np, 0, 1 /* REG_SZ */, uintptr(unsafe.Pointer(&data[0])), uintptr(len(data)*2))
			if r != 0 {
				asRegClose.Call(h)
				return syscall.Errno(r)
			}
		}
		asRegClose.Call(h)
	}
	asChangeNotify.Call(0x08000000, 0, 0, 0) // SHCNE_ASSOCCHANGED
	return nil
}

func asRegString(path, name string) (string, bool) {
	buf := make([]uint16, 2048)
	size := uint32(len(buf) * 2)
	var np uintptr
	if name != "" {
		np = uintptr(unsafe.Pointer(u16(name)))
	}
	r, _, _ := asRegGet.Call(asHKCU, uintptr(unsafe.Pointer(u16(path))), np, 0x2 /* RRF_RT_REG_SZ */, 0,
		uintptr(unsafe.Pointer(&buf[0])), uintptr(unsafe.Pointer(&size)))
	if r != 0 {
		return "", false
	}
	return syscall.UTF16ToString(buf), true
}

// commandExe henter programstien ut av en kommandolinje som `"C:\x\y.exe" "%1"`.
func commandExe(cmd string) string {
	cmd = strings.TrimSpace(cmd)
	if strings.HasPrefix(cmd, `"`) {
		if i := strings.Index(cmd[1:], `"`); i >= 0 {
			return cmd[1 : i+1]
		}
	}
	if i := strings.Index(cmd, " "); i >= 0 {
		return cmd[:i]
	}
	return cmd
}

// fileTypesRegistered: er programmet allerede meldt inn (av denne eller en tidligere plassering)?
func fileTypesRegistered(a appIdentity) bool {
	_, ok := asRegString(`Software\Classes\`+a.ProgID+`\shell\open\command`, "")
	return ok
}

// refreshAppSetup kalles ved oppstart: er programmet flyttet, oppdateres
// registreringen og snarveiene så de peker hit.
func refreshAppSetup(a appIdentity) {
	exe := asExe()
	if cmd, ok := asRegString(`Software\Classes\`+a.ProgID+`\shell\open\command`, ""); ok {
		if old := commandExe(cmd); !strings.EqualFold(old, exe) && !asFileExists(old) {
			registerFileTypes(a)
		}
	}
	for _, kind := range []int{shortcutStart, shortcutDesktop} {
		p := shortcutPath(kind, a.Name)
		if p == "" || !asFileExists(p) {
			continue
		}
		if t := shortcutTarget(p); t != "" && !strings.EqualFold(t, exe) && !asFileExists(t) {
			setShortcut(kind, a, true)
		}
	}
}

func asFileExists(p string) bool {
	if p == "" {
		return false
	}
	_, err := os.Stat(p)
	return err == nil
}

// openDefaultApps melder programmet inn og åpner programmets side under
// «Standardapper» i Windows (Windows 11), eller «Standardapper» (Windows 10).
func openDefaultApps(owner uintptr, a appIdentity) error {
	if err := registerFileTypes(a); err != nil {
		return err
	}
	page := "ms-settings:defaultapps?registeredAppUser=" + a.Key
	asShellExec.Call(owner, uintptr(unsafe.Pointer(u16("open"))), uintptr(unsafe.Pointer(u16(page))), 0, 0, 1)
	return nil
}

// ---------- Snarveier ----------

const (
	shortcutStart   = 0
	shortcutDesktop = 1
)

func shortcutPath(kind int, name string) string {
	csidl := uintptr(0x02) // CSIDL_PROGRAMS (Start-menyen for brukeren)
	if kind == shortcutDesktop {
		csidl = 0x10 // CSIDL_DESKTOPDIRECTORY
	}
	buf := make([]uint16, 520)
	if r, _, _ := asFolderPath.Call(0, csidl, 0, 0, uintptr(unsafe.Pointer(&buf[0]))); r != 0 {
		return ""
	}
	dir := syscall.UTF16ToString(buf)
	if dir == "" {
		return ""
	}
	return filepath.Join(dir, name+".lnk")
}

func hasShortcut(kind int, name string) bool { return asFileExists(shortcutPath(kind, name)) }

// exeOnDesktop: ligger selve programmet på skrivebordet? Da trengs ingen snarvei der.
func exeOnDesktop() bool {
	d := shortcutPath(shortcutDesktop, "x")
	return d != "" && strings.EqualFold(filepath.Dir(d), filepath.Dir(asExe()))
}

type asGUID struct {
	a    uint32
	b, c uint16
	d    [8]byte
}

var (
	clsidShellLink  = asGUID{0x00021401, 0, 0, [8]byte{0xC0, 0, 0, 0, 0, 0, 0, 0x46}}
	iidIShellLinkW  = asGUID{0x000214F9, 0, 0, [8]byte{0xC0, 0, 0, 0, 0, 0, 0, 0x46}}
	iidIPersistFile = asGUID{0x0000010B, 0, 0, [8]byte{0xC0, 0, 0, 0, 0, 0, 0, 0x46}}
)

func asCall(obj uintptr, idx int, args ...uintptr) uintptr {
	vtbl := *(*uintptr)(unsafe.Pointer(obj))
	fn := *(*uintptr)(unsafe.Pointer(vtbl + uintptr(idx)*unsafe.Sizeof(uintptr(0))))
	r, _, _ := syscall.SyscallN(fn, append([]uintptr{obj}, args...)...)
	return r
}

// withShellLink lager et IShellLinkW- og et IPersistFile-objekt.
func withShellLink(f func(link, file uintptr) error) error {
	// Egen tråd, så COM-oppsettet ikke «smitter» andre deler av programmet
	// (f.eks. PDF-motoren, som vil ha en flertrådet tråd).
	done := make(chan error, 1)
	go func() {
		runtime.LockOSThread()
		defer runtime.UnlockOSThread()
		hr, _, _ := asCoInit.Call(0, 0x2) // STA
		if hr == 0 || hr == 1 {           // S_OK / S_FALSE: må avsluttes igjen
			defer asCoUninit.Call()
		}
		done <- shellLinkOnThread(f)
	}()
	return <-done
}

func shellLinkOnThread(f func(link, file uintptr) error) error {
	var link uintptr
	if r, _, _ := asCoCreate.Call(uintptr(unsafe.Pointer(&clsidShellLink)), 0, 1, /* CLSCTX_INPROC_SERVER */
		uintptr(unsafe.Pointer(&iidIShellLinkW)), uintptr(unsafe.Pointer(&link))); r != 0 || link == 0 {
		return syscall.Errno(r)
	}
	defer asCall(link, 2) // Release
	var file uintptr
	if r := asCall(link, 0, uintptr(unsafe.Pointer(&iidIPersistFile)), uintptr(unsafe.Pointer(&file))); r != 0 || file == 0 {
		return syscall.Errno(r)
	}
	defer asCall(file, 2)
	return f(link, file)
}

// setShortcut lager (on) eller sletter (!on) snarveien.
func setShortcut(kind int, a appIdentity, on bool) error {
	p := shortcutPath(kind, a.Name)
	if p == "" {
		return syscall.ERROR_PATH_NOT_FOUND
	}
	if !on {
		if err := os.Remove(p); err != nil && !os.IsNotExist(err) {
			return err
		}
		return nil
	}
	return saveShortcut(p, asExe(), a.Desc)
}

// saveShortcut skriver en .lnk-fil i p som starter exe.
func saveShortcut(p, exe, desc string) error {
	os.MkdirAll(filepath.Dir(p), 0o755)
	return withShellLink(func(link, file uintptr) error {
		asCall(link, 20, uintptr(unsafe.Pointer(u16(exe))))                   // SetPath
		asCall(link, 9, uintptr(unsafe.Pointer(u16(filepath.Dir(exe)))))      // SetWorkingDirectory
		asCall(link, 7, uintptr(unsafe.Pointer(u16(desc))))                   // SetDescription
		asCall(link, 17, uintptr(unsafe.Pointer(u16(exe))), 0)                // SetIconLocation
		if r := asCall(file, 6, uintptr(unsafe.Pointer(u16(p))), 1); r != 0 { // Save
			return syscall.Errno(r)
		}
		return nil
	})
}

// shortcutTarget leser hvilket program en snarvei peker på.
func shortcutTarget(p string) string {
	var out string
	withShellLink(func(link, file uintptr) error {
		if r := asCall(file, 5, uintptr(unsafe.Pointer(u16(p))), 0); r != 0 { // Load
			return syscall.Errno(r)
		}
		buf := make([]uint16, 1024)
		if r := asCall(link, 3, uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)), 0, 0x4 /* SLGP_RAWPATH */); r == 0 {
			out = syscall.UTF16ToString(buf)
		}
		return nil
	})
	return out
}
