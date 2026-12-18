// Package main is the entry point for vimtmpl-gui, the graphical (desktop)
// version of vimtmpl built with Fyne.
package main

import (
	"fmt"
	"os"
)

var (
	version  = "dev"
	revision = "unknown"
)

func main() {
	opts := parseFlags()

	if opts.Cwd != "" {
		if err := os.Chdir(opts.Cwd); err != nil {
			fmt.Fprintf(os.Stderr, "vimtmpl-gui: cannot change to directory %s: %s\n", opts.Cwd, err)
			os.Exit(1)
		}
	}

	u := newUI(newApp(), opts.Filename)
	u.run()

	if u.written == "" {
		return
	}

	fmt.Printf("wrote %s\n", u.written)
	if err := openEditor(u.written); err != nil {
		fmt.Fprintf(os.Stderr, "vimtmpl-gui: cannot open editor: %s\n", err)
		os.Exit(1)
	}
}
