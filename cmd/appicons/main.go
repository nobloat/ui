package main

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/nobloat/ui"
)

func main() {
	if len(os.Args) < 3 {
		fmt.Fprintln(os.Stderr, "usage: appicons <static-dir> <app> [#colour]")
		os.Exit(2)
	}
	b := ui.Brand{Name: os.Args[2], Char: "?"}
	if len(os.Args) > 3 {
		b.Color = os.Args[3]
	}
	if err := os.MkdirAll(os.Args[1], 0o755); err != nil {
		fmt.Fprintln(os.Stderr, "appicons:", err)
		os.Exit(1)
	}
	for name, size := range map[string]int{"app-icon-192.png": 192, "app-icon-512.png": 512, "app-icon.png": 180} {
		body, err := ui.IconPNG(b, size)
		if err == nil {
			err = os.WriteFile(filepath.Join(os.Args[1], name), body, 0o644)
		}
		if err != nil {
			fmt.Fprintln(os.Stderr, "appicons:", err)
			os.Exit(1)
		}
	}
}
