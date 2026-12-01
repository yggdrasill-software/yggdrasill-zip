//go:build windows

package main

// Oppdateringsvinduet og knappen «Se etter oppdateringer» nede til høyre.
// Samme løsning som i Yggdrasill PDF, med én ekstra sikring: etter byttet
// venter den gamle utgaven til den nye har startet ordentlig. Gjør den ikke
// det, settes den gamle programfila tilbake.

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"time"
	"unsafe"
)

const (
	wmUpdate   = wmApp + 11
	esReadOnly = 0x0800

	idUpdate      = 116 // knappen i hovedvinduet
	idUpdClose    = idCancel
	idUpdCheck    = 401
	idUpdAuto     = 402
	idUpdInstall  = 403
	idUpdRollback = 404
	idUpdRollMenu = 950 // + nummer i lista over eldre versjoner

	updatedFlag = "--updated" // den nye utgaven startes med dette etter en oppdatering
)

var (
	pCreateEventW = kernel32.NewProc("CreateEventW")
	pSetEvent     = kernel32.NewProc("SetEvent")
	pWaitForObj   = kernel32.NewProc("WaitForSingleObject")
)

var (
	btnUpdate      uintptr  // knappen nede til høyre i hovedvinduet
	latest         *Release // siste svar fra GitHub (nil = ikke sjekket)
	startedUpdated bool     // startet av en eldre utgave som nettopp oppdaterte
	updResults     = make(chan func(), 8)
	upd            struct {
		hwnd                             uintptr
		hTitle, hCurrent, hInfo, hStatus uintptr
		hNotes                           uintptr
		btns                             []uintptr // Se etter, avkrysning, Last ned, Lukk
		working                          bool
		classDone                        bool
		status                           string
	}
)

func updateReadyEventName() string { return `Local\YggdrasillZip.UpdateReady` }

// updPost kjører f i GUI-tråden (fra en bakgrunnsjobb).
func updPost(f func()) {
	updResults <- f
	post(hwndMain, wmUpdate, 0, 0)
}

func runUpdateResults() {
	for {
		select {
		case f := <-updResults:
			f()
		default:
			return
		}
	}
}

func updateButtonText() string {
	if latest != nil && latest.IsNewer() {
		return T("btnUpdateNew", latest.Version())
	}
	return T("btnUpdate")
}

// startupUpdate: si fra til den gamle utgaven at vi startet fint, rydd etter en
// tidligere oppdatering, og se etter ny versjon hvis brukeren har bedt om det.
func startupUpdate() {
	if startedUpdated {
		if h, _, _ := pCreateEventW.Call(0, 1, 0, uintptr(unsafe.Pointer(u16(updateReadyEventName())))); h != 0 {
			pSetEvent.Call(h)
			// Håndtaket holdes åpent til programmet avsluttes, så den gamle utgaven rekker å se det.
		}
	}
	if exe, err := os.Executable(); err == nil {
		go CleanupOld(exe)
	}
	go cleanStaleTemp()
	if cfg.AutoUpdate {
		checkForUpdates(false)
	}
}

// checkForUpdates spør GitHub. interactive = brukeren trykket selv;
// ellers (ved oppstart) sies det bare fra hvis det finnes en ny versjon.
func checkForUpdates(interactive bool) {
	if upd.working {
		return
	}
	upd.working = true
	updSetStatus(T("updChecking"))
	updEnable()
	go func() {
		rel, err := CheckLatest(context.Background(), UpdateAPI, downloadPrefix)
		updPost(func() {
			upd.working = false
			switch {
			case errors.Is(err, ErrNoReleases):
				latest = nil
				updSetStatus(T("updNone"))
			case err != nil:
				updSetStatus(T("updFailed"))
			default:
				latest = &rel
				if rel.IsNewer() {
					updSetStatus(T("updNewer", rel.Version()))
					if !interactive && !busy.Load() {
						v := rel.Version()
						setStatus(func() string { return T("updAvailable", v) })
					}
				} else {
					updSetStatus(T("updLatest"))
				}
			}
			updMainButton()
			updShowNotes()
			updEnable()
		})
	}()
}

func updMainButton() {
	setText(btnUpdate, updateButtonText())
	w := textWidth(updateButtonText(), fontNormal) + scale(32)
	if w < scale(130) {
		w = scale(130)
	}
	pSetWindowPos.Call(btnUpdate, 0, uintptr(scale(504)-w), uintptr(yy(434)), uintptr(w), uintptr(scale(30)), 0x4|0x10)
	pInvalidateRect.Call(btnUpdate, 0, 1)
}

// openUpdates åpner oppdateringsvinduet.
func openUpdates() {
	if upd.hwnd == 0 {
		createUpdates()
	}
	pShowWindow.Call(upd.hwnd, 9)
	pSetForegroundWin.Call(upd.hwnd)
}

func createUpdates() {
	hinst, _, _ := pGetModuleHandleW.Call(0)
	cls := u16("YggdrasillZipUpdate")
	if !upd.classDone {
		cursor, _, _ := pLoadCursorW.Call(0, 32512)
		icon, _, _ := pLoadImageW.Call(hinst, uintptr(unsafe.Pointer(u16("APP"))), 1, 0, 0, 0x40)
		wc := wndClassEx{lpfnWndProc: syscall.NewCallback(updateProc), hInstance: hinst, hIcon: icon,
			hIconSm: icon, hCursor: cursor, lpszClassName: cls}
		wc.cbSize = uint32(unsafe.Sizeof(wc))
		pRegisterClassExW.Call(uintptr(unsafe.Pointer(&wc)))
		upd.classDone = true
	}
	w, h := scale(640), scale(560)
	var mr rect
	pGetWindowRect.Call(hwndMain, uintptr(unsafe.Pointer(&mr)))
	x, y := mr.left+(mr.right-mr.left-w)/2, mr.top+(mr.bottom-mr.top-h)/2
	if y < 0 {
		y = 0
	}
	upd.hwnd, _, _ = pCreateWindowExW.Call(0, uintptr(unsafe.Pointer(cls)), uintptr(unsafe.Pointer(u16(""))),
		0x00CF0000|0x02000000, uintptr(x), uintptr(y), uintptr(w), uintptr(h), hwndMain, 0, hinst, 0)
	p := upd.hwnd
	static := uint32(wsChild | wsVisible | ssLeft | ssNoPrefix)
	upd.hTitle = createIn(p, 0, "STATIC", "", static, 0, 0, 10, 10, 0)
	send(upd.hTitle, wmSetFont, fontBold, 1)
	upd.hCurrent = createIn(p, 0, "STATIC", "", static, 0, 0, 10, 10, 0)
	upd.hInfo = createIn(p, 0, "STATIC", "", static, 0, 0, 10, 10, 0)
	upd.btns = []uintptr{
		ownerButton(p, kindButton, "", 0, 0, 10, 10, idUpdCheck),
		ownerButton(p, kindCheck, "", 0, 0, 10, 10, idUpdAuto),
		ownerButton(p, kindButton, "", 0, 0, 10, 10, idUpdInstall),
		ownerButton(p, kindButton, "", 0, 0, 10, 10, idUpdClose),
		ownerButton(p, kindButton, "", 0, 0, 10, 10, idUpdRollback),
	}
	checked[upd.btns[1]] = cfg.AutoUpdate
	upd.hStatus = createIn(p, 0, "STATIC", "", static, 0, 0, 10, 10, 0)
	send(upd.hStatus, wmSetFont, fontBold, 1)
	upd.hNotes = createIn(p, 0x200, "EDIT", "", wsChild|wsVisible|wsVScroll|esMultiline|esAutoVScr|esReadOnly, 0, 0, 10, 10, 0)
	updateApplyLanguage()
	updateApplyTheme()
	updShowNotes()
	updEnable()
	updLayout()
}

func updateApplyLanguage() {
	if btnUpdate != 0 {
		updMainButton()
	}
	if upd.hwnd == 0 {
		return
	}
	setText(upd.hwnd, T("updTitle")+" – Yggdrasill Zip")
	setText(upd.hTitle, T("updTitle"))
	setText(upd.hCurrent, T("updCurrent", AppVersion))
	setText(upd.hInfo, T("updInfo"))
	setText(upd.btns[0], T("updCheck"))
	setText(upd.btns[1], T("updAuto"))
	setText(upd.btns[2], T("updInstall"))
	setText(upd.btns[3], T("btnClose"))
	setText(upd.btns[4], T("upd.rollback"))
	setText(upd.hStatus, upd.status)
	redrawAll(upd.hwnd)
}

func updateApplyTheme() {
	if upd.hwnd == 0 {
		return
	}
	setDarkTitleBar(upd.hwnd, isDark)
	if isDark {
		pSetWindowTheme.Call(upd.hNotes, uintptr(unsafe.Pointer(u16("DarkMode_Explorer"))), 0)
	} else {
		pSetWindowTheme.Call(upd.hNotes, 0, 0)
	}
	redrawAll(upd.hwnd)
}

func updSetStatus(t string) {
	upd.status = t
	if upd.hwnd != 0 {
		setText(upd.hStatus, t)
	}
}

func updShowNotes() {
	if upd.hwnd == 0 {
		return
	}
	notes := ""
	if latest != nil && latest.IsNewer() {
		notes = strings.ReplaceAll(strings.ReplaceAll(latest.Notes, "\r\n", "\n"), "\n", "\r\n")
	}
	setText(upd.hNotes, notes)
}

func updEnable() {
	if upd.hwnd == 0 {
		return
	}
	on := func(h uintptr, b bool) {
		v := uintptr(0)
		if b {
			v = 1
		}
		pEnableWindow.Call(h, v)
	}
	on(upd.btns[0], !upd.working)
	on(upd.btns[2], !upd.working && latest != nil && latest.IsNewer())
	on(upd.btns[3], !upd.working)
	on(upd.btns[4], !upd.working)
}

func updLayout() {
	var r rect
	pGetClientRect.Call(upd.hwnd, uintptr(unsafe.Pointer(&r)))
	W, H := r.right, r.bottom
	m := scale(16)
	w := W - 2*m
	mv := func(h uintptr, x, y, cw, ch int32) {
		pSetWindowPos.Call(h, 0, uintptr(x), uintptr(y), uintptr(cw), uintptr(ch), 0x4|0x10)
	}
	y := m
	mv(upd.hTitle, m, y, w, scale(26))
	y += scale(30)
	mv(upd.hCurrent, m, y, w, scale(22))
	y += scale(28)
	mv(upd.hInfo, m, y, w, scale(70))
	y += scale(76)
	mv(upd.btns[0], m, y, scale(240), scale(38))
	mv(upd.btns[4], m+scale(250), y, w-scale(250), scale(38))
	y += scale(46)
	mv(upd.btns[1], m, y, w, scale(28))
	y += scale(38)
	mv(upd.hStatus, m, y, w, scale(24))
	y += scale(30)
	btnH := scale(38)
	notesH := H - m - btnH - scale(12) - y
	if notesH < scale(40) {
		notesH = scale(40)
	}
	mv(upd.hNotes, m, y, w, notesH)
	bw := scale(130)
	iw := scale(230)
	mv(upd.btns[3], W-m-bw, H-m-btnH, bw, btnH)
	mv(upd.btns[2], W-m-bw-scale(10)-iw, H-m-btnH, iw, btnH)
	pInvalidateRect.Call(upd.hwnd, 0, 1)
}

func openURL(u string) {
	pShellExecuteW.Call(0, uintptr(unsafe.Pointer(u16("open"))), uintptr(unsafe.Pointer(u16(u))), 0, 0, 1)
}

// installUpdate laster ned den nye versjonen, bytter ut programfila og starter på nytt.
func installUpdate() {
	if latest == nil || !latest.IsNewer() || upd.working || busy.Load() {
		return
	}
	installRelease(*latest, false)
}

// installRelease laster ned rel, bytter ut programfila og starter på nytt.
// back = true når brukeren går tilbake til en eldre versjon. Eldre versjoner kjenner
// ikke nødvendigvis «--updated»-signalet, så da startes den bare på vanlig måte.
func installRelease(rel Release, back bool) {
	exe, err := os.Executable()
	if err != nil || rel.AssetURL == "" {
		openURL(UpdatePage)
		return
	}
	upd.working = true
	updEnable()
	updSetStatus(T("updDownloading", 0))
	newFile := exe + ".new"
	go func() {
		err := DownloadUpdate(context.Background(), rel.AssetURL, rel.AssetSize, rel.AssetSHA, newFile, func(p int) {
			updPost(func() { updSetStatus(T("updDownloading", p)) })
		})
		if err == nil {
			if err = ReplaceSelf(exe, newFile); err != nil {
				os.Remove(newFile)
			}
		}
		updPost(func() {
			if err != nil {
				upd.working = false
				updEnable()
				updSetStatus(T("failed"))
				if os.IsPermission(err) || errors.Is(err, syscall.ERROR_ACCESS_DENIED) {
					msgBoxOwner(upd.hwnd, T("updNoPermission"), mbOK|mbIconWarning)
					openURL(SafePage(rel.Page))
				} else if errors.Is(err, ErrBadDownload) {
					msgBoxOwner(upd.hwnd, err.Error(), mbOK|mbIconWarning)
				} else {
					msgBoxOwner(upd.hwnd, T("updFailed"), mbOK|mbIconWarning)
				}
				return
			}
			if back {
				msgBoxOwner(upd.hwnd, T("upd.rollbackDone", rel.Version()), mbOK|0x40)
				cmd := exec.Command(exe)
				cmd.Dir = filepath.Dir(exe)
				if cmd.Start() == nil {
					pDestroyWindow.Call(hwndMain)
				} else {
					rollbackUpdate(exe, 0)
				}
				return
			}
			msgBoxOwner(upd.hwnd, T("updDone", rel.Version()), mbOK|0x40)
			restartUpdated(exe)
		})
	}()
}

// restartUpdated starter den nye utgaven og venter (inntil 30 sekunder) på at
// den sier fra at den kjører. Skjer ikke det, settes den gamle fila tilbake.
func restartUpdated(exe string) {
	ev, _, _ := pCreateEventW.Call(0, 1, 0, uintptr(unsafe.Pointer(u16(updateReadyEventName()))))
	cmd := exec.Command(exe, updatedFlag)
	cmd.Dir = filepath.Dir(exe)
	if err := cmd.Start(); err != nil {
		rollbackUpdate(exe, ev)
		return
	}
	exited := make(chan struct{})
	go func() { cmd.Wait(); close(exited) }()
	go func() {
		ok := false
		deadline := time.Now().Add(30 * time.Second)
		for !ok && time.Now().Before(deadline) {
			if ev != 0 {
				if r, _, _ := pWaitForObj.Call(ev, 200); r == 0 { // WAIT_OBJECT_0
					ok = true
					break
				}
			} else {
				time.Sleep(200 * time.Millisecond)
			}
			select {
			case <-exited:
				deadline = time.Now() // den nye utgaven stoppet før den kom i gang
			default:
			}
		}
		if !ok && cmd.Process != nil {
			cmd.Process.Kill()
			<-exited
		}
		updPost(func() {
			if ok {
				pDestroyWindow.Call(hwndMain)
				return
			}
			rollbackUpdate(exe, ev)
		})
	}()
}

func rollbackUpdate(exe string, ev uintptr) {
	if ev != 0 {
		pCloseHandle.Call(ev)
	}
	RestoreOld(exe)
	upd.working = false
	updEnable()
	updSetStatus(T("failed"))
	msgBoxOwner(upd.hwnd, T("updRolledBack"), mbOK|mbIconWarning)
}

func updateProc(hwnd uintptr, m uint32, wp, lp uintptr) uintptr {
	if r, ok := handleColors(hwnd, m, wp, lp); ok {
		return r
	}
	switch m {
	case wmSize:
		if len(upd.btns) == 5 {
			updLayout()
		}
		return 0
	case wmGetMinMax:
		mmi := (*[10]int32)(unsafe.Pointer(lp))
		mmi[6], mmi[7] = scale(560), scale(500)
		return 0
	case wmCommand:
		code := (wp >> 16) & 0xFFFF
		if code != bnClicked && code != bnDoubleClicked {
			return 0
		}
		switch wp & 0xFFFF {
		case idUpdCheck:
			checkForUpdates(true)
		case idUpdAuto:
			cfg.AutoUpdate = !cfg.AutoUpdate
			checked[upd.btns[1]] = cfg.AutoUpdate
			pInvalidateRect.Call(upd.btns[1], 0, 1)
			saveCfg()
		case idUpdInstall:
			installUpdate()
		case idUpdRollback:
			rollbackFlow()
		case idUpdClose:
			if !upd.working {
				pDestroyWindow.Call(hwnd)
			}
		}
		return 0
	case wmClose:
		if !upd.working {
			pDestroyWindow.Call(hwnd)
		}
		return 0
	case wmDestroy:
		for _, b := range upd.btns {
			delete(kinds, b)
			delete(checked, b)
		}
		upd.hwnd, upd.btns = 0, nil
		return 0
	}
	r, _, _ := pDefWindowProcW.Call(hwnd, uintptr(m), wp, lp)
	return r
}

// rollbackFlow: «Gå tilbake til en tidligere versjon…». Henter listen over
// publiserte versjoner fra GitHub, lar brukeren velge en eldre, advarer, og
// installerer den på samme trygge måte som en oppdatering (sjekksum kontrolleres).
func rollbackFlow() {
	if upd.working || busy.Load() {
		return
	}
	upd.working = true
	updSetStatus(T("updChecking"))
	updEnable()
	go func() {
		all, err := ListReleases(context.Background(), ReleasesAPI, downloadPrefix)
		updPost(func() {
			upd.working = false
			updEnable()
			if err != nil {
				updSetStatus(T("updFailed"))
				return
			}
			updSetStatus("")
			// Bare versjoner som selv har tilbakerulling, SHA-256-sjekk og innstillinger i AppData.
			var older []Release
			for _, r := range OlderReleases(all, AppVersion) {
				if CompareVersions(r.Tag, minRollbackVersion) >= 0 {
					older = append(older, r)
				}
			}
			if len(older) == 0 {
				msgBoxOwner(upd.hwnd, T("upd.rollbackNone"), mbOK|0x40)
				return
			}
			var items []menuEntry
			for i, r := range older {
				text := "Yggdrasill Zip " + r.Version()
				if r.Date != "" {
					if d, err := time.Parse("2006-01-02", r.Date); err == nil {
						text += "   ·   " + FormatDate(langCode(), d)
					}
				}
				items = append(items, menuEntry{id: idUpdRollMenu + i, text: text})
			}
			i := popupMenu(upd.btns[4], items) - idUpdRollMenu
			if i < 0 || i >= len(older) {
				return
			}
			if msgBoxOwner(upd.hwnd, T("upd.rollbackAsk", older[i].Version()), mbYesNo|mbIconWarning) != idYes {
				return
			}
			installRelease(older[i], true)
		})
	}()
}

// minRollbackVersion er den eldste versjonen man kan gå tilbake til.
const minRollbackVersion = "1.7"
