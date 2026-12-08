//go:build !windows && !darwin

package main

import "errors"

// Linux builds are only used for development and testing.
const (
	dropTarget = "banger-saver"
	canReveal  = false
)

func setupConsole() bool           { return false }
func pickFiles() ([]string, error) { return nil, errors.New("no file picker on this system") }
func revealFile(path string)       {}
