package greyvarserver

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	lua "github.com/yuin/gopher-lua"
)

// modeServer starts a server with a game mode made of files.
func modeServer(t *testing.T, files map[string]string) *serverInterface {
	t.Helper()
	dir := t.TempDir()
	mode := filepath.Join(dir, "test_mode")
	if err := os.MkdirAll(mode, 0o755); err != nil {
		t.Fatal(err)
	}
	if _, ok := files["mode.yml"]; !ok {
		files["mode.yml"] = "title: Test mode\n"
	}
	for name, body := range files {
		if err := os.WriteFile(filepath.Join(mode, name), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("GREYVAR_MODES_DIR", dir)
	t.Setenv("GREYVAR_GAME_MODE", "test_mode")
	return tailorServer(t)
}

func luaGlobal(s *serverInterface, name string) lua.LValue { return s.mode.L.GetGlobal(name) }

func TestModeLoadsAndRaisesEvents(t *testing.T) {
	s := modeServer(t, map[string]string{
		"util.lua": `local M = {} function M.double(x) return x * 2 end return M`,
		"main.lua": `
			local util = require("util")
			started = false
			seen = 0
			greyvar.on("mode_start", function() started = true end)
			greyvar.on("ping", function(ev) seen = seen + util.double(ev.count) end)
			greyvar.on("ping", function(ev) seen = seen + 1 end)
		`,
	})
	if s.mode == nil || s.mode.manifest.Title != "Test mode" {
		t.Fatal("the mode should load")
	}
	if luaGlobal(s, "started") != lua.LTrue {
		t.Fatal("mode_start should run after main.lua")
	}
	s.publish(&Event{Name: "ping", Count: 5})
	if luaGlobal(s, "seen") != lua.LNumber(11) {
		t.Fatalf("both handlers run, in order: seen %v", luaGlobal(s, "seen"))
	}
}

func TestBrokenScriptsDoNotStopTheServer(t *testing.T) {
	old := luaCallBudget
	luaCallBudget = 50 * time.Millisecond
	t.Cleanup(func() { luaCallBudget = old })
	s := modeServer(t, map[string]string{
		"main.lua": `
			after = 0
			greyvar.on("boom", function() error("kaboom") end)
			greyvar.on("boom", function() after = after + 1 end)
			greyvar.on("spin", function() while true do end end)
			greyvar.on("spin", function() after = after + 10 end)
		`,
	})
	s.publish(&Event{Name: "boom"})
	if luaGlobal(s, "after") != lua.LNumber(1) || s.mode.errors != 1 {
		t.Fatalf("an erroring handler is isolated: after %v errors %d", luaGlobal(s, "after"), s.mode.errors)
	}
	start := time.Now()
	s.publish(&Event{Name: "spin"})
	if time.Since(start) > 2*time.Second {
		t.Fatal("an endless loop must be cut off")
	}
	if luaGlobal(s, "after") != lua.LNumber(11) || s.mode.errors != 2 {
		t.Fatalf("after a cut-off loop the next handler still runs: after %v errors %d", luaGlobal(s, "after"), s.mode.errors)
	}
}

func TestModeSandbox(t *testing.T) {
	s := modeServer(t, map[string]string{
		"main.lua": `
			has_os = os ~= nil
			has_io = io ~= nil
			has_dofile = dofile ~= nil
			escape_ok = pcall(require, "../secrets")
		`,
	})
	for _, g := range []string{"has_os", "has_io", "has_dofile", "escape_ok"} {
		if luaGlobal(s, g) != lua.LFalse {
			t.Errorf("%s should be false", g)
		}
	}
}

func TestBrokenOrMissingModeKeepsTheGame(t *testing.T) {
	s := modeServer(t, map[string]string{"main.lua": `this is not lua`})
	if s.mode == nil || s.mode.errors != 1 || s.loadedWorlds[s.defaultWorldId] == nil {
		t.Fatal("a main.lua that doesn't compile is logged; the server runs")
	}
	t.Setenv("GREYVAR_GAME_MODE", "no_such_mode")
	if s2 := tailorServer(t); s2.mode != nil {
		t.Fatal("a missing mode means no mode")
	}
	t.Setenv("GREYVAR_GAME_MODE", "")
	if s3 := tailorServer(t); s3.mode != nil || s3.publish(&Event{Name: "anything"}) {
		t.Fatal("no mode: nothing to run")
	}
}
