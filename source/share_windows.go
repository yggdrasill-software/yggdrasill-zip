//go:build windows

package main

// «Del ▾» ved siden av «Vis i Utforsker»: når et arkiv er laget, kan det sendes
// som e-postvedlegg, kopieres (lim inn i e-post, chat eller mappe) eller vises i
// Utforsker. Samme valg som i Yggdrasill PDF.

import (
	"golang.org/x/sys/windows"
	"path/filepath"
	"syscall"
	"time"
	"unsafe"
)

const (
	idShare           = 119
	menuShareMail     = 7001
	menuShareCopy     = 7002
	menuShareExplorer = 7003
)

var (
	btnShare   uintptr
	shareFiles []string // arkivet som sist ble laget (alle delene hvis det er delt opp)

	pGlobalFree = kernel32.NewProc("GlobalFree")
	mapi32      = windows.NewLazySystemDLL("mapi32.dll")
	pMAPISend   = mapi32.NewProc("MAPISendMailW")
)

func shareMenu() { shareMenuFor(shareFiles, btnShare) }

// shareMenuFor viser Del-menyen for filene (ved knappen anchor).
func shareMenuFor(shareFiles []string, anchor uintptr) {
	if len(shareFiles) == 0 {
		return
	}
	items := []menuEntry{
		{id: menuShareMail, text: T("shareMail")},
		{id: menuShareCopy, text: T("shareCopy")},
		{sep: true},
		{id: menuShareExplorer, text: T("btnShow")},
	}
	switch popupMenu(anchor, items) {
	case menuShareMail:
		// Windows' eget Del-vindu (e-post i nye Outlook/Mail, Teams, Deling i nærheten …).
		// Finnes det ikke (eldre Windows), prøves klassisk e-post (MAPI), ellers kopieres fila.
		if showShareSheet(hwndMain, filepath.Base(shareFiles[0]), shareFiles) == nil {
			return
		}
		if !sendAsMail(shareFiles) {
			copyFilesToClipboard(shareFiles)
			msgBox(T("shareNoMail"), mbOK|0x40)
		}
	case menuShareCopy:
		if copyFilesToClipboard(shareFiles) {
			msgBox(T("shareCopied"), mbOK|0x40)
		}
	case menuShareExplorer:
		showInExplorer(shareFiles[0])
	}
}

// sendAsMail åpner e-postprogrammet med filene som vedlegg (Simple MAPI).
// false = det finnes ikke noe e-postprogram som kan det.
func sendAsMail(files []string) bool {
	if mapi32.Load() != nil || pMAPISend.Find() != nil {
		return false
	}
	type mapiFile struct {
		reserved, flags, position uint32
		pathName, fileName        *uint16
		fileType                  uintptr
	}
	type mapiMessage struct {
		reserved                                         uint32
		subject, noteText, messageType, dateRecv, convID *uint16
		flags                                            uint32
		originator                                       uintptr
		recipCount                                       uint32
		recips                                           uintptr
		fileCount                                        uint32
		files                                            *mapiFile
	}
	att := make([]mapiFile, len(files))
	for i, f := range files {
		att[i] = mapiFile{position: 0xFFFFFFFF, pathName: u16(f), fileName: u16(filepath.Base(f))}
	}
	msg := mapiMessage{subject: u16(filepath.Base(files[0])), fileCount: uint32(len(att)), files: &att[0]}
	// Første gang etter oppstart svarer noen e-postprogrammer (f.eks. Outlook) med en
	// feil mens de selv starter opp. Da prøves det igjen et par ganger.
	for try := 0; ; try++ {
		r, _, _ := pMAPISend.Call(0, hwndMain, uintptr(unsafe.Pointer(&msg)), 0x1|0x8, 0) // LOGON_UI|DIALOG
		if r == 0 || r == 1 {                                                             // 1 = brukeren avbrøt selv
			return true
		}
		if try == 3 {
			return false
		}
		time.Sleep(1500 * time.Millisecond)
	}
}

// copyFilesToClipboard legger filene på utklippstavla (som «Kopier» i Utforsker).
func copyFilesToClipboard(files []string) bool {
	var list []uint16
	for _, f := range files {
		u, err := syscall.UTF16FromString(f)
		if err != nil {
			return false
		}
		list = append(list, u...) // med null på slutten
	}
	list = append(list, 0)
	if r, _, _ := pOpenClipboard.Call(hwndMain); r == 0 {
		return false
	}
	defer pCloseClipboard.Call()
	pEmptyClipboard.Call()
	const hdr = 20 // DROPFILES: pFiles, pt.x, pt.y, fNC, fWide
	n := uintptr(hdr + len(list)*2)
	h, _, _ := pGlobalAlloc.Call(0x0002|0x0040, n) // GMEM_MOVEABLE|GMEM_ZEROINIT
	if h == 0 {
		return false
	}
	p, _, _ := pGlobalLock.Call(h)
	if p == 0 {
		pGlobalFree.Call(h)
		return false
	}
	b := unsafe.Slice((*byte)(unsafe.Pointer(p)), n)
	b[0] = hdr // pFiles
	b[16] = 1  // fWide
	copy(unsafe.Slice((*uint16)(unsafe.Pointer(p+hdr)), len(list)), list)
	pGlobalUnlock.Call(h)
	if r, _, _ := pSetClipboardData.Call(15, h); r == 0 { // CF_HDROP
		pGlobalFree.Call(h)
		return false
	}
	return true
}
