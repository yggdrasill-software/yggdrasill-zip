//go:build windows

package main

// «⚙ Innstillinger»: et lite vindu med valgene som sjelden endres (utseende,
// standardprogram, snarveier, høyreklikk-menyen og hvor det pakkes ut), så
// hovedvinduet holdes ryddig. Første gang programmet startes, vises det samme
// vinduet som et velkomstvindu (førstegangsoppsett) med språk øverst.
// Tema, språk, høyreklikk-meny og utpakking sendes videre til hovedvinduet.

import (
	"syscall"
	"unsafe"
)

const (
	idSettings      = 118 // knappen i hovedvinduet
	idSettingsClose = 601
	idSetDefault    = 602
	idSetStart      = 603
	idSetDesktop    = 604
	idSetUpd        = 605
)

var (
	btnSettings uintptr
	sets        struct {
		hwnd, btnClose               uintptr
		chkStart, chkDesktop, chkUpd uintptr
		ctls                         []uintptr // alle eierknappene (ryddes når vinduet lukkes)
		extractY                     int32     // hvor «Pakk ut til» står (uskalert)
		welcome, rebuilding          bool
		classDone                    bool
	}
)

const setsW = 520

// zipIdentity er Yggdrasill Zip slik Windows ser programmet under «Standardapper».
func zipIdentity() appIdentity {
	return appIdentity{Name: "Yggdrasill Zip", Key: "YggdrasillZip", ProgID: "YggdrasillZip.Archive",
		TypeName: "Yggdrasill Zip", Desc: "Yggdrasill Zip", Exts: archiveExts, OpenArgs: `--open "%1"`}
}

// openWelcome viser velkomstvinduet (førstegangsoppsettet).
func openWelcome() {
	settingsClose()
	sets.welcome = true
	openSettings()
}

// measureUnscaled er høyden (i uskalerte enheter) teksten trenger i bredden w.
func measureUnscaled(text string, font uintptr, w int32) int32 {
	hdc, _, _ := pGetDC.Call(0)
	of, _, _ := pSelectObject.Call(hdc, font)
	r := rect{0, 0, scale(w), 0}
	pDrawTextW.Call(hdc, uintptr(unsafe.Pointer(u16(text))), ^uintptr(0), uintptr(unsafe.Pointer(&r)), dtWordBreak|dtCalcRect|dtNoPrefix)
	pSelectObject.Call(hdc, of)
	pReleaseDC.Call(0, hdc)
	return (r.bottom-r.top)*96/dpi + 2
}

func openSettings() {
	if sets.hwnd != 0 {
		pShowWindow.Call(sets.hwnd, 9)
		pSetForegroundWin.Call(sets.hwnd)
		return
	}
	hinst, _, _ := pGetModuleHandleW.Call(0)
	cls := u16("YggdrasillZipSettings")
	if !sets.classDone {
		cursor, _, _ := pLoadCursorW.Call(0, 32512)
		icon, _, _ := pLoadImageW.Call(hinst, uintptr(unsafe.Pointer(u16("APP"))), 1, 0, 0, 0x40)
		wc := wndClassEx{lpfnWndProc: syscall.NewCallback(settingsProc), hInstance: hinst, hIcon: icon,
			hIconSm: icon, hCursor: cursor, lpszClassName: cls}
		wc.cbSize = uint32(unsafe.Sizeof(wc))
		pRegisterClassExW.Call(uintptr(unsafe.Pointer(&wc)))
		sets.classDone = true
	}
	title := T("settingsTitle")
	if sets.welcome {
		title = T("setup.welcome", "Yggdrasill Zip")
	}
	style := uint32(wsPopup | wsCaption | wsSysMenu)
	sets.hwnd, _, _ = pCreateWindowExW.Call(0x1, uintptr(unsafe.Pointer(cls)), uintptr(unsafe.Pointer(u16(title))),
		uintptr(style), 0, 0, uintptr(scale(setsW)), uintptr(scale(300)), hwndMain, 0, hinst, 0)
	p := sets.hwnd
	sets.ctls = nil
	own := func(kind ctlKind, text string, x, y, w, h int32, id uintptr) uintptr {
		b := ownerButton(p, kind, text, x, y, w, h, id)
		sets.ctls = append(sets.ctls, b)
		return b
	}
	const m = 16
	w := int32(setsW - 2*m)
	y := int32(14)
	label := func(text string, font uintptr) {
		h := measureUnscaled(text, font, w)
		st := createIn(p, 0, "STATIC", text, wsChild|wsVisible|ssNoPrefix, m, y, w, h, 0)
		send(st, wmSetFont, font, 1)
		y += h + 8
	}
	check := func(text string, id uintptr, on bool) uintptr {
		c := own(kindCheck, text, m, y, w, 28, id)
		checked[c] = on
		y += 34
		return c
	}
	if sets.welcome {
		label(T("setup.welcome", "Yggdrasill Zip"), fontBold)
		label(T("setup.intro", T("settingsTitle")), fontNormal)
		createIn(p, 0, "STATIC", T("setup.language"), wsChild|wsVisible|ssNoPrefix, m, y+6, 150, 24, 0)
		own(kindLang, "", 170, y, 220, 32, idLang)
		y += 42
	}
	createIn(p, 0, "STATIC", T("settingsTheme"), wsChild|wsVisible|ssNoPrefix, m, y+6, 150, 24, 0)
	own(kindTheme, "", 170, y, 220, 32, idTheme)
	y += 48
	own(kindButton, T("setup.default", "Yggdrasill Zip"), m, y, w, 36, idSetDefault)
	y += 42
	label(T("setup.defaultHint", "Yggdrasill Zip", ".zip, .7z, .rar, .tar, .gz …"), fontNormal)
	sets.chkStart = check(T("setup.startMenu"), idSetStart, hasShortcut(shortcutStart, "Yggdrasill Zip"))
	if exeOnDesktop() {
		sets.chkDesktop = check(T("setup.desktop")+"  "+T("setup.onDesktop"), idSetDesktop, false)
		pEnableWindow.Call(sets.chkDesktop, 0)
	} else {
		sets.chkDesktop = check(T("setup.desktop"), idSetDesktop, hasShortcut(shortcutDesktop, "Yggdrasill Zip"))
	}
	y += 2
	label(T("setup.taskbar"), fontNormal)
	chkContext = check(T("chkContext"), idContext, contextMenuInstalled())
	sets.ctls = append(sets.ctls, chkContext)
	sets.chkUpd = check(T("updAuto"), idSetUpd, cfg.AutoUpdate)
	label(T("setup.updRec"), fontNormal)
	if !sets.welcome {
		y += 4
		sets.extractY = y
		btnExtractTo = own(kindDropdown, "", m, y, w, 32, idExtractTo)
		y += 42
		chkExtractAsk = own(kindCheck, "", m, y, w, 28, idExtractAsk)
		checked[chkExtractAsk] = cfg.ExtractAsk
		setText(chkExtractAsk, T("extractAsk"))
		y += 34
		layoutExtract()
		pEnableWindow.Call(btnExtractTo, boolPtr(!busy.Load()))
	}
	closeText := T("btnClose")
	if sets.welcome {
		closeText = T("setup.done")
	}
	y += 6
	sets.btnClose = own(kindButton, closeText, setsW-m-140, y, 140, 36, idSettingsClose)
	h := y + 36 + 14

	r := rect{0, 0, scale(setsW), scale(h)}
	pAdjustWindowRectEx.Call(uintptr(unsafe.Pointer(&r)), uintptr(style), 0, 0x1)
	ww, wh := r.right-r.left, r.bottom-r.top
	var mr rect
	pGetWindowRect.Call(hwndMain, uintptr(unsafe.Pointer(&mr)))
	x, yy := mr.left+(mr.right-mr.left-ww)/2, mr.top+(mr.bottom-mr.top-wh)/2
	if yy < 0 {
		yy = 0
	}
	pSetWindowPos.Call(p, 0, uintptr(x), uintptr(yy), uintptr(ww), uintptr(wh), 0x4)
	settingsApplyTheme()
	pShowWindow.Call(p, 1)
	pSetFocus.Call(sets.btnClose)
}

func boolPtr(b bool) uintptr {
	if b {
		return 1
	}
	return 0
}

// settingsApplyLanguage: nytt språk gir nye tekstlengder, så vinduet lages på nytt.
func settingsApplyLanguage() {
	if btnSettings != 0 {
		setText(btnSettings, T("btnSettings"))
	}
	if sets.hwnd == 0 {
		return
	}
	sets.rebuilding = true
	settingsClose()
	sets.rebuilding = false
	openSettings()
}

func settingsApplyTheme() {
	if sets.hwnd == 0 {
		return
	}
	setDarkTitleBar(sets.hwnd, isDark)
	redrawAll(sets.hwnd)
}

func settingsClose() {
	if sets.hwnd == 0 {
		return
	}
	for _, h := range sets.ctls {
		delete(kinds, h)
		delete(checked, h)
	}
	chkContext, btnExtractTo, chkExtractAsk = 0, 0, 0
	h := sets.hwnd
	sets.hwnd, sets.ctls = 0, nil
	pDestroyWindow.Call(h)
	if sets.rebuilding {
		return
	}
	if sets.welcome {
		sets.welcome = false
		cfg.SetupDone = true
		saveCfg()
	}
	pSetForegroundWin.Call(hwndMain)
}

func settingsProc(hwnd uintptr, m uint32, wp, lp uintptr) uintptr {
	if r, ok := handleColors(hwnd, m, wp, lp); ok {
		return r
	}
	switch m {
	case wmCommand:
		code := (wp >> 16) & 0xFFFF
		switch wp & 0xFFFF {
		case idSettingsClose, idCancel:
			settingsClose()
			return 0
		case idSetDefault:
			if code == bnClicked {
				if err := openDefaultApps(hwnd, zipIdentity()); err != nil {
					msgBoxOwner(hwnd, T("setup.error", err.Error()), mbOK|mbIconError)
				}
			}
			return 0
		case idSetStart, idSetDesktop:
			if code != bnClicked && code != bnDoubleClicked {
				return 0
			}
			kind := shortcutStart
			if lp == sets.chkDesktop {
				kind = shortcutDesktop
			}
			if err := setShortcut(kind, zipIdentity(), !hasShortcut(kind, "Yggdrasill Zip")); err != nil {
				msgBoxOwner(hwnd, T("setup.error", err.Error()), mbOK|mbIconError)
			}
			checked[lp] = hasShortcut(kind, "Yggdrasill Zip")
			pInvalidateRect.Call(lp, 0, 1)
			return 0
		case idSetUpd:
			if code != bnClicked && code != bnDoubleClicked {
				return 0
			}
			cfg.AutoUpdate = !cfg.AutoUpdate
			saveCfg()
			checked[lp] = cfg.AutoUpdate
			pInvalidateRect.Call(lp, 0, 1)
			if upd.hwnd != 0 && len(upd.btns) > 1 {
				checked[upd.btns[1]] = cfg.AutoUpdate
				pInvalidateRect.Call(upd.btns[1], 0, 1)
			}
			return 0
		}
		// Språk, tema, høyreklikk-meny og utpakking håndteres av hovedvinduet.
		return wndProc(hwndMain, m, wp, lp)
	case wmClose:
		settingsClose()
		return 0
	}
	r, _, _ := pDefWindowProcW.Call(hwnd, uintptr(m), wp, lp)
	return r
}
