//go:build nocgo || !cgo

package main

import (
	"fmt"
)

func runGUI() {
	fmt.Println("GUI is disabled in this build. Please build with CGO enabled and a C compiler (like GCC) installed to use the GUI.")
}
