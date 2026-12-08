// mkfixtures writes the fake test projects used by the smoke tests.
//
//	go run ./cmd/mkfixtures <folder>
package main

import (
	"fmt"
	"os"

	"bangersaver/internal/fixtures"
)

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "usage: mkfixtures <folder>")
		os.Exit(2)
	}
	if err := fixtures.WriteAll(os.Args[1]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Println("test projects written to", os.Args[1])
}
