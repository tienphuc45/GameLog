//go:build windows

package main

import (
	"strings"
	"syscall"
	"unsafe"
)

var (
	modkernel32                    = syscall.NewLazyDLL("kernel32.dll")
	procQueryFullProcessImageNameW = modkernel32.NewProc("QueryFullProcessImageNameW")
	pathCache                      = map[uint32]cachedPath{}
)

// cachedPath remembers a process's exe path together with its exe name, so a PID that Windows reuses
// for another program is looked up again instead of inheriting the old path.
type cachedPath struct {
	exe  string
	path string
}

type procInfo struct {
	PID  uint32
	Path string
}

const processQueryLimitedInformation = 0x1000

// listProcesses returns running processes with their full exe path (best effort, no admin needed).
func listProcesses() []procInfo {
	snap, err := syscall.CreateToolhelp32Snapshot(syscall.TH32CS_SNAPPROCESS, 0)
	if err != nil {
		return nil
	}
	defer syscall.CloseHandle(snap)
	var pe syscall.ProcessEntry32
	pe.Size = uint32(unsafe.Sizeof(pe))
	if err := syscall.Process32First(snap, &pe); err != nil {
		return nil
	}
	seen := map[uint32]bool{}
	var out []procInfo
	for {
		pid := pe.ProcessID
		if pid > 4 {
			seen[pid] = true
			exe := syscall.UTF16ToString(pe.ExeFile[:])
			c, ok := pathCache[pid]
			if !ok || !strings.EqualFold(c.exe, exe) {
				c = cachedPath{exe: exe, path: fullPath(pid)}
				pathCache[pid] = c
			}
			if p := c.path; p != "" {
				out = append(out, procInfo{pid, p})
			}
		}
		if err := syscall.Process32Next(snap, &pe); err != nil {
			break
		}
	}
	for pid := range pathCache {
		if !seen[pid] {
			delete(pathCache, pid)
		}
	}
	return out
}

func fullPath(pid uint32) string {
	h, err := syscall.OpenProcess(processQueryLimitedInformation, false, pid)
	if err != nil {
		return ""
	}
	defer syscall.CloseHandle(h)
	buf := make([]uint16, 1024)
	n := uint32(len(buf))
	r, _, _ := procQueryFullProcessImageNameW.Call(uintptr(h), 0, uintptr(unsafe.Pointer(&buf[0])), uintptr(unsafe.Pointer(&n)))
	if r == 0 || n == 0 || int(n) > len(buf) {
		return ""
	}
	return syscall.UTF16ToString(buf[:n])
}

// activeSteamAccount is the account id Steam is signed in with right now ("" when Steam is closed).
func activeSteamAccount() string {
	v, typ, err := regValue(`Software\Valve\Steam\ActiveProcess`, "ActiveUser")
	if err != nil || typ != syscall.REG_DWORD || v == "0" || v == "" {
		return ""
	}
	return v
}

// steamAppRunning asks Steam's own registry flag whether it thinks the app is running.
// known is false when Steam does not keep the flag for this app.
func steamAppRunning(app string) (known, running bool) {
	v, typ, err := regValue(`Software\Valve\Steam\Apps\`+app, "Running")
	if err != nil || typ != syscall.REG_DWORD {
		return false, false
	}
	return true, v != "0"
}
