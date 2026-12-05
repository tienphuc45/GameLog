//go:build windows

package main

import (
	"errors"
	"fmt"
	"runtime"
	"sync"
	"syscall"
	"time"
	"unsafe"
)

// pickFolder opens Windows' own "choose folder" dialog (IFileOpenDialog with FOS_PICKFOLDERS) and returns the
// folder, or "" when the dialog was cancelled.

var (
	pCoInitializeEx              = modole32.NewProc("CoInitializeEx")
	pCoUninitialize              = modole32.NewProc("CoUninitialize")
	pCoCreateInstance            = modole32.NewProc("CoCreateInstance")
	pSHCreateItemFromParsingName = shell32.NewProc("SHCreateItemFromParsingName")
	pSetWindowPos                = user32.NewProc("SetWindowPos")
)

var (
	clsidFileOpenDialog = guid{0xDC1C5A9C, 0xE88A, 0x4DDE, [8]byte{0xA5, 0xA1, 0x60, 0xF8, 0x2A, 0x20, 0xAE, 0xF7}}
	iidFileOpenDialog   = guid{0xD57C7288, 0xD4AD, 0x4768, [8]byte{0xBE, 0x02, 0x9D, 0x96, 0x95, 0x32, 0xD9, 0x60}}
	iidShellItem        = guid{0x43826D1E, 0xE718, 0x42EE, [8]byte{0xBC, 0x55, 0xA1, 0xE2, 0x61, 0xC3, 0x7B, 0xFE}}
)

// method numbers in the interfaces' tables (IUnknown 0-2, IModalWindow 3, IFileDialog 4-26; IShellItem 3-7)
const (
	mRelease           = 2
	mShow              = 3
	mSetOptions        = 9
	mGetOptions        = 10
	mSetFolder         = 12
	mSetTitle          = 17
	mSetOkButtonLabel  = 18
	mGetResult         = 20
	mGetDisplayName    = 5
	fosPickFolders     = 0x20
	fosForceFileSystem = 0x40
	fosPathMustExist   = 0x800
	sigdnFileSysPath   = 0x80058000
	hrCancelled        = int32(-2147023673) // HRESULT_FROM_WIN32(ERROR_CANCELLED)
)

// comObj is a COM interface pointer: its first word is the method table.
type comObj struct{ vtbl *[32]uintptr }

//go:uintptrescapes
func (o *comObj) call(method int, args ...uintptr) int32 {
	r, _, _ := syscall.SyscallN(o.vtbl[method], append([]uintptr{uintptr(unsafe.Pointer(o))}, args...)...)
	return int32(r)
}

func wstr(p *uint16) string {
	if p == nil {
		return ""
	}
	n := 0
	for *(*uint16)(unsafe.Add(unsafe.Pointer(p), n*2)) != 0 {
		n++
	}
	return syscall.UTF16ToString(unsafe.Slice(p, n))
}

var pickMu sync.Mutex

func pickFolder(title, start string) (string, error) {
	if !pickMu.TryLock() {
		return "", errors.New(T("Hộp chọn thư mục đang mở"))
	}
	defer pickMu.Unlock()
	type result struct {
		path string
		err  error
	}
	done := make(chan result, 1)
	go func() { // COM dialogs need a single-threaded apartment on one OS thread
		runtime.LockOSThread()
		defer runtime.UnlockOSThread()
		p, err := pickFolderSTA(title, start)
		done <- result{p, err}
	}()
	r := <-done
	return r.path, r.err
}

func pickFolderSTA(title, start string) (string, error) {
	hr, _, _ := pCoInitializeEx.Call(0, 0x2|0x4) // COINIT_APARTMENTTHREADED | COINIT_DISABLE_OLE1DDE
	if int32(hr) >= 0 {
		defer pCoUninitialize.Call()
	}
	var dlg *comObj
	hr, _, _ = pCoCreateInstance.Call(uintptr(unsafe.Pointer(&clsidFileOpenDialog)), 0, 1, // CLSCTX_INPROC_SERVER
		uintptr(unsafe.Pointer(&iidFileOpenDialog)), uintptr(unsafe.Pointer(&dlg)))
	if int32(hr) < 0 || dlg == nil {
		return "", fmt.Errorf(T("không mở được hộp chọn thư mục (0x%08x)"), uint32(hr))
	}
	defer dlg.call(mRelease)
	var opts uint32
	dlg.call(mGetOptions, uintptr(unsafe.Pointer(&opts)))
	dlg.call(mSetOptions, uintptr(opts|fosPickFolders|fosForceFileSystem|fosPathMustExist))
	dlg.call(mSetTitle, uintptr(unsafe.Pointer(utf16p(title))))
	dlg.call(mSetOkButtonLabel, uintptr(unsafe.Pointer(utf16p(T("Chọn thư mục này")))))
	if start != "" && isDir(start) {
		var item *comObj
		hr, _, _ := pSHCreateItemFromParsingName.Call(uintptr(unsafe.Pointer(utf16p(start))), 0,
			uintptr(unsafe.Pointer(&iidShellItem)), uintptr(unsafe.Pointer(&item)))
		if int32(hr) >= 0 && item != nil {
			dlg.call(mSetFolder, uintptr(unsafe.Pointer(item)))
			item.call(mRelease)
		}
	}
	stop := make(chan struct{})
	go raiseDialog(title, stop)
	r := dlg.call(mShow, 0)
	close(stop)
	if r == hrCancelled {
		return "", nil
	}
	if r < 0 {
		return "", fmt.Errorf(T("không mở được hộp chọn thư mục (0x%08x)"), uint32(r))
	}
	var item *comObj
	if dlg.call(mGetResult, uintptr(unsafe.Pointer(&item))) < 0 || item == nil {
		return "", nil
	}
	defer item.call(mRelease)
	var name *uint16
	if item.call(mGetDisplayName, sigdnFileSysPath, uintptr(unsafe.Pointer(&name))) < 0 || name == nil {
		return "", errors.New(T("thư mục đã chọn không nằm trên ổ đĩa"))
	}
	defer pCoTaskMemFree.Call(uintptr(unsafe.Pointer(name)))
	return wstr(name), nil
}

// raiseDialog brings the dialog above the GameLog window: the click came from the browser window, so Windows
// would otherwise open it behind.
func raiseDialog(title string, stop <-chan struct{}) {
	cls, tp := utf16p("#32770"), utf16p(title)
	for i := 0; i < 100; i++ {
		select {
		case <-stop:
			return
		case <-time.After(50 * time.Millisecond):
		}
		h, _, _ := pFindWindowW.Call(uintptr(unsafe.Pointer(cls)), uintptr(unsafe.Pointer(tp)))
		if h != 0 {
			pSetWindowPos.Call(h, ^uintptr(0), 0, 0, 0, 0, 0x0001|0x0002|0x0040) // HWND_TOPMOST, SWP_NOSIZE|SWP_NOMOVE|SWP_SHOWWINDOW
			pSetForegroundWindow.Call(h)
			return
		}
	}
}
