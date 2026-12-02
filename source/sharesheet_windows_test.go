//go:build windows

package main

import (
	"golang.org/x/sys/windows"
	"os"
	"path/filepath"
	"runtime"
	"syscall"
	"testing"
	"unsafe"
)

// StorageFile-objektene Del-vinduet får, skal peke på riktig fil.
func TestStorageItems(t *testing.T) {
	runtime.LockOSThread() // COM hører til én tråd
	defer runtime.UnlockOSThread()
	shCoInitializeE.Call(0, 0x2)
	shRoInit.Call(0)
	p := filepath.Join(t.TempDir(), "Del meg æøå.zip")
	os.WriteFile(p, []byte("x"), 0o644)
	items, err := storageItems([]string{p})
	if err != nil {
		t.Skip("WinRT ikke tilgjengelig her:", err)
	}
	defer releaseAll(items)
	var h uintptr
	if hr := shCall(items[0], 12, uintptr(unsafe.Pointer(&h))); hr != 0 { // get_Path
		t.Fatalf("get_Path 0x%08X", hr)
	}
	var n uint32
	buf, _, _ := windows.NewLazySystemDLL("combase.dll").NewProc("WindowsGetStringRawBuffer").Call(h, uintptr(unsafe.Pointer(&n)))
	got := syscall.UTF16ToString(unsafe.Slice((*uint16)(unsafe.Pointer(buf)), n))
	shDeleteString.Call(h)
	if got != p {
		t.Fatalf("fikk %q, ville ha %q", got, p)
	}
}
