package main

// Game mode checks (server/dat/modes/<name>/): mode.yml parses and has a
// title, main.lua exists, every .lua file parses, the start world exists.

import (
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
			Title string `yaml:"title"`
			World string `yaml:"world"`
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
