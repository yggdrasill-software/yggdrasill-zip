//go:build windows

package main

// «Hva er nytt – alle versjoner»: et eget vindu med hele endringsloggen, fra første
// publiserte versjon til nå, nyeste øverst. Vises én gang etter en oppdatering og
// fra knappen i Om-vinduet.

import (
	"strings"
	"syscall"
	"time"
	"unsafe"
)

const idNewsClose = idCancel // Esc lukker

// newsLog er alle publiserte versjoner, nyeste først. Ny versjon: legg den øverst
// (med tekst på norsk og engelsk) og flytt den forrige ned med fast versjon og dato.
var newsLog = []struct{ Version, Date, Key string }{
	{AppVersion, BuildDate, "news.v181"},
	{"1.8", "2026-12-01", "news.more18+news.patch1"},
	{"1.7", "2026-12-01", "news.body"},
	{"1.6", "2026-12-01", "news.v16"},
	{"1.5", "2026-12-01", "news.v15"},
}

// NewsText er hele endringsloggen på språket som er valgt.
func NewsText() string {
	var b strings.Builder
	for i, e := range newsLog {
		if i > 0 {
			b.WriteString("\n\n")
		}
		b.WriteString("Yggdrasill Zip " + e.Version)
		if d, err := time.Parse("2006-01-02", e.Date); err == nil {
			b.WriteString("   ·   " + FormatDate(langCode(), d))
		}
		for _, k := range strings.Split(e.Key, "+") { // flere nøkler skilles med +
			b.WriteString("\n" + T(k))
		}
	}
	return strings.ReplaceAll(b.String(), "\n", "\r\n")
}

var news struct {
	hwnd, hTitle, hText, btnClose uintptr
	classDone                     bool
}

func showNews() {
	if news.hwnd != 0 {
		pShowWindow.Call(news.hwnd, 9)
		pSetForegroundWin.Call(news.hwnd)
		return
	}
	hinst, _, _ := pGetModuleHandleW.Call(0)
	cls := u16("YggdrasillZipNews")
	if !news.classDone {
		cursor, _, _ := pLoadCursorW.Call(0, 32512)
		icon, _, _ := pLoadImageW.Call(hinst, uintptr(unsafe.Pointer(u16("APP"))), 1, 0, 0, 0x40)
		wc := wndClassEx{lpfnWndProc: syscall.NewCallback(newsProc), hInstance: hinst, hIcon: icon,
			hIconSm: icon, hCursor: cursor, lpszClassName: cls}
		wc.cbSize = uint32(unsafe.Sizeof(wc))
		pRegisterClassExW.Call(uintptr(unsafe.Pointer(&wc)))
		news.classDone = true
	}
	w, h := scale(620), scale(560)
	var mr rect
	pGetWindowRect.Call(hwndMain, uintptr(unsafe.Pointer(&mr)))
	x, y := mr.left+(mr.right-mr.left-w)/2, mr.top+(mr.bottom-mr.top-h)/2
	if y < 0 {
		y = 0
	}
	news.hwnd, _, _ = pCreateWindowExW.Call(0, uintptr(unsafe.Pointer(cls)), uintptr(unsafe.Pointer(u16(""))),
		0x00CF0000|0x02000000, uintptr(x), uintptr(y), uintptr(w), uintptr(h), hwndMain, 0, hinst, 0)
	p := news.hwnd
	news.hTitle = createIn(p, 0, "STATIC", "", wsChild|wsVisible|ssLeft|ssNoPrefix, 0, 0, 10, 10, 0)
	send(news.hTitle, wmSetFont, fontBold, 1)
	news.hText = createIn(p, 0x200, "EDIT", "", wsChild|wsVisible|wsTabStop|wsVScroll|esMultiline|esAutoVScr|esReadOnly, 0, 0, 10, 10, 0)
	news.btnClose = ownerButton(p, kindButton, "", 0, 0, 10, 10, idNewsClose)
	newsApplyLanguage()
	newsApplyTheme()
	newsLayout()
	pShowWindow.Call(p, 1)
	pSetFocus.Call(news.btnClose)
}

func newsApplyLanguage() {
	if news.hwnd == 0 {
		return
	}
	setText(news.hwnd, T("news.logTitle")+" – Yggdrasill Zip")
	setText(news.hTitle, T("news.logTitle"))
	setText(news.hText, NewsText())
	setText(news.btnClose, T("btnClose"))
	redrawAll(news.hwnd)
}

func newsApplyTheme() {
	if news.hwnd == 0 {
		return
	}
	setDarkTitleBar(news.hwnd, isDark)
	if isDark {
		pSetWindowTheme.Call(news.hText, uintptr(unsafe.Pointer(u16("DarkMode_Explorer"))), 0)
	} else {
		pSetWindowTheme.Call(news.hText, 0, 0)
	}
	redrawAll(news.hwnd)
}

func newsLayout() {
	var r rect
	pGetClientRect.Call(news.hwnd, uintptr(unsafe.Pointer(&r)))
	W, H := r.right, r.bottom
	m := scale(16)
	mv := func(h uintptr, x, y, cw, ch int32) {
		pSetWindowPos.Call(h, 0, uintptr(x), uintptr(y), uintptr(cw), uintptr(ch), 0x4|0x10)
	}
	mv(news.hTitle, m, m, W-2*m, scale(28))
	btnH := scale(38)
	top := m + scale(36)
	textH := H - m - btnH - scale(12) - top
	if textH < scale(60) {
		textH = scale(60)
	}
	mv(news.hText, m, top, W-2*m, textH)
	mv(news.btnClose, W-m-scale(130), H-m-btnH, scale(130), btnH)
	pInvalidateRect.Call(news.hwnd, 0, 1)
}

func newsProc(hwnd uintptr, m uint32, wp, lp uintptr) uintptr {
	if r, ok := handleColors(hwnd, m, wp, lp); ok {
		return r
	}
	switch m {
	case wmSize:
		if news.btnClose != 0 {
			newsLayout()
		}
		return 0
	case wmGetMinMax:
		mmi := (*[10]int32)(unsafe.Pointer(lp))
		mmi[6], mmi[7] = scale(420), scale(360)
		return 0
	case wmCommand:
		if wp&0xFFFF == idNewsClose {
			pDestroyWindow.Call(hwnd)
		}
		return 0
	case wmClose:
		pDestroyWindow.Call(hwnd)
		return 0
	case wmDestroy:
		delete(kinds, news.btnClose)
		news.hwnd, news.btnClose = 0, 0
		return 0
	}
	r, _, _ := pDefWindowProcW.Call(hwnd, uintptr(m), wp, lp)
	return r
}
