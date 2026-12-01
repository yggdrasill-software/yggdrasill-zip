//go:build windows

package main

// Hurtigtilgang til høyre i hovedvinduet: «Nylige filer» og «Mine mapper»
// (Nedlastinger som forslag), med store knapper for å pakke ut eller se
// innholdet. Og valget av hvor det pakkes ut («Pakk ut til» + «Spør hver gang»).

import (
	"path/filepath"
	"strings"
	"syscall"
	"unsafe"
)

const (
	idQuickView    = 140
	idQuickList    = 141
	idQuickExtract = 142
	idQuickShow    = 143
	idQuickShare   = 148

	idExtractTo  = 146
	idExtractAsk = 147

	menuQuickBase   = 5000
	menuQuickAdd    = 5999
	menuQuickRemove = 5998
	menuExtractBase = 6000

	kindList ctlKind = 50

	wmActivate        = 0x0006
	wmMeasureItem     = 0x002C
	wmCtlColorListBox = 0x0134

	lbAddString    = 0x0180
	lbResetContent = 0x0184
	lbSetCurSel    = 0x0186
	lbGetCurSel    = 0x0188
	lbnSelChange   = 1
	lbnDblClk      = 2

	dtPathEllipsis = 0x4000
)

var (
	btnQuickView, quickList, btnQuickExtract, btnQuickShow, btnQuickShare uintptr
	btnExtractTo, chkExtractAsk                                           uintptr

	quickItems   []quickFile
	quickHintKey string // teksten som vises når listen er tom

	pGetFocus = user32.NewProc("GetFocus")
)

// Nedlastinger-mappen slik Windows kjenner den (den kan være flyttet til en annen disk).
func init() {
	fallback := downloadsDir
	var cached string
	downloadsDir = func() string {
		if cached != "" {
			return cached
		}
		guid := [16]byte{0x90, 0xE2, 0x4D, 0x37, 0x3F, 0x12, 0x65, 0x45, 0x91, 0x64, 0x39, 0xC4, 0x92, 0x5E, 0x46, 0x7B} // FOLDERID_Downloads
		var p *uint16
		proc := shell32.NewProc("SHGetKnownFolderPath")
		if r, _, _ := proc.Call(uintptr(unsafe.Pointer(&guid)), 0, 0, uintptr(unsafe.Pointer(&p))); r == 0 && p != nil {
			cached = syscall.UTF16ToString(unsafe.Slice(p, wcslen(p)))
			pCoTaskMemFree.Call(uintptr(unsafe.Pointer(p)))
		}
		if cached == "" {
			cached = fallback()
		}
		return cached
	}
}

func wcslen(p *uint16) int {
	n := 0
	for *(*uint16)(unsafe.Add(unsafe.Pointer(p), n*2)) != 0 {
		n++
	}
	return n
}

// Plasseringen av hurtigpanelet (i 96-dpi-punkter).
var quickFrame = rect{528, 54, 824, 412} // vokser med curDx/curDy når vinduet gjøres større

func createQuickPanel() {
	x, w := quickFrame.left, quickFrame.right-quickFrame.left
	btnQuickView = ownerButton(hwndMain, kindDropdown, "", x, 12, w, 30, idQuickView)
	// LBS_NOTIFY|LBS_OWNERDRAWFIXED|LBS_NOINTEGRALHEIGHT|WS_VSCROLL
	quickList = create(0, "LISTBOX", "", wsChild|wsVisible|wsTabStop|0x1|0x10|0x100|0x00200000,
		x+1, quickFrame.top+1, w-2, quickFrame.bottom-quickFrame.top-2, idQuickList)
	kinds[quickList] = kindList
	half := (w - 8) / 2
	// «Legg til mappe…», «Fjern mappen» og «Tøm listen» ligger i menyen øverst i panelet.
	btnQuickExtract = ownerButton(hwndMain, kindButton, "", x, 422, half, 42, idQuickExtract)
	btnQuickShow = ownerButton(hwndMain, kindButton, "", x+half+8, 422, half, 42, idQuickShow)
	btnQuickShare = ownerButton(hwndMain, kindButton, "", x, 422, 10, 42, idQuickShare)
}

// paintQuickFrame tegner en tynn ramme rundt listen (kalles når bakgrunnen tegnes).
func paintQuickFrame(hdc uintptr) {
	if quickList == 0 {
		return
	}
	f := rect{scale(quickFrame.left), scale(quickFrame.top), scale(quickFrame.right) + curDx, scale(quickFrame.bottom) + curDy}
	gdi{hdc}.fill(f, pal.border)
	in := rect{f.left + 1, f.top + 1, f.right - 1, f.bottom - 1}
	gdi{hdc}.fill(in, pal.panel)
}

func quickApplyTheme() {
	if quickList == 0 {
		return
	}
	if isDark {
		pSetWindowTheme.Call(quickList, uintptr(unsafe.Pointer(u16("DarkMode_Explorer"))), 0)
	} else {
		pSetWindowTheme.Call(quickList, uintptr(unsafe.Pointer(u16("Explorer"))), 0)
	}
}

func quickApplyLanguage() {
	if quickList == 0 {
		return
	}
	setText(btnQuickExtract, T("quickExtract"))
	setText(btnQuickShow, T("quickShow"))
	setText(btnQuickShare, T("btnShare"))
	layoutQuick()

	refreshQuick()
}

// folderName er navnet en mappe vises med. Nedlastinger får navnet på valgt språk.
func folderName(dir string) string {
	if d := downloadsDir(); d != "" && samePathFold(d, dir) {
		return T("folderDownloads")
	}
	if b := filepath.Base(dir); b != "" && b != `\` && b != "." {
		return b
	}
	return dir
}

func containsFold(list []string, p string) bool {
	for _, q := range list {
		if samePathFold(q, p) {
			return true
		}
	}
	return false
}

func selectedQuick() string {
	if quickList == 0 || len(quickItems) == 0 {
		return ""
	}
	i := int(int32(send(quickList, lbGetCurSel, 0, 0)))
	if i < 0 || i >= len(quickItems) {
		return ""
	}
	return quickItems[i].Path
}

// refreshQuick leser listen på nytt (nylige filer eller arkivene i valgt mappe).
func refreshQuick() {
	if quickList == 0 {
		return
	}
	prev := selectedQuick()
	if cfg.QuickView != "" && !containsFold(cfg.Favorites, cfg.QuickView) {
		cfg.QuickView = ""
	}
	if cfg.QuickView == "" {
		quickItems = recentFiles(cfg.Recent)
		quickHintKey = "quickEmptyRecent"
		setText(btnQuickView, T("quickRecent"))
	} else {
		items, err := listArchivesIn(cfg.QuickView)
		quickItems = items
		quickHintKey = "quickEmptyFolder"
		if err != nil {
			quickHintKey = "quickMissingFolder"
		}
		setText(btnQuickView, T("quickFolder", folderName(cfg.QuickView)))
	}
	send(quickList, lbResetContent, 0, 0)
	n := len(quickItems)
	ih := scale(42)
	if n == 0 {
		n = 1           // én linje med en forklaring
		ih = scale(120) // plass til forklaringen også på lange språk
	}
	for i := 0; i < n; i++ {
		send(quickList, lbAddString, 0, uintptr(i))
	}
	send(quickList, 0x01A0 /* LB_SETITEMHEIGHT */, 0, uintptr(ih))
	sel := -1
	if len(quickItems) > 0 {
		sel = 0
		for i, f := range quickItems {
			if prev != "" && samePathFold(f.Path, prev) {
				sel = i
			}
		}
	}
	send(quickList, lbSetCurSel, uintptr(sel), 0)
	en := uintptr(0)
	if len(quickItems) > 0 {
		en = 1
	}
	pEnableWindow.Call(btnQuickExtract, en)
	pEnableWindow.Call(btnQuickShow, en)
	pEnableWindow.Call(btnQuickShare, en)
	for _, h := range []uintptr{btnQuickView, quickList} {
		pInvalidateRect.Call(h, 0, 1)
	}
}

func drawQuickItem(g gdi, di *drawItemStruct) {
	rc := di.rcItem
	if int32(di.itemID) < 0 {
		g.fill(rc, pal.panel)
		return
	}
	if len(quickItems) == 0 {
		g.fill(rc, pal.panel)
		g.text(T(quickHintKey), rect{rc.left + scale(10), rc.top + scale(4), rc.right - scale(8), rc.bottom - scale(2)},
			pal.subtext, fontNormal, dtWordBreak|dtEndEllips)
		return
	}
	i := int(di.itemID)
	if i >= len(quickItems) {
		g.fill(rc, pal.panel)
		return
	}
	f := quickItems[i]
	sel := di.itemState&odsSelected != 0
	bg := pal.panel
	if sel {
		bg = pal.btnPressed
	}
	g.fill(rc, bg)
	if sel {
		g.fill(rect{rc.left + scale(2), rc.top + scale(7), rc.left + scale(5), rc.bottom - scale(7)}, pal.accent)
	}
	left, right := rc.left+scale(12), rc.right-scale(8)
	g.text(visibleName(filepath.Base(f.Path)), rect{left, rc.top + scale(4), right, rc.top + scale(22)},
		pal.text, fontNormal, dtSingleLine|dtEndEllips)
	sub := humanSize(f.Size) + " · " + FormatDate(langCode(), f.Modified)
	if cfg.QuickView == "" {
		sub = folderName(filepath.Dir(f.Path)) + " · " + sub
	}
	g.text(sub, rect{left, rc.top + scale(22), right, rc.bottom - scale(3)}, pal.subtext, fontNormal, dtSingleLine|dtEndEllips)
}

func showQuickViewMenu(anchor uintptr) {
	items := []menuEntry{{id: menuQuickBase, text: T("quickRecent"), checked: cfg.QuickView == "", radio: true}, {sep: true}}
	for i, d := range cfg.Favorites {
		items = append(items, menuEntry{id: menuQuickBase + 1 + i, text: folderName(d) + "    " + d,
			checked: samePathFold(cfg.QuickView, d), radio: true})
	}
	if len(cfg.Favorites) > 0 {
		items = append(items, menuEntry{sep: true})
	}
	items = append(items, menuEntry{id: menuQuickAdd, text: T("quickAddFolder")})
	// Det som gjelder visningen som er valgt nå: fjerne mappen, eller tømme listen.
	if cfg.QuickView != "" {
		items = append(items, menuEntry{id: menuQuickRemove, text: T("quickRemoveFolder")})
	} else if len(cfg.Recent) > 0 {
		items = append(items, menuEntry{id: menuQuickRemove, text: T("quickClearRecent")})
	}
	cmd := popupMenu(anchor, items)
	switch {
	case cmd == menuQuickAdd:
		quickAddFolder()
	case cmd == menuQuickRemove:
		quickRemove()
	case cmd == menuQuickBase:
		cfg.QuickView = ""
		saveCfg()
		refreshQuick()
	case cmd > menuQuickBase && cmd-menuQuickBase-1 < len(cfg.Favorites):
		cfg.QuickView = cfg.Favorites[cmd-menuQuickBase-1]
		saveCfg()
		refreshQuick()
	}
}

func quickAddFolder() {
	dir := pickFolderOwner(hwndMain, T("dlgPickFavorite"))
	if dir == "" {
		return
	}
	cfg.Favorites = addFavorite(cfg.Favorites, dir)
	cfg.QuickView = dir
	saveCfg()
	refreshQuick()
}

func quickRemove() {
	if cfg.QuickView == "" {
		if len(cfg.Recent) == 0 {
			return
		}
		if msgBox(T("quickConfirmClear"), mbYesNo|mbIconWarning) == idYes {
			cfg.Recent = nil
			saveCfg()
			refreshQuick()
		}
		return
	}
	if msgBox(T("quickConfirmRemove", folderName(cfg.QuickView)), mbYesNo|mbIconWarning) == idYes {
		cfg.Favorites = removeFavorite(cfg.Favorites, cfg.QuickView)
		cfg.QuickView = ""
		saveCfg()
		refreshQuick()
	}
}

// rememberRecent legger arkivet i «Nylige filer».
func rememberRecent(paths ...string) {
	if len(paths) == 0 {
		return
	}
	list := pruneMissing(cfg.Recent)
	for _, p := range paths {
		if p != "" && IsArchiveName(p) {
			if abs, err := filepath.Abs(p); err == nil {
				list = addRecent(list, abs)
			}
		}
	}
	cfg.Recent = list
	saveCfg()
	refreshQuick()
}

// ---------- Hvor det pakkes ut ----------

func extractLabel() string {
	if cfg.ExtractTo == "" {
		return T("extractTo", T("extractNextTo"))
	}
	return T("extractTo", folderName(cfg.ExtractTo))
}

// layoutExtract gjør «Pakk ut til»-knappen så bred som teksten (innenfor grenser)
// og legger «Spør hver gang» under.
func layoutExtract() {
	if btnExtractTo == 0 {
		return
	}
	setText(btnExtractTo, extractLabel())
	w := textWidth(extractLabel(), fontNormal) + scale(10+22+4)
	if w < scale(180) {
		w = scale(180)
	}
	if w > scale(setsW-32) {
		w = scale(setsW - 32)
	}
	// I innstillingsvinduet: «Pakk ut til», og «Spør hver gang» på linjen under
	// (så ingen av dem kuttes på lange språk).
	pSetWindowPos.Call(btnExtractTo, 0, uintptr(scale(16)), uintptr(scale(sets.extractY)), uintptr(w), uintptr(scale(32)), 0x4|0x10)
	pSetWindowPos.Call(chkExtractAsk, 0, uintptr(scale(16)), uintptr(scale(sets.extractY+42)), uintptr(scale(setsW-32)), uintptr(scale(28)), 0x4|0x10)
	pInvalidateRect.Call(btnExtractTo, 0, 1)
	pInvalidateRect.Call(chkExtractAsk, 0, 1)
}

func showExtractMenu(anchor uintptr) {
	items := []menuEntry{{id: menuExtractBase, text: T("extractNextTo"), checked: cfg.ExtractTo == "", radio: true}}
	if cfg.ExtractTo != "" {
		items = append(items, menuEntry{id: menuExtractBase + 1, text: folderName(cfg.ExtractTo) + "    " + cfg.ExtractTo, checked: true, radio: true})
	}
	items = append(items, menuEntry{sep: true}, menuEntry{id: menuExtractBase + 2, text: T("extractPickFolder")})
	switch popupMenu(anchor, items) {
	case menuExtractBase:
		cfg.ExtractTo = ""
	case menuExtractBase + 2:
		dir := pickFolderOwner(hwndMain, T("dlgExtractDefault"))
		if dir == "" {
			return
		}
		cfg.ExtractTo = dir
	default:
		return
	}
	saveCfg()
	layoutExtract()
}

// quickCommand tar seg av knappene og listen i hurtigpanelet. true = håndtert.
func quickCommand(id, code, ctl uintptr) bool {
	switch {
	case ctl == quickList && ctl != 0:
		if code == lbnDblClk && !busy.Load() {
			if p := selectedQuick(); p != "" {
				openBrowser(p)
			}
		}
		return true
	case ctl == chkExtractAsk && ctl != 0:
		cfg.ExtractAsk = checked[chkExtractAsk]
		saveCfg()
		return true
	}
	if code != bnClicked {
		return false
	}
	switch id {
	case idQuickView:
		showQuickViewMenu(ctl)

	case idExtractTo:
		if !busy.Load() {
			showExtractMenu(ctl)
		}
	case idQuickShare:
		if p := selectedQuick(); p != "" {
			shareMenuFor(archiveParts(p), btnQuickShare)
		}
	case idQuickExtract, idQuickShow:
		p := selectedQuick()
		if p == "" || busy.Load() {
			return true
		}
		if id == idQuickExtract {
			startUnzip([]string{p})
		} else {
			openBrowser(p)
		}
	case idOK: // Enter i listen = vis innholdet
		if f, _, _ := pGetFocus.Call(); f == quickList && !busy.Load() {
			if p := selectedQuick(); p != "" {
				openBrowser(p)
			}
		}
	default:
		return false
	}
	return true
}

// layoutQuick plasserer panelet til høyre når vinduet endrer størrelse:
// listen og knappene blir bredere/høyere sammen med vinduet.
func layoutQuick() {
	if quickList == 0 {
		return
	}
	x, w := scale(quickFrame.left), scale(quickFrame.right-quickFrame.left)+curDx
	pSetWindowPos.Call(btnQuickView, 0, uintptr(x), uintptr(scale(12)), uintptr(w), uintptr(scale(30)), 0x4|0x10)
	top, bottom := scale(quickFrame.top), scale(quickFrame.bottom)+curDy
	pSetWindowPos.Call(quickList, 0, uintptr(x+1), uintptr(top+1), uintptr(w-2), uintptr(bottom-top-2), 0x4|0x10)
	// Tre knapper under listen: Pakk ut, Vis innhold og Del (den smaleste).
	g := scale(8)
	shareW := (w - 2*g) * 26 / 100
	// Lange språk (f.eks. «Поделиться ▾») får plass på én linje, men maks 40 %.
	if need := textWidth(strings.TrimSpace(strings.TrimSuffix(T("btnShare"), "▾")), fontNormal) + scale(40); need > shareW {
		shareW = min(need, (w-2*g)*40/100)
	}
	bw := (w - 2*g - shareW) / 2
	pSetWindowPos.Call(btnQuickExtract, 0, uintptr(x), uintptr(yy(422)), uintptr(bw), uintptr(scale(42)), 0x4|0x10)
	pSetWindowPos.Call(btnQuickShow, 0, uintptr(x+bw+g), uintptr(yy(422)), uintptr(bw), uintptr(scale(42)), 0x4|0x10)
	pSetWindowPos.Call(btnQuickShare, 0, uintptr(x+2*bw+2*g), uintptr(yy(422)), uintptr(w-2*bw-2*g), uintptr(scale(42)), 0x4|0x10)
}
