//go:build windows

package main

// Tilbakemeldingsvinduet: melding, valgfri e-post og «Send». Meldingen sendes
// over internett først når brukeren trykker «Send» (se feedback.go).
// Samme løsning som i Yggdrasill PDF.

import (
	"context"
	"fmt"
	"os"
	"strings"
	"syscall"
	"unsafe"
)

const (
	wmFeedbackDone = wmApp + 10
	idFeedback     = 115

	idFbSend     = idOK     // Enter i e-postfeltet sender
	idFbCancel   = idCancel // Esc lukker
	idFbTech     = 210
	idFbTechShow = 211

	esMultiline  = 0x0004
	esAutoVScr   = 0x0040
	esAutoHScr   = 0x0080
	esWantReturn = 0x1000
	wsVScroll    = 0x00200000
)

var (
	pOpenClipboard    = user32.NewProc("OpenClipboard")
	pCloseClipboard   = user32.NewProc("CloseClipboard")
	pEmptyClipboard   = user32.NewProc("EmptyClipboard")
	pSetClipboardData = user32.NewProc("SetClipboardData")
	pGlobalAlloc      = kernel32.NewProc("GlobalAlloc")
	pGlobalLock       = kernel32.NewProc("GlobalLock")
	pGlobalUnlock     = kernel32.NewProc("GlobalUnlock")
)

var btnFeedback uintptr // knappen nederst i hovedvinduet

var fb struct {
	hwnd                    uintptr
	hTitle, hIntro, hMsgLbl uintptr
	hMsg, hEmailLbl, hEmail uintptr
	hIncluded, hStatus      uintptr
	chkTech, btnTechShow    uintptr
	tech                    string    // teknisk info (sendes bare hvis brukeren huker av)
	btns                    []uintptr // Send, Avbryt
	sending                 bool
	program                 string
	result                  chan error
	classDone               bool
}

func windowsVersion() string {
	var v osVersionInfo
	v.size = uint32(unsafe.Sizeof(v))
	pRtlGetVersion.Call(uintptr(unsafe.Pointer(&v)))
	return fmt.Sprintf("%d.%d.%d", v.major, v.minor, v.build)
}

// openFeedback åpner tilbakemeldingsvinduet (eller viser det som er åpent).
func openFeedback() {
	if fb.hwnd == 0 {
		createFeedback()
	}
	pShowWindow.Call(fb.hwnd, 9) // SW_RESTORE
	pSetForegroundWin.Call(fb.hwnd)
	pSetFocus.Call(fb.hMsg)
}

func createFeedback() {
	hinst, _, _ := pGetModuleHandleW.Call(0)
	cls := u16("YggdrasillZipFeedback")
	if !fb.classDone {
		cursor, _, _ := pLoadCursorW.Call(0, 32512)
		icon, _, _ := pLoadImageW.Call(hinst, uintptr(unsafe.Pointer(u16("APP"))), 1, 0, 0, 0x40) // LR_DEFAULTSIZE
		wc := wndClassEx{lpfnWndProc: syscall.NewCallback(feedbackProc), hInstance: hinst, hIcon: icon,
			hIconSm: icon, hCursor: cursor, lpszClassName: cls}
		wc.cbSize = uint32(unsafe.Sizeof(wc))
		pRegisterClassExW.Call(uintptr(unsafe.Pointer(&wc)))
		fb.classDone = true
	}
	fb.result = make(chan error, 1)
	fb.program = ProgramInfo(windowsVersion())
	fb.tech = collectTechInfo().Text()

	w, h := scale(600), scale(640)
	var mr rect
	pGetWindowRect.Call(hwndMain, uintptr(unsafe.Pointer(&mr)))
	x, y := mr.left+(mr.right-mr.left-w)/2, mr.top+(mr.bottom-mr.top-h)/2
	if y < 0 {
		y = 0
	}
	fb.hwnd, _, _ = pCreateWindowExW.Call(0, uintptr(unsafe.Pointer(cls)), uintptr(unsafe.Pointer(u16(""))),
		0x00CF0000|0x02000000, /* WS_OVERLAPPEDWINDOW|WS_CLIPCHILDREN */
		uintptr(x), uintptr(y), uintptr(w), uintptr(h), hwndMain, 0, hinst, 0)
	p := fb.hwnd
	static := uint32(wsChild | wsVisible | ssLeft | ssNoPrefix)
	fb.hTitle = createIn(p, 0, "STATIC", "", static, 0, 0, 10, 10, 0)
	send(fb.hTitle, wmSetFont, fontBold, 1)
	fb.hIntro = createIn(p, 0, "STATIC", "", static, 0, 0, 10, 10, 0)
	fb.hMsgLbl = createIn(p, 0, "STATIC", "", static, 0, 0, 10, 10, 0)
	fb.hMsg = createIn(p, 0x200, "EDIT", "", wsChild|wsVisible|wsTabStop|wsVScroll|esMultiline|esAutoVScr|esWantReturn, 0, 0, 10, 10, 0)
	fb.hEmailLbl = createIn(p, 0, "STATIC", "", static, 0, 0, 10, 10, 0)
	fb.hEmail = createIn(p, 0x200, "EDIT", "", wsChild|wsVisible|wsTabStop|esAutoHScr, 0, 0, 10, 10, 0)
	fb.hIncluded = createIn(p, 0, "STATIC", "", static, 0, 0, 10, 10, 0)
	fb.hStatus = createIn(p, 0, "STATIC", "", static, 0, 0, 10, 10, 0)
	fb.chkTech = ownerButton(p, kindCheck, "", 0, 0, 10, 10, idFbTech)
	checked[fb.chkTech] = false
	fb.btnTechShow = ownerButton(p, kindButton, "", 0, 0, 10, 10, idFbTechShow)
	fb.btns = []uintptr{
		ownerButton(p, kindButton, "", 0, 0, 10, 10, idFbSend),
		ownerButton(p, kindButton, "", 0, 0, 10, 10, idFbCancel),
	}
	send(fb.btns[0], wmSetFont, fontBold, 1)
	send(fb.hMsg, 0x00C5 /* EM_LIMITTEXT */, 20000, 0)
	send(fb.hEmail, 0x00C5, 200, 0)
	feedbackApplyLanguage()
	feedbackApplyTheme()
	feedbackLayout()
}

func feedbackApplyLanguage() {
	if fb.hwnd == 0 {
		return
	}
	setText(fb.hwnd, T("fbTitle")+" – Yggdrasill Zip")
	setText(fb.hTitle, T("fbTitle"))
	setText(fb.hIntro, T("fbIntro"))
	setText(fb.hMsgLbl, T("fbMessage"))
	setText(fb.hEmailLbl, T("fbEmail"))
	fb.program = ProgramInfo(windowsVersion())
	setText(fb.hIncluded, T("fbIncluded", fb.program))
	setText(fb.chkTech, T("fbTech"))
	setText(fb.btnTechShow, T("fbTechShow"))
	setText(fb.btns[0], T("fbSend"))
	setText(fb.btns[1], T("cancel"))
	if fb.sending {
		setText(fb.hStatus, T("fbSending"))
	} else {
		setText(fb.hStatus, "")
	}
	redrawAll(fb.hwnd)
}

func feedbackApplyTheme() {
	if fb.hwnd == 0 {
		return
	}
	setDarkTitleBar(fb.hwnd, isDark)
	if isDark {
		pSetWindowTheme.Call(fb.hMsg, uintptr(unsafe.Pointer(u16("DarkMode_Explorer"))), 0) // mørk rullefelt
		pSetWindowTheme.Call(fb.hEmail, uintptr(unsafe.Pointer(u16("DarkMode_CFD"))), 0)
	} else {
		pSetWindowTheme.Call(fb.hMsg, 0, 0)
		pSetWindowTheme.Call(fb.hEmail, 0, 0)
	}
	redrawAll(fb.hwnd)
}

func feedbackLayout() {
	var r rect
	pGetClientRect.Call(fb.hwnd, uintptr(unsafe.Pointer(&r)))
	W, H := r.right, r.bottom
	m := scale(16)
	w := W - 2*m
	mv := func(h uintptr, x, y, cw, ch int32) {
		pSetWindowPos.Call(h, 0, uintptr(x), uintptr(y), uintptr(cw), uintptr(ch), 0x4|0x10)
	}
	y := m
	mv(fb.hTitle, m, y, w, scale(26))
	y += scale(32)
	mv(fb.hIntro, m, y, w, scale(84)) // plass til fem linjer
	y += scale(90)
	mv(fb.hMsgLbl, m, y, w, scale(20))
	y += scale(22)

	btnH := scale(38)
	// Fra bunnen: knapper, status, «sendes også med», e-postfelt og -tekst.
	bottom := H - m - btnH - scale(8) - scale(22) - scale(36) - scale(44) - scale(36) - scale(22) - scale(10)
	msgH := bottom - y
	if msgH < scale(60) {
		msgH = scale(60)
	}
	mv(fb.hMsg, m, y, w, msgH)
	y += msgH + scale(10)
	mv(fb.hEmailLbl, m, y, w, scale(20))
	y += scale(22)
	mv(fb.hEmail, m, y, w, scale(28))
	y += scale(36)
	mv(fb.hIncluded, m, y, w, scale(40))
	y += scale(44)
	showW := textWidth(T("fbTechShow"), fontNormal) + scale(28)
	mv(fb.chkTech, m, y, w-showW-scale(8), scale(28))
	mv(fb.btnTechShow, W-m-showW, y, showW, scale(30))
	y += scale(36)
	mv(fb.hStatus, m, y, w, scale(20))
	bw := scale(130)
	mv(fb.btns[1], W-m-bw, H-m-btnH, bw, btnH)
	mv(fb.btns[0], W-m-2*bw-scale(10), H-m-btnH, bw, btnH)
	pInvalidateRect.Call(fb.hwnd, 0, 1)
}

func feedbackSend() {
	if fb.sending {
		return
	}
	msg := strings.TrimSpace(windowText(fb.hMsg))
	if msg == "" {
		msgBoxOwner(fb.hwnd, T("fbEmpty"), mbOK|mbIconWarning)
		pSetFocus.Call(fb.hMsg)
		return
	}
	email := windowText(fb.hEmail)
	fb.sending = true
	for _, b := range fb.btns {
		pEnableWindow.Call(b, 0)
	}
	setText(fb.hStatus, T("fbSending"))
	program, hwnd, result := feedbackProgram(), fb.hwnd, fb.result
	go func() {
		result <- SendFeedback(context.Background(), FeedbackFormURL, msg, email, program)
		post(hwnd, wmFeedbackDone, 0, 0)
	}()
}

func feedbackDone(err error) {
	fb.sending = false
	for _, b := range fb.btns {
		pEnableWindow.Call(b, 1)
	}
	if err == nil {
		setText(fb.hStatus, "")
		msgBoxOwner(fb.hwnd, T("fbThanks"), mbOK|0x40 /* MB_ICONINFORMATION */)
		pDestroyWindow.Call(fb.hwnd)
		if !busy.Load() {
			setStatus(func() string { return T("fbThanks") })
		}
		return
	}
	// Ikke sendt (f.eks. uten nett): teksten blir stående, og brukeren kan prøve
	// igjen eller bruke e-post i stedet.
	setText(fb.hStatus, T("failed"))
	copyToClipboard(FeedbackAddress)
	if msgBoxOwner(fb.hwnd, T("fbFailed", FeedbackAddress), mbYesNo|mbIconWarning) != idYes {
		return
	}
	msg, email := windowText(fb.hMsg), windowText(fb.hEmail)
	link := MailtoURL(FeedbackAddress, FeedbackSubject(), FeedbackMailBody(msg, email, feedbackProgram()))
	r, _, _ := pShellExecuteW.Call(fb.hwnd, uintptr(unsafe.Pointer(u16("open"))),
		uintptr(unsafe.Pointer(u16(link))), 0, 0, 1)
	if r <= 32 { // ikke noe e-postprogram satt opp
		msgBoxOwner(fb.hwnd, T("fbNoMail", FeedbackAddress), mbOK|0x40)
	}
}

func copyToClipboard(text string) {
	u, err := syscall.UTF16FromString(text)
	if err != nil {
		return
	}
	if r, _, _ := pOpenClipboard.Call(hwndMain); r == 0 {
		return
	}
	defer pCloseClipboard.Call()
	pEmptyClipboard.Call()
	h, _, _ := pGlobalAlloc.Call(0x0002, uintptr(len(u)*2)) // GMEM_MOVEABLE
	if h == 0 {
		return
	}
	p, _, _ := pGlobalLock.Call(h)
	if p == 0 {
		return
	}
	copy(unsafe.Slice((*uint16)(unsafe.Pointer(p)), len(u)), u)
	pGlobalUnlock.Call(h)
	pSetClipboardData.Call(13, h) // CF_UNICODETEXT
}

func feedbackProc(hwnd uintptr, m uint32, wp, lp uintptr) uintptr {
	if r, ok := handleColors(hwnd, m, wp, lp); ok {
		return r
	}
	switch m {
	case wmSize:
		if len(fb.btns) == 2 {
			feedbackLayout()
		}
		return 0
	case wmGetMinMax:
		mmi := (*[10]int32)(unsafe.Pointer(lp)) // MINMAXINFO: ptMinTrackSize er nr. 6 og 7
		mmi[6], mmi[7] = scale(460), scale(520)
		return 0
	case wmCommand:
		code := (wp >> 16) & 0xFFFF
		if code != bnClicked && code != bnDoubleClicked {
			return 0
		}
		switch wp & 0xFFFF {
		case idFbTech:
			checked[fb.chkTech] = !checked[fb.chkTech]
			pInvalidateRect.Call(fb.chkTech, 0, 1)
		case idFbTechShow:
			// Viser nøyaktig det som sendes med (med teknisk info, også om den ikke er huket av ennå).
			msgBoxOwner(fb.hwnd, T("fbTechWhat", fb.program+"\n"+fb.tech), mbOK|0x40)
		case idFbSend:
			feedbackSend()
		case idFbCancel:
			if !fb.sending {
				pDestroyWindow.Call(hwnd)
			}
		}
		return 0
	case wmFeedbackDone:
		select {
		case err := <-fb.result:
			feedbackDone(err)
		default:
		}
		return 0
	case wmClose:
		if !fb.sending {
			pDestroyWindow.Call(hwnd)
		}
		return 0
	case wmDestroy:
		for _, b := range append(fb.btns, fb.chkTech, fb.btnTechShow) {
			delete(kinds, b)
			delete(checked, b)
		}
		fb.hwnd, fb.btns, fb.sending = 0, nil, false
		return 0
	}
	r, _, _ := pDefWindowProcW.Call(hwnd, uintptr(m), wp, lp)
	return r
}

// feedbackProgram er feltet «Program»: versjon, Windows og språk, pluss teknisk info hvis brukeren har huket av.
func feedbackProgram() string {
	if checked[fb.chkTech] && fb.tech != "" {
		return fb.program + "\n" + fb.tech
	}
	return fb.program
}

// offerCrashReport spør om rapporten fra en krasj skal sendes. Svarer brukeren ja,
// åpnes tilbakemeldingsvinduet med rapporten (uten brukernavn og filstier) i
// meldingsfeltet. Ingenting sendes før brukeren selv trykker «Send».
func offerCrashReport(report string) {
	if msgBox(T("crashAsk", "Yggdrasill Zip"), mbYesNo|mbIconWarning) != idYes {
		return
	}
	home, _ := os.UserHomeDir()
	clean := SanitizeCrash(report, home, os.Getenv("USERNAME"))
	openFeedback()
	text := T("crashIntro") + "\n\n" + clean
	setText(fb.hMsg, strings.ReplaceAll(strings.ReplaceAll(text, "\r\n", "\n"), "\n", "\r\n"))
	checked[fb.chkTech] = true // teknisk info hjelper ved feil (kan fjernes før sending)
	pInvalidateRect.Call(fb.chkTech, 0, 1)
}
