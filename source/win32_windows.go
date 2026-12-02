//go:build windows

package main

// Tynt lag over Windows-API-et: funksjoner, konstanter og strukturer.

import (
	"golang.org/x/sys/windows"
	"syscall"
	"unicode/utf16"
	"unsafe"
)

var (
	user32   = windows.NewLazySystemDLL("user32.dll")
	gdi32    = windows.NewLazySystemDLL("gdi32.dll")
	shell32  = windows.NewLazySystemDLL("shell32.dll")
	comdlg32 = windows.NewLazySystemDLL("comdlg32.dll")
	kernel32 = windows.NewLazySystemDLL("kernel32.dll")
	ole32    = windows.NewLazySystemDLL("ole32.dll")
	dwmapi   = windows.NewLazySystemDLL("dwmapi.dll")
	uxtheme  = windows.NewLazySystemDLL("uxtheme.dll")
	advapi32 = windows.NewLazySystemDLL("advapi32.dll")
	ntdll    = windows.NewLazySystemDLL("ntdll.dll")

	pRegisterClassExW   = user32.NewProc("RegisterClassExW")
	pCreateWindowExW    = user32.NewProc("CreateWindowExW")
	pDefWindowProcW     = user32.NewProc("DefWindowProcW")
	pGetMessageW        = user32.NewProc("GetMessageW")
	pIsDialogMessageW   = user32.NewProc("IsDialogMessageW")
	pTranslateMessage   = user32.NewProc("TranslateMessage")
	pDispatchMessageW   = user32.NewProc("DispatchMessageW")
	pPostQuitMessage    = user32.NewProc("PostQuitMessage")
	pPostMessageW       = user32.NewProc("PostMessageW")
	pSendMessageW       = user32.NewProc("SendMessageW")
	pMessageBoxW        = user32.NewProc("MessageBoxW")
	pEnableWindow       = user32.NewProc("EnableWindow")
	pIsWindowEnabled    = user32.NewProc("IsWindowEnabled")
	pSetWindowTextW     = user32.NewProc("SetWindowTextW")
	pGetWindowTextW     = user32.NewProc("GetWindowTextW")
	pGetWindowTextLenW  = user32.NewProc("GetWindowTextLengthW")
	pLoadCursorW        = user32.NewProc("LoadCursorW")
	pLoadImageW         = user32.NewProc("LoadImageW")
	pGetSystemMetrics   = user32.NewProc("GetSystemMetrics")
	pAdjustWindowRectEx = user32.NewProc("AdjustWindowRectEx")
	pDestroyWindow      = user32.NewProc("DestroyWindow")
	pShowWindow         = user32.NewProc("ShowWindow")
	pUpdateWindow       = user32.NewProc("UpdateWindow")
	pGetDC              = user32.NewProc("GetDC")
	pReleaseDC          = user32.NewProc("ReleaseDC")
	pFillRect           = user32.NewProc("FillRect")
	pDrawTextW          = user32.NewProc("DrawTextW")
	pDrawFocusRect      = user32.NewProc("DrawFocusRect")
	pInvalidateRect     = user32.NewProc("InvalidateRect")
	pRedrawWindow       = user32.NewProc("RedrawWindow")
	pSetForegroundWin   = user32.NewProc("SetForegroundWindow")
	pSetFocus           = user32.NewProc("SetFocus")
	pGetWindowRect      = user32.NewProc("GetWindowRect")
	pGetClientRect      = user32.NewProc("GetClientRect")
	pSetWindowPos       = user32.NewProc("SetWindowPos")
	pCreatePopupMenu    = user32.NewProc("CreatePopupMenu")
	pInsertMenuItemW    = user32.NewProc("InsertMenuItemW")
	pTrackPopupMenu     = user32.NewProc("TrackPopupMenu")
	pDestroyMenu        = user32.NewProc("DestroyMenu")

	pGetDeviceCaps      = gdi32.NewProc("GetDeviceCaps")
	pCreateFontW        = gdi32.NewProc("CreateFontW")
	pCreatePen          = gdi32.NewProc("CreatePen")
	pCreateSolidBr      = gdi32.NewProc("CreateSolidBrush")
	pSelectObject       = gdi32.NewProc("SelectObject")
	pDeleteObject       = gdi32.NewProc("DeleteObject")
	pGetStockObject     = gdi32.NewProc("GetStockObject")
	pRectangle          = gdi32.NewProc("Rectangle")
	pRoundRect          = gdi32.NewProc("RoundRect")
	pEllipse            = gdi32.NewProc("Ellipse")
	pChord              = gdi32.NewProc("Chord")
	pPolygon            = gdi32.NewProc("Polygon")
	pPolyline           = gdi32.NewProc("Polyline")
	pMoveToEx           = gdi32.NewProc("MoveToEx")
	pLineTo             = gdi32.NewProc("LineTo")
	pSetBkMode          = gdi32.NewProc("SetBkMode")
	pSetBkColor         = gdi32.NewProc("SetBkColor")
	pSetTextColor       = gdi32.NewProc("SetTextColor")
	pCreateCompatibleDC = gdi32.NewProc("CreateCompatibleDC")
	pDeleteDC           = gdi32.NewProc("DeleteDC")
	pBitBlt             = gdi32.NewProc("BitBlt")
	pCreateDIBSection   = gdi32.NewProc("CreateDIBSection")

	pDragAcceptFiles      = shell32.NewProc("DragAcceptFiles")
	pDragQueryFileW       = shell32.NewProc("DragQueryFileW")
	pDragFinish           = shell32.NewProc("DragFinish")
	pShellExecuteW        = shell32.NewProc("ShellExecuteW")
	pSHBrowseForFolderW   = shell32.NewProc("SHBrowseForFolderW")
	pSHGetPathFromIDListW = shell32.NewProc("SHGetPathFromIDListW")

	pGetOpenFileNameW = comdlg32.NewProc("GetOpenFileNameW")
	pGetSaveFileNameW = comdlg32.NewProc("GetSaveFileNameW")

	pGetModuleHandleW = kernel32.NewProc("GetModuleHandleW")
	pGetProcAddress   = kernel32.NewProc("GetProcAddress")
	pCoInitializeEx   = ole32.NewProc("CoInitializeEx")
	pCoTaskMemFree    = ole32.NewProc("CoTaskMemFree")

	pDwmSetWindowAttribute = dwmapi.NewProc("DwmSetWindowAttribute")
	pSetWindowTheme        = uxtheme.NewProc("SetWindowTheme")
	pRegGetValueW          = advapi32.NewProc("RegGetValueW")
	pRtlGetVersion         = ntdll.NewProc("RtlGetVersion")
)

const (
	wsCaption      = 0x00C00000
	wsSysMenu      = 0x00080000
	wsMinimizeBox  = 0x00020000
	wsVisible      = 0x10000000
	wsChild        = 0x40000000
	wsTabStop      = 0x00010000
	wsPopup        = 0x80000000
	wsThickFrame   = 0x00040000
	wsMaximizeBox  = 0x00010000
	wsClipChildren = 0x02000000

	ssLeft         = 0x0
	ssNoPrefix     = 0x80
	ssOwnerDraw    = 0xD
	ssPathEllipsis = 0x8000
	bsOwnerDraw    = 0xB

	wmDestroy        = 0x0002
	wmClose          = 0x0010
	wmEraseBkgnd     = 0x0014
	wmSettingChange  = 0x001A
	wmSetFont        = 0x0030
	wmDrawItem       = 0x002B
	wmCommand        = 0x0111
	wmCtlColorEdit   = 0x0133
	wmCtlColorBtn    = 0x0135
	wmCtlColorStatic = 0x0138
	wmDropFiles      = 0x0233
	wmApp            = 0x8000

	bnClicked       = 0
	bnDoubleClicked = 5
	emSetPwChr      = 0x00CC

	odsSelected    = 0x1
	odsDisabled    = 0x4
	odsFocus       = 0x10
	odsNoFocusRect = 0x200

	mbOK          = 0x0
	mbYesNo       = 0x4
	mbIconError   = 0x10
	mbIconWarning = 0x30
	idYes         = 6

	dtCenter     = 0x1
	dtVCenter    = 0x4
	dtWordBreak  = 0x10
	dtSingleLine = 0x20
	dtCalcRect   = 0x400
	dtNoPrefix   = 0x800
	dtEndEllips  = 0x8000
)

type wndClassEx struct {
	cbSize        uint32
	style         uint32
	lpfnWndProc   uintptr
	cbClsExtra    int32
	cbWndExtra    int32
	hInstance     uintptr
	hIcon         uintptr
	hCursor       uintptr
	hbrBackground uintptr
	lpszMenuName  *uint16
	lpszClassName *uint16
	hIconSm       uintptr
}

type point struct{ x, y int32 }
type rect struct{ left, top, right, bottom int32 }

type msg struct {
	hwnd    uintptr
	message uint32
	wParam  uintptr
	lParam  uintptr
	time    uint32
	pt      point
	private uint32
}

type drawItemStruct struct {
	ctlType    uint32
	ctlID      uint32
	itemID     uint32
	itemAction uint32
	itemState  uint32
	hwndItem   uintptr
	hDC        uintptr
	rcItem     rect
	itemData   uintptr
}

type openFileName struct {
	lStructSize       uint32
	hwndOwner         uintptr
	hInstance         uintptr
	lpstrFilter       *uint16
	lpstrCustomFilter *uint16
	nMaxCustFilter    uint32
	nFilterIndex      uint32
	lpstrFile         *uint16
	nMaxFile          uint32
	lpstrFileTitle    *uint16
	nMaxFileTitle     uint32
	lpstrInitialDir   *uint16
	lpstrTitle        *uint16
	flags             uint32
	nFileOffset       uint16
	nFileExtension    uint16
	lpstrDefExt       *uint16
	lCustData         uintptr
	lpfnHook          uintptr
	lpTemplateName    *uint16
	pvReserved        uintptr
	dwReserved        uint32
	flagsEx           uint32
}

type browseInfo struct {
	hwndOwner      uintptr
	pidlRoot       uintptr
	pszDisplayName *uint16
	lpszTitle      *uint16
	ulFlags        uint32
	lpfn           uintptr
	lParam         uintptr
	iImage         int32
}

type menuItemInfo struct {
	cbSize        uint32
	fMask         uint32
	fType         uint32
	fState        uint32
	wID           uint32
	hSubMenu      uintptr
	hbmpChecked   uintptr
	hbmpUnchecked uintptr
	dwItemData    uintptr
	dwTypeData    *uint16
	cch           uint32
	hbmpItem      uintptr
}

type bitmapInfoHeader struct {
	biSize          uint32
	biWidth         int32
	biHeight        int32
	biPlanes        uint16
	biBitCount      uint16
	biCompression   uint32
	biSizeImage     uint32
	biXPelsPerMeter int32
	biYPelsPerMeter int32
	biClrUsed       uint32
	biClrImportant  uint32
}

type osVersionInfo struct {
	size, major, minor, build, platform uint32
	csd                                 [128]uint16
}

func u16(s string) *uint16 {
	p, _ := syscall.UTF16PtrFromString(s)
	return p
}

// u16z lager en tekst som kan inneholde \x00 (trengs for filtrene i fildialogene).
func u16z(s string) *uint16 {
	b := utf16.Encode([]rune(s + "\x00"))
	return &b[0]
}

func send(h uintptr, m uint32, w, l uintptr) uintptr {
	r, _, _ := pSendMessageW.Call(h, uintptr(m), w, l)
	return r
}

func post(h uintptr, m uint32, w, l uintptr) {
	pPostMessageW.Call(h, uintptr(m), w, l)
}

func setText(h uintptr, s string) { pSetWindowTextW.Call(h, uintptr(unsafe.Pointer(u16(s)))) }

func windowText(h uintptr) string {
	n, _, _ := pGetWindowTextLenW.Call(h)
	buf := make([]uint16, n+1)
	pGetWindowTextW.Call(h, uintptr(unsafe.Pointer(&buf[0])), n+1)
	return syscall.UTF16ToString(buf)
}

func colorref(v uint32) uintptr { // 0xRRGGBB -> Windows sin 0x00BBGGRR
	return uintptr(v>>16&0xff | v&0xff00 | (v&0xff)<<16)
}

func windowsBuild() uint32 {
	var v osVersionInfo
	v.size = uint32(unsafe.Sizeof(v))
	pRtlGetVersion.Call(uintptr(unsafe.Pointer(&v)))
	return v.build
}

// systemUsesDark leser Windows-innstillingen «Velg appmodus».
func systemUsesDark() bool {
	var val, size uint32 = 1, 4
	r, _, _ := pRegGetValueW.Call(0x80000001, // HKEY_CURRENT_USER
		uintptr(unsafe.Pointer(u16(`Software\Microsoft\Windows\CurrentVersion\Themes\Personalize`))),
		uintptr(unsafe.Pointer(u16("AppsUseLightTheme"))), 0x10, 0, // RRF_RT_REG_DWORD
		uintptr(unsafe.Pointer(&val)), uintptr(unsafe.Pointer(&size)))
	return r == 0 && val == 0
}

// setDarkTitleBar gjør tittellinjen mørk eller lys (Windows 10 2004+ og 11).
func setDarkTitleBar(h uintptr, dark bool) {
	var v int32
	if dark {
		v = 1
	}
	if r, _, _ := pDwmSetWindowAttribute.Call(h, 20, uintptr(unsafe.Pointer(&v)), 4); r != 0 {
		pDwmSetWindowAttribute.Call(h, 19, uintptr(unsafe.Pointer(&v)), 4)
	}
	// Tegn rammen på nytt så endringen vises med en gang.
	pSetWindowPos.Call(h, 0, 0, 0, 0, 0, 0x1|0x2|0x4|0x10|0x20) // NOSIZE|NOMOVE|NOZORDER|NOACTIVATE|FRAMECHANGED
}

// setDarkMenus gjør hurtigmenyene mørke/lyse. Bruker en udokumentert funksjon i
// Windows (samme som Utforsker bruker), så vi gjør det bare på Windows 10 1903 og nyere.
func setDarkMenus(dark bool) {
	if windowsBuild() < 18362 || uxtheme.Load() != nil {
		return
	}
	h := uxtheme.Handle()
	setMode, _, _ := pGetProcAddress.Call(h, 135)
	flush, _, _ := pGetProcAddress.Call(h, 136)
	if setMode == 0 || flush == 0 {
		return
	}
	mode := uintptr(3) // ForceLight
	if dark {
		mode = 2 // ForceDark
	}
	syscall.SyscallN(setMode, mode)
	syscall.SyscallN(flush)
}
