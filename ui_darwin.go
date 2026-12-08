//go:build darwin

package main

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"
)

// Text and abilities that differ between Windows and Mac.
// On the Mac the app window is the Swift app (mac/BangerSaver); this Go
// program is its engine (--json) and also works on its own in Terminal.
const (
	dropTarget = "the Banger Saver app"
	canReveal  = true
	hasGUI     = false
)

func attachConsole()         {}
func guiMain(paths []string) { cliMain(paths, true) }

// Sets the Terminal window title, widens the window so the report reads
// cleanly, and turns on colours when we're running in a real terminal.
func setupConsole() bool {
	fi, err := os.Stdout.Stat()
	if err != nil || fi.Mode()&os.ModeCharDevice == 0 {
		return false
	}
	fmt.Print("\x1b]0;Banger Saver\x07") // window title
	fmt.Print("\x1b[8;46;110t")          // 110 columns x 46 rows
	return true
}

// Shows the standard Mac "Choose a File" dialog. Returns nil, nil if cancelled.
func pickFiles(owner uintptr) ([]string, error) {
	lines := []string{
		`set picked to choose file with prompt "Banger Saver - pick the Ableton Live Set (.als) that won't open" with multiple selections allowed`,
		`set out to ""`,
		`repeat with f in picked`,
		`set out to out & POSIX path of f & linefeed`,
		`end repeat`,
		`return out`,
	}
	var args []string
	for _, l := range lines {
		args = append(args, "-e", l)
	}
	res, err := exec.Command("osascript", args...).Output()
	if err != nil {
		var ee *exec.ExitError
		if errors.As(err, &ee) && strings.Contains(string(ee.Stderr), "-128") {
			return nil, nil // user clicked Cancel
		}
		return nil, err
	}
	var files []string
	for _, l := range strings.Split(string(res), "\n") {
		if l = strings.TrimRight(l, "\r"); l != "" {
			files = append(files, l)
		}
	}
	return files, nil
}

// Opens Finder with the file selected.
func revealFile(path string) {
	_ = exec.Command("open", "-R", path).Start()
}
