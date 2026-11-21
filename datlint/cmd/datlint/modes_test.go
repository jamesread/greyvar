package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestModeChecks(t *testing.T) {
	dat := t.TempDir()
	write := func(p, s string) {
		_ = os.MkdirAll(filepath.Dir(filepath.Join(dat, p)), 0o755)
		if err := os.WriteFile(filepath.Join(dat, p), []byte(s), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("modes/good/mode.yml", "title: Good\n")
	write("modes/good/main.lua", "greyvar.on('tick', function(ev) end)\n")
	write("modes/bad/mode.yml", "title: Bad\nworld: nowhere\n")
	write("modes/bad/main.lua", "function (\n")
	got := map[string]string{}
	for _, c := range modeChecks(dat) {
		var s []string
		for _, i := range c.Issues {
			s = append(s, i.Issue)
		}
		got[filepath.Base(c.Filename)] = strings.Join(s, "; ")
	}
	if got["good"] != "" {
		t.Errorf("good mode: %s", got["good"])
	}
	if !strings.Contains(got["bad"], "nowhere") || !strings.Contains(got["bad"], "main.lua:") {
		t.Errorf("bad mode: %s", got["bad"])
	}
}

func TestRepoModesLint(t *testing.T) {
	for _, c := range modeChecks("../../../server/dat") {
		for _, i := range c.Issues {
			t.Errorf("%s: %s", c.Filename, i.Issue)
		}
	}
}
