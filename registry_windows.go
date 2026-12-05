//go:build windows

package main

import (
	"errors"
	"strconv"
	"syscall"
	"unsafe"
)

// Registry and known folders through the Win32 API (no reg.exe subprocesses).

var (
	modadvapi32       = syscall.NewLazyDLL("advapi32.dll")
	pRegSetValueExW   = modadvapi32.NewProc("RegSetValueExW")
	pRegDeleteValueW  = modadvapi32.NewProc("RegDeleteValueW")
	pRegCreateKeyExW  = modadvapi32.NewProc("RegCreateKeyExW")
	modole32          = syscall.NewLazyDLL("ole32.dll")
	pCoTaskMemFree    = modole32.NewProc("CoTaskMemFree")
	pSHGetKnownFolder = syscall.NewLazyDLL("shell32.dll").NewProc("SHGetKnownFolderPath")
)

func openHKCU(sub string, access uint32) (syscall.Handle, error) {
	var h syscall.Handle
	p, err := syscall.UTF16PtrFromString(sub)
	if err != nil {
		return 0, err
	}
	if err := syscall.RegOpenKeyEx(syscall.HKEY_CURRENT_USER, p, 0, access, &h); err != nil {
		return 0, err
	}
	return h, nil
}

// regValue reads a REG_SZ / REG_EXPAND_SZ (as text) or REG_DWORD (as decimal) value under HKCU.
func regValue(sub, name string) (string, uint32, error) {
	h, err := openHKCU(sub, syscall.KEY_QUERY_VALUE)
	if err != nil {
		return "", 0, err
	}
	defer syscall.RegCloseKey(h)
	np, _ := syscall.UTF16PtrFromString(name)
	var typ, n uint32
	if err := syscall.RegQueryValueEx(h, np, nil, &typ, nil, &n); err != nil {
		return "", 0, err
	}
	if n == 0 {
		return "", typ, nil
	}
	buf := make([]byte, n+2)
	if err := syscall.RegQueryValueEx(h, np, nil, &typ, &buf[0], &n); err != nil {
		return "", 0, err
	}
	switch typ {
	case syscall.REG_SZ, syscall.REG_EXPAND_SZ:
		u := unsafe.Slice((*uint16)(unsafe.Pointer(&buf[0])), n/2)
		return syscall.UTF16ToString(u), typ, nil
	case syscall.REG_DWORD:
		if n < 4 {
			return "", typ, errors.New("short DWORD")
		}
		v := uint32(buf[0]) | uint32(buf[1])<<8 | uint32(buf[2])<<16 | uint32(buf[3])<<24
		return strconv.FormatUint(uint64(v), 10), typ, nil
	}
	return "", typ, errors.New("unsupported registry type")
}

func regString(sub, name string) string {
	v, _, err := regValue(sub, name)
	if err != nil {
		return ""
	}
	return v
}

func regSetString(sub, name, value string) error {
	sp, _ := syscall.UTF16PtrFromString(sub)
	var h syscall.Handle
	r, _, _ := pRegCreateKeyExW.Call(uintptr(syscall.HKEY_CURRENT_USER), uintptr(unsafe.Pointer(sp)), 0, 0, 0,
		uintptr(syscall.KEY_SET_VALUE), 0, uintptr(unsafe.Pointer(&h)), 0)
	if r != 0 {
		return syscall.Errno(r)
	}
	defer syscall.RegCloseKey(h)
	np, _ := syscall.UTF16PtrFromString(name)
	data, _ := syscall.UTF16FromString(value)
	r, _, _ = pRegSetValueExW.Call(uintptr(h), uintptr(unsafe.Pointer(np)), 0, syscall.REG_SZ,
		uintptr(unsafe.Pointer(&data[0])), uintptr(len(data)*2))
	if r != 0 {
		return syscall.Errno(r)
	}
	return nil
}

func regDelete(sub, name string) error {
	h, err := openHKCU(sub, syscall.KEY_SET_VALUE)
	if err != nil {
		return nil // key missing: nothing to delete
	}
	defer syscall.RegCloseKey(h)
	np, _ := syscall.UTF16PtrFromString(name)
	r, _, _ := pRegDeleteValueW.Call(uintptr(h), uintptr(unsafe.Pointer(np)))
	if r != 0 && r != 2 { // 2 = ERROR_FILE_NOT_FOUND
		return syscall.Errno(r)
	}
	return nil
}

type guid struct {
	Data1 uint32
	Data2 uint16
	Data3 uint16
	Data4 [8]byte
}

var (
	folderDocuments     = guid{0xFDD39AD0, 0x238F, 0x46AF, [8]byte{0xAD, 0xB4, 0x6C, 0x85, 0x48, 0x03, 0x69, 0xC7}}
	folderSavedGames    = guid{0x4C5C32FF, 0xBB9D, 0x43B0, [8]byte{0xB5, 0xB4, 0x2D, 0x72, 0xE5, 0x4E, 0xAA, 0xA4}}
	folderLocalAppLow   = guid{0xA520A1A4, 0x1780, 0x4FF6, [8]byte{0xBD, 0x18, 0x16, 0x73, 0x43, 0xC5, 0xAF, 0x16}}
	folderRoamingAppDat = guid{0x3EB685DB, 0x65F9, 0x4CF6, [8]byte{0xA0, 0x3A, 0xE3, 0xEF, 0x65, 0x72, 0x9F, 0x3D}}
	folderDesktop       = guid{0xB4BFCC3A, 0xDB2C, 0x424C, [8]byte{0xB0, 0x29, 0x7F, 0xE9, 0x9A, 0x87, 0xC6, 0x41}}
	folderLocalAppData  = guid{0xF1B32785, 0x6FBA, 0x4FCF, [8]byte{0x9D, 0x55, 0x7B, 0x8E, 0x7F, 0x15, 0x70, 0x91}}
)

// knownFolder resolves a shell folder the way Explorer does (follows OneDrive redirection and moved folders).
func knownFolder(id guid) string {
	if pSHGetKnownFolder.Find() != nil {
		return ""
	}
	var p *uint16
	r, _, _ := pSHGetKnownFolder.Call(uintptr(unsafe.Pointer(&id)), 0, 0, uintptr(unsafe.Pointer(&p)))
	if p != nil {
		defer pCoTaskMemFree.Call(uintptr(unsafe.Pointer(p)))
	}
	if r != 0 || p == nil {
		return ""
	}
	n := 0
	for *(*uint16)(unsafe.Add(unsafe.Pointer(p), n*2)) != 0 {
		n++
	}
	return syscall.UTF16ToString(unsafe.Slice(p, n))
}
