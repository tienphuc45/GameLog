//go:build windows

package main

import (
	"log"
	"os"
	"path/filepath"
	"runtime"
	"syscall"
	"unsafe"
)

var (
	user32               = syscall.NewLazyDLL("user32.dll")
	shell32              = syscall.NewLazyDLL("shell32.dll")
	pRegisterClassExW    = user32.NewProc("RegisterClassExW")
	pCreateWindowExW     = user32.NewProc("CreateWindowExW")
	pDefWindowProcW      = user32.NewProc("DefWindowProcW")
	pGetMessageW         = user32.NewProc("GetMessageW")
	pTranslateMessage    = user32.NewProc("TranslateMessage")
	pDispatchMessageW    = user32.NewProc("DispatchMessageW")
	pPostQuitMessage     = user32.NewProc("PostQuitMessage")
	pPostMessageW        = user32.NewProc("PostMessageW")
	pCreatePopupMenu     = user32.NewProc("CreatePopupMenu")
	pAppendMenuW         = user32.NewProc("AppendMenuW")
	pTrackPopupMenu      = user32.NewProc("TrackPopupMenu")
	pDestroyMenu         = user32.NewProc("DestroyMenu")
	pGetCursorPos        = user32.NewProc("GetCursorPos")
	pSetForegroundWindow = user32.NewProc("SetForegroundWindow")
	pLoadImageW          = user32.NewProc("LoadImageW")
	pLoadIconW           = user32.NewProc("LoadIconW")
	pShellNotifyIconW    = shell32.NewProc("Shell_NotifyIconW")
	pRegisterWindowMsgW  = user32.NewProc("RegisterWindowMessageW")
	pGetModuleHandleW    = syscall.NewLazyDLL("kernel32.dll").NewProc("GetModuleHandleW")
)

type wndClassExW struct {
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

type pointT struct{ x, y int32 }

type msgT struct {
	hwnd    uintptr
	message uint32
	wParam  uintptr
	lParam  uintptr
	time    uint32
	pt      pointT
	private uint32
}

type notifyIconDataW struct {
	cbSize           uint32
	hWnd             uintptr
	uID              uint32
	uFlags           uint32
	uCallbackMessage uint32
	hIcon            uintptr
	szTip            [128]uint16
	dwState          uint32
	dwStateMask      uint32
	szInfo           [256]uint16
	uVersion         uint32
	szInfoTitle      [64]uint16
	dwInfoFlags      uint32
	guidItem         [16]byte
	hBalloonIcon     uintptr
}

const (
	wmNull        = 0x0000
	wmDestroy     = 0x0002
	wmClose       = 0x0010
	wmEndSession  = 0x0016
	wmContextMenu = 0x007B
	wmLButtonUp   = 0x0202
	wmLButtonDbl  = 0x0203
	wmRButtonUp   = 0x0205
	wmTray        = 0x8000 + 1
	nimAdd        = 0
	nimDelete     = 2
	nifMessage    = 1
	nifIcon       = 2
	nifTip        = 4
	mfString      = 0
	mfChecked     = 8
	mfSeparator   = 0x800
	tpmRightBtn   = 0x0002
	tpmNoNotify   = 0x0080
	tpmReturnCmd  = 0x0100
)

var (
	trayHwnd   uintptr
	trayNid    notifyIconDataW
	trayOpen   func()
	trayBackup func()
	trayQuit   func()
	// Explorer broadcasts this when the taskbar is recreated (Explorer crash or restart); the icon must be added again.
	taskbarCreated uint32
)

func trayWndProc(hwnd, msg, wparam, lparam uintptr) uintptr {
	if taskbarCreated != 0 && uint32(msg) == taskbarCreated {
		pShellNotifyIconW.Call(nimAdd, uintptr(unsafe.Pointer(&trayNid)))
		return 0
	}
	switch uint32(msg) {
	case wmTray:
		switch uint32(lparam & 0xFFFF) {
		case wmLButtonUp, wmLButtonDbl:
			go trayOpen()
		case wmRButtonUp, wmContextMenu:
			trayMenu(hwnd)
		}
		return 0
	case wmEndSession:
		if wparam != 0 && onSessionEnd != nil {
			onSessionEnd()
		}
		return 0
	case wmDestroy:
		pShellNotifyIconW.Call(nimDelete, uintptr(unsafe.Pointer(&trayNid)))
		pPostQuitMessage.Call(0)
		return 0
	}
	r, _, _ := pDefWindowProcW.Call(hwnd, msg, wparam, lparam)
	return r
}

func utf16p(s string) *uint16 {
	p, _ := syscall.UTF16PtrFromString(s)
	return p
}

func trayMenu(hwnd uintptr) {
	m, _, _ := pCreatePopupMenu.Call()
	if m == 0 {
		return
	}
	auto := uintptr(mfString)
	if AutostartEnabled() {
		auto |= mfChecked
	}
	pAppendMenuW.Call(m, mfString, 1, uintptr(unsafe.Pointer(utf16p(T("Mở bảng theo dõi")))))
	if trayBackup != nil { // sample-data mode has no backups and must not touch the real Windows startup entry
		pAppendMenuW.Call(m, mfString, 2, uintptr(unsafe.Pointer(utf16p(T("Mở thư mục backup")))))
		pAppendMenuW.Call(m, mfSeparator, 0, 0)
		pAppendMenuW.Call(m, auto, 3, uintptr(unsafe.Pointer(utf16p(T("Tự chạy cùng Windows")))))
	}
	pAppendMenuW.Call(m, mfSeparator, 0, 0)
	pAppendMenuW.Call(m, mfString, 4, uintptr(unsafe.Pointer(utf16p(T("Thoát GameLog")))))
	var pt pointT
	pGetCursorPos.Call(uintptr(unsafe.Pointer(&pt)))
	pSetForegroundWindow.Call(hwnd)
	cmd, _, _ := pTrackPopupMenu.Call(m, tpmReturnCmd|tpmRightBtn|tpmNoNotify, uintptr(pt.x), uintptr(pt.y), 0, hwnd, 0)
	pDestroyMenu.Call(m)
	pPostMessageW.Call(hwnd, wmNull, 0, 0)
	switch cmd {
	case 1:
		go trayOpen()
	case 2:
		if trayBackup != nil {
			go trayBackup()
		}
	case 3:
		if trayBackup == nil {
			break
		}
		go func() { _ = SetAutostart(!AutostartEnabled()) }()
	case 4:
		go trayQuit()
	}
}

// startTray shows the GameLog icon in the notification area. Failure is logged and ignored.
func startTray(dataDir string, onOpen, onBackups, onQuit func()) {
	trayOpen, trayBackup, trayQuit = onOpen, onBackups, onQuit
	go func() {
		defer func() {
			if r := recover(); r != nil {
				log.Printf("tray: %v", r)
			}
		}()
		runtime.LockOSThread()
		if r, _, _ := pRegisterWindowMsgW.Call(uintptr(unsafe.Pointer(utf16p("TaskbarCreated")))); r != 0 {
			taskbarCreated = uint32(r)
		}
		hInst, _, _ := pGetModuleHandleW.Call(0)
		cls := utf16p("GameLogTrayWindow")
		wc := wndClassExW{lpfnWndProc: syscall.NewCallback(trayWndProc), hInstance: hInst, lpszClassName: cls}
		wc.cbSize = uint32(unsafe.Sizeof(wc))
		if r, _, err := pRegisterClassExW.Call(uintptr(unsafe.Pointer(&wc))); r == 0 {
			log.Printf("tray: RegisterClassEx: %v", err)
			return
		}
		hwnd, _, err := pCreateWindowExW.Call(0, uintptr(unsafe.Pointer(cls)), uintptr(unsafe.Pointer(utf16p("GameLog"))), 0, 0, 0, 0, 0, 0, 0, hInst, 0)
		if hwnd == 0 {
			log.Printf("tray: CreateWindowEx: %v", err)
			return
		}
		trayHwnd = hwnd
		icon := uintptr(0)
		ico := filepath.Join(dataDir, "gamelog.ico")
		if err := os.WriteFile(ico, makeIcon(), 0o644); err == nil {
			icon, _, _ = pLoadImageW.Call(0, uintptr(unsafe.Pointer(utf16p(ico))), 1, 0, 0, 0x10|0x40)
		}
		if icon == 0 {
			icon, _, _ = pLoadIconW.Call(0, 32512)
		}
		trayNid.cbSize = uint32(unsafe.Sizeof(trayNid))
		trayNid.hWnd = hwnd
		trayNid.uID = 1
		trayNid.uFlags = nifMessage | nifIcon | nifTip
		trayNid.uCallbackMessage = wmTray
		trayNid.hIcon = icon
		tip, _ := syscall.UTF16FromString(T("GameLog: đang ghi lại lúc bạn chơi"))
		copy(trayNid.szTip[:len(trayNid.szTip)-1], tip)
		if r, _, err := pShellNotifyIconW.Call(nimAdd, uintptr(unsafe.Pointer(&trayNid))); r == 0 {
			log.Printf("tray: Shell_NotifyIcon: %v", err)
		}
		var m msgT
		for {
			r, _, _ := pGetMessageW.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0)
			if int32(r) <= 0 {
				break
			}
			pTranslateMessage.Call(uintptr(unsafe.Pointer(&m)))
			pDispatchMessageW.Call(uintptr(unsafe.Pointer(&m)))
		}
	}()
}

func stopTray() {
	if trayHwnd != 0 {
		pPostMessageW.Call(trayHwnd, wmClose, 0, 0)
	}
}
