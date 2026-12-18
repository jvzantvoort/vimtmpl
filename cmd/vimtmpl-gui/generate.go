package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/jvzantvoort/vimtmpl/config"
	"github.com/jvzantvoort/vimtmpl/generate"
	"github.com/jvzantvoort/vimtmpl/templates"
)

// switchItem represents a single toggleable template switch, as declared in
// a template's [switches] header section.
type switchItem struct {
	Name        string
	Description string
	Enabled     bool
}

// errNoTemplates is returned when no templates are installed.
var errNoTemplates = errors.New(`no templates found - run "vimtmpl init" first`)

// listTemplates returns the names of all available templates, sorted.
func listTemplates() []string {
	langs := templates.ListTemplateNames()
	sort.Strings(langs)
	return langs
}

// loadSwitches returns the ordered list of switches declared in the header
// of the template named lang, or nil if it declares none.
func loadSwitches(lang string) []switchItem {
	header, _, err := templates.ParseLang(lang)
	if err != nil {
		return nil
	}

	sec, err := header.GetSection("switches")
	if err != nil {
		return nil
	}

	keys := sec.Keys()
	items := make([]switchItem, 0, len(keys))
	for _, k := range keys {
		items = append(items, switchItem{Name: k.Name(), Description: k.Value()})
	}
	return items
}

// generateFile renders template lang with the given switches and writes it
// to filename (resolved against the current working directory when
// relative). It returns the absolute path of the written file.
func generateFile(filename, lang string, switches []switchItem) (string, error) {
	if lang == "" {
		return "", errNoTemplates
	}

	filename = strings.TrimSpace(filename)
	if filename == "" {
		return "", errors.New("filename is required")
	}

	cfg := config.NewTemplateConfig(lang)
	cfg.Load()

	fullPath := filename
	if !filepath.IsAbs(fullPath) {
		if wd, err := os.Getwd(); err == nil {
			fullPath = filepath.Join(wd, fullPath)
		}
	}
	cfg.FullPath = fullPath
	cfg.ScriptName = filepath.Base(fullPath)

	if cfg.Description == "" {
		cfg.Description = cfg.GetKeyAsString("description")
	}

	for _, sw := range switches {
		cfg.Flags[sw.Name] = sw.Enabled
	}

	content, err := generate.Render(cfg)
	if err != nil {
		return "", fmt.Errorf("render failed: %w", err)
	}

	if err := generate.WriteFile(cfg, content); err != nil {
		return "", fmt.Errorf("write failed: %w", err)
	}

	return fullPath, nil
}
