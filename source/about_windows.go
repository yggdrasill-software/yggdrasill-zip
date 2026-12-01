//go:build windows

package main

// «Om»-vinduet: navn og versjon, hva programmet kan, litt om Yggdrasill,
// og knapper til GitHub-siden og tilbakemelding.

import (
	"syscall"
	"unsafe"
)

const (
	idAbout         = 117 // knappen i hovedvinduet
	idAboutGitHub   = 501
	idAboutFeedback = 502
	idAboutNews     = 503
	idAboutClose    = idCancel // Esc lukker
)

var (
	btnAbout uintptr
	about    struct {
		hwnd             uintptr
		hTitle, hVersion uintptr
		hText            uintptr
		btns             []uintptr // GitHub, Tilbakemelding, Lukk
		classDone        bool
	}
)

func openAbout() {
	if about.hwnd == 0 {
		createAbout()
	}
	pShowWindow.Call(about.hwnd, 9)
	pSetForegroundWin.Call(about.hwnd)
	pSetFocus.Call(about.btns[2])
}

func createAbout() {
	hinst, _, _ := pGetModuleHandleW.Call(0)
	cls := u16("YggdrasillZipAbout")
	if !about.classDone {
		cursor, _, _ := pLoadCursorW.Call(0, 32512)
		icon, _, _ := pLoadImageW.Call(hinst, uintptr(unsafe.Pointer(u16("APP"))), 1, 0, 0, 0x40)
		wc := wndClassEx{lpfnWndProc: syscall.NewCallback(aboutProc), hInstance: hinst, hIcon: icon,
			hIconSm: icon, hCursor: cursor, lpszClassName: cls}
		wc.cbSize = uint32(unsafe.Sizeof(wc))
		pRegisterClassExW.Call(uintptr(unsafe.Pointer(&wc)))
		about.classDone = true
	}
	w, h := scale(660), scale(600)
	var mr rect
	pGetWindowRect.Call(hwndMain, uintptr(unsafe.Pointer(&mr)))
	x, y := mr.left+(mr.right-mr.left-w)/2, mr.top+(mr.bottom-mr.top-h)/2
	if y < 0 {
		y = 0
	}
	about.hwnd, _, _ = pCreateWindowExW.Call(0, uintptr(unsafe.Pointer(cls)), uintptr(unsafe.Pointer(u16(""))),
		0x00CF0000|0x02000000, uintptr(x), uintptr(y), uintptr(w), uintptr(h), hwndMain, 0, hinst, 0)
	p := about.hwnd
	static := uint32(wsChild | wsVisible | ssLeft | ssNoPrefix)
	about.hTitle = createIn(p, 0, "STATIC", "Yggdrasill Zip", static, 0, 0, 10, 10, 0)
	send(about.hTitle, wmSetFont, fontBig, 1)
	about.hVersion = createIn(p, 0, "STATIC", "", static, 0, 0, 10, 10, 0)
	about.hText = createIn(p, 0x200, "EDIT", "", wsChild|wsVisible|wsTabStop|wsVScroll|esMultiline|esAutoVScr|esReadOnly, 0, 0, 10, 10, 0)
	about.btns = []uintptr{
		ownerButton(p, kindButton, "", 0, 0, 10, 10, idAboutGitHub),
		ownerButton(p, kindButton, "", 0, 0, 10, 10, idAboutFeedback),
		ownerButton(p, kindButton, "", 0, 0, 10, 10, idAboutClose),
		ownerButton(p, kindButton, "", 0, 0, 10, 10, idAboutNews),
	}
	aboutApplyLanguage()
	aboutApplyTheme()
	aboutLayout()
}

// aboutMainButton plasserer «Om»-knappen rett til høyre for «Tilbakemelding».
func aboutMainButton() {
	if btnAbout == 0 {
		return
	}
	setText(btnAbout, T("btnAbout"))
	var r rect
	pGetWindowRect.Call(btnFeedback, uintptr(unsafe.Pointer(&r)))
	fw := r.right - r.left
	w := textWidth(T("btnAbout"), fontNormal) + scale(32)
	if w < scale(80) {
		w = scale(80)
	}
	pSetWindowPos.Call(btnAbout, 0, uintptr(scale(16)+fw+scale(8)), uintptr(yy(434)), uintptr(w), uintptr(scale(30)), 0x4|0x10)
	pInvalidateRect.Call(btnAbout, 0, 1)
}

func aboutApplyLanguage() {
	aboutMainButton()
	if about.hwnd == 0 {
		return
	}
	setText(about.hwnd, T("aboutTitle"))
	setText(about.hVersion, VersionLine())
	setText(about.hText, AboutText())
	setText(about.btns[0], "GitHub ↗") // samme som i Yggdrasill PDF
	setText(about.btns[1], T("btnFeedback"))
	setText(about.btns[2], T("btnClose"))
	setText(about.btns[3], T("news.btn"))
	redrawAll(about.hwnd)
}

func aboutApplyTheme() {
	if about.hwnd == 0 {
		return
	}
	setDarkTitleBar(about.hwnd, isDark)
	if isDark {
		pSetWindowTheme.Call(about.hText, uintptr(unsafe.Pointer(u16("DarkMode_Explorer"))), 0)
	} else {
		pSetWindowTheme.Call(about.hText, 0, 0)
	}
	redrawAll(about.hwnd)
}

func aboutLayout() {
	var r rect
	pGetClientRect.Call(about.hwnd, uintptr(unsafe.Pointer(&r)))
	W, H := r.right, r.bottom
	m := scale(16)
	w := W - 2*m
	mv := func(h uintptr, x, y, cw, ch int32) {
		pSetWindowPos.Call(h, 0, uintptr(x), uintptr(y), uintptr(cw), uintptr(ch), 0x4|0x10)
	}
	y := m
	mv(about.hTitle, m, y, w, scale(28))
	y += scale(32)
	mv(about.hVersion, m, y, w, scale(22))
	y += scale(32)
	btnH := scale(38)
	textH := H - m - btnH - scale(14) - y
	if textH < scale(60) {
		textH = scale(60)
	}
	mv(about.hText, m, y, w, textH)
	by := H - m - btnH
	gw := scale(130)
	fw := max(textWidth(T("btnFeedback"), fontNormal)+scale(32), scale(130))
	cw := scale(110)
	mv(about.btns[0], m, by, gw, btnH)
	mv(about.btns[1], m+gw+scale(10), by, fw, btnH)
	mv(about.btns[2], W-m-cw, by, cw, btnH)
	nw := max(textWidth(T("news.btn"), fontNormal)+scale(32), scale(110))
	mv(about.btns[3], m+gw+fw+scale(20), by, nw, btnH)
	pInvalidateRect.Call(about.hwnd, 0, 1)
}

func aboutProc(hwnd uintptr, m uint32, wp, lp uintptr) uintptr {
	if r, ok := handleColors(hwnd, m, wp, lp); ok {
		return r
	}
	switch m {
	case wmSize:
		if len(about.btns) == 4 {
			aboutLayout()
		}
		return 0
	case wmGetMinMax:
		mmi := (*[10]int32)(unsafe.Pointer(lp))
		mmi[6], mmi[7] = scale(620), scale(420)
		return 0
	case wmCommand:
		if (wp>>16)&0xFFFF != bnClicked {
			return 0
		}
		switch wp & 0xFFFF {
		case idAboutGitHub:
			openURL(RepoPage)
		case idAboutFeedback:
			openFeedback()
		case idAboutNews:
			showNews()
		case idAboutClose:
			pDestroyWindow.Call(hwnd)
		}
		return 0
	case wmClose:
		pDestroyWindow.Call(hwnd)
		return 0
	case wmDestroy:
		for _, b := range about.btns {
			delete(kinds, b)
		}
		about.hwnd, about.btns = 0, nil
		return 0
	}
	r, _, _ := pDefWindowProcW.Call(hwnd, uintptr(m), wp, lp)
	return r
}

// ---------- Hva er nytt ----------

// newsAtStartup viser «Hva er nytt» én gang etter en oppdatering. Ved aller første
// start (ingen innstillinger fra før) vises velkomstvinduet i stedet.
func newsAtStartup(existingUser bool) {
	if cfg.SeenVersion == AppVersion {
		return
	}
	cfg.SeenVersion = AppVersion
	saveCfg()
	if existingUser {
		showNews()
	}
}
