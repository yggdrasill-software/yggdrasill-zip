//go:build windows

package main

// Windows' eget Del-vindu (det samme som «Del» i Utforsker): e-post i nye Outlook
// eller Mail, Teams, «Deling i nærheten» osv. Brukes av «Del ▾». Snakker med
// Windows via WinRT/COM direkte (DataTransferManager), uten tredjepartsbiblioteker.
// Samme kode i Yggdrasill Zip og PDF.

import (
	"errors"
	"fmt"
	"golang.org/x/sys/windows"
	"sync/atomic"
	"syscall"
	"time"
	"unsafe"
)

var (
	shCombase       = windows.NewLazySystemDLL("combase.dll")
	shOle32         = windows.NewLazySystemDLL("ole32.dll")
	shRoInit        = shCombase.NewProc("RoInitialize")
	shRoGetFactory  = shCombase.NewProc("RoGetActivationFactory")
	shCreateString  = shCombase.NewProc("WindowsCreateString")
	shDeleteString  = shCombase.NewProc("WindowsDeleteString")
	shCoInitializeE = shOle32.NewProc("CoInitializeEx")
)

type shGUID struct {
	d1     uint32
	d2, d3 uint16
	d4     [8]byte
}

func shParseGUID(s string) shGUID {
	var g shGUID
	var b [8]byte
	fmt.Sscanf(s, "%08x-%04x-%04x-%02x%02x-%02x%02x%02x%02x%02x%02x", &g.d1, &g.d2, &g.d3,
		&b[0], &b[1], &b[2], &b[3], &b[4], &b[5], &b[6], &b[7])
	g.d4 = b
	return g
}

var (
	iidDTMInterop    = shParseGUID("3A3DCD6C-3EAB-43DC-BCDE-45671CE800C8")
	iidDTM           = shParseGUID("A5CAEE9B-8708-49D1-8D36-67D25A8DA00C")
	iidStorageStatic = shParseGUID("5984C710-DAF2-43C8-8BB4-A4D3EACFD03F")
	iidStorageItem   = shParseGUID("4207A996-CA2F-42F7-BDE8-8B10457A7F30")
	iidAsyncInfoSh   = shParseGUID("00000036-0000-0000-C000-000000000046")
	iidMarshal       = shParseGUID("00000003-0000-0000-C000-000000000046")
)

func shCall(obj uintptr, idx int, args ...uintptr) uintptr {
	vtbl := *(*uintptr)(unsafe.Pointer(obj))
	fn := *(*uintptr)(unsafe.Pointer(vtbl + uintptr(idx)*unsafe.Sizeof(uintptr(0))))
	r, _, _ := syscall.SyscallN(fn, append([]uintptr{obj}, args...)...)
	return r
}

func shRelease(o uintptr) {
	if o != 0 {
		shCall(o, 2)
	}
}

func shQI(o uintptr, iid *shGUID) (uintptr, error) {
	var out uintptr
	if hr := shCall(o, 0, uintptr(unsafe.Pointer(iid)), uintptr(unsafe.Pointer(&out))); hr != 0 {
		return 0, fmt.Errorf("QueryInterface 0x%08X", uint32(hr))
	}
	return out, nil
}

func shHString(s string) uintptr {
	u, _ := syscall.UTF16FromString(s)
	var h uintptr
	shCreateString.Call(uintptr(unsafe.Pointer(&u[0])), uintptr(len(u)-1), uintptr(unsafe.Pointer(&h)))
	return h
}

func shFactory(class string, iid *shGUID) (uintptr, error) {
	h := shHString(class)
	defer shDeleteString.Call(h)
	var f uintptr
	if hr, _, _ := shRoGetFactory.Call(h, uintptr(unsafe.Pointer(iid)), uintptr(unsafe.Pointer(&f))); hr != 0 {
		return 0, fmt.Errorf("%s: 0x%08X", class, uint32(hr))
	}
	return f, nil
}

// shAwait venter på en asynkron WinRT-operasjon og gir resultatet (GetResults).
func shAwait(op uintptr) (uintptr, error) {
	info, err := shQI(op, &iidAsyncInfoSh)
	if err != nil {
		return 0, err
	}
	defer shRelease(info)
	deadline := time.Now().Add(15 * time.Second)
	for {
		var st int32
		shCall(info, 7, uintptr(unsafe.Pointer(&st))) // get_Status
		if st == 1 {
			break
		}
		if st >= 2 || time.Now().After(deadline) {
			return 0, errors.New("WinRT-operasjonen feilet")
		}
		time.Sleep(5 * time.Millisecond)
	}
	var res uintptr
	if hr := shCall(op, 8, uintptr(unsafe.Pointer(&res))); hr != 0 || res == 0 { // GetResults
		return 0, fmt.Errorf("GetResults 0x%08X", uint32(hr))
	}
	return res, nil
}

// storageItems gjør filstiene om til Windows' StorageFile-objekter (som IStorageItem).
func storageItems(paths []string) ([]uintptr, error) {
	statics, err := shFactory("Windows.Storage.StorageFile", &iidStorageStatic)
	if err != nil {
		return nil, err
	}
	defer shRelease(statics)
	var items []uintptr
	for _, p := range paths {
		h := shHString(p)
		var op uintptr
		hr := shCall(statics, 6, h, uintptr(unsafe.Pointer(&op))) // GetFileFromPathAsync
		shDeleteString.Call(h)
		if hr != 0 || op == 0 {
			releaseAll(items)
			return nil, fmt.Errorf("GetFileFromPathAsync 0x%08X", uint32(hr))
		}
		file, err := shAwait(op)
		shRelease(op)
		if err != nil {
			releaseAll(items)
			return nil, err
		}
		item, err := shQI(file, &iidStorageItem)
		shRelease(file)
		if err != nil {
			releaseAll(items)
			return nil, err
		}
		items = append(items, item)
	}
	return items, nil
}

func releaseAll(items []uintptr) {
	for _, it := range items {
		shRelease(it)
	}
}

// ---------- Små COM-objekter laget i Go ----------
// Windows kaller tilbake til oss: når Del-vinduet ber om innholdet (DataRequested),
// og når det leser fillisten (IIterable<IStorageItem> og dens IIterator).

type comObj struct {
	vtbl  *[10]uintptr
	ref   int32
	items []uintptr // fillisten (iterable og iterator)
	pos   int       // iterator
}

var (
	keepAlive  []*comObj // Go må ikke rydde bort objekter Windows bruker
	vtblHandle [10]uintptr
	vtblIter   [10]uintptr
	vtblIt     [10]uintptr
	cbOnce     int32

	shareTitle  string
	invokeCount int // for testene
	shareItems  []uintptr
)

func comInit() {
	if !atomic.CompareAndSwapInt32(&cbOnce, 0, 1) {
		return
	}
	qi := syscall.NewCallback(func(this, riid, ppv uintptr) uintptr {
		g := (*shGUID)(unsafe.Pointer(riid))
		if *g == iidMarshal {
			*(*uintptr)(unsafe.Pointer(ppv)) = 0
			return 0x80004002 // E_NOINTERFACE
		}
		*(*uintptr)(unsafe.Pointer(ppv)) = this
		atomic.AddInt32(&(*comObj)(unsafe.Pointer(this)).ref, 1)
		return 0
	})
	addRef := syscall.NewCallback(func(this uintptr) uintptr {
		return uintptr(atomic.AddInt32(&(*comObj)(unsafe.Pointer(this)).ref, 1))
	})
	rel := syscall.NewCallback(func(this uintptr) uintptr {
		return uintptr(atomic.AddInt32(&(*comObj)(unsafe.Pointer(this)).ref, -1))
	})
	getIids := syscall.NewCallback(func(this, count, iids uintptr) uintptr {
		*(*uint32)(unsafe.Pointer(count)) = 0
		*(*uintptr)(unsafe.Pointer(iids)) = 0
		return 0
	})
	className := syscall.NewCallback(func(this, out uintptr) uintptr {
		*(*uintptr)(unsafe.Pointer(out)) = 0
		return 0
	})
	trust := syscall.NewCallback(func(this, out uintptr) uintptr {
		*(*int32)(unsafe.Pointer(out)) = 0
		return 0
	})
	// TypedEventHandler<DataTransferManager, DataRequestedEventArgs>::Invoke
	invoke := syscall.NewCallback(func(this, sender, args uintptr) uintptr {
		defer func() { recover() }()
		invokeCount++
		var req uintptr
		if shCall(args, 6, uintptr(unsafe.Pointer(&req))) != 0 || req == 0 { // get_Request
			return 0
		}
		defer shRelease(req)
		var data uintptr
		if shCall(req, 6, uintptr(unsafe.Pointer(&data))) != 0 || data == 0 { // get_Data
			return 0
		}
		defer shRelease(data)
		var props uintptr
		if shCall(data, 7, uintptr(unsafe.Pointer(&props))) == 0 && props != 0 { // get_Properties
			h := shHString(shareTitle)
			shCall(props, 7, h) // put_Title (må være satt)
			shDeleteString.Call(h)
			shRelease(props)
		}
		shCall(data, 22, newIterable(shareItems)) // SetStorageItemsReadOnly
		return 0
	})
	first := syscall.NewCallback(func(this, out uintptr) uintptr {
		o := (*comObj)(unsafe.Pointer(this))
		it := &comObj{vtbl: &vtblIt, ref: 1, items: o.items}
		keepAlive = append(keepAlive, it)
		*(*uintptr)(unsafe.Pointer(out)) = uintptr(unsafe.Pointer(it))
		return 0
	})
	current := syscall.NewCallback(func(this, out uintptr) uintptr {
		o := (*comObj)(unsafe.Pointer(this))
		if o.pos >= len(o.items) {
			*(*uintptr)(unsafe.Pointer(out)) = 0
			return 0x8000000B // E_BOUNDS
		}
		item := o.items[o.pos]
		shCall(item, 1) // AddRef: den som får den, slipper den
		*(*uintptr)(unsafe.Pointer(out)) = item
		return 0
	})
	hasCurrent := syscall.NewCallback(func(this, out uintptr) uintptr {
		o := (*comObj)(unsafe.Pointer(this))
		v := byte(0)
		if o.pos < len(o.items) {
			v = 1
		}
		*(*byte)(unsafe.Pointer(out)) = v
		return 0
	})
	moveNext := syscall.NewCallback(func(this, out uintptr) uintptr {
		o := (*comObj)(unsafe.Pointer(this))
		if o.pos < len(o.items) {
			o.pos++
		}
		v := byte(0)
		if o.pos < len(o.items) {
			v = 1
		}
		*(*byte)(unsafe.Pointer(out)) = v
		return 0
	})
	getMany := syscall.NewCallback(func(this, capacity, dst, actual uintptr) uintptr {
		o := (*comObj)(unsafe.Pointer(this))
		n := 0
		for o.pos < len(o.items) && uintptr(n) < capacity {
			item := o.items[o.pos]
			shCall(item, 1)
			*(*uintptr)(unsafe.Pointer(dst + uintptr(n)*unsafe.Sizeof(uintptr(0)))) = item
			o.pos++
			n++
		}
		*(*uint32)(unsafe.Pointer(actual)) = uint32(n)
		return 0
	})
	vtblHandle = [10]uintptr{qi, addRef, rel, invoke}
	vtblIter = [10]uintptr{qi, addRef, rel, getIids, className, trust, first}
	vtblIt = [10]uintptr{qi, addRef, rel, getIids, className, trust, current, hasCurrent, moveNext, getMany}
}

func newIterable(items []uintptr) uintptr {
	o := &comObj{vtbl: &vtblIter, ref: 1, items: items}
	keepAlive = append(keepAlive, o)
	return uintptr(unsafe.Pointer(o))
}

var shareRegistered = map[uintptr]bool{} // vinduer som alt har fått DataRequested-mottakeren

// showShareSheet åpner Windows' Del-vindu for filene. Feil = Del-vinduet finnes ikke
// (eldre Windows) eller noe gikk galt; da brukes reserveløsningen.
func showShareSheet(hwnd uintptr, title string, paths []string) (err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("%v", r)
		}
	}()
	shCoInitializeE.Call(0, 0x2) // STA i vindustråden (ufarlig hvis det alt er gjort)
	shRoInit.Call(0)
	comInit()
	items, err := storageItems(paths)
	if err != nil {
		return err
	}
	releaseAll(shareItems)
	shareTitle, shareItems = title, items
	interop, err := shFactory("Windows.ApplicationModel.DataTransfer.DataTransferManager", &iidDTMInterop)
	if err != nil {
		return err
	}
	defer shRelease(interop)
	if !shareRegistered[hwnd] {
		var dtm uintptr
		if hr := shCall(interop, 3, hwnd, uintptr(unsafe.Pointer(&iidDTM)), uintptr(unsafe.Pointer(&dtm))); hr != 0 || dtm == 0 { // GetForWindow
			return fmt.Errorf("GetForWindow 0x%08X", uint32(hr))
		}
		h := &comObj{vtbl: &vtblHandle, ref: 1}
		keepAlive = append(keepAlive, h)
		var token int64
		hr := shCall(dtm, 6, uintptr(unsafe.Pointer(h)), uintptr(unsafe.Pointer(&token))) // add_DataRequested
		shRelease(dtm)
		if hr != 0 {
			return fmt.Errorf("add_DataRequested 0x%08X", uint32(hr))
		}
		shareRegistered[hwnd] = true
	}
	if hr := shCall(interop, 4, hwnd); hr != 0 { // ShowShareUIForWindow
		return fmt.Errorf("ShowShareUIForWindow 0x%08X", uint32(hr))
	}
	return nil
}
