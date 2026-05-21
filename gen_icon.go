//go:build genicon

package main

import (
	"fmt"
	"os"
)

func main() {
	data := buildIcon(32, 0x1E, 0x90, 0xFF)
	if err := os.WriteFile("icon.ico", data, 0644); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Printf("wrote icon.ico (%d bytes)\n", len(data))
}
