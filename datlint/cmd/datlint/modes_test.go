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
	write("modes/lost/mode.yml", "title: Lost\nendless:\n  biome: moon\n")
	write("modes/lost/main.lua", "\n")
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
	if !strings.Contains(got["lost"], "biome moon") {
		t.Errorf("missing biome: %s", got["lost"])
	}
}

func TestBiomeChecks(t *testing.T) {
	dat := t.TempDir()
	_ = os.MkdirAll(filepath.Join(dat, "biomes"), 0o755)
	_ = os.WriteFile(filepath.Join(dat, "biomes", "bad.yml"), []byte("tileset: x.tsx\nterrains: [water, grass]\nthresholds: []\nscale: 0\nentities: [{type: nope}, {types: [{type: nope2}], near: [nope3]}, {terrain: grass}]\n"), 0o644)
	var issues []string
	for _, c := range biomeChecks(dat, "") {
		for _, i := range c.Issues {
			issues = append(issues, i.Issue)
		}
	}
	got := strings.Join(issues, "; ")
	for _, want := range []string{"need 1 thresholds", "scale", `"nope"`, `"nope2"`, `"nope3"`, "neither type nor types"} {
		if !strings.Contains(got, want) {
			t.Errorf("want %q in %s", want, got)
		}
	}
}

func TestRepoModesLint(t *testing.T) {
	for _, c := range biomeChecks("../../../server/dat", "../../../res") {
		for _, i := range c.Issues {
			t.Errorf("%s: %s", c.Filename, i.Issue)
		}
	}
	for _, c := range modeChecks("../../../server/dat") {
		for _, i := range c.Issues {
			t.Errorf("%s: %s", c.Filename, i.Issue)
		}
	}
}
