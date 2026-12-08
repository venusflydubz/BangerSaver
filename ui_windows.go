//go:build windows

package main

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"syscall"
	"unicode/utf16"
	"unsafe"
)

var (
	kernel32                 = syscall.NewLazyDLL("kernel32.dll")
	comdlg32                 = syscall.NewLazyDLL("comdlg32.dll")
	ole32                    = syscall.NewLazyDLL("ole32.dll")
	procGetConsoleWindow     = kernel32.NewProc("GetConsoleWindow")
	procSetConsoleTitleW     = kernel32.NewProc("SetConsoleTitleW")
	procSetConsoleMode       = kernel32.NewProc("SetConsoleMode")
	procGetOpenFileNameW     = comdlg32.NewProc("GetOpenFileNameW")
	procCommDlgExtendedError = comdlg32.NewProc("CommDlgExtendedError")
	procCoInitializeEx       = ole32.NewProc("CoInitializeEx")
	procAttachConsole        = kernel32.NewProc("AttachConsole")
	procAllocConsole         = kernel32.NewProc("AllocConsole")
)

func init() { runtime.LockOSThread() }

// Sets the window title and turns on colours (Windows 10 and newer).
func setupConsole() bool {
	if t, err := syscall.UTF16PtrFromString("Banger Saver"); err == nil {
		procSetConsoleTitleW.Call(uintptr(unsafe.Pointer(t)))
	}
	h, err := syscall.GetStdHandle(syscall.STD_OUTPUT_HANDLE)
	if err != nil {
		return false
	}
	var mode uint32
	if err := syscall.GetConsoleMode(h, &mode); err != nil {
		return false
	}
	const enableVirtualTerminalProcessing = 0x0004
	r, _, _ := procSetConsoleMode.Call(uintptr(h), uintptr(mode|enableVirtualTerminalProcessing))
	return r != 0
}

// OPENFILENAMEW (64-bit layout; Go inserts the same padding as C).
type openFileNameW struct {
	lStructSize       uint32
	hwndOwner         uintptr
	hInstance         uintptr
	lpstrFilter       *uint16
	lpstrCustomFilter *uint16
	nMaxCustFilter    uint32
	nFilterIndex      uint32
	lpstrFile         *uint16
	nMaxFile          uint32
	lpstrFileTitle    *uint16
	nMaxFileTitle     uint32
	lpstrInitialDir   *uint16
	lpstrTitle        *uint16
	Flags             uint32
	nFileOffset       uint16
	nFileExtension    uint16
	lpstrDefExt       *uint16
	lCustData         uintptr
	lpfnHook          uintptr
	lpTemplateName    *uint16
	pvReserved        uintptr
	dwReserved        uint32
	FlagsEx           uint32
}

// Compile-time checks: the build fails unless the struct matches the Windows
// SDK layout exactly (sizeof(OPENFILENAMEW) == 152 on 64-bit Windows).
var (
	_ [152 - unsafe.Sizeof(openFileNameW{})]byte
	_ [unsafe.Sizeof(openFileNameW{}) - 152]byte
	_ [96 - unsafe.Offsetof(openFileNameW{}.Flags)]byte
	_ [unsafe.Offsetof(openFileNameW{}.Flags) - 96]byte
	_ [48 - unsafe.Offsetof(openFileNameW{}.lpstrFile)]byte
	_ [unsafe.Offsetof(openFileNameW{}.lpstrFile) - 48]byte
	_ [88 - unsafe.Offsetof(openFileNameW{}.lpstrTitle)]byte
	_ [unsafe.Offsetof(openFileNameW{}.lpstrTitle) - 88]byte
	_ [148 - unsafe.Offsetof(openFileNameW{}.FlagsEx)]byte
	_ [unsafe.Offsetof(openFileNameW{}.FlagsEx) - 148]byte
)

const (
	ofnAllowMultiSelect = 0x00000200
	ofnPathMustExist    = 0x00000800
	ofnFileMustExist    = 0x00001000
	ofnExplorer         = 0x00080000
	ofnNoChangeDir      = 0x00000008
	ofnHideReadOnly     = 0x00000004
)

// Shows the standard Windows "Open" dialog. Returns nil, nil if cancelled.
func pickFiles(owner uintptr) ([]string, error) {
	procCoInitializeEx.Call(0, 2) // COINIT_APARTMENTTHREADED
	buf := make([]uint16, 1<<16)
	filter := utf16.Encode([]rune("Ableton Live Set (*.als)\x00*.als\x00All files (*.*)\x00*.*\x00\x00"))
	title, _ := syscall.UTF16PtrFromString("Banger Saver - pick the Ableton Live Set (.als) that won't open")
	hwnd := owner
	if hwnd == 0 {
		hwnd, _, _ = procGetConsoleWindow.Call()
	}

	var ofn openFileNameW
	ofn.lStructSize = uint32(unsafe.Sizeof(ofn))
	ofn.hwndOwner = hwnd
	ofn.lpstrFilter = &filter[0]
	ofn.nFilterIndex = 1
	ofn.lpstrFile = &buf[0]
	ofn.nMaxFile = uint32(len(buf))
	ofn.lpstrTitle = title
	ofn.Flags = ofnExplorer | ofnFileMustExist | ofnPathMustExist | ofnAllowMultiSelect | ofnNoChangeDir | ofnHideReadOnly

	r, _, _ := procGetOpenFileNameW.Call(uintptr(unsafe.Pointer(&ofn)))
	runtime.KeepAlive(filter)
	runtime.KeepAlive(title)
	runtime.KeepAlive(&ofn)
	if r == 0 {
		code, _, _ := procCommDlgExtendedError.Call()
		if code == 0 {
			return nil, nil
		}
		return nil, fmt.Errorf("error code %#x", code)
	}
	// Result: one full path, or a folder followed by file names (multi-select).
	var parts []string
	start := 0
	for i := 0; i < len(buf); i++ {
		if buf[i] == 0 {
			if i == start {
				break
			}
			parts = append(parts, syscall.UTF16ToString(buf[start:i]))
			start = i + 1
		}
	}
	if len(parts) <= 1 {
		return parts, nil
	}
	dir := parts[0]
	var files []string
	for _, f := range parts[1:] {
		if len(dir) > 0 && dir[len(dir)-1] == '\\' {
			files = append(files, dir+f)
		} else {
			files = append(files, dir+`\`+f)
		}
	}
	return files, nil
}

// Text and abilities that differ between Windows and Mac.
const (
	dropTarget = "Banger Saver.exe"
	canReveal  = true
	hasGUI     = true // double-clicking opens the app window (gui_windows.go)
)

// attachConsole gives console mode (--cli) somewhere to print. The .exe is a
// windowed app, so it has no console of its own: use the one it was started
// from, or open a new one. Redirected output (tests, pipes) is left alone.
func attachConsole() {
	if h, err := syscall.GetStdHandle(syscall.STD_OUTPUT_HANDLE); err == nil && h != 0 && h != syscall.InvalidHandle {
		return
	}
	if r, _, _ := procAttachConsole.Call(uintptr(^uint32(0))); r == 0 {
		procAllocConsole.Call()
	}
	if f, err := os.OpenFile("CONOUT$", os.O_RDWR, 0); err == nil {
		os.Stdout, os.Stderr = f, f
	}
	if f, err := os.OpenFile("CONIN$", os.O_RDWR, 0); err == nil {
		os.Stdin = f
		stdin = bufio.NewReader(f)
	}
}

// Opens File Explorer with the file selected.
func revealFile(path string) {
	cmd := exec.Command("explorer.exe")
	cmd.SysProcAttr = &syscall.SysProcAttr{CmdLine: `explorer.exe /select,"` + path + `"`}
	_ = cmd.Start()
}
