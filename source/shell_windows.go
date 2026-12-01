//go:build windows

package main

// Høyreklikk-menyen i Utforsker, og innsamling av filer når Windows starter
// programmet én gang per valgt fil.
//
// Menyen legges bare inn for brukeren selv (HKEY_CURRENT_USER), så det trengs
// ikke administrator. På Windows 11 havner den under «Vis flere alternativer».

import (
	"errors"
	"os"
	"strings"
	"syscall"
	"time"
	"unsafe"
)

var (
	pRegCreateKeyExW = advapi32.NewProc("RegCreateKeyExW")
	pRegSetValueExW  = advapi32.NewProc("RegSetValueExW")
	pRegCloseKey     = advapi32.NewProc("RegCloseKey")
	pRegDeleteTreeW  = advapi32.NewProc("RegDeleteTreeW")
	pSHChangeNotify  = shell32.NewProc("SHChangeNotify")
	pCreateMutexW    = kernel32.NewProc("CreateMutexW")
	pCloseHandle     = kernel32.NewProc("CloseHandle")
	pFindWindowW     = user32.NewProc("FindWindowW")
	pSetTimer        = user32.NewProc("SetTimer")
	pKillTimer       = user32.NewProc("KillTimer")
)

const hkcu = 0x80000001

var archiveExts = []string{".zip", ".7z", ".rar", ".001", ".tar", ".gz", ".tgz", ".bz2", ".tbz2", ".xz", ".txz", ".zst", ".tzst"}

type regKey struct {
	path   string
	values map[string]string // "" = standardverdien
}

func contextKeys() []regKey {
	exe, _ := os.Executable()
	q := `"` + exe + `"`
	var keys []regKey
	zip := func(base string) {
		keys = append(keys,
			regKey{base + `\shell\YggdrasillZip.Zip`, map[string]string{"MUIVerb": T("ctxZip"), "Icon": exe, "MultiSelectModel": "Player"}},
			regKey{base + `\shell\YggdrasillZip.Zip\command`, map[string]string{"": q + ` --ctx-zip "%1"`}},
		)
	}
	zip(`Software\Classes\*`)
	zip(`Software\Classes\Directory`)
	for _, ext := range archiveExts {
		base := `Software\Classes\SystemFileAssociations\` + ext + `\shell`
		keys = append(keys,
			regKey{base + `\YggdrasillZip.Extract`, map[string]string{"MUIVerb": T("ctxExtract"), "Icon": exe, "MultiSelectModel": "Player"}},
			regKey{base + `\YggdrasillZip.Extract\command`, map[string]string{"": q + ` --ctx-extract "%1"`}},
			regKey{base + `\YggdrasillZip.Open`, map[string]string{"MUIVerb": T("ctxOpen"), "Icon": exe, "MultiSelectModel": "Single"}},
			regKey{base + `\YggdrasillZip.Open\command`, map[string]string{"": q + ` --open "%1"`}},
		)
	}
	return keys
}

// topKeys er nøklene som fjernes (med alt under seg) når menyen slås av.
func topKeys() []string {
	var out []string
	for _, k := range contextKeys() {
		if !strings.HasSuffix(k.path, `\command`) {
			out = append(out, k.path)
		}
	}
	return out
}

func installContextMenu() error {
	for _, k := range contextKeys() {
		var h uintptr
		r, _, _ := pRegCreateKeyExW.Call(hkcu, uintptr(unsafe.Pointer(u16(k.path))), 0, 0, 0, 0x20006 /* KEY_WRITE */, 0, uintptr(unsafe.Pointer(&h)), 0)
		if r != 0 {
			return syscall.Errno(r)
		}
		for name, val := range k.values {
			data, _ := syscall.UTF16FromString(val)
			var np uintptr
			if name != "" {
				np = uintptr(unsafe.Pointer(u16(name)))
			}
			r, _, _ = pRegSetValueExW.Call(h, np, 0, 1 /* REG_SZ */, uintptr(unsafe.Pointer(&data[0])), uintptr(len(data)*2))
			if r != 0 {
				pRegCloseKey.Call(h)
				return syscall.Errno(r)
			}
		}
		pRegCloseKey.Call(h)
	}
	pSHChangeNotify.Call(0x08000000, 0, 0, 0) // SHCNE_ASSOCCHANGED
	return nil
}

func uninstallContextMenu() error {
	var firstErr error
	for _, k := range topKeys() {
		r, _, _ := pRegDeleteTreeW.Call(hkcu, uintptr(unsafe.Pointer(u16(k))))
		if r != 0 && r != 2 /* finnes ikke */ && firstErr == nil {
			firstErr = syscall.Errno(r)
		}
	}
	pSHChangeNotify.Call(0x08000000, 0, 0, 0)
	return firstErr
}

func contextMenuInstalled() bool {
	buf := make([]uint16, 1024)
	size := uint32(len(buf) * 2)
	r, _, _ := pRegGetValueW.Call(hkcu, uintptr(unsafe.Pointer(u16(`Software\Classes\*\shell\YggdrasillZip.Zip\command`))),
		0, 0x2 /* RRF_RT_REG_SZ */, 0, uintptr(unsafe.Pointer(&buf[0])), uintptr(unsafe.Pointer(&size)))
	return r == 0
}

// ---------- Kommandolinje ----------

var (
	startMode     string
	startList     []string
	collectMutex  uintptr
	collectHwnd   uintptr
	collectedMu   []string
	collectorProc = syscall.NewCallback(collectorWndProc)
)

func parseArgs(args []string) (mode string, paths []string) {
	for _, a := range args {
		switch a {
		case "--ctx-zip":
			mode = "zip"
		case "--ctx-extract":
			mode = "extract"
		case "--open":
			mode = "open"
		case updatedFlag:
			startedUpdated = true
		default:
			paths = append(paths, a)
		}
	}
	return
}

func collectorClass() *uint16 { return u16("YggdrasillZipCollector") }

// forwardToCollector: finnes det allerede et program som samler filer for
// samme handling, sender vi filene dit og avslutter (true).
func forwardToCollector(mode string, paths []string) bool {
	name := u16(`Local\YggdrasillZip.Collect.` + mode)
	h, _, err := pCreateMutexW.Call(0, 0, uintptr(unsafe.Pointer(name)))
	if h == 0 {
		return false
	}
	if !errors.Is(err, syscall.Errno(183)) { // ERROR_ALREADY_EXISTS: vi er først
		collectMutex = h
		return false
	}
	pCloseHandle.Call(h)
	for i := 0; i < 60; i++ {
		w, _, _ := pFindWindowW.Call(uintptr(unsafe.Pointer(collectorClass())), uintptr(unsafe.Pointer(u16(mode))))
		if w != 0 {
			for _, p := range paths {
				data, _ := syscall.UTF16FromString(p)
				cds := struct {
					dwData uintptr
					cbData uint32
					lpData uintptr
				}{1, uint32(len(data) * 2), uintptr(unsafe.Pointer(&data[0]))}
				send(w, 0x004A /* WM_COPYDATA */, 0, uintptr(unsafe.Pointer(&cds)))
			}
			return true
		}
		time.Sleep(50 * time.Millisecond)
	}
	return false
}

// startCollector lager et usynlig vindu som tar imot filer fra de andre
// programmene i et lite øyeblikk, og så starter jobben med alle sammen.
func startCollector(mode string, paths []string) {
	collectedMu = append([]string(nil), paths...)
	hinst, _, _ := pGetModuleHandleW.Call(0)
	wc := wndClassEx{lpfnWndProc: collectorProc, hInstance: hinst, lpszClassName: collectorClass()}
	wc.cbSize = uint32(unsafe.Sizeof(wc))
	pRegisterClassExW.Call(uintptr(unsafe.Pointer(&wc)))
	collectHwnd, _, _ = pCreateWindowExW.Call(0, uintptr(unsafe.Pointer(collectorClass())), uintptr(unsafe.Pointer(u16(mode))),
		wsPopup, 0, 0, 0, 0, 0, 0, hinst, 0)
	pSetTimer.Call(collectHwnd, 1, 500, 0)
}

func collectorWndProc(hwnd uintptr, m uint32, wp, lp uintptr) uintptr {
	switch m {
	case 0x004A: // WM_COPYDATA
		cds := (*struct {
			dwData uintptr
			cbData uint32
			lpData uintptr
		})(unsafe.Pointer(lp))
		if cds.dwData == 1 && cds.cbData >= 2 {
			s := unsafe.Slice((*uint16)(unsafe.Pointer(cds.lpData)), cds.cbData/2)
			collectedMu = append(collectedMu, syscall.UTF16ToString(s))
		}
		pSetTimer.Call(hwnd, 1, 500, 0) // vent litt til, det kan komme flere
		return 1
	case 0x0113: // WM_TIMER
		pKillTimer.Call(hwnd, 1)
		pDestroyWindow.Call(hwnd)
		collectHwnd = 0
		if collectMutex != 0 {
			pCloseHandle.Call(collectMutex)
			collectMutex = 0
		}
		post(hwndMain, wmAppStartArg, 1, 0)
		return 0
	}
	r, _, _ := pDefWindowProcW.Call(hwnd, uintptr(m), wp, lp)
	return r
}

func collected() []string { return collectedMu }
