package main

import (
	"fmt"
	"os"
)

const helpTemplate = `NAME
    vimtmpl-gui - graphical (desktop) version of vimtmpl

SYNOPSIS
    %[1]s [-c|--cwd <dir>] [-f|--filename <name>]
    %[1]s -h | --help

DESCRIPTION
    vimtmpl-gui is a desktop front-end for vimtmpl built with Fyne. It lets
    you pick the output filename, the template to use, and the template's
    switches in a window, then writes the file exactly as "vimtmpl" would.

    Templates and configuration are shared with vimtmpl. Run
    "vimtmpl init" once to install the bundled default templates and
    create a skeleton ~/.template.cfg.

    After writing the file, vimtmpl-gui closes its window and opens the
    file in an editor. When started from a terminal it replaces itself
    with $EDITOR (default vim). Without a terminal it uses $VISUAL if set,
    otherwise the desktop's default application (xdg-open / open).

OPTIONS
    -c, --cwd <dir>
            Directory to start from (default: current working directory).
            Relative filenames are resolved against this directory.

    -f, --filename <name>
            Pre-fill the filename field with <name>.

    -h, --help
            Print this help text.

KEYS
    tab / shift+tab   move between fields
    enter             generate the file (from the filename field)
    ctrl+s            generate the file
    esc               quit without writing

`

func printHelp() {
	fmt.Printf(helpTemplate, os.Args[0])
}
