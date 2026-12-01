//go:build windows

package main

// Meldingsvinduer (info, advarsel, feil, ja/nei) som følger lys og mørk modus.
// Windows' egen MessageBox er alltid lys, og den er vanskelig å lese når resten
// av programmet er mørkt. Dette vinduet bruker de samme fargene og knappene som
// resten av programmet, og får rullefelt hvis teksten er lang.

import (
	"strings"
	"syscall"
	"unicode/utf16"
	"unsafe"
)

const (
	idDlgYes = 6 // IDYES
	idDlgNo  = 7 // IDNO
)

var (
	pGetFocusD        = user32.NewProc("GetFocus")
	pMessageBeep      = user32.NewProc("MessageBeep")
	pIsIconic         = user32.NewProc("IsIconic")
	pIsWindowVisibleD = user32.NewProc("IsWindowVisible")
)

var mdlg struct {
	hwnd      uintptr
	btns      []uintptr
	yesNo     bool
	result    int
	done      bool
	classDone bool
}

// themedBox viser en melding og venter på svar, som MessageBox.
// Svarer idYes, idDlgNo eller idOK.
func themedBox(owner uintptr, text string, flags uintptr) int {
	if mdlg.hwnd != 0 || bgBrush == 0 || fontNormal == 0 {
		// Et meldingsvindu er allerede åpent (eller programmet er ikke klart ennå).
		r, _, _ := pMessageBoxW.Call(owner, uintptr(unsafe.Pointer(u16(text))), uintptr(unsafe.Pointer(u16("Yggdrasill Zip"))), flags)
		return int(r)
	}
	hinst, _, _ := pGetModuleHandleW.Call(0)
	cls := u16("YggdrasillZipDialog")
	if !mdlg.classDone {
		cursor, _, _ := pLoadCursorW.Call(0, 32512)
		icon, _, _ := pLoadImageW.Call(hinst, uintptr(unsafe.Pointer(u16("APP"))), 1, 0, 0, 0x40)
		wc := wndClassEx{lpfnWndProc: syscall.NewCallback(themedBoxProc), hInstance: hinst, hIcon: icon,
			hIconSm: icon, hCursor: cursor, lpszClassName: cls}
		wc.cbSize = uint32(unsafe.Sizeof(wc))
		pRegisterClassExW.Call(uintptr(unsafe.Pointer(&wc)))
		mdlg.classDone = true
	}
	if owner != 0 {
		if v, _, _ := pIsWindowVisibleD.Call(owner); v == 0 {
			owner = hwndMain
		}
	}
	mdlg.yesNo = flags&0xF == mbYesNo
	mdlg.done = false
	mdlg.result = idOK
	if mdlg.yesNo {
		mdlg.result = idDlgNo
	}

	// Mål teksten (i piksler) for å finne passe størrelse.
	text = strings.ReplaceAll(strings.ReplaceAll(text, "\r\n", "\n"), "\n", "\r\n")
	m, glyphW, gap := scale(18), scale(32), scale(12)
	textW := scale(420)
	if len(text) > 600 {
		textW = scale(540)
	}
	tu := utf16.Encode([]rune(text))
	if len(tu) == 0 {
		tu = []uint16{' '}
	}
	hdc, _, _ := pGetDC.Call(0)
	old, _, _ := pSelectObject.Call(hdc, fontNormal)
	calc := rect{0, 0, textW, 0}
	pDrawTextW.Call(hdc, uintptr(unsafe.Pointer(&tu[0])), uintptr(len(tu)), uintptr(unsafe.Pointer(&calc)),
		0x10|0x800|dtCalcRect|0x2000) // WORDBREAK|NOPREFIX|CALCRECT|EDITCONTROL
	pSelectObject.Call(hdc, old)
	pReleaseDC.Call(0, hdc)
	maxH := scale(440)
	if sh, _, _ := pGetSystemMetrics.Call(1); sh > 0 {
		maxH = min(maxH, int32(sh)*6/10)
	}
	textH := calc.bottom - calc.top + scale(4)
	scroll := textH > maxH
	if scroll {
		textH = maxH
		textW += scale(18)
	}
	textH = max(textH, scale(32))
	btnW, btnH := scale(96), scale(32)
	cw := m + glyphW + gap + textW + m
	ch := m + textH + scale(16) + btnH + m

	style := uint32(wsCaption | 0x00080000 | 0x02000000) // CAPTION|SYSMENU|CLIPCHILDREN
	wr := rect{0, 0, cw, ch}
	pAdjustWindowRectEx.Call(uintptr(unsafe.Pointer(&wr)), uintptr(style), 0, 0x1)
	ww, wh := wr.right-wr.left, wr.bottom-wr.top
	var or rect
	if ic, _, _ := pIsIconic.Call(owner); owner != 0 && ic == 0 {
		pGetWindowRect.Call(owner, uintptr(unsafe.Pointer(&or)))
	} else {
		sw, _, _ := pGetSystemMetrics.Call(0)
		sh, _, _ := pGetSystemMetrics.Call(1)
		or = rect{0, 0, int32(sw), int32(sh)}
	}
	x, y := or.left+(or.right-or.left-ww)/2, max(0, or.top+(or.bottom-or.top-wh)/2)
	mdlg.hwnd, _, _ = pCreateWindowExW.Call(0x1, uintptr(unsafe.Pointer(cls)), uintptr(unsafe.Pointer(u16("Yggdrasill Zip"))),
		uintptr(style), uintptr(x), uintptr(y), uintptr(ww), uintptr(wh), owner, 0, hinst, 0)
	p := mdlg.hwnd
	setDarkTitleBar(p, isDark)
	place := func(h uintptr, x, y, w, hh int32) uintptr {
		pSetWindowPos.Call(h, 0, uintptr(x), uintptr(y), uintptr(w), uintptr(hh), 0x4|0x10)
		return h
	}
	glyph := "ⓘ"
	switch flags & 0xF0 {
	case mbIconWarning:
		glyph = "⚠"
	case mbIconError:
		glyph = "⛔"
	case 0x20:
		glyph = "?"
	}
	g := place(createIn(p, 0, "STATIC", glyph, wsChild|wsVisible|0x1 /* SS_CENTER */, 0, 0, 10, 10, 0), m, m-scale(2), glyphW, scale(32))
	send(g, wmSetFont, fontBig, 1)
	est := uint32(wsChild | wsVisible | esMultiline | esReadOnly)
	if scroll {
		est |= wsVScroll
	}
	hText := place(createIn(p, 0, "EDIT", text, est, 0, 0, 10, 10, 0), m+glyphW+gap, m, textW, textH)
	if isDark {
		pSetWindowTheme.Call(hText, uintptr(unsafe.Pointer(u16("DarkMode_Explorer"))), 0)
	}
	send(hText, 0x00B1, 0, 0) // EM_SETSEL: ingen markering
	send(hText, 0x0115, 6, 0) // WM_VSCROLL SB_TOP
	by := m + textH + scale(16)
	if mdlg.yesNo {
		mdlg.btns = []uintptr{
			place(ownerButton(p, kindButton, T("yes"), 0, 0, 10, 10, idDlgYes), cw-m-2*btnW-scale(8), by, btnW, btnH),
			place(ownerButton(p, kindButton, T("no"), 0, 0, 10, 10, idDlgNo), cw-m-btnW, by, btnW, btnH),
		}
	} else {
		mdlg.btns = []uintptr{place(ownerButton(p, kindButton, T("ok"), 0, 0, 10, 10, idOK), cw-m-btnW, by, btnW, btnH)}
	}

	if owner != 0 {
		pEnableWindow.Call(owner, 0)
	}
	pShowWindow.Call(p, 1)
	pSetFocus.Call(mdlg.btns[0])
	pMessageBeep.Call(flags & 0xF0)

	var mm msg
	for !mdlg.done {
		r, _, _ := pGetMessageW.Call(uintptr(unsafe.Pointer(&mm)), 0, 0, 0)
		if int32(r) <= 0 {
			pPostQuitMessage.Call(mm.wParam)
			break
		}
		if ok, _, _ := pIsDialogMessageW.Call(p, uintptr(unsafe.Pointer(&mm))); ok != 0 {
			continue
		}
		pTranslateMessage.Call(uintptr(unsafe.Pointer(&mm)))
		pDispatchMessageW.Call(uintptr(unsafe.Pointer(&mm)))
	}
	if owner != 0 {
		pEnableWindow.Call(owner, 1)
	}
	if mdlg.hwnd != 0 {
		pDestroyWindow.Call(mdlg.hwnd)
	}
	if owner != 0 {
		pSetForegroundWin.Call(owner)
	}
	if mdlg.result == idDlgYes {
		return idYes
	}
	return mdlg.result
}

func themedBoxFinish(r int) {
	mdlg.result = r
	mdlg.done = true
}

// themedBoxCancel: Esc, lukkeknappen eller «Nei».
func themedBoxCancel() {
	if mdlg.yesNo {
		themedBoxFinish(idDlgNo)
	} else {
		themedBoxFinish(idOK)
	}
}

func themedBoxProc(hwnd uintptr, m uint32, wp, lp uintptr) uintptr {
	if r, ok := handleColors(hwnd, m, wp, lp); ok {
		return r
	}
	switch m {
	case wmCommand:
		switch wp & 0xFFFF {
		case idDlgYes:
			themedBoxFinish(idDlgYes)
		case idDlgNo:
			themedBoxFinish(idDlgNo)
		case idOK: // OK, eller Enter
			if f, _, _ := pGetFocusD.Call(); mdlg.yesNo && len(mdlg.btns) == 2 && f == mdlg.btns[1] {
				themedBoxFinish(idDlgNo)
			} else if mdlg.yesNo {
				themedBoxFinish(idDlgYes)
			} else {
				themedBoxFinish(idOK)
			}
		case idCancel:
			themedBoxCancel()
		}
		return 0
	case wmClose:
		themedBoxCancel()
		return 0
	case wmDestroy:
		for _, b := range mdlg.btns {
			delete(kinds, b)
		}
		mdlg.hwnd, mdlg.btns = 0, nil
		mdlg.done = true
		return 0
	}
	r, _, _ := pDefWindowProcW.Call(hwnd, uintptr(m), wp, lp)
	return r
}
