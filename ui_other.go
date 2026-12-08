//go:build !windows && !darwin

package main

import "errors"

// Linux builds are only used for development and testing (console mode).
const (
	dropTarget = "banger-saver"
	canReveal  = false
	hasGUI     = false
)

func setupConsole() bool { return false }
func attachConsole()     {}
func pickFiles(owner uintptr) ([]string, error) {
	return nil, errors.New("no file picker on this system")
}
func revealFile(path string) {}
func guiMain(paths []string) { cliMain(paths, true) }
