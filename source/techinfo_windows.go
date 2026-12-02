//go:build windows

package main

// Henter den tekniske infoen (se techinfo.go) fra Windows. Kalles bare når
// tilbakemeldingsvinduet åpnes, og sendes bare hvis brukeren huker av for det.

import (
	"golang.org/x/sys/windows"
	"os"
	"runtime"
	"strings"
	"syscall"
	"unsafe"
)

var (
	tiAdvapi = windows.NewLazySystemDLL("advapi32.dll")
	tiKernel = windows.NewLazySystemDLL("kernel32.dll")
	tiUser   = windows.NewLazySystemDLL("user32.dll")
	tiGdi    = windows.NewLazySystemDLL("gdi32.dll")

	tiRegGetValue = tiAdvapi.NewProc("RegGetValueW")
	tiMemStatus   = tiKernel.NewProc("GlobalMemoryStatusEx")
	tiDiskFree    = tiKernel.NewProc("GetDiskFreeSpaceExW")
	tiSysMetrics  = tiUser.NewProc("GetSystemMetrics")
	tiGetDC       = tiUser.NewProc("GetDC")
	tiReleaseDC   = tiUser.NewProc("ReleaseDC")
	tiDeviceCaps  = tiGdi.NewProc("GetDeviceCaps")
)

func tiRegString(root uintptr, key, value string) string {
	buf := make([]uint16, 512)
	size := uint32(len(buf) * 2)
	k, _ := syscall.UTF16PtrFromString(key)
	v, _ := syscall.UTF16PtrFromString(value)
	r, _, _ := tiRegGetValue.Call(root, uintptr(unsafe.Pointer(k)), uintptr(unsafe.Pointer(v)), 0x2, // RRF_RT_REG_SZ
		0, uintptr(unsafe.Pointer(&buf[0])), uintptr(unsafe.Pointer(&size)))
	if r != 0 {
		return ""
	}
	return cleanHW(syscall.UTF16ToString(buf))
}

func collectTechInfo() (t TechInfo) {
	defer func() { recover() }() // teknisk info skal aldri stoppe tilbakemeldingen
	const hklm = 0x80000002
	t.CPU = tiRegString(hklm, `HARDWARE\DESCRIPTION\System\CentralProcessor\0`, "ProcessorNameString")
	t.Threads = runtime.NumCPU()
	t.Arch = runtime.GOARCH

	var ms struct {
		length, load               uint32
		total, avail, pageT, pageA uint64
		virtT, virtA, extAvail     uint64
	}
	ms.length = uint32(unsafe.Sizeof(ms))
	if r, _, _ := tiMemStatus.Call(uintptr(unsafe.Pointer(&ms))); r != 0 {
		t.RAMGB = float64(ms.total) / (1 << 30)
	}

	var gpus []string
	for _, n := range []string{"0000", "0001", "0002"} {
		g := tiRegString(hklm, `SYSTEM\CurrentControlSet\Control\Class\{4d36e968-e325-11ce-bfc1-08002be10318}\`+n, "DriverDesc")
		if g != "" && !strings.Contains(strings.Join(gpus, "|"), g) {
			gpus = append(gpus, g)
		}
	}
	t.GPU = strings.Join(gpus, ", ")

	w, _, _ := tiSysMetrics.Call(0)
	h, _, _ := tiSysMetrics.Call(1)
	mon, _, _ := tiSysMetrics.Call(80) // SM_CMONITORS
	t.ScreenW, t.ScreenH, t.Monitors = int(w), int(h), int(mon)
	if hdc, _, _ := tiGetDC.Call(0); hdc != 0 {
		d, _, _ := tiDeviceCaps.Call(hdc, 90) // LOGPIXELSY
		tiReleaseDC.Call(0, hdc)
		t.ScalePct = int(d) * 100 / 96
	}

	drive := os.Getenv("SystemDrive")
	if drive == "" {
		drive = "C:"
	}
	p, _ := syscall.UTF16PtrFromString(drive + `\`)
	var free, total, totalFree uint64
	if r, _, _ := tiDiskFree.Call(uintptr(unsafe.Pointer(p)), uintptr(unsafe.Pointer(&free)), uintptr(unsafe.Pointer(&total)), uintptr(unsafe.Pointer(&totalFree))); r != 0 {
		t.DiskFreeGB, t.DiskTotalGB = float64(free)/(1<<30), float64(total)/(1<<30)
	}
	return t
}
