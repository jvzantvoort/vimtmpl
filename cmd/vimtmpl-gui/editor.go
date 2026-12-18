package main

import (
	"fmt"
	"os"
	"os/exec"
	"runtime"

	"github.com/jvzantvoort/vimtmpl/generate"
)

// isTerminal reports whether f is connected to a terminal.
func isTerminal(f *os.File) bool {
	fi, err := f.Stat()
	if err != nil {
		return false
	}
	return fi.Mode()&os.ModeCharDevice != 0
}

// openEditor opens path for editing after the GUI has exited.
//
// When started from a terminal it behaves like vimtmplx: the process is
// replaced by $EDITOR (default vim), falling back to running it as a child
// process. Without a terminal a console editor cannot work, so it starts
// $VISUAL if set, otherwise the desktop's default handler for the file.
func openEditor(path string) error {
	if isTerminal(os.Stdin) && isTerminal(os.Stdout) {
		if err := generate.ExecEditor(path); err != nil {
			return generate.OpenEditor(path)
		}
		return nil
	}

	var cmd *exec.Cmd
	switch visual := os.Getenv("VISUAL"); {
	case visual != "":
		cmd = exec.Command(visual, path)
	case runtime.GOOS == "darwin":
		cmd = exec.Command("open", path)
	case runtime.GOOS == "windows":
		cmd = exec.Command("cmd", "/c", "start", "", path)
	default:
		cmd = exec.Command("xdg-open", path)
	}

	if err := cmd.Start(); err != nil {
		return fmt.Errorf("cannot start %s: %w", cmd.Path, err)
	}
	return cmd.Process.Release()
}
