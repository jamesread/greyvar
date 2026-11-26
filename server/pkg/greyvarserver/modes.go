package greyvarserver

// Game modes: Lua scripts the server runs alongside the core game (GDD
// section 5; server/dat/modes/README.md). One mode is active per server,
// chosen by GREYVAR_GAME_MODE: the directory server/dat/modes/<name>/ (or
// $GREYVAR_MODES_DIR/<name>/) with a mode.yml manifest and main.lua. With no
// mode the game runs as it always has.
//
// The server keeps every primitive (movement, collision, inventory,
// entities, rifts...). Scripts subscribe to events (greyvar.on) and call
// the greyvar API. One Lua state is owned by the frame loop, so scripts run
// synchronously, under the server lock, never concurrently. Each call has a
// time budget (an endless loop is cut off) and errors are caught per
// handler: a broken script is logged and never stops the server.
//
// The sandbox opens only the base (without dofile/loadfile), table, string
// and math libraries; require loads <name>.lua from the mode's directory.

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"time"

	common "github.com/jamesread/greyvar/datlib/common"
	log "github.com/sirupsen/logrus"
	lua "github.com/yuin/gopher-lua"
	"gopkg.in/yaml.v3"
)

// luaCallBudget is how long one script call (a handler, main.lua) may run.
var luaCallBudget = 200 * time.Millisecond

var luaModuleName = regexp.MustCompile(`^[A-Za-z0-9_]+$`)

// modeManifest is a mode's mode.yml.
type modeManifest struct {
	Title       string `yaml:"title"`
	Description string `yaml:"description"`
	// World is the world players start in ("" keeps the server's default).
	World string `yaml:"world"`
	// Endless, if set, starts players in an endless world of this biome
	// instead (endless.go).
	Endless *endlessSpec `yaml:"endless"`
}

// endlessSpec is mode.yml's endless block.
type endlessSpec struct {
	Biome string `yaml:"biome"`
	Seed  int64  `yaml:"seed"` // 0: random the first time, then kept
}

type gameMode struct {
	name     string
	dir      string
	manifest modeManifest
	L        *lua.LState
	handlers map[string][]*lua.LFunction
	modules  map[string]lua.LValue
	errors   int // script errors so far (for tests and diagnostics)
	// timers and saved state (lua_world.go)
	timers    []*luaTimer
	nextTimer int
	state     *modeState
	// nextDialog numbers Lua dialogs (lua_dialogs.go).
	nextDialog int
	// nextRift numbers the mode's generated rifts (lua_generate.go).
	nextRift int
	// callDepth: script calls in progress (nested through events).
	callDepth int
	// started: main.lua has run and mode_start was raised.
	started bool
}

func modesDir() string {
	if d := os.Getenv("GREYVAR_MODES_DIR"); d != "" {
		return d
	}
	return filepath.Join(common.DatDir(), "modes")
}

// loadGameMode reads the configured mode's manifest and prepares its Lua
// state (main.lua runs later, in startGameMode, once the world is loaded).
func (s *serverInterface) loadGameMode() error {
	name := os.Getenv("GREYVAR_GAME_MODE")
	if name == "" {
		return nil
	}
	if !luaModuleName.MatchString(name) {
		return fmt.Errorf("game mode %q: use letters, digits and _", name)
	}
	dir := filepath.Join(modesDir(), name)
	m := &gameMode{name: name, dir: dir, handlers: map[string][]*lua.LFunction{}, modules: map[string]lua.LValue{}}
	data, err := os.ReadFile(filepath.Join(dir, "mode.yml"))
	if err != nil {
		return fmt.Errorf("game mode %q: %w", name, err)
	}
	if err := yaml.Unmarshal(data, &m.manifest); err != nil {
		return fmt.Errorf("game mode %q: mode.yml: %w", name, err)
	}
	m.L = s.newLuaState(m)
	s.mode = m
	log.WithFields(log.Fields{"mode": name, "title": m.manifest.Title}).Info("Game mode loaded")
	return nil
}

// startGameMode runs main.lua and raises mode_start.
func (s *serverInterface) startGameMode() {
	m := s.mode
	if m == nil {
		return
	}
	fn, err := m.L.LoadFile(filepath.Join(m.dir, "main.lua"))
	if err != nil {
		s.scriptError("main.lua", err)
		return
	}
	s.callLua("main.lua", fn)
	m.started = true
	s.publish(&Event{Name: "mode_start"})
	// Maps of endless worlds made before the scripts were listening.
	for id := range s.endless {
		for gridId := range s.loadedWorlds[id].Grids {
			s.publish(&Event{Name: "map_generated", World: id, Grid: gridId, State: "new"})
		}
	}
}

// newLuaState builds the sandboxed state with the greyvar API.
func (s *serverInterface) newLuaState(m *gameMode) *lua.LState {
	L := lua.NewState(lua.Options{SkipOpenLibs: true})
	for _, lib := range []struct {
		name string
		fn   lua.LGFunction
	}{
		{lua.BaseLibName, lua.OpenBase},
		{lua.TabLibName, lua.OpenTable},
		{lua.StringLibName, lua.OpenString},
		{lua.MathLibName, lua.OpenMath},
	} {
		L.Push(L.NewFunction(lib.fn))
		L.Push(lua.LString(lib.name))
		L.Call(1, 0)
	}
	for _, unsafe := range []string{"dofile", "loadfile", "collectgarbage"} {
		L.SetGlobal(unsafe, lua.LNil)
	}
	L.SetGlobal("print", L.NewFunction(func(L *lua.LState) int {
		var parts []any
		for i := 1; i <= L.GetTop(); i++ {
			parts = append(parts, L.ToStringMeta(L.Get(i)).String())
		}
		log.WithField("mode", m.name).Info(fmt.Sprint(parts...))
		return 0
	}))
	L.SetGlobal("require", L.NewFunction(func(L *lua.LState) int {
		name := L.CheckString(1)
		if !luaModuleName.MatchString(name) {
			L.ArgError(1, "module names are letters, digits and _ (a file in the mode's directory)")
		}
		if v, ok := m.modules[name]; ok {
			L.Push(v)
			return 1
		}
		path := filepath.Join(m.dir, name+".lua")
		var fn *lua.LFunction
		var err error
		if _, statErr := os.Stat(path); statErr != nil && builtinLuaLib(name) != "" {
			// A library that ships with the server (lualib/), e.g. quests.
			fn, err = L.LoadString(builtinLuaLib(name))
		} else {
			fn, err = L.LoadFile(path)
		}
		if err != nil {
			L.RaiseError("require %s: %v", name, err)
		}
		L.Push(fn)
		L.Call(0, 1)
		v := L.Get(-1)
		if v == lua.LNil {
			v = lua.LTrue
		}
		m.modules[name] = v
		return 1
	}))

	api := L.NewTable()
	L.SetFuncs(api, map[string]lua.LGFunction{
		// greyvar.on(event, fn): call fn when event happens.
		"on": func(L *lua.LState) int {
			ev := L.CheckString(1)
			fn := L.CheckFunction(2)
			m.handlers[ev] = append(m.handlers[ev], fn)
			return 0
		},
		// greyvar.log(...): a line in the server log.
		"log": func(L *lua.LState) int {
			log.WithField("mode", m.name).Info(L.ToStringMeta(L.Get(1)).String())
			return 0
		},
	})
	api.RawSetString("mode", lua.LString(m.name))
	L.SetGlobal("greyvar", api)
	s.installLuaAPI(L, api) // the rest of the API (lua_api.go)
	return L
}

// callLua runs fn within the time budget, catching errors. It returns the
// first result (LNil when none or on error).
func (s *serverInterface) callLua(where string, fn *lua.LFunction, args ...lua.LValue) lua.LValue {
	m := s.mode
	if m == nil || fn == nil {
		return lua.LNil
	}
	// A script's action can raise an event whose handlers run inside this
	// call (nested): the outermost call's budget covers them all.
	if m.callDepth == 0 {
		ctx, cancel := context.WithTimeout(context.Background(), luaCallBudget)
		defer cancel()
		m.L.SetContext(ctx)
		defer m.L.RemoveContext()
	}
	m.callDepth++
	defer func() { m.callDepth-- }()
	if err := m.L.CallByParam(lua.P{Fn: fn, NRet: 1, Protect: true}, args...); err != nil {
		s.scriptError(where, err)
		return lua.LNil
	}
	ret := m.L.Get(-1)
	m.L.Pop(1)
	return ret
}

func (s *serverInterface) scriptError(where string, err error) {
	if s.mode != nil {
		s.mode.errors++
	}
	log.WithFields(log.Fields{"mode": s.modeName(), "where": where}).Warnf("Script error: %v", err)
}

func (s *serverInterface) modeName() string {
	if s.mode == nil {
		return ""
	}
	return s.mode.name
}

// emitLua passes an event to the mode's handlers as one table (ev). It
// returns true if any handler returned true (for events a script can take
// over, e.g. interact).
func (s *serverInterface) emitLua(ev *Event) bool {
	m := s.mode
	if m == nil || len(m.handlers[ev.Name]) == 0 {
		return false
	}
	t := s.luaEvent(m.L, ev)
	handled := false
	for _, fn := range m.handlers[ev.Name] {
		if s.callLua(ev.Name, fn, t) == lua.LTrue {
			handled = true
		}
	}
	return handled
}

// luaEvent is ev as a Lua table: name, and only the fields it has.
func (s *serverInterface) luaEvent(L *lua.LState, ev *Event) *lua.LTable {
	t := L.NewTable()
	set := func(k, v string) {
		if v != "" {
			t.RawSetString(k, lua.LString(v))
		}
	}
	set("name", ev.Name)
	set("item", ev.Item)
	set("world", ev.World)
	set("grid", ev.Grid)
	set("from_world", ev.FromWorld)
	set("from_grid", ev.FromGrid)
	set("state", ev.State)
	set("old", ev.Old)
	set("choice", ev.Choice)
	set("speaker", ev.Speaker)
	set("node", ev.Node)
	set("area", ev.Area)
	if ev.Count != 0 {
		t.RawSetString("count", lua.LNumber(ev.Count))
	}
	if ev.Level != 0 {
		t.RawSetString("level", lua.LNumber(ev.Level))
	}
	if ev.Dt != 0 {
		t.RawSetString("dt", lua.LNumber(ev.Dt))
	}
	if ev.Player != nil {
		t.RawSetString("player", s.luaPlayer(L, ev.Player))
	}
	if ev.Entity != nil {
		t.RawSetString("entity", s.luaEntity(L, ev.Entity))
	}
	return t
}
