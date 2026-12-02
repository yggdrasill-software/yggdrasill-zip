//go:build windows

package main

// Vinduet til Yggdrasill Zip, skrevet direkte mot Windows-API-et uten
// tredjepartsbiblioteker. Alle knapper tegnes selv, slik at lys og mørk
// modus ser riktig ut.

import (
	"fmt"
	"golang.org/x/sys/windows"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"unicode/utf16"
	"unsafe"
)

func init() { runtime.LockOSThread() }

const (
	wmAppStatus   = wmApp + 1
	wmAppDone     = wmApp + 2
	wmAppStartArg = wmApp + 3
	wmAppProgress = wmApp + 4

	idZipFiles  = 101
	idZipFolder = 102
	idUnzip     = 103
	idShow      = 104
	idDrop      = 105
	idPassword  = 106
	idProtect   = 107
	idLang      = 108
	idTheme     = 109
	idProgress  = 110
	idBrowse    = 111
	idSplit     = 112
	idSplitSize = 113
	idContext   = 114
	idFormat    = 130

	idOK     = 1
	idCancel = 2
	idShowPw = 201

	menuLangBase  = 1000
	menuThemeBase = 2000
	menuSizeBase  = 3000
	menuFmtBase   = 4000
)

var formatNames = []string{"zip", "7z"}

var themeNames = []string{"light", "dark", "system"}

// ---------- Farger ----------

type palette struct {
	bg, panel, border, text, subtext, btn, btnPressed, btnBorder, accent, disabled, track, editBg uint32
}

var (
	lightPal = palette{bg: 0xF3F3F3, panel: 0xFFFFFF, border: 0xBDBDBD, text: 0x1B1B1B, subtext: 0x5E5E5E,
		btn: 0xFDFDFD, btnPressed: 0xE4E4E4, btnBorder: 0xC9C9C9, accent: 0x2E7D4F, disabled: 0xA3A3A3,
		track: 0xDDDDDD, editBg: 0xFFFFFF}
	darkPal = palette{bg: 0x202020, panel: 0x2B2B2B, border: 0x5A5A5A, text: 0xF2F2F2, subtext: 0xB0B0B0,
		btn: 0x2F2F2F, btnPressed: 0x3D3D3D, btnBorder: 0x4C4C4C, accent: 0x5CBF85, disabled: 0x6E6E6E,
		track: 0x3A3A3A, editBg: 0x2B2B2B}
)

// ---------- Tilstand ----------
// Alt GUI-arbeid skjer i hovedtråden; jobbene kjører i en goroutine
// og snakker med vinduet via PostMessage.

type ctlKind int

const (
	kindButton ctlKind = iota
	kindCheck
	kindLang
	kindTheme
	kindDrop
	kindProgress
	kindDropdown // knapp med tekst og en liten pil (størrelse på deler)
)

var (
	hwndMain, hwndDrop, hwndStatus, hwndProgress, hwndShow, hwndTitle uintptr
	chkProtect, chkSplit, chkContext, btnSplitSize, btnFormat         uintptr
	jobParts                                                          int       // antall deler i siste pakking
	jobFiles                                                          []string  // filene siste pakking laget (til «Del»)
	buttons                                                           []uintptr // låses mens en jobb kjører
	kinds                                                                       = map[uintptr]ctlKind{}
	checked                                                                     = map[uintptr]bool{}
	dpi                                                               int32     = 96
	fontNormal, fontBig, fontBold                                     uintptr

	cfg                          settings
	cfgPath                      string
	isDark                       bool
	pal                          = lightPal
	bgBrush, panelBrush, edBrush uintptr
	flagBitmaps                  = map[string]uintptr{}
	progressPos                  int // 0..1000

	statusFn func() string // statusteksten, regnes ut på nytt når språket byttes

	mu          sync.Mutex
	asyncStatus func() string
	resultPath  string // det "Vis i Utforsker" skal peke på
	jobErr      error
	openAfter   bool   // åpne mappen automatisk etter utpakking
	doneKey     string // teksten foran resultatet når jobben er ferdig
	// Hva som skal inn i «Nylige filer» når jobben har gått bra: arkivene i
	// recentAfter (pakket ut o.l.), eller resultatet selv (et nytt arkiv).
	recentAfter  []string
	recentResult bool
	busy         atomic.Bool
	cancelJob    atomic.Bool
	closingWhen  atomic.Bool
)

func scale(v int32) int32 { return v * dpi / 96 }

func msgBoxOwner(owner uintptr, text string, flags uintptr) int {
	return themedBox(owner, text, flags)
}

func msgBox(text string, flags uintptr) int { return msgBoxOwner(hwndMain, text, flags) }

func setStatus(f func() string) {
	statusFn = f
	setText(hwndStatus, f())
}

func setStatusAsync(f func() string) {
	mu.Lock()
	asyncStatus = f
	mu.Unlock()
	post(hwndMain, wmAppStatus, 0, 0)
}

func create(ex uint32, class, text string, style uint32, x, y, w, h int32, id uintptr) uintptr {
	return createIn(hwndMain, ex, class, text, style, x, y, w, h, id)
}

func createIn(parent uintptr, ex uint32, class, text string, style uint32, x, y, w, h int32, id uintptr) uintptr {
	hinst, _, _ := pGetModuleHandleW.Call(0)
	r, _, _ := pCreateWindowExW.Call(uintptr(ex), uintptr(unsafe.Pointer(u16(class))), uintptr(unsafe.Pointer(u16(text))),
		uintptr(style), uintptr(scale(x)), uintptr(scale(y)), uintptr(scale(w)), uintptr(scale(h)), parent, id, hinst, 0)
	send(r, wmSetFont, fontNormal, 1)
	return r
}

// ownerButton lager en knapp vi tegner selv.
func ownerButton(parent uintptr, kind ctlKind, text string, x, y, w, h int32, id uintptr) uintptr {
	b := createIn(parent, 0, "BUTTON", text, wsChild|wsVisible|wsTabStop|bsOwnerDraw, x, y, w, h, id)
	kinds[b] = kind
	return b
}

// ---------- Oppstart ----------

func main() {
	pCoInitializeEx.Call(0, 0x2)              // STA, trengs av mappevelgeren
	icc := struct{ size, icc uint32 }{8, 0x1} // ICC_LISTVIEW_CLASSES
	windows.NewLazySystemDLL("comctl32.dll").NewProc("InitCommonControlsEx").Call(uintptr(unsafe.Pointer(&icc)))

	cfgPath = settingsPath()
	// Fantes innstillingene fra før? Da er dette en oppdatering, ikke aller første start.
	existingUser := false
	for _, p := range append([]string{cfgPath}, legacySettingsPaths()...) {
		if _, err := os.Stat(p); p != "" && err == nil {
			existingUser = true
		}
	}
	cfg = loadSettingsMigrating(cfgPath, legacySettingsPaths())
	if !cfg.FavoritesSet {
		ensureFavorites(&cfg) // Nedlastinger som forslag første gang
		saveCfg()
	}
	setLanguage(cfg.Language)
	if cfg.Language != "" && cfg.Language != langCode() {
		// Språket finnes ikke lenger (bare engelsk og norsk fra 1.8.1): bruk engelsk.
		cfg.Language = langCode()
		saveCfg()
	}

	// Startet fra høyreklikk-menyen? Da samles alle valgte filer først
	// (Windows starter ett program per fil).
	mode, startPaths := parseArgs(os.Args[1:])
	if mode == "zip" || mode == "extract" {
		if forwardToCollector(mode, startPaths) {
			return
		}
	}
	defer cleanupTemp()
	// Krasjer programmet, skriver Go feilen hit (bare lokalt). Neste gang tilbys den sendt.
	prevCrash := ""
	if cfgPath != "" {
		prevCrash = startCrashCapture(crashFile(filepath.Dir(cfgPath), "YggdrasillZip"))
	}

	hdc, _, _ := pGetDC.Call(0)
	d, _, _ := pGetDeviceCaps.Call(hdc, 90) // LOGPIXELSY
	pReleaseDC.Call(0, hdc)
	if d > 0 {
		dpi = int32(d)
	}
	// Litt større tekst og knapper enn Windows' standard, så det er lett å lese.
	// Blir vinduet for høyt for skjermen, brukes vanlig størrelse.
	sysDpi := dpi
	dpi = dpi * uiZoom / 100
	if fh, _, _ := pGetSystemMetrics.Call(17); fh > 0 && scale(baseH)+scale(40) > int32(fh) { // SM_CYFULLSCREEN
		dpi = sysDpi
	}
	mkFont := func(pt int32, weight int32) uintptr {
		h := -(pt * dpi / 72)
		r, _, _ := pCreateFontW.Call(uintptr(h), 0, 0, 0, uintptr(weight), 0, 0, 0, 1, 0, 0, 5, 0, uintptr(unsafe.Pointer(u16("Segoe UI"))))
		return r
	}
	fontNormal = mkFont(9, 400)
	fontBig = mkFont(12, 400)
	fontBold = mkFont(11, 600)

	hinst, _, _ := pGetModuleHandleW.Call(0)
	cursor, _, _ := pLoadCursorW.Call(0, 32512) // IDC_ARROW
	smX, _, _ := pGetSystemMetrics.Call(49)
	smY, _, _ := pGetSystemMetrics.Call(50)
	bigX, _, _ := pGetSystemMetrics.Call(11)
	bigY, _, _ := pGetSystemMetrics.Call(12)
	iconBig, _, _ := pLoadImageW.Call(hinst, uintptr(unsafe.Pointer(u16("APP"))), 1, bigX, bigY, 0)
	iconSm, _, _ := pLoadImageW.Call(hinst, uintptr(unsafe.Pointer(u16("APP"))), 1, smX, smY, 0)

	className := u16("YggdrasillZipWindow")
	wc := wndClassEx{
		lpfnWndProc:   syscall.NewCallback(wndProc),
		hInstance:     hinst,
		hIcon:         iconBig,
		hCursor:       cursor,
		lpszClassName: className,
		hIconSm:       iconSm,
	}
	wc.cbSize = uint32(unsafe.Sizeof(wc))
	pRegisterClassExW.Call(uintptr(unsafe.Pointer(&wc)))

	resolveTheme()

	style := uint32(wsCaption | wsSysMenu | wsMinimizeBox | wsMaximizeBox | wsThickFrame | wsClipChildren)
	r := rect{0, 0, scale(baseW), scale(baseH)}
	pAdjustWindowRectEx.Call(uintptr(unsafe.Pointer(&r)), uintptr(style), 0, 0x10)
	w, h := r.right-r.left, r.bottom-r.top
	sw, _, _ := pGetSystemMetrics.Call(0)
	sh, _, _ := pGetSystemMetrics.Call(1)
	x, y := (int32(sw)-w)/2, (int32(sh)-h)/2

	hwndMain, _, _ = pCreateWindowExW.Call(0x10, uintptr(unsafe.Pointer(className)), uintptr(unsafe.Pointer(u16("Yggdrasill Zip"))),
		uintptr(style), uintptr(x), uintptr(y), uintptr(w), uintptr(h), 0, 0, hinst, 0)

	hwndTitle = create(0, "STATIC", "Yggdrasill Zip", wsChild|wsVisible|ssNoPrefix, 16, 15, 112, 26, 0)
	send(hwndTitle, wmSetFont, fontBold, 1)
	ownerButton(hwndMain, kindLang, "", 180, 12, 160, 30, idLang)
	// Utseende, høyreklikk-meny og utpakkingsmappe ligger under «⚙ Innstillinger».
	btnSettings = ownerButton(hwndMain, kindButton, "", 346, 12, 158, 30, idSettings)

	hwndDrop = create(0, "STATIC", "", wsChild|wsVisible|ssOwnerDraw, 16, 54, 488, 180, idDrop)
	kinds[hwndDrop] = kindDrop
	chkProtect = ownerButton(hwndMain, kindCheck, "", 16, 304, 488, 26, idProtect)
	chkSplit = ownerButton(hwndMain, kindCheck, "", 16, 332, 300, 26, idSplit)
	btnSplitSize = ownerButton(hwndMain, kindDropdown, "", 200, 330, 96, 30, idSplitSize)
	btnFormat = ownerButton(hwndMain, kindDropdown, "", 384, 302, 120, 30, idFormat)
	buttons = []uintptr{
		ownerButton(hwndMain, kindButton, "", 16, 246, 92, 48, idZipFiles),
		ownerButton(hwndMain, kindButton, "", 115, 246, 92, 48, idZipFolder),
		ownerButton(hwndMain, kindButton, "", 214, 246, 92, 48, idUnzip),
		ownerButton(hwndMain, kindButton, "", 313, 246, 92, 48, idBrowse),
		ownerButton(hwndMain, kindButton, "", 412, 246, 92, 48, idPassword),
		chkProtect, chkSplit, btnSplitSize, btnFormat,
	}
	hwndProgress = create(0, "STATIC", "", wsChild|wsVisible|ssOwnerDraw, 16, 372, 488, 8, idProgress)
	kinds[hwndProgress] = kindProgress
	hwndStatus = create(0, "STATIC", "", wsChild|wsVisible|ssLeft|ssNoPrefix|ssPathEllipsis, 16, 396, 222, 20, 0)
	hwndShow = ownerButton(hwndMain, kindButton, "", 374, 386, 130, 38, idShow)
	btnShare = ownerButton(hwndMain, kindButton, "", 246, 386, 120, 38, idShare)
	btnFeedback = ownerButton(hwndMain, kindButton, "", 16, 434, 160, 30, idFeedback)
	btnAbout = ownerButton(hwndMain, kindButton, "", 184, 434, 100, 30, idAbout)
	btnUpdate = ownerButton(hwndMain, kindButton, "", 344, 434, 160, 30, idUpdate)
	createQuickPanel()
	if contextMenuInstalled() {
		installContextMenu() // oppdaterer stien hvis programmet er flyttet
	}
	pEnableWindow.Call(hwndShow, 0)
	pEnableWindow.Call(btnShare, 0)
	pDragAcceptFiles.Call(hwndMain, 1)

	statusFn = func() string { return T("ready") }
	applyTexts()
	applyTheme()

	pShowWindow.Call(hwndMain, 1)
	pUpdateWindow.Call(hwndMain)
	startupUpdate() // går bare på nett hvis brukeren selv har huket av for det
	if prevCrash != "" {
		offerCrashReport(prevCrash)
	}
	// Er programmet flyttet, pekes standardprogram-registreringen og snarveiene hit.
	refreshAppSetup(zipIdentity())
	// Oppdatert siden sist: «Hva er nytt» én gang (ikke ved aller første start).
	// Ikke når programmet er startet fra høyreklikk-menyen for å pakke/pakke ut.
	if mode != "zip" && mode != "extract" {
		newsAtStartup(existingUser)
	}
	// Første gang (og ikke startet med en fil): velkomstvinduet med de viktigste valgene.
	if !cfg.SetupDone && mode == "" && len(startPaths) == 0 {
		if !existingUser { // helt ny bruker: anbefalt valg er på (kan slås av i vinduet)
			cfg.AutoUpdate = true
			saveCfg()
		}
		openWelcome()
	}

	// Startet med filer som argument (dratt inn på ikonet, "Send til" eller høyreklikk)?
	switch {
	case mode == "zip" || mode == "extract":
		startCollector(mode, startPaths)
	case len(startPaths) > 0:
		post(hwndMain, wmAppStartArg, 0, 0)
	}
	startMode, startList = mode, startPaths

	var m msg
	for {
		r, _, _ := pGetMessageW.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0)
		if int32(r) <= 0 {
			break
		}
		if fb.hwnd != 0 {
			if ok, _, _ := pIsDialogMessageW.Call(fb.hwnd, uintptr(unsafe.Pointer(&m))); ok != 0 {
				continue
			}
		}
		if upd.hwnd != 0 {
			if ok, _, _ := pIsDialogMessageW.Call(upd.hwnd, uintptr(unsafe.Pointer(&m))); ok != 0 {
				continue
			}
		}
		if about.hwnd != 0 {
			if ok, _, _ := pIsDialogMessageW.Call(about.hwnd, uintptr(unsafe.Pointer(&m))); ok != 0 {
				continue
			}
		}
		if news.hwnd != 0 {
			if ok, _, _ := pIsDialogMessageW.Call(news.hwnd, uintptr(unsafe.Pointer(&m))); ok != 0 {
				continue
			}
		}
		if sets.hwnd != 0 {
			if ok, _, _ := pIsDialogMessageW.Call(sets.hwnd, uintptr(unsafe.Pointer(&m))); ok != 0 {
				continue
			}
		}
		if ok, _, _ := pIsDialogMessageW.Call(hwndMain, uintptr(unsafe.Pointer(&m))); ok != 0 {
			continue
		}
		pTranslateMessage.Call(uintptr(unsafe.Pointer(&m)))
		pDispatchMessageW.Call(uintptr(unsafe.Pointer(&m)))
	}
}

// applyTexts setter all tekst på valgt språk.
func applyTexts() {
	keys := []string{"btnZipFiles", "btnZipFolder", "btnUnzip", "btnBrowse", "btnPassword"}
	for i, k := range keys {
		setText(buttons[i], T(k))
	}
	setText(chkProtect, T("chkProtect"))
	setText(chkSplit, T("chkSplit"))
	setText(btnSplitSize, sizeLabel(cfg.SplitMB))
	setText(hwndShow, T("btnShow"))
	setText(btnShare, T("btnShare"))
	setText(btnFeedback, T("btnFeedback"))
	fw := textWidth(T("btnFeedback"), fontNormal) + scale(32)
	if fw < scale(130) {
		fw = scale(130)
	}
	pSetWindowPos.Call(btnFeedback, 0, 0, 0, uintptr(fw), uintptr(scale(30)), 0x2|0x4|0x10)
	feedbackApplyLanguage()
	updateApplyLanguage()
	aboutApplyLanguage()
	newsApplyLanguage()
	quickApplyLanguage()
	settingsApplyLanguage()
	// Størrelsesknappen plasseres rett etter teksten «Del opp i biter på».
	w := textWidth(T("chkSplit"), fontNormal) + scale(1+18+9+12)
	pSetWindowPos.Call(chkSplit, 0, 0, 0, uintptr(w), uintptr(scale(26)), 0x2|0x4|0x10) // NOMOVE|NOZORDER|NOACTIVATE
	pSetWindowPos.Call(btnSplitSize, 0, uintptr(scale(16)+w), uintptr(yy(330)), 0, 0, 0x1|0x4|0x10)
	layoutFormat()
	if contextMenuInstalled() {
		installContextMenu() // tekstene i høyreklikk-menyen følger språket
	}
	setText(hwndStatus, statusFn())
	redrawAll(hwndMain)
}

func textWidth(s string, font uintptr) int32 {
	hdc, _, _ := pGetDC.Call(hwndMain)
	of, _, _ := pSelectObject.Call(hdc, font)
	r := rect{}
	pDrawTextW.Call(hdc, uintptr(unsafe.Pointer(u16(s))), ^uintptr(0), uintptr(unsafe.Pointer(&r)), dtSingleLine|dtCalcRect|dtNoPrefix)
	pSelectObject.Call(hdc, of)
	pReleaseDC.Call(hwndMain, hdc)
	return r.right - r.left
}

func sizeLabel(mb int) string {
	if mb >= 1000 {
		return fmt.Sprintf("%d GB", mb/1000)
	}
	return fmt.Sprintf("%d MB", mb)
}

func showSizeMenu(anchor uintptr) {
	var items []menuEntry
	for i, mb := range splitSizesMB {
		items = append(items, menuEntry{id: menuSizeBase + i, text: sizeLabel(mb), checked: cfg.SplitMB == mb, radio: true})
	}
	if i := popupMenu(anchor, items) - menuSizeBase; i >= 0 && i < len(splitSizesMB) {
		cfg.SplitMB = splitSizesMB[i]
		saveCfg()
		setText(btnSplitSize, sizeLabel(cfg.SplitMB))
		pInvalidateRect.Call(btnSplitSize, 0, 1)
		if !checked[chkSplit] { // å velge størrelse betyr at man vil dele opp
			checked[chkSplit] = true
			pInvalidateRect.Call(chkSplit, 0, 1)
		}
	}
}

// layoutFormat setter formatknappen («Format: zip») helt til høyre på linjen
// med passord-avkrysningen, og gjør avkrysningen akkurat bred nok.
func layoutFormat() {
	setText(btnFormat, T("fmtButton", cfg.Format))
	fw := textWidth(T("fmtButton", "zip"), fontNormal) + scale(10+22+4)
	right := scale(504)
	pSetWindowPos.Call(btnFormat, 0, uintptr(right-fw), uintptr(yy(302)), uintptr(fw), uintptr(scale(30)), 0x4|0x10)
	pw := textWidth(T("chkProtect"), fontNormal) + scale(1+18+9+4)
	if maxW := right - fw - scale(16+8); pw > maxW {
		pw = maxW
	}
	pSetWindowPos.Call(chkProtect, 0, 0, 0, uintptr(pw), uintptr(scale(26)), 0x2|0x4|0x10)
	pInvalidateRect.Call(btnFormat, 0, 1)
}

func showFormatMenu(anchor uintptr) {
	var items []menuEntry
	for i, f := range formatNames {
		items = append(items, menuEntry{id: menuFmtBase + i, text: T(formatKey(f)), checked: cfg.Format == f, radio: true})
	}
	if i := popupMenu(anchor, items) - menuFmtBase; i >= 0 && i < len(formatNames) {
		cfg.Format = formatNames[i]
		saveCfg()
		layoutFormat()
	}
}

func formatKey(f string) string {
	if f == "7z" {
		return "fmt7z"
	}
	return "fmtZip"
}

// newArchiveName foreslår navn på arkivet i valgt format.
func newArchiveName(first string) string { return DefaultArchiveName(first, cfg.Format) }

func redrawAll(h uintptr) {
	pRedrawWindow.Call(h, 0, 0, 0x1|0x4|0x80|0x100) // INVALIDATE|ERASE|ALLCHILDREN|UPDATENOW
}

// ---------- Tema ----------

func resolveTheme() {
	switch cfg.Theme {
	case "dark":
		isDark = true
	case "light":
		isDark = false
	default:
		isDark = systemUsesDark()
	}
	pal = lightPal
	if isDark {
		pal = darkPal
	}
	for _, b := range []*uintptr{&bgBrush, &panelBrush, &edBrush} {
		if *b != 0 {
			pDeleteObject.Call(*b)
		}
	}
	bgBrush, _, _ = pCreateSolidBr.Call(colorref(pal.bg))
	panelBrush, _, _ = pCreateSolidBr.Call(colorref(pal.panel))
	edBrush, _, _ = pCreateSolidBr.Call(colorref(pal.editBg))
}

func applyTheme() {
	resolveTheme()
	setDarkMenus(isDark)
	setDarkTitleBar(hwndMain, isDark)
	if pwd.hwnd != 0 && !pwd.done {
		themeDialog()
	}
	feedbackApplyTheme()
	updateApplyTheme()
	aboutApplyTheme()
	newsApplyTheme()
	quickApplyTheme()
	settingsApplyTheme()
	redrawAll(hwndMain)
}

func saveCfg() { saveSettings(cfgPath, cfg) }

// ---------- Flagg ----------

func flagBitmap(code string) uintptr {
	if b, ok := flagBitmaps[code]; ok {
		return b
	}
	w, h := int(scale(21)), int(scale(14))
	img := RenderFlag(code, w, h)
	bi := struct {
		hdr  bitmapInfoHeader
		cols [4]byte
	}{hdr: bitmapInfoHeader{biWidth: int32(w), biHeight: -int32(h), biPlanes: 1, biBitCount: 32}}
	bi.hdr.biSize = uint32(unsafe.Sizeof(bi.hdr))
	var bits uintptr
	hbm, _, _ := pCreateDIBSection.Call(0, uintptr(unsafe.Pointer(&bi)), 0, uintptr(unsafe.Pointer(&bits)), 0, 0)
	if hbm == 0 || bits == 0 {
		return 0
	}
	px := unsafe.Slice((*byte)(unsafe.Pointer(bits)), w*h*4)
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			c := img.NRGBAAt(x, y)
			// Tynn grå kant rundt, så hvite flagg synes.
			if x == 0 || y == 0 || x == w-1 || y == h-1 {
				c.R, c.G, c.B = uint8(int(c.R)*6/10+40), uint8(int(c.G)*6/10+40), uint8(int(c.B)*6/10+40)
			}
			i := (y*w + x) * 4
			px[i], px[i+1], px[i+2], px[i+3] = c.B, c.G, c.R, 255
		}
	}
	flagBitmaps[code] = hbm
	return hbm
}

// ---------- Menyer for språk og tema ----------

func popupMenu(anchor uintptr, items []menuEntry) int {
	menu, _, _ := pCreatePopupMenu.Call()
	defer pDestroyMenu.Call(menu)
	for i, it := range items {
		if it.sep {
			sep := menuItemInfo{fMask: 0x100, fType: 0x800} // FTYPE, MFT_SEPARATOR
			sep.cbSize = uint32(unsafe.Sizeof(sep))
			pInsertMenuItemW.Call(menu, uintptr(i), 1, uintptr(unsafe.Pointer(&sep)))
			continue
		}
		mi := menuItemInfo{fMask: 0x1 | 0x2 | 0x40 | 0x100, wID: uint32(it.id), dwTypeData: u16(it.text)} // STATE|ID|STRING|FTYPE
		mi.cbSize = uint32(unsafe.Sizeof(mi))
		if it.radio {
			mi.fType = 0x200 // MFT_RADIOCHECK
		}
		if it.checked {
			mi.fState = 0x8 // MFS_CHECKED
		}
		if it.bitmap != 0 {
			mi.fMask |= 0x80 // MIIM_BITMAP
			mi.hbmpItem = it.bitmap
		}
		pInsertMenuItemW.Call(menu, uintptr(i), 1, uintptr(unsafe.Pointer(&mi)))
	}
	var r rect
	pGetWindowRect.Call(anchor, uintptr(unsafe.Pointer(&r)))
	cmd, _, _ := pTrackPopupMenu.Call(menu, 0x100|0x8|0x2, uintptr(r.right), uintptr(r.bottom+2), 0, hwndMain, 0) // RETURNCMD|RIGHTALIGN|RIGHTBUTTON
	return int(cmd)
}

type menuEntry struct {
	id             int
	text           string
	bitmap         uintptr
	checked, radio bool
	sep            bool // skillelinje
}

func showLanguageMenu(anchor uintptr) {
	var items []menuEntry
	for i, l := range languages {
		items = append(items, menuEntry{id: menuLangBase + i, text: l.Name, bitmap: flagBitmap(l.Flag), checked: l.Code == langCode()})
	}
	cmd := popupMenu(anchor, items)
	if i := cmd - menuLangBase; i >= 0 && i < len(languages) {
		setLanguage(languages[i].Code)
		cfg.Language = languages[i].Code
		saveCfg()
		applyTexts()
	}
}

func showThemeMenu(anchor uintptr) {
	var items []menuEntry
	for i, t := range themeNames {
		items = append(items, menuEntry{id: menuThemeBase + i, text: T(themeKey(t)), checked: cfg.Theme == t, radio: true})
	}
	cmd := popupMenu(anchor, items)
	if i := cmd - menuThemeBase; i >= 0 && i < len(themeNames) {
		cfg.Theme = themeNames[i]
		saveCfg()
		applyTheme()
	}
}

func themeKey(t string) string {
	return map[string]string{"light": "themeLight", "dark": "themeDark", "system": "themeSystem"}[t]
}

// ---------- Hovedvinduet ----------

func filterArchives() string {
	return T("filterArchives") + " (*.zip, *.7z, *.rar, *.tar, *.gz, *.tgz, *.bz2, *.xz, *.zst, *.001)\x00" +
		"*.zip;*.7z;*.rar;*.tar;*.gz;*.tgz;*.bz2;*.tbz2;*.tbz;*.xz;*.txz;*.zst;*.tzst;*.001\x00" +
		T("filterAll") + "\x00*.*\x00"
}

// handleColors tar seg av bakgrunn og tekstfarger for begge vinduene.
func handleColors(hwnd uintptr, m uint32, wp, lp uintptr) (uintptr, bool) {
	switch m {
	case wmEraseBkgnd:
		var r rect
		pGetClientRect.Call(hwnd, uintptr(unsafe.Pointer(&r)))
		pFillRect.Call(wp, uintptr(unsafe.Pointer(&r)), bgBrush)
		if hwnd == hwndMain {
			paintQuickFrame(wp)
		}
		return 1, true
	case wmCtlColorListBox:
		pSetTextColor.Call(wp, colorref(pal.text))
		pSetBkColor.Call(wp, colorref(pal.panel))
		return panelBrush, true
	case wmMeasureItem:
		// Linjene i hurtiglisten: filnavn + en linje med detaljer.
		mis := (*[5]uint32)(unsafe.Pointer(lp)) // CtlType, CtlID, itemID, itemWidth, itemHeight
		mis[4] = uint32(scale(42))
		return 1, true
	case wmCtlColorStatic, wmCtlColorBtn:
		pSetTextColor.Call(wp, colorref(pal.text))
		pSetBkColor.Call(wp, colorref(pal.bg))
		return bgBrush, true
	case wmCtlColorEdit:
		pSetTextColor.Call(wp, colorref(pal.text))
		pSetBkColor.Call(wp, colorref(pal.editBg))
		return edBrush, true
	case wmDrawItem:
		drawItem((*drawItemStruct)(unsafe.Pointer(lp)))
		return 1, true
	}
	return 0, false
}

func wndProc(hwnd uintptr, m uint32, wp, lp uintptr) uintptr {
	if r, ok := handleColors(hwnd, m, wp, lp); ok {
		return r
	}
	switch m {
	case wmCommand:
		id, code := wp&0xFFFF, (wp>>16)&0xFFFF
		ctl := lp
		if kinds[ctl] == kindCheck && (code == bnClicked || code == bnDoubleClicked) {
			checked[ctl] = !checked[ctl]
			pInvalidateRect.Call(ctl, 0, 1)
			if ctl == chkContext {
				var err error
				if checked[ctl] {
					err = installContextMenu()
				} else {
					err = uninstallContextMenu()
				}
				if err != nil {
					checked[ctl] = contextMenuInstalled()
					pInvalidateRect.Call(ctl, 0, 1)
					msgBox(T("errContext")+"\n\n("+err.Error()+")", mbOK|mbIconError)
				}
			}
			quickCommand(id, code, ctl)
			return 0
		}
		if quickCommand(id, code, ctl) {
			return 0
		}
		if code != bnClicked {
			return 0
		}
		switch id {
		case idLang:
			showLanguageMenu(ctl)
			return 0
		case idTheme:
			showThemeMenu(ctl)
			return 0
		case idSplitSize:
			showSizeMenu(ctl)
			return 0
		case idFormat:
			showFormatMenu(ctl)
			return 0
		case idFeedback:
			openFeedback() // kan brukes også mens en jobb kjører
			return 0
		case idUpdate:
			openUpdates()
			return 0
		case idAbout:
			openAbout()
			return 0
		case idSettings:
			openSettings()
			return 0
		case idShare:
			shareMenu()
			return 0
		}
		if busy.Load() {
			return 0
		}
		switch id {
		case idZipFiles:
			if files := pickFiles(T("dlgPickFiles"), T("filterAll")+"\x00*.*\x00", true); len(files) > 0 {
				if dest := pickSave(newArchiveName(files[0])); dest != "" {
					startZip(files, dest)
				}
			}
		case idZipFolder:
			if dir := pickFolder(); dir != "" {
				if dest := pickSave(newArchiveName(dir)); dest != "" {
					startZip([]string{dir}, dest)
				}
			}
		case idUnzip:
			if files := pickFiles(T("dlgPickZip"), filterArchives(), true); len(files) > 0 {
				startUnzip(files)
			}
		case idBrowse:
			if files := pickFiles(T("dlgPickArchive"), filterArchives(), false); len(files) > 0 {
				openBrowser(files[0])
			}
		case idPassword:
			if files := pickFiles(T("dlgPickZipPw"), T("filterPw")+" (*.zip, *.7z)\x00*.zip;*.7z\x00", false); len(files) > 0 {
				passwordFlow(files[0])
			}
		case idShow:
			mu.Lock()
			p := resultPath
			mu.Unlock()
			showInExplorer(p)
		}
		return 0
	case wmDropFiles:
		paths := droppedFiles(wp)
		if !busy.Load() {
			handlePaths(paths)
		}
		return 0
	case wmSettingChange:
		if cfg.Theme == "system" && lp != 0 {
			if wideEquals(lp, "ImmersiveColorSet") {
				applyTheme()
			}
		}
	case wmUpdate:
		runUpdateResults()
		return 0
	case wmSize:
		if hwnd == hwndMain && wp != 1 { // ikke når vinduet minimeres
			relayoutMain()
		}
		return 0
	case wmGetMinMax:
		if hwnd == hwndMain {
			// Aldri mindre enn standardstørrelsen (ptMinTrackSize er nr. 6 og 7).
			r := rect{0, 0, scale(baseW), scale(baseH)}
			pAdjustWindowRectEx.Call(uintptr(unsafe.Pointer(&r)), uintptr(wsCaption|wsSysMenu|wsThickFrame), 0, 0x10)
			mmi := (*[10]int32)(unsafe.Pointer(lp))
			mmi[6], mmi[7] = r.right-r.left, r.bottom-r.top
			return 0
		}
	case wmActivate:
		if hwnd == hwndMain && wp&0xFFFF != 0 {
			refreshQuick() // nye filer kan ha kommet i mappene mens vi var borte
		}
	case wmAppStartArg:
		pSetForegroundWin.Call(hwndMain)
		paths := startList
		if wp == 1 { // fra samleren
			paths = collected()
		}
		handlePathsMode(paths, startMode)
		return 0
	case wmAppStatus:
		mu.Lock()
		f := asyncStatus
		mu.Unlock()
		if f != nil {
			setStatus(f)
		}
		return 0
	case wmAppProgress:
		progressPos = int(wp)
		pInvalidateRect.Call(hwndProgress, 0, 0)
		// Prosent etter teksten om hva som skjer (f.eks. «Pakker 12 filer …  ·  42 %»).
		if busy.Load() && statusFn != nil && progressPos > 0 && progressPos < 1000 {
			setText(hwndStatus, statusFn()+fmt.Sprintf("  ·  %d %%", progressPos/10))
		}
		return 0
	case wmAppDone:
		finishJob()
		return 0
	case wmClose:
		if busy.Load() {
			if msgBox(T("confirmClose"), mbYesNo|mbIconWarning) == idYes {
				closingWhen.Store(true)
				cancelJob.Store(true)
				if !busy.Load() { // jobben rakk å bli ferdig mens spørsmålet var oppe
					pDestroyWindow.Call(hwnd)
				}
			}
			return 0
		}
		pDestroyWindow.Call(hwnd)
		return 0
	case wmDestroy:
		pPostQuitMessage.Call(0)
		return 0
	}
	r, _, _ := pDefWindowProcW.Call(hwnd, uintptr(m), wp, lp)
	return r
}

// ---------- Tegning ----------

type gdi struct{ hdc uintptr }

func (g gdi) fill(r rect, color uint32) {
	b, _, _ := pCreateSolidBr.Call(colorref(color))
	pFillRect.Call(g.hdc, uintptr(unsafe.Pointer(&r)), b)
	pDeleteObject.Call(b)
}

// shape tegner med gitt pennefarge (0 = ingen) og fyllfarge (nil = ingen).
func (g gdi) shape(penColor uint32, penWidth int32, fill *uint32, penStyle uintptr, draw func()) {
	var pen uintptr
	if penWidth > 0 {
		pen, _, _ = pCreatePen.Call(penStyle, uintptr(penWidth), colorref(penColor))
	} else {
		pen, _, _ = pGetStockObject.Call(8) // NULL_PEN
	}
	var br uintptr
	if fill != nil {
		br, _, _ = pCreateSolidBr.Call(colorref(*fill))
	} else {
		br, _, _ = pGetStockObject.Call(5) // NULL_BRUSH
	}
	op, _, _ := pSelectObject.Call(g.hdc, pen)
	ob, _, _ := pSelectObject.Call(g.hdc, br)
	draw()
	pSelectObject.Call(g.hdc, op)
	pSelectObject.Call(g.hdc, ob)
	if penWidth > 0 {
		pDeleteObject.Call(pen)
	}
	if fill != nil {
		pDeleteObject.Call(br)
	}
}

func (g gdi) roundRect(r rect, radius int32, border uint32, fill uint32) {
	g.shape(border, 1, &fill, 0, func() {
		pRoundRect.Call(g.hdc, uintptr(r.left), uintptr(r.top), uintptr(r.right), uintptr(r.bottom), uintptr(radius), uintptr(radius))
	})
}

func (g gdi) text(s string, r rect, color uint32, font uintptr, flags uintptr) {
	pSetBkMode.Call(g.hdc, 1)
	pSetTextColor.Call(g.hdc, colorref(color))
	of, _, _ := pSelectObject.Call(g.hdc, font)
	pDrawTextW.Call(g.hdc, uintptr(unsafe.Pointer(u16(s))), ^uintptr(0), uintptr(unsafe.Pointer(&r)), flags|dtNoPrefix)
	pSelectObject.Call(g.hdc, of)
}

// textCentered tegner tekst midt i r, med linjeskift om den er for lang.
func (g gdi) textCentered(s string, r rect, color uint32, font uintptr) int32 {
	of, _, _ := pSelectObject.Call(g.hdc, font)
	calc := rect{r.left, 0, r.right, 0}
	pDrawTextW.Call(g.hdc, uintptr(unsafe.Pointer(u16(s))), ^uintptr(0), uintptr(unsafe.Pointer(&calc)), dtCenter|dtWordBreak|dtCalcRect|dtNoPrefix)
	pSelectObject.Call(g.hdc, of)
	h := calc.bottom - calc.top
	top := r.top + (r.bottom-r.top-h)/2
	g.text(s, rect{r.left, top, r.right, top + h}, color, font, dtCenter|dtWordBreak)
	return h
}

func (g gdi) triangleDown(cx, cy int32, color uint32) {
	s := scale(4)
	pts := []point{{cx - s, cy - s/2}, {cx + s, cy - s/2}, {cx, cy + s/2 + 1}}
	g.shape(color, 1, &color, 0, func() { pPolygon.Call(g.hdc, uintptr(unsafe.Pointer(&pts[0])), 3) })
}

func drawItem(di *drawItemStruct) {
	g := gdi{di.hDC}
	rc := di.rcItem
	kind := kinds[di.hwndItem]
	disabled := di.itemState&odsDisabled != 0
	pressed := di.itemState&odsSelected != 0
	focus := di.itemState&odsFocus != 0 && di.itemState&odsNoFocusRect == 0
	textColor := pal.text
	if disabled {
		textColor = pal.disabled
	}

	switch kind {
	case kindList:
		drawQuickItem(g, di)

	case kindDrop:
		g.fill(rc, pal.panel)
		g.shape(pal.border, 1, nil, 1 /* PS_DASH */, func() {
			pRectangle.Call(g.hdc, uintptr(rc.left), uintptr(rc.top), uintptr(rc.right), uintptr(rc.bottom))
		})
		mid := (rc.top + rc.bottom) / 2
		inner := rect{rc.left + scale(10), rc.top, rc.right - scale(10), mid}
		// Teksten holdes samlet midt i feltet, også når vinduet er gjort større.
		g.textCentered(T("dropMain"), rect{inner.left, max(rc.top+scale(16), mid-scale(70)), inner.right, mid + scale(4)}, pal.text, fontBig)
		g.textCentered(T("dropSub"), rect{inner.left, mid + scale(8), inner.right, min(rc.bottom-scale(16), mid+scale(70))}, pal.subtext, fontNormal)

	case kindProgress:
		g.fill(rc, pal.bg)
		rad := rc.bottom - rc.top
		g.roundRect(rc, rad, pal.track, pal.track)
		if progressPos > 0 {
			w := (rc.right - rc.left) * int32(progressPos) / 1000
			if w < rad {
				w = rad
			}
			g.roundRect(rect{rc.left, rc.top, rc.left + w, rc.bottom}, rad, pal.accent, pal.accent)
		}

	case kindButton, kindLang, kindTheme, kindDropdown:
		g.fill(rc, pal.bg)
		face := pal.btn
		if pressed {
			face = pal.btnPressed
		}
		border := pal.btnBorder
		if focus {
			border = pal.accent
		}
		g.roundRect(rc, scale(8), border, face)
		if focus {
			in := rect{rc.left + 1, rc.top + 1, rc.right - 1, rc.bottom - 1}
			g.shape(pal.accent, 1, nil, 0, func() {
				pRoundRect.Call(g.hdc, uintptr(in.left), uintptr(in.top), uintptr(in.right), uintptr(in.bottom), uintptr(scale(7)), uintptr(scale(7)))
			})
		}
		switch kind {
		case kindDropdown:
			g.text(windowText(di.hwndItem), rect{rc.left + scale(10), rc.top, rc.right - scale(22), rc.bottom}, textColor, fontNormal, dtVCenter|dtSingleLine|dtEndEllips)
			g.triangleDown(rc.right-scale(13), (rc.top+rc.bottom)/2, pal.subtext)
		case kindButton:
			if s := windowText(di.hwndItem); strings.HasSuffix(s, "▾") {
				// Menyknapp («Del ▾»): teksten på én linje med pilen tegnet etter,
				// så pilen aldri havner alene på en ny linje.
				s = strings.TrimSpace(strings.TrimSuffix(s, "▾"))
				avail := rc.right - rc.left - scale(12) - scale(14)
				tw := min(textWidth(s, fontNormal), avail)
				x := rc.left + (rc.right-rc.left-tw-scale(14))/2
				g.text(s, rect{x, rc.top, x + tw, rc.bottom}, textColor, fontNormal, dtVCenter|dtSingleLine|dtEndEllips)
				g.triangleDown(x+tw+scale(10), (rc.top+rc.bottom)/2, textColor)
				break
			}
			g.textCentered(windowText(di.hwndItem), rect{rc.left + scale(6), rc.top + scale(2), rc.right - scale(6), rc.bottom - scale(2)}, textColor, fontNormal)
		case kindLang:
			l := langByCode(langCode())
			fx, fy := rc.left+scale(10), (rc.top+rc.bottom-scale(14))/2
			if bm := flagBitmap(l.Flag); bm != 0 {
				mdc, _, _ := pCreateCompatibleDC.Call(g.hdc)
				old, _, _ := pSelectObject.Call(mdc, bm)
				pBitBlt.Call(g.hdc, uintptr(fx), uintptr(fy), uintptr(scale(21)), uintptr(scale(14)), mdc, 0, 0, 0x00CC0020) // SRCCOPY
				pSelectObject.Call(mdc, old)
				pDeleteDC.Call(mdc)
			}
			g.text(l.Name, rect{fx + scale(29), rc.top, rc.right - scale(22), rc.bottom}, textColor, fontNormal, dtVCenter|dtSingleLine|dtEndEllips)
			g.triangleDown(rc.right-scale(13), (rc.top+rc.bottom)/2, pal.subtext)
		case kindTheme:
			cx, cy := rc.left+scale(19), (rc.top+rc.bottom)/2
			drawThemeIcon(g, cx, cy, face)
			g.text(T(themeKey(cfg.Theme)), rect{rc.left + scale(34), rc.top, rc.right - scale(22), rc.bottom}, textColor, fontNormal, dtVCenter|dtSingleLine|dtEndEllips)
			g.triangleDown(rc.right-scale(13), (rc.top+rc.bottom)/2, pal.subtext)
		}

	case kindCheck:
		g.fill(rc, pal.bg)
		box := scale(18)
		top := (rc.top + rc.bottom - box) / 2
		br := rect{rc.left + 1, top, rc.left + 1 + box, top + box}
		on := checked[di.hwndItem]
		if on {
			g.roundRect(br, scale(5), pal.accent, pal.accent)
			mark := uint32(0xFFFFFF)
			if isDark {
				mark = 0x101010
			}
			pts := []point{
				{br.left + box*24/100, br.top + box*52/100},
				{br.left + box*42/100, br.top + box*70/100},
				{br.left + box*76/100, br.top + box*32/100},
			}
			g.shape(mark, scale(2), nil, 0, func() { pPolyline.Call(g.hdc, uintptr(unsafe.Pointer(&pts[0])), 3) })
		} else {
			border := pal.border
			if focus {
				border = pal.accent
			}
			g.roundRect(br, scale(5), border, pal.panel)
		}
		tr := rect{br.right + scale(9), rc.top, rc.right, rc.bottom}
		g.text(windowText(di.hwndItem), tr, textColor, fontNormal, dtVCenter|dtSingleLine|dtEndEllips)
		if focus {
			calc := tr
			of, _, _ := pSelectObject.Call(g.hdc, fontNormal)
			pDrawTextW.Call(g.hdc, uintptr(unsafe.Pointer(u16(windowText(di.hwndItem)))), ^uintptr(0), uintptr(unsafe.Pointer(&calc)), dtSingleLine|dtCalcRect|dtNoPrefix)
			pSelectObject.Call(g.hdc, of)
			y := (rc.top+rc.bottom)/2 + (calc.bottom-calc.top)/2
			g.shape(pal.accent, 1, nil, 0, func() {
				pMoveToEx.Call(g.hdc, uintptr(tr.left), uintptr(y), 0)
				pLineTo.Call(g.hdc, uintptr(min(tr.left+calc.right-calc.left, rc.right)), uintptr(y))
			})
		}
	}
}

// drawThemeIcon: sol (lys), måne (mørk) eller halv sirkel (som Windows).
func drawThemeIcon(g gdi, cx, cy int32, face uint32) {
	c := pal.text
	r := scale(6)
	switch cfg.Theme {
	case "light":
		g.shape(c, 1, &c, 0, func() {
			pEllipse.Call(g.hdc, uintptr(cx-r+2), uintptr(cy-r+2), uintptr(cx+r-1), uintptr(cy+r-1))
		})
		g.shape(c, max(int32(1), dpi/80), nil, 0, func() {
			ri, ro := r+scale(1), r+scale(4)
			for _, d := range [][2]int32{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
				pMoveToEx.Call(g.hdc, uintptr(cx+d[0]*ri), uintptr(cy+d[1]*ri), 0)
				pLineTo.Call(g.hdc, uintptr(cx+d[0]*ro), uintptr(cy+d[1]*ro))
			}
			k1, k2 := ri*7/10, ro*7/10
			for _, d := range [][2]int32{{1, 1}, {-1, 1}, {1, -1}, {-1, -1}} {
				pMoveToEx.Call(g.hdc, uintptr(cx+d[0]*k1), uintptr(cy+d[1]*k1), 0)
				pLineTo.Call(g.hdc, uintptr(cx+d[0]*k2), uintptr(cy+d[1]*k2))
			}
		})
	case "dark":
		r = scale(8)
		g.shape(c, 1, &c, 0, func() { pEllipse.Call(g.hdc, uintptr(cx-r), uintptr(cy-r), uintptr(cx+r), uintptr(cy+r)) })
		o := scale(5)
		g.shape(face, 1, &face, 0, func() {
			pEllipse.Call(g.hdc, uintptr(cx-r+o), uintptr(cy-r-o/2), uintptr(cx+r+o), uintptr(cy+r-o/2))
		})
	default:
		r = scale(8)
		g.shape(c, scale(1), &face, 0, func() { pEllipse.Call(g.hdc, uintptr(cx-r), uintptr(cy-r), uintptr(cx+r), uintptr(cy+r)) })
		g.shape(c, 1, &c, 0, func() {
			pChord.Call(g.hdc, uintptr(cx-r), uintptr(cy-r), uintptr(cx+r), uintptr(cy+r), uintptr(cx), uintptr(cy+r), uintptr(cx), uintptr(cy-r))
		})
	}
}

// ---------- Filer og dialoger ----------

func droppedFiles(hdrop uintptr) []string {
	defer pDragFinish.Call(hdrop)
	n, _, _ := pDragQueryFileW.Call(hdrop, 0xFFFFFFFF, 0, 0)
	var out []string
	for i := uintptr(0); i < n; i++ {
		l, _, _ := pDragQueryFileW.Call(hdrop, i, 0, 0)
		buf := make([]uint16, l+1)
		pDragQueryFileW.Call(hdrop, i, uintptr(unsafe.Pointer(&buf[0])), l+1)
		out = append(out, syscall.UTF16ToString(buf))
	}
	return out
}

// handlePaths: bare zip-filer -> pakk ut. Ellers -> pakk alt i én zip ved siden av.
func handlePaths(paths []string) { handlePathsMode(paths, "") }

// handlePathsMode: mode "zip" pakker alltid, "extract" pakker alltid ut, "open"
// viser innholdet, "" velger selv (bare arkiver -> pakk ut, ellers pakk).
func handlePathsMode(paths []string, mode string) {
	if len(paths) == 0 {
		return
	}
	if mode == "open" {
		openBrowser(paths[0])
		return
	}
	allArchives := true
	for _, p := range paths {
		st, err := os.Stat(p)
		if err != nil || st.IsDir() || !IsArchiveName(p) {
			allArchives = false
		}
	}
	if mode == "extract" || (mode == "" && allArchives) {
		// «Pakk ut her» fra høyreklikk-menyen pakker alltid ut ved siden av arkivet.
		startUnzipTo(uniqueArchives(paths), mode == "extract")
		return
	}
	startZip(paths, UniqueZipDest(newArchiveName(paths[0])))
}

var rarPartRe = regexp.MustCompile(`\.part\d+\.rar$`)

// uniqueArchives fjerner ekstra deler av samme oppdelte arkiv (x.001, x.002 …),
// så det bare pakkes ut én gang.
func uniqueArchives(paths []string) []string {
	pos := map[string]int{}
	var out []string
	for _, p := range paths {
		key := strings.ToLower(p)
		if m := partRe.FindStringIndex(key); m != nil {
			key = key[:m[0]]
		} else if m := rarPartRe.FindStringIndex(key); m != nil {
			key = key[:m[0]]
		}
		if i, ok := pos[key]; ok {
			// Behold første del (x.001, x.part1.rar), det er den som må åpnes.
			if strings.ToLower(p) < strings.ToLower(out[i]) {
				out[i] = p
			}
			continue
		}
		pos[key] = len(out)
		out = append(out, p)
	}
	return out
}

func pickFiles(title, filter string, multi bool) []string {
	buf := make([]uint16, 65536)
	ofn := openFileName{
		hwndOwner:   hwndMain,
		lpstrFilter: u16z(filter),
		lpstrFile:   &buf[0],
		nMaxFile:    uint32(len(buf)),
		lpstrTitle:  u16(title),
		flags:       0x00080000 | 0x00001000 | 0x00000800 | 0x00000008, // EXPLORER|FILEMUSTEXIST|PATHMUSTEXIST|NOCHANGEDIR
	}
	if multi {
		ofn.flags |= 0x00000200 // ALLOWMULTISELECT
	}
	ofn.lStructSize = uint32(unsafe.Sizeof(ofn))
	if r, _, _ := pGetOpenFileNameW.Call(uintptr(unsafe.Pointer(&ofn))); r == 0 {
		return nil
	}
	// Formatet er enten "full sti\0\0" eller "mappe\0fil1\0fil2\0\0".
	var parts []string
	start := 0
	for i, c := range buf {
		if c == 0 {
			if i == start {
				break
			}
			parts = append(parts, string(utf16.Decode(buf[start:i])))
			start = i + 1
		}
	}
	if len(parts) <= 1 {
		return parts
	}
	var out []string
	for _, f := range parts[1:] {
		out = append(out, filepath.Join(parts[0], f))
	}
	return out
}

func pickSave(suggest string) string {
	buf := make([]uint16, 32768)
	copy(buf, utf16.Encode([]rune(filepath.Base(suggest))))
	// Valgt format først i listen; man kan bytte til det andre i dialogen.
	zipF := T("filterZip") + " (*.zip)\x00*.zip\x00"
	sevenF := T("filter7z") + " (*.7z)\x00*.7z\x00"
	filter, title, ext := zipF+sevenF, T("dlgSaveAs"), "zip"
	if strings.EqualFold(filepath.Ext(suggest), ".7z") {
		filter, title, ext = sevenF+zipF, T("dlgSaveAs7z"), "7z"
	}
	ofn := openFileName{
		hwndOwner:       hwndMain,
		lpstrFilter:     u16z(filter),
		lpstrFile:       &buf[0],
		nMaxFile:        uint32(len(buf)),
		lpstrInitialDir: u16(filepath.Dir(suggest)),
		lpstrTitle:      u16(title),
		lpstrDefExt:     u16(ext),
		flags:           0x00080000 | 0x00000800 | 0x00000002 | 0x00000008, // EXPLORER|PATHMUSTEXIST|OVERWRITEPROMPT|NOCHANGEDIR
	}
	ofn.lStructSize = uint32(unsafe.Sizeof(ofn))
	if r, _, _ := pGetSaveFileNameW.Call(uintptr(unsafe.Pointer(&ofn))); r == 0 {
		return ""
	}
	out := syscall.UTF16ToString(buf)
	if strings.EqualFold(filepath.Ext(out), ".rar") {
		return rarNotPossible(out)
	}
	return out
}

// rarNotPossible: brukeren har skrevet et navn som slutter på .rar. RAR kan ikke
// lages av andre programmer enn WinRAR (lisensregel), så det forklares vennlig, og
// brukeren kan lage zip/7z i stedet (samme navn, annen filtype) eller avbryte.
func rarNotPossible(out string) string {
	ext := cfg.Format
	if ext != "7z" {
		ext = "zip"
	}
	msg := T("rarCreateInfo", ext)
	if winrarInstalled() {
		msg += "\n\n" + T("rarHasWinrar")
	} else {
		msg += "\n\n" + T("rarNoWinrar")
	}
	if msgBox(msg, mbYesNo|0x40) != idYes {
		return ""
	}
	return strings.TrimSuffix(out, filepath.Ext(out)) + "." + ext
}

// winrarInstalled: ligger WinRAR på et av de vanlige stedene?
func winrarInstalled() bool {
	for _, env := range []string{"ProgramFiles", "ProgramFiles(x86)", "ProgramW6432"} {
		if d := os.Getenv(env); d != "" {
			if _, err := os.Stat(filepath.Join(d, "WinRAR", "WinRAR.exe")); err == nil {
				return true
			}
		}
	}
	return false
}

func pickFolder() string { return pickFolderOwner(hwndMain, T("dlgPickFolder")) }

func pickFolderOwner(owner uintptr, title string) string {
	name := make([]uint16, 260)
	bi := browseInfo{
		hwndOwner:      owner,
		pszDisplayName: &name[0],
		lpszTitle:      u16(title),
		ulFlags:        0x1 | 0x40, // RETURNONLYFSDIRS | NEWDIALOGSTYLE
	}
	pidl, _, _ := pSHBrowseForFolderW.Call(uintptr(unsafe.Pointer(&bi)))
	if pidl == 0 {
		return ""
	}
	defer pCoTaskMemFree.Call(pidl)
	buf := make([]uint16, 32768)
	if r, _, _ := pSHGetPathFromIDListW.Call(pidl, uintptr(unsafe.Pointer(&buf[0]))); r == 0 {
		return ""
	}
	return syscall.UTF16ToString(buf)
}

func showInExplorer(p string) {
	if p == "" {
		return
	}
	args := `/select,"` + p + `"`
	if st, err := os.Stat(p); err == nil && st.IsDir() {
		args = `"` + p + `"`
	}
	pShellExecuteW.Call(0, uintptr(unsafe.Pointer(u16("open"))), uintptr(unsafe.Pointer(u16("explorer.exe"))),
		uintptr(unsafe.Pointer(u16(args))), 0, 1)
}

// ---------- Jobber ----------

func setBusy(b bool) {
	busy.Store(b)
	en := uintptr(1)
	if b {
		en = 0
	}
	for _, h := range buttons {
		pEnableWindow.Call(h, en)
	}
	pDragAcceptFiles.Call(hwndMain, en)
	if b {
		pEnableWindow.Call(hwndShow, 0)
		pEnableWindow.Call(btnShare, 0)
	}
}

func setProgress(pos int) {
	progressPos = pos
	pInvalidateRect.Call(hwndProgress, 0, 0)
}

func progressFn() ProgressFunc {
	last := int64(-1)
	return func(done, total int64) bool {
		pos := int64(1000)
		if total > 0 {
			pos = done * 1000 / total
		}
		if pos != last {
			last = pos
			post(hwndMain, wmAppProgress, uintptr(pos), 0)
		}
		return !cancelJob.Load()
	}
}

func runJob(work func() (result string, err error)) {
	setBusy(true)
	cancelJob.Store(false)
	setProgress(0)
	go func() {
		var res string
		var err error
		func() {
			// En feil i et bibliotek skal gi en feilmelding, ikke krasje programmet.
			defer func() {
				if r := recover(); r != nil {
					err = lerr("failed", fmt.Errorf("%v", r))
				}
			}()
			res, err = work()
		}()
		mu.Lock()
		resultPath, jobErr = res, err
		mu.Unlock()
		post(hwndMain, wmAppDone, 0, 0)
	}()
}

func protectChecked() bool { return checked[chkProtect] }

func startZip(items []string, dest string) {
	pw := ""
	if protectChecked() {
		var ok bool
		pw, ok = askPassword(T("pwTitle"), T("pwNewFor", filepath.Base(dest)), true, false)
		if !ok {
			return
		}
	}
	openAfter = false
	doneKey = "done"
	recentAfter, recentResult = nil, true
	if pw != "" {
		doneKey = "doneWithPw"
	}
	var partSize int64
	if checked[chkSplit] {
		partSize = int64(cfg.SplitMB) * 1000 * 1000
	}
	base := filepath.Base(dest)
	setStatus(func() string { return T("statusZipping", base) })
	runJob(func() (string, error) {
		parts, err := ZipItemsSplit(items, dest, pw, partSize, progressFn())
		mu.Lock()
		jobParts = len(parts)
		jobFiles = parts
		mu.Unlock()
		if len(parts) > 0 {
			return parts[0], err
		}
		return dest, err
	})
}

// askZipPassword spør om passord hvis zip-filen trenger det, og sjekker det.
// ok=false betyr at brukeren avbrøt (eller at filen ikke kunne leses).
func askZipPassword(z string) (string, bool) {
	needs, err := ZipNeedsPassword(z)
	if err != nil {
		msgBox(err.Error(), mbOK|mbIconError)
		return "", false
	}
	if !needs {
		return "", true
	}
	prompt := T("pwEnterFor", filepath.Base(z))
	for {
		pw, ok := askPassword(T("pwTitle"), prompt, false, false)
		if !ok {
			return "", false
		}
		err := CheckPassword(z, pw)
		if err == nil {
			return pw, true
		}
		if err != ErrWrongPassword {
			msgBox(err.Error(), mbOK|mbIconError)
			return "", false
		}
		prompt = T("pwWrongFor", filepath.Base(z))
	}
}

// startUnzip pakker ut dit brukeren har valgt («Pakk ut til» / «Spør hver gang»).
func startUnzip(zips []string) { startUnzipTo(zips, false) }

// startUnzipTo: here=true pakker alltid ut ved siden av arkivet.
func startUnzipTo(zips []string, here bool) {
	type job struct{ zip, pw string }
	var jobs []job
	for _, z := range zips {
		if pw, ok := askZipPassword(z); ok {
			jobs = append(jobs, job{z, pw})
		}
	}
	if len(jobs) == 0 {
		return
	}
	base := "" // "" = ved siden av hvert arkiv
	if !here {
		base = cfg.ExtractTo
		if cfg.ExtractAsk {
			if base = pickFolderOwner(hwndMain, T("dlgExtractTo")); base == "" {
				return
			}
		}
	}
	openAfter = true
	doneKey = "done"
	recentAfter, recentResult = nil, false
	for _, j := range jobs {
		recentAfter = append(recentAfter, j.zip)
	}
	runJob(func() (string, error) {
		var last string
		for i, j := range jobs {
			// NB: «name», ikke «base»: base er målmappen fra innstillingene.
			name, n, total := filepath.Base(j.zip), i+1, len(jobs)
			if total > 1 {
				setStatusAsync(func() string { return T("statusUnzippingN", name, n, total) })
			} else {
				setStatusAsync(func() string { return T("statusUnzipping", name) })
			}
			out := UnzipDefaultDir(j.zip)
			if base != "" {
				out = UnzipDirIn(j.zip, extractBase(j.zip, base))
			}
			if err := ExtractToNew(j.zip, out, j.pw, progressFn()); err != nil {
				return out, err
			}
			last = out
		}
		if len(jobs) > 1 {
			last = filepath.Dir(jobs[0].zip)
			if base != "" {
				last = extractBase(jobs[0].zip, base)
			}
		}
		return last, nil
	})
}

// passwordFlow: legg til, bytt eller fjern passord på en eksisterende zip-fil.
func passwordFlow(z string) {
	if !CanChangePassword(z) {
		msgBox(T("errPwZipOnly"), mbOK|mbIconWarning)
		return
	}
	needs, err := ZipNeedsPassword(z)
	if err != nil {
		msgBox(err.Error(), mbOK|mbIconError)
		return
	}
	base := filepath.Base(z)
	oldPw, newPw := "", ""
	if needs {
		var ok bool
		if oldPw, ok = askZipPassword(z); !ok {
			return
		}
		newPw, ok = askPassword(T("pwChangeTitle"), T("pwChangePrompt", base), true, true)
		if !ok {
			return
		}
	} else {
		var ok bool
		newPw, ok = askPassword(T("pwAddTitle"), T("pwAddPrompt", base), true, false)
		if !ok {
			return
		}
	}
	openAfter = false
	recentAfter, recentResult = []string{z}, false
	switch {
	case newPw == "":
		doneKey = "pwRemoved"
		setStatus(func() string { return T("statusRemovingPw") })
	case needs:
		doneKey = "pwChanged"
		setStatus(func() string { return T("statusChangingPw") })
	default:
		doneKey = "pwAdded"
		setStatus(func() string { return T("statusAddingPw") })
	}
	runJob(func() (string, error) {
		return z, ChangeArchivePassword(z, oldPw, newPw, progressFn())
	})
}

func finishJob() {
	mu.Lock()
	p, err := resultPath, jobErr
	madeFiles := jobFiles
	jobFiles = nil
	mu.Unlock()
	wasZip := recentResult // jobben laget et nytt arkiv
	setBusy(false)
	if closingWhen.Load() {
		pDestroyWindow.Call(hwndMain)
		return
	}
	if err != nil {
		recentAfter, recentResult = nil, false
		refreshQuick()
	}
	if err == ErrCanceled {
		setStatus(func() string { return T("canceled") })
		setProgress(0)
		return
	}
	if err != nil {
		setStatus(func() string { return T("failed") })
		setProgress(0)
		msgBox(err.Error(), mbOK|mbIconError)
		return
	}
	setProgress(1000)
	if recentResult {
		rememberRecent(p)
	} else {
		rememberRecent(recentAfter...)
	}
	recentAfter, recentResult = nil, false
	key := doneKey
	mu.Lock()
	n := jobParts
	jobParts = 0
	mu.Unlock()
	if n > 1 && (key == "done" || key == "doneWithPw") {
		setStatus(func() string { return T("doneParts", n) + p })
	} else {
		setStatus(func() string { return T(key) + p })
	}
	pEnableWindow.Call(hwndShow, 1)
	// «Del» gjelder et arkiv som nettopp er laget (ikke en mappe som er pakket ut).
	shareFiles = nil
	if wasZip {
		shareFiles = madeFiles
	}
	pEnableWindow.Call(btnShare, boolPtr(len(shareFiles) > 0))
	if openAfter {
		showInExplorer(p)
	}
}

// ---------- Passordvinduet ----------

var pwd struct {
	hwnd, edit1, edit2, showCb uintptr
	done, ok, confirm, empty   bool
	result                     string
	registered                 bool
}

func pwdEnd(ok bool) {
	pwd.done, pwd.ok = true, ok
	pEnableWindow.Call(hwndMain, 1)
	pDestroyWindow.Call(pwd.hwnd)
	pSetForegroundWin.Call(hwndMain)
}

func themeDialog() {
	setDarkTitleBar(pwd.hwnd, isDark)
	for _, e := range []uintptr{pwd.edit1, pwd.edit2} {
		if e == 0 {
			continue
		}
		if isDark {
			pSetWindowTheme.Call(e, uintptr(unsafe.Pointer(u16("DarkMode_CFD"))), 0)
		} else {
			pSetWindowTheme.Call(e, 0, 0)
		}
	}
	redrawAll(pwd.hwnd)
}

func pwdProc(hwnd uintptr, m uint32, wp, lp uintptr) uintptr {
	if r, ok := handleColors(hwnd, m, wp, lp); ok {
		return r
	}
	switch m {
	case wmCommand:
		id, code := wp&0xFFFF, (wp>>16)&0xFFFF
		if id == idShowPw && (code == bnClicked || code == bnDoubleClicked) {
			checked[pwd.showCb] = !checked[pwd.showCb]
			pInvalidateRect.Call(pwd.showCb, 0, 1)
			ch := uintptr(0x25CF) // ●
			if checked[pwd.showCb] {
				ch = 0
			}
			for _, e := range []uintptr{pwd.edit1, pwd.edit2} {
				if e != 0 {
					send(e, emSetPwChr, ch, 0)
					pInvalidateRect.Call(e, 0, 1)
				}
			}
			return 0
		}
		if code != bnClicked {
			return 0
		}
		switch id {
		case idOK:
			p1 := windowText(pwd.edit1)
			if p1 == "" && !pwd.empty {
				msgBoxOwner(pwd.hwnd, T("pwEmpty"), mbOK|mbIconWarning)
				pSetFocus.Call(pwd.edit1)
				return 0
			}
			if pwd.confirm && p1 != windowText(pwd.edit2) {
				msgBoxOwner(pwd.hwnd, T("pwMismatch"), mbOK|mbIconWarning)
				pSetFocus.Call(pwd.edit2)
				return 0
			}
			if p1 == "" && pwd.empty {
				if msgBoxOwner(pwd.hwnd, T("pwConfirmRemove"), mbYesNo|mbIconWarning) != idYes {
					return 0
				}
			}
			pwd.result = p1
			pwdEnd(true)
		case idCancel:
			pwdEnd(false)
		}
		return 0
	case wmClose:
		pwdEnd(false)
		return 0
	}
	r, _, _ := pDefWindowProcW.Call(hwnd, uintptr(m), wp, lp)
	return r
}

// askPassword viser et lite vindu som spør om passord. confirm = be om det to
// ganger. allowEmpty = tomt passord er lov (betyr "fjern passordet").
func askPassword(title, prompt string, confirm, allowEmpty bool) (string, bool) {
	hinst, _, _ := pGetModuleHandleW.Call(0)
	cls := u16("YggdrasillZipPassword")
	if !pwd.registered {
		cursor, _, _ := pLoadCursorW.Call(0, 32512)
		wc := wndClassEx{lpfnWndProc: syscall.NewCallback(pwdProc), hInstance: hinst, hCursor: cursor, lpszClassName: cls}
		wc.cbSize = uint32(unsafe.Sizeof(wc))
		pRegisterClassExW.Call(uintptr(unsafe.Pointer(&wc)))
		pwd.registered = true
	}
	pwd.done, pwd.ok, pwd.result, pwd.confirm, pwd.empty = false, false, "", confirm, allowEmpty
	pwd.edit2 = 0

	cw, ch := int32(380), int32(168)
	if confirm {
		ch += 54
	}
	style := uint32(wsPopup | wsCaption | wsSysMenu)
	r := rect{0, 0, scale(cw), scale(ch)}
	pAdjustWindowRectEx.Call(uintptr(unsafe.Pointer(&r)), uintptr(style), 0, 0x1)
	w, h := r.right-r.left, r.bottom-r.top
	var mr rect
	pGetWindowRect.Call(hwndMain, uintptr(unsafe.Pointer(&mr)))
	x, y := mr.left+(mr.right-mr.left-w)/2, mr.top+(mr.bottom-mr.top-h)/2

	pwd.hwnd, _, _ = pCreateWindowExW.Call(0x1, uintptr(unsafe.Pointer(cls)), uintptr(unsafe.Pointer(u16(title))),
		uintptr(style), uintptr(x), uintptr(y), uintptr(w), uintptr(h), hwndMain, 0, hinst, 0)
	p := pwd.hwnd
	createIn(p, 0, "STATIC", prompt, wsChild|wsVisible|ssNoPrefix, 16, 14, cw-32, 40, 0)
	edit := uint32(wsChild | wsVisible | wsTabStop | 0x20 | 0x80) // ES_PASSWORD|ES_AUTOHSCROLL
	pwd.edit1 = createIn(p, 0x200, "EDIT", "", edit, 16, 58, cw-32, 26, 0)
	yy := int32(94)
	if confirm {
		createIn(p, 0, "STATIC", T("pwRepeat"), wsChild|wsVisible|ssNoPrefix, 16, yy, cw-32, 20, 0)
		pwd.edit2 = createIn(p, 0x200, "EDIT", "", edit, 16, yy+22, cw-32, 26, 0)
		yy += 54
	}
	pwd.showCb = ownerButton(p, kindCheck, T("pwShow"), 16, yy+2, cw-32, 24, idShowPw)
	checked[pwd.showCb] = false
	dlgCtls := []uintptr{
		pwd.showCb,
		ownerButton(p, kindButton, T("ok"), cw-224, ch-48, 100, 34, idOK),
		ownerButton(p, kindButton, T("cancel"), cw-116, ch-48, 100, 34, idCancel),
	}
	themeDialog()

	pEnableWindow.Call(hwndMain, 0)
	pShowWindow.Call(p, 1)
	pSetFocus.Call(pwd.edit1)

	var m msg
	for !pwd.done {
		r, _, _ := pGetMessageW.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0)
		if int32(r) <= 0 {
			pPostQuitMessage.Call(0)
			break
		}
		if ok, _, _ := pIsDialogMessageW.Call(p, uintptr(unsafe.Pointer(&m))); ok != 0 {
			continue
		}
		pTranslateMessage.Call(uintptr(unsafe.Pointer(&m)))
		pDispatchMessageW.Call(uintptr(unsafe.Pointer(&m)))
	}
	// Rydd bort kontrollene til det lukkede vinduet.
	for _, h := range dlgCtls {
		delete(kinds, h)
		delete(checked, h)
	}
	return pwd.result, pwd.ok
}

// wideEquals sammenligner en UTF-16-tekst i minnet med s, uten å lese forbi slutten.
func wideEquals(p uintptr, s string) bool {
	want := utf16.Encode([]rune(s))
	for i := 0; i <= len(want); i++ {
		c := *(*uint16)(unsafe.Pointer(p + uintptr(i*2)))
		if i == len(want) {
			return c == 0
		}
		if c != want[i] {
			return false
		}
	}
	return false
}

// ---------- Størrelse ----------

const (
	uiZoom       = 115 // prosent: litt større tekst og knapper enn standard
	baseW, baseH = 840, 478
)

var curDx, curDy int32 // hvor mye større enn standard vinduet er nå (piksler)

// yy er en y-posisjon under slippfeltet: den flyttes ned når vinduet blir høyere.
func yy(v int32) int32 { return scale(v) + curDy }

var pMapWindowPoints = user32.NewProc("MapWindowPoints")

// setY flytter en kontroll loddrett og beholder x, bredde og høyde.
func setY(h uintptr, y int32) {
	var r rect
	pGetWindowRect.Call(h, uintptr(unsafe.Pointer(&r)))
	pMapWindowPoints.Call(0, hwndMain, uintptr(unsafe.Pointer(&r)), 2)
	pSetWindowPos.Call(h, 0, uintptr(r.left), uintptr(y), 0, 0, 0x1|0x4|0x10) // NOSIZE|NOZORDER|NOACTIVATE
}

// relayoutMain: slippfeltet og listen til høyre vokser, resten flytter seg ned.
func relayoutMain() {
	if hwndDrop == 0 || btnUpdate == 0 {
		return
	}
	var r rect
	pGetClientRect.Call(hwndMain, uintptr(unsafe.Pointer(&r)))
	curDx, curDy = max(0, r.right-scale(baseW)), max(0, r.bottom-scale(baseH))
	pSetWindowPos.Call(hwndDrop, 0, 0, 0, uintptr(scale(488)), uintptr(scale(180)+curDy), 0x2|0x4|0x10)
	for i := 0; i < 5; i++ {
		setY(buttons[i], yy(246))
	}
	setY(chkProtect, yy(304))
	setY(chkSplit, yy(332))
	setY(btnSplitSize, yy(330))
	layoutFormat()
	setY(hwndProgress, yy(372))
	setY(hwndStatus, yy(396))
	setY(hwndShow, yy(386))
	setY(btnShare, yy(386))
	setY(btnFeedback, yy(434))
	aboutMainButton()
	updMainButton()
	layoutQuick()
	redrawAll(hwndMain)
}
