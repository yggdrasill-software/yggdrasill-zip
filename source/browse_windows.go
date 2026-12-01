//go:build windows

package main

// Vinduet som viser innholdet i et arkiv, der man kan hente ut enkeltfiler.

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"time"
	"unsafe"
)

const (
	idBExtractSel = 301
	idBExtractAll = 302
	idBClose      = 303
	idBList       = 304
	idBOpenPDF    = 305

	lvmSetBkColor     = 0x1001
	lvmGetItemCount   = 0x1004
	lvmGetNextItem    = 0x100C
	lvmGetHeader      = 0x101F
	lvmSetTextColor   = 0x1024
	lvmSetTextBkColor = 0x1026
	lvmSetExtStyle    = 0x1036
	lvmInsertItemW    = 0x104D
	lvmInsertColumnW  = 0x1061
	lvmSetItemTextW   = 0x1074
	lvmSetColumnWidth = 0x101E

	wmSize      = 0x0005
	wmNotify    = 0x004E
	wmGetMinMax = 0x0024
)

type lvColumn struct {
	mask       uint32
	fmt        int32
	cx         int32
	pszText    *uint16
	cchTextMax int32
	iSubItem   int32
	iImage     int32
	iOrder     int32
	cxMin      int32
	cxDefault  int32
	cxIdeal    int32
}

type lvItem struct {
	mask       uint32
	iItem      int32
	iSubItem   int32
	state      uint32
	stateMask  uint32
	pszText    *uint16
	cchTextMax int32
	iImage     int32
	lParam     uintptr
	iIndent    int32
	iGroupID   int32
	cColumns   uint32
	puColumns  uintptr
	piColFmt   uintptr
	iGroup     int32
}

var br struct {
	hwnd, list   uintptr
	btns         []uintptr
	path, pw     string
	entries      []ArchiveEntry
	done         bool
	registered   bool
	extractNames []string // satt når brukeren valgte å pakke ut
	extractTo    string
	pdfExe       string // YggdrasillPDF.exe hvis den finnes, ellers tom
}

var tempDirs []string

func cleanupTemp() {
	for _, d := range tempDirs {
		os.RemoveAll(d)
	}
}

// cleanStaleTemp fjerner gamle midlertidige mapper fra tidligere kjøringer
// (f.eks. hvis en fil fortsatt var åpen i et annet program da vi avsluttet).
func cleanStaleTemp() {
	dirs, _ := filepath.Glob(filepath.Join(os.TempDir(), "Yggdrasill-*"))
	for _, d := range dirs {
		if st, err := os.Lstat(d); err == nil && st.IsDir() && time.Since(st.ModTime()) > 24*time.Hour {
			os.RemoveAll(d)
		}
	}
}

// isRunnable sier om fila er et program eller skript som Windows kjører når den åpnes.
func isRunnable(name string) bool {
	switch strings.ToLower(filepath.Ext(strings.TrimRight(name, " ."))) {
	case ".exe", ".com", ".scr", ".pif", ".bat", ".cmd", ".ps1", ".psm1", ".vbs", ".vbe", ".js", ".jse",
		".wsf", ".wsh", ".hta", ".msi", ".msp", ".msix", ".appx", ".lnk", ".url", ".reg", ".cpl", ".jar",
		".scf", ".inf", ".application", ".appref-ms", ".gadget", ".msc", ".xll", ".chm", ".iso", ".img", ".vhd", ".vhdx":
		return true
	}
	return false
}

func humanSize(n int64) string {
	switch {
	case n < 1024:
		return fmt.Sprintf("%d B", n)
	case n < 1024*1024:
		return fmt.Sprintf("%.1f KB", float64(n)/1024)
	case n < 1024*1024*1024:
		return fmt.Sprintf("%.1f MB", float64(n)/1024/1024)
	default:
		return fmt.Sprintf("%.2f GB", float64(n)/1024/1024/1024)
	}
}

func openBrowser(p string) {
	pw, ok := askZipPassword(p)
	if !ok {
		return
	}
	entries, err := ListArchive(p, pw)
	if err != nil {
		msgBox(err.Error(), mbOK|mbIconError)
		return
	}
	rememberRecent(p)
	br.path, br.pw, br.entries, br.done = p, pw, entries, false
	br.extractNames, br.extractTo = nil, ""

	hinst, _, _ := pGetModuleHandleW.Call(0)
	cls := u16("YggdrasillZipBrowse")
	if !br.registered {
		cursor, _, _ := pLoadCursorW.Call(0, 32512)
		wc := wndClassEx{lpfnWndProc: syscall.NewCallback(browseProc), hInstance: hinst, hCursor: cursor, lpszClassName: cls}
		wc.cbSize = uint32(unsafe.Sizeof(wc))
		pRegisterClassExW.Call(uintptr(unsafe.Pointer(&wc)))
		br.registered = true
	}
	w, h := scale(680), scale(480)
	var mr rect
	pGetWindowRect.Call(hwndMain, uintptr(unsafe.Pointer(&mr)))
	x, y := mr.left+(mr.right-mr.left-w)/2, mr.top+(mr.bottom-mr.top-h)/2
	if y < 0 {
		y = 0
	}
	title := filepath.Base(p) + " – Yggdrasill Zip"
	br.hwnd, _, _ = pCreateWindowExW.Call(0, uintptr(unsafe.Pointer(cls)), uintptr(unsafe.Pointer(u16(title))),
		0x00CF0000 /* WS_OVERLAPPEDWINDOW */, uintptr(x), uintptr(y), uintptr(w), uintptr(h), hwndMain, 0, hinst, 0)
	b := br.hwnd

	br.list = createIn(b, 0, "SysListView32", "", wsChild|wsVisible|wsTabStop|0x1|0x8 /* LVS_REPORT|LVS_SHOWSELALWAYS */, 12, 12, 600, 380, idBList)
	send(br.list, lvmSetExtStyle, 0x20|0x10000, 0x20|0x10000) // FULLROWSELECT|DOUBLEBUFFER
	cols := []struct {
		key   string
		width int32
		fmt   int32
	}{{"colName", 400, 0}, {"colSize", 100, 1}, {"colModified", 140, 0}}
	for i, c := range cols {
		col := lvColumn{mask: 0x1 | 0x2 | 0x4, fmt: c.fmt, cx: scale(c.width), pszText: u16(T(c.key))} // FMT|WIDTH|TEXT
		send(br.list, lvmInsertColumnW, uintptr(i), uintptr(unsafe.Pointer(&col)))
	}
	for i, e := range entries {
		name := visibleName(strings.TrimSuffix(e.Name, "/"))
		name = strings.ReplaceAll(name, "/", `\`)
		if e.IsDir {
			name += `\`
		}
		it := lvItem{mask: 0x1 | 0x4 /* TEXT|PARAM */, iItem: int32(i), pszText: u16(name), lParam: uintptr(i)}
		idx := send(br.list, lvmInsertItemW, 0, uintptr(unsafe.Pointer(&it)))
		size := ""
		if !e.IsDir {
			size = humanSize(e.Size)
		}
		mod := ""
		if !e.Modified.IsZero() {
			mod = e.Modified.Local().Format("2006-01-02 15:04")
		}
		for col, txt := range map[int32]string{1: size, 2: mod} {
			sub := lvItem{iSubItem: col, pszText: u16(txt)}
			send(br.list, lvmSetItemTextW, idx, uintptr(unsafe.Pointer(&sub)))
		}
	}
	br.btns = nil
	if exe, err := os.Executable(); err == nil {
		br.pdfExe = FindPDFExe(filepath.Dir(exe))
	}
	if br.pdfExe != "" {
		w := textWidth(T("btnOpenInPdf"), fontNormal)*96/dpi + 32
		br.btns = append(br.btns, ownerButton(b, kindButton, T("btnOpenInPdf"), 0, 0, w, 36, idBOpenPDF))
	}
	br.btns = append(br.btns,
		ownerButton(b, kindButton, T("btnExtractSel"), 0, 0, 170, 36, idBExtractSel),
		ownerButton(b, kindButton, T("btnExtractAll"), 0, 0, 150, 36, idBExtractAll),
		ownerButton(b, kindButton, T("btnClose"), 0, 0, 110, 36, idBClose),
	)
	themeBrowser()
	layoutBrowser()

	pEnableWindow.Call(hwndMain, 0)
	pShowWindow.Call(b, 1)
	pSetFocus.Call(br.list)

	var m msg
	for !br.done {
		r, _, _ := pGetMessageW.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0)
		if int32(r) <= 0 {
			pPostQuitMessage.Call(0)
			break
		}
		if ok, _, _ := pIsDialogMessageW.Call(b, uintptr(unsafe.Pointer(&m))); ok != 0 {
			continue
		}
		pTranslateMessage.Call(uintptr(unsafe.Pointer(&m)))
		pDispatchMessageW.Call(uintptr(unsafe.Pointer(&m)))
	}
	for _, h := range br.btns {
		delete(kinds, h)
	}
	if br.extractTo != "" {
		startExtractSelected(br.path, br.pw, br.extractNames, br.extractTo)
	}
}

func themeBrowser() {
	setDarkTitleBar(br.hwnd, isDark)
	header := send(br.list, lvmGetHeader, 0, 0)
	if isDark {
		pSetWindowTheme.Call(br.list, uintptr(unsafe.Pointer(u16("DarkMode_Explorer"))), 0)
		pSetWindowTheme.Call(header, uintptr(unsafe.Pointer(u16("DarkMode_ItemsView"))), 0)
	} else {
		pSetWindowTheme.Call(br.list, uintptr(unsafe.Pointer(u16("Explorer"))), 0)
		pSetWindowTheme.Call(header, uintptr(unsafe.Pointer(u16("ItemsView"))), 0)
	}
	send(br.list, lvmSetBkColor, 0, colorref(pal.panel))
	send(br.list, lvmSetTextBkColor, 0, colorref(pal.panel))
	send(br.list, lvmSetTextColor, 0, colorref(pal.text))
	redrawAll(br.hwnd)
}

func layoutBrowser() {
	var r rect
	pGetClientRect.Call(br.hwnd, uintptr(unsafe.Pointer(&r)))
	m, bh := scale(12), scale(36)
	pSetWindowPos.Call(br.list, 0, uintptr(m), uintptr(m), uintptr(r.right-2*m), uintptr(r.bottom-3*m-bh), 0x4|0x10)
	x := r.right - m
	for i := len(br.btns) - 1; i >= 0; i-- {
		var wr rect
		pGetWindowRect.Call(br.btns[i], uintptr(unsafe.Pointer(&wr)))
		w := wr.right - wr.left
		x -= w
		pSetWindowPos.Call(br.btns[i], 0, uintptr(x), uintptr(r.bottom-m-bh), 0, 0, 0x1|0x4|0x10)
		x -= scale(8)
	}
	pInvalidateRect.Call(br.hwnd, 0, 1)
}

func selectedEntries() []ArchiveEntry {
	var out []ArchiveEntry
	i := int(-1)
	for {
		r := send(br.list, lvmGetNextItem, uintptr(i), 0x2 /* LVNI_SELECTED */)
		if int32(r) < 0 {
			break
		}
		i = int(int32(r))
		it := lvItem{mask: 0x4, iItem: int32(i)}
		send(br.list, 0x104B /* LVM_GETITEMW */, 0, uintptr(unsafe.Pointer(&it)))
		out = append(out, br.entries[it.lParam])
	}
	return out
}

func browseClose() {
	br.done = true
	pEnableWindow.Call(hwndMain, 1)
	pDestroyWindow.Call(br.hwnd)
	pSetForegroundWin.Call(hwndMain)
}

func browseExtract(all bool) {
	var names []string
	if !all {
		for _, e := range selectedEntries() {
			names = append(names, e.Name)
		}
		if len(names) == 0 {
			return
		}
	}
	dir := pickFolderOwner(br.hwnd, T("dlgExtractTo"))
	if dir == "" {
		return
	}
	if all {
		dir = UniquePath(filepath.Join(dir, ArchiveBaseName(br.path)), true)
		names = nil
	}
	br.extractNames, br.extractTo = names, dir
	browseClose()
}

// openEntry pakker ut én fil til en midlertidig mappe og åpner den.
func browseOpenSelected() {
	sel := selectedEntries()
	if len(sel) != 1 || sel[0].IsDir {
		return
	}
	// Programmer og skript fra et arkiv kan være skadelige: spør først.
	if isRunnable(sel[0].Name) {
		if msgBoxOwner(br.hwnd, T("openRunWarn", visibleName(filepath.Base(sel[0].Name))), mbYesNo|mbIconWarning) != idYes {
			return
		}
	}
	tmp, err := os.MkdirTemp("", "Yggdrasill-")
	if err != nil {
		msgBoxOwner(br.hwnd, err.Error(), mbOK|mbIconError)
		return
	}
	tempDirs = append(tempDirs, tmp)
	cursor, _, _ := pLoadCursorW.Call(0, 32514) // IDC_WAIT
	old, _, _ := user32.NewProc("SetCursor").Call(cursor)
	err = ExtractArchive(br.path, tmp, br.pw, []string{sel[0].Name}, nil)
	user32.NewProc("SetCursor").Call(old)
	if err != nil {
		msgBoxOwner(br.hwnd, err.Error(), mbOK|mbIconError)
		return
	}
	target := filepath.Join(append([]string{tmp}, safeParts(sel[0].Name)...)...)
	if br.pdfExe != "" && IsPDFName(sel[0].Name) {
		openInPDF(target)
		return
	}
	pShellExecuteW.Call(br.hwnd, uintptr(unsafe.Pointer(u16("open"))), uintptr(unsafe.Pointer(u16(target))), 0, uintptr(unsafe.Pointer(u16(filepath.Dir(target)))), 1)
}

func browseProc(hwnd uintptr, m uint32, wp, lp uintptr) uintptr {
	if r, ok := handleColors(hwnd, m, wp, lp); ok {
		return r
	}
	switch m {
	case wmSize:
		if br.list != 0 {
			layoutBrowser()
		}
		return 0
	case wmGetMinMax:
		mmi := (*[10]int32)(unsafe.Pointer(lp)) // MINMAXINFO: ptMinTrackSize er nr. 6 og 7
		mmi[6], mmi[7] = scale(520), scale(300)
		return 0
	case wmNotify:
		hdr := (*struct {
			hwndFrom uintptr
			idFrom   uintptr
			code     int32
		})(unsafe.Pointer(lp))
		if hdr.hwndFrom == br.list && hdr.code == -114 { // LVN_ITEMACTIVATE
			browseOpenSelected()
		}
		return 0
	case wmCommand:
		id, code := wp&0xFFFF, (wp>>16)&0xFFFF
		if code != bnClicked {
			return 0
		}
		switch id {
		case idBExtractSel:
			browseExtract(false)
		case idBExtractAll:
			browseExtract(true)
		case idBOpenPDF:
			browseOpenInPDF()
		case idOK: // Enter i listen
			browseOpenSelected()
		case idBClose, idCancel:
			browseClose()
		}
		return 0
	case wmClose:
		browseClose()
		return 0
	}
	r, _, _ := pDefWindowProcW.Call(hwnd, uintptr(m), wp, lp)
	return r
}

func startExtractSelected(p, pw string, names []string, dest string) {
	openAfter = true
	doneKey = "done"
	base := filepath.Base(p)
	setStatus(func() string { return T("statusUnzipping", base) })
	runJob(func() (string, error) {
		return dest, ExtractArchive(p, dest, pw, names, progressFn())
	})
}

// browseOpenInPDF åpner den valgte PDF-filen i Yggdrasill PDF.
func browseOpenInPDF() {
	sel := selectedEntries()
	if len(sel) != 1 || sel[0].IsDir || !IsPDFName(sel[0].Name) {
		msgBoxOwner(br.hwnd, T("pdfSelectOne"), mbOK|0x40)
		return
	}
	browseOpenSelected() // pakker ut til en midlertidig mappe og åpner i Yggdrasill PDF
}

// openInPDF starter Yggdrasill PDF med filen.
func openInPDF(file string) {
	pShellExecuteW.Call(br.hwnd, uintptr(unsafe.Pointer(u16("open"))), uintptr(unsafe.Pointer(u16(br.pdfExe))),
		uintptr(unsafe.Pointer(u16(`"`+file+`"`))), uintptr(unsafe.Pointer(u16(filepath.Dir(br.pdfExe)))), 1)
}
