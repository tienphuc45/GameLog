//go:build windows

package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
	"time"
	"unsafe"
)

var (
	pFindWindowW              = user32.NewProc("FindWindowW")
	pShowWindow               = user32.NewProc("ShowWindow")
	pAllowSetForegroundWindow = user32.NewProc("AllowSetForegroundWindow")
)

// appWindow finds an open GameLog window (a Chromium/Edge app window with GameLog's page title).
func appWindow() uintptr {
	h, _, _ := pFindWindowW.Call(uintptr(unsafe.Pointer(utf16p("Chrome_WidgetWin_1"))), uintptr(unsafe.Pointer(utf16p(windowTitle()))))
	return h
}

// appBrowser is a Chromium browser that can show a page as its own app window: Edge ships with Windows 10/11.
func appBrowser() string {
	var cands []string
	for _, root := range []string{os.Getenv("ProgramFiles(x86)"), os.Getenv("ProgramFiles"), os.Getenv("LOCALAPPDATA")} {
		if root == "" {
			continue
		}
		cands = append(cands,
			filepath.Join(root, "Microsoft", "Edge", "Application", "msedge.exe"),
			filepath.Join(root, "Google", "Chrome", "Application", "chrome.exe"))
	}
	for _, c := range cands {
		if fi, err := os.Stat(c); err == nil && !fi.IsDir() {
			return c
		}
	}
	return ""
}

// showWindow brings GameLog up as a separate app window (no tabs, no address bar, its own taskbar icon).
// An open window is brought to the front instead of opening a second one.
func showWindow(url, dataDir string) {
	pAllowSetForegroundWindow.Call(^uintptr(0)) // ASFW_ANY: the window may take the focus we were given
	if h := appWindow(); h != 0 {
		pShowWindow.Call(h, 9) // SW_RESTORE
		pSetForegroundWindow.Call(h)
		return
	}
	if exe := appBrowser(); exe != "" {
		c := exec.Command(exe, "--app="+url, "--user-data-dir="+filepath.Join(dataDir, "window"),
			"--no-first-run", "--no-default-browser-check", "--disable-sync", "--window-size=1440,960")
		c.SysProcAttr = &syscall.SysProcAttr{HideWindow: false}
		if c.Start() == nil {
			go c.Wait()
			return
		}
	}
	openURL(url) // no Chromium browser: a normal browser tab
}

// closeWindow closes the window an older GameLog opened: it still shows the page of that build.
func closeWindow() {
	h := appWindow()
	if h == 0 {
		return
	}
	pPostMessageW.Call(h, 0x0010, 0, 0) // WM_CLOSE
	for i := 0; i < 24 && appWindow() == h; i++ {
		time.Sleep(125 * time.Millisecond)
	}
	time.Sleep(400 * time.Millisecond) // let the browser leave, or it would take the new window into the old process
}

// createDesktopShortcut puts GameLog.lnk on the desktop through Windows' own shortcut maker (WScript.Shell).
func createDesktopShortcut(exe, icon string) error {
	desk := knownFolder(folderDesktop)
	if desk == "" {
		desk = filepath.Join(os.Getenv("USERPROFILE"), "Desktop")
	}
	q := func(s string) string { return "'" + replaceAll(s, "'", "''") + "'" }
	script := "$s=(New-Object -ComObject WScript.Shell).CreateShortcut(" + q(filepath.Join(desk, "GameLog.lnk")) + ");" +
		"$s.TargetPath=" + q(exe) + ";$s.WorkingDirectory=" + q(filepath.Dir(exe)) + ";" +
		"$s.IconLocation=" + q(icon+",0") + ";$s.Description='GameLog';$s.Save()"
	return hiddenCmd("powershell.exe", "-NoProfile", "-NonInteractive", "-ExecutionPolicy", "Bypass", "-Command", script).Run()
}

// exePath is this program's file, after replaceOldExes may have renamed it.
func exePath() string {
	if selfPath != "" {
		return selfPath
	}
	p, _ := os.Executable()
	return p
}
