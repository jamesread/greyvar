package main

// Game mode checks (server/dat/modes/<name>/): mode.yml parses and has a
// title, main.lua exists, every .lua file parses, the start world (or the
// endless world's biome) exists. Biomes (server/dat/biomes/*.yml) are
// checked too: terrains, thresholds, tilesets and scattered entdefs.

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"

	"github.com/jamesread/greyvar/datlib/lint"
	"github.com/yuin/gopher-lua/parse"
	"gopkg.in/yaml.v3"
)

func modeChecks(datDir string) []lint.Check {
	root := filepath.Join(datDir, "modes")
	entries, err := os.ReadDir(root)
	if err != nil {
		return nil
	}
	var checks []lint.Check
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		dir := filepath.Join(root, e.Name())
		check := lint.Check{Type: "mode", Filename: filepath.Join("modes", e.Name())}
		var manifest struct {
			Title   string `yaml:"title"`
			World   string `yaml:"world"`
			Endless *struct {
				Biome string `yaml:"biome"`
			} `yaml:"endless"`
		}
		data, err := os.ReadFile(filepath.Join(dir, "mode.yml"))
		switch {
		case err != nil:
			check.AddError("no mode.yml")
		case yaml.Unmarshal(data, &manifest) != nil:
			check.AddError("mode.yml does not parse")
		default:
			if manifest.Title == "" {
				check.AddWarning("mode.yml has no title")
			}
			if manifest.World != "" {
				if _, err := os.Stat(filepath.Join(datDir, "worlds", manifest.World)); err != nil {
					check.AddError("start world " + manifest.World + " does not exist")
				}
			}
			if e := manifest.Endless; e != nil {
				if e.Biome == "" {
					check.AddError("endless: needs a biome")
				} else if _, err := os.Stat(filepath.Join(datDir, "biomes", e.Biome+".yml")); err != nil {
					check.AddError("endless biome " + e.Biome + " does not exist (server/dat/biomes)")
				}
			}
		}
		if _, err := os.Stat(filepath.Join(dir, "main.lua")); err != nil {
			check.AddError("no main.lua")
		}
		files, _ := filepath.Glob(filepath.Join(dir, "*.lua"))
		sort.Strings(files)
		for _, f := range files {
			src, err := os.Open(f)
			if err != nil {
				check.AddError(err.Error())
				continue
			}
			if _, err := parse.Parse(src, filepath.Base(f)); err != nil {
				check.AddError(filepath.Base(f) + ": " + err.Error())
			}
			src.Close()
		}
		checks = append(checks, check)
	}
	return checks
}

// biomeChecks lints server/dat/biomes/*.yml (endless worlds' terrain).
func biomeChecks(datDir, resDir string) []lint.Check {
	files, _ := filepath.Glob(filepath.Join(datDir, "biomes", "*.yml"))
	sort.Strings(files)
	var checks []lint.Check
	for _, f := range files {
		check := lint.Check{Type: "biome", Filename: filepath.Join("biomes", filepath.Base(f))}
		var b struct {
			Title      string    `yaml:"title"`
			Tileset    string    `yaml:"tileset"`
			Terrains   []string  `yaml:"terrains"`
			Thresholds []float64 `yaml:"thresholds"`
			Scale      float64   `yaml:"scale"`
			Decor      struct {
				Tileset string `yaml:"tileset"`
			} `yaml:"decor"`
			Entities []struct {
				Type  string `yaml:"type"`
				Types []struct {
					Type string `yaml:"type"`
				} `yaml:"types"`
				Near []string `yaml:"near"`
			} `yaml:"entities"`
		}
		data, err := os.ReadFile(f)
		if err == nil {
			err = yaml.Unmarshal(data, &b)
		}
		if err != nil {
			check.AddError("does not parse: " + err.Error())
			checks = append(checks, check)
			continue
		}
		if len(b.Terrains) == 0 {
			check.AddError("no terrains")
		} else if len(b.Thresholds) != len(b.Terrains)-1 {
			check.AddError(fmt.Sprintf("%d terrains need %d thresholds, not %d", len(b.Terrains), len(b.Terrains)-1, len(b.Thresholds)))
		}
		for i := 1; i < len(b.Thresholds); i++ {
			if b.Thresholds[i] <= b.Thresholds[i-1] {
				check.AddError("thresholds must go up")
			}
		}
		if b.Scale <= 0 {
			check.AddError("scale must be positive")
		}
		for _, ts := range []string{b.Tileset, b.Decor.Tileset} {
			if ts == "" || resDir == "" {
				continue
			}
			if _, err := os.Stat(filepath.Join(resDir, "img", "textures", "tilesets", ts)); err != nil {
				check.AddError("tileset " + ts + " does not exist (res/img/textures/tilesets)")
			}
		}
		if b.Tileset == "" {
			check.AddError("no tileset")
		}
		for i, e := range b.Entities {
			// One type, or weighted types (gridgen.EntityPlacement); near
			// names types too.
			names := append([]string(nil), e.Near...)
			if e.Type != "" {
				names = append(names, e.Type)
			}
			for _, t := range e.Types {
				names = append(names, t.Type)
			}
			if e.Type == "" && len(e.Types) == 0 {
				check.AddError(fmt.Sprintf("entities[%d] has neither type nor types", i))
			}
			for _, name := range names {
				if _, err := os.Stat(filepath.Join(datDir, "entdefs", name+".yml")); err != nil {
					check.AddError(fmt.Sprintf("entities[%d]: entity %q has no entdef", i, name))
				}
			}
		}
		checks = append(checks, check)
	}
	return checks
}
