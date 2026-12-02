//go:build windows

package main

import (
	"errors"
	"golang.org/x/sys/windows"
	"strings"
	"syscall"
	"unsafe"
)

var pGetFinalPathNameByHandleW = windows.NewLazySystemDLL("kernel32.dll").NewProc("GetFinalPathNameByHandleW")

// realPath gir stien der mappen eller fila egentlig ligger, etter at Windows
// har fulgt alle snarveier og koblingspunkter (junctions) på veien.
// (filepath.EvalSymlinks følger ikke koblingspunkter.)
func realPath(p string) (string, error) {
	u, err := syscall.UTF16PtrFromString(p)
	if err != nil {
		return "", err
	}
	const fileFlagBackupSemantics = 0x02000000 // trengs for å åpne mapper
	h, err := syscall.CreateFile(u, 0,
		syscall.FILE_SHARE_READ|syscall.FILE_SHARE_WRITE|syscall.FILE_SHARE_DELETE,
		nil, syscall.OPEN_EXISTING, fileFlagBackupSemantics, 0)
	if err != nil {
		return "", err
	}
	defer syscall.CloseHandle(h)
	buf := make([]uint16, 1024)
	for {
		n, _, e := pGetFinalPathNameByHandleW.Call(uintptr(h), uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)), 0)
		if n == 0 {
			return "", e
		}
		if int(n) < len(buf) {
			s := syscall.UTF16ToString(buf[:n])
			switch {
			case strings.HasPrefix(s, `\\?\UNC\`):
				return `\\` + s[len(`\\?\UNC\`):], nil
			case strings.HasPrefix(s, `\\?\`):
				return s[len(`\\?\`):], nil
			}
			return s, nil
		}
		if n > 1<<16 {
			return "", errors.New("for lang sti")
		}
		buf = make([]uint16, n+1)
	}
}
