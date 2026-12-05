//go:build windows

package main

import (
	"syscall"
	"time"
	"unsafe"
)

var (
	pGetLastInputInfo = user32.NewProc("GetLastInputInfo")
	pGetTickCount     = syscall.NewLazyDLL("kernel32.dll").NewProc("GetTickCount")
	xinput            = syscall.NewLazyDLL("xinput1_4.dll")
	pXInputGetState   = xinput.NewProc("XInputGetState")
	padPackets        [4]uint32
	lastPadInput      time.Time
)

type lastInputInfo struct {
	cbSize uint32
	dwTime uint32
}

type xinputState struct {
	packet  uint32
	buttons uint16
	lt, rt  uint8
	lx, ly  int16
	rx, ry  int16
}

// idleSeconds is how long since the last keyboard, mouse or XInput gamepad input.
func idleSeconds() int64 {
	li := lastInputInfo{cbSize: 8}
	var idle int64
	if r, _, _ := pGetLastInputInfo.Call(uintptr(unsafe.Pointer(&li))); r != 0 {
		tick, _, _ := pGetTickCount.Call()
		idle = int64(uint32(tick)-li.dwTime) / 1000
	}
	if xinput.Load() == nil {
		for i := 0; i < 4; i++ {
			var st xinputState
			if r, _, _ := pXInputGetState.Call(uintptr(i), uintptr(unsafe.Pointer(&st))); r == 0 {
				if st.packet != padPackets[i] {
					padPackets[i] = st.packet
					lastPadInput = time.Now()
				}
			}
		}
	}
	if !lastPadInput.IsZero() {
		if p := int64(time.Since(lastPadInput).Seconds()); p < idle {
			idle = p
		}
	}
	return idle
}
