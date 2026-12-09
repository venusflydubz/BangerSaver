//go:build citest

package main

// Test builds only (go build -tags citest), used by GitHub's automated tests.
// This key works ONLY in those builds - the versions you ship and sell never
// accept it, and CI checks that.
var extraKeys = []string{"BSVR-TEST-0000-0000-0001"}
