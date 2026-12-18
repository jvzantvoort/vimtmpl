package main

import (
	"os"
	"path/filepath"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
)

func installTemplateFixture(t *testing.T, home, name, content string) {
	t.Helper()
	dir := filepath.Join(home, ".templates.d", "default")
	if err := os.MkdirAll(dir, 0755); err != nil {
		t.Fatalf("failed to create templates dir: %v", err)
	}
	if err := os.WriteFile(filepath.Join(dir, name+".gtmpl"), []byte(content), 0644); err != nil {
		t.Fatalf("failed to write template fixture: %v", err)
	}
}

func chdirTemp(t *testing.T) string {
	t.Helper()
	workdir := t.TempDir()
	oldWd, err := os.Getwd()
	if err != nil {
		t.Fatalf("Getwd: %v", err)
	}
	if err := os.Chdir(workdir); err != nil {
		t.Fatalf("Chdir: %v", err)
	}
	t.Cleanup(func() { _ = os.Chdir(oldWd) })
	return workdir
}

func TestLoadSwitchesReturnsOrderedEntries(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)

	installTemplateFixture(t, home, "bash", "---\n[switches]\nsafe = Enable safety switches\nheader = Add basic header\n---\necho hi\n")

	switches := loadSwitches("bash")
	if len(switches) != 2 {
		t.Fatalf("expected 2 switches, got %d: %+v", len(switches), switches)
	}
	if switches[0].Name != "safe" || switches[0].Description != "Enable safety switches" {
		t.Errorf("unexpected first switch: %+v", switches[0])
	}
	if switches[1].Name != "header" || switches[1].Description != "Add basic header" {
		t.Errorf("unexpected second switch: %+v", switches[1])
	}
}

func TestLoadSwitchesNoHeader(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)

	installTemplateFixture(t, home, "plain", "echo hi\n")

	if switches := loadSwitches("plain"); switches != nil {
		t.Errorf("expected nil switches for headerless template, got %+v", switches)
	}
}

func TestGenerateFileErrors(t *testing.T) {
	if _, err := generateFile("x.sh", "", nil); err != errNoTemplates {
		t.Errorf("expected errNoTemplates, got %v", err)
	}
	if _, err := generateFile("   ", "bash", nil); err == nil {
		t.Errorf("expected error for empty filename")
	}
}

func TestUIGenerateWritesFile(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)

	installTemplateFixture(t, home, "bash",
		"---\n[switches]\nsafe = Enable safety switches\n---\n#!/bin/bash {{ if index .Flags \"safe\" }}-eu{{ end }}\necho {{.ScriptName}}\n")

	cfgFixture := "[DEFAULT]\nuser = dduck\n\n[bash]\nmode = 0644\n"
	if err := os.WriteFile(filepath.Join(home, ".template.cfg"), []byte(cfgFixture), 0644); err != nil {
		t.Fatalf("failed to write config fixture: %v", err)
	}

	workdir := chdirTemp(t)

	u := newUI(test.NewTempApp(t), "deploy.sh")
	if len(u.langs) != 1 || u.template.Selected != "bash" {
		t.Fatalf("expected bash selected, got langs=%+v selected=%q", u.langs, u.template.Selected)
	}
	if len(u.switches) != 1 || len(u.switchBox.Objects) != 1 {
		t.Fatalf("expected 1 switch rendered, got %+v", u.switches)
	}

	check, ok := u.switchBox.Objects[0].(*escCheck)
	if !ok {
		t.Fatalf("expected an escCheck, got %T", u.switchBox.Objects[0])
	}
	test.Tap(check)
	if !u.switches[0].Enabled {
		t.Fatalf("expected tapping the check box to enable the switch")
	}

	test.Tap(u.generateBtn)
	if u.written == "" {
		t.Fatalf("expected a file to be written, status: %q", u.status.Text)
	}

	target := filepath.Join(workdir, "deploy.sh")
	data, err := os.ReadFile(target)
	if err != nil {
		t.Fatalf("failed to read generated file: %v", err)
	}
	want := "#!/bin/bash -eu\necho deploy.sh\n"
	if string(data) != want {
		t.Errorf("got content %q, want %q", string(data), want)
	}
}

func TestUIGenerateRequiresFilename(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	installTemplateFixture(t, home, "bash", "echo hi\n")
	chdirTemp(t)

	u := newUI(test.NewTempApp(t), "")
	u.generate()
	if u.written != "" {
		t.Errorf("expected nothing written, got %q", u.written)
	}
	if u.status.Text == "" {
		t.Errorf("expected an error status when filename is empty")
	}
}

func TestUISelectTemplateReloadsSwitches(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	installTemplateFixture(t, home, "aaa", "---\n[switches]\nfoo = Foo switch\n---\nbody\n")
	installTemplateFixture(t, home, "bbb", "body\n")

	u := newUI(test.NewTempApp(t), "")
	if len(u.switches) != 1 {
		t.Fatalf("expected aaa's switch to be loaded, got %+v", u.switches)
	}

	u.template.SetSelected("bbb")
	if len(u.switches) != 0 {
		t.Errorf("expected no switches for bbb, got %+v", u.switches)
	}
}

func TestUINoTemplates(t *testing.T) {
	t.Setenv("HOME", t.TempDir())

	u := newUI(test.NewTempApp(t), "")
	if !u.generateBtn.Disabled() || !u.template.Disabled() {
		t.Errorf("expected template and generate to be disabled without templates")
	}
	if u.status.Text != errNoTemplates.Error() {
		t.Errorf("unexpected status %q", u.status.Text)
	}
}

func TestEscapeInEntryQuits(t *testing.T) {
	quit := false
	e := newEscEntry(func() { quit = true })
	e.TypedKey(&fyne.KeyEvent{Name: fyne.KeyEscape})
	if !quit {
		t.Errorf("expected Escape to call the quit handler")
	}
}
