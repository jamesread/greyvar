package greyvarserver

// Entities, timers and saved state for game modes.
//
//	greyvar.entities{world=, grid=, type=, id=}   matching entities
//	e:set_state(s)  e:set_prop(k, v)  e:remove()
//	greyvar.spawn{type=, world=, grid=, x=, y=, props={}}
//	greyvar.after(seconds, fn)  greyvar.every(seconds, fn)  greyvar.cancel(id)
//	greyvar.get(key)  greyvar.set(key, value)          the mode's own state
//	p:get(key)  p:set(key, value)                       a player's state
//
// State values are numbers, strings, booleans or tables of them, saved as
// JSON in $GREYVAR_STATE_DIR/modes/<mode>.json, so they survive restarts.

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"

	log "github.com/sirupsen/logrus"
	lua "github.com/yuin/gopher-lua"
)

type luaTimer struct {
	id      int
	at      int64 // frame time (ns) it fires
	everyNs int64 // 0: once
	fn      *lua.LFunction
}

type modeState struct {
	World   map[string]any            `json:"world"`
	Players map[string]map[string]any `json:"players"`
}

func modeStatePath(mode string) string {
	return filepath.Join(stateDir(), "modes", mode+".json")
}

func (s *serverInterface) modeState() *modeState {
	m := s.mode
	if m.state == nil {
		m.state = &modeState{World: map[string]any{}, Players: map[string]map[string]any{}}
		if data, err := os.ReadFile(modeStatePath(m.name)); err == nil {
			if err := json.Unmarshal(data, m.state); err != nil {
				log.Warnf("Cannot read %s: %v", modeStatePath(m.name), err)
			}
		}
		if m.state.World == nil {
			m.state.World = map[string]any{}
		}
		if m.state.Players == nil {
			m.state.Players = map[string]map[string]any{}
		}
	}
	return m.state
}

func (s *serverInterface) saveModeState() {
	m := s.mode
	data, err := json.MarshalIndent(s.modeState(), "", "  ")
	if err == nil {
		err = os.MkdirAll(filepath.Dir(modeStatePath(m.name)), 0o755)
	}
	if err == nil {
		tmp := modeStatePath(m.name) + ".tmp"
		if err = os.WriteFile(tmp, data, 0o644); err == nil {
			err = os.Rename(tmp, modeStatePath(m.name))
		}
	}
	if err != nil {
		log.Warnf("Cannot save mode state: %v", err)
	}
}

// luaToGo converts a state value (tables become maps, or slices when they
// are arrays 1..n).
func luaToGo(v lua.LValue, depth int) (any, error) {
	if depth > 16 {
		return nil, fmt.Errorf("state nested too deep")
	}
	switch v := v.(type) {
	case *lua.LNilType:
		return nil, nil
	case lua.LBool:
		return bool(v), nil
	case lua.LNumber:
		return float64(v), nil
	case lua.LString:
		return string(v), nil
	case *lua.LTable:
		if n := v.Len(); n > 0 {
			arr := make([]any, 0, n)
			for i := 1; i <= n; i++ {
				x, err := luaToGo(v.RawGetInt(i), depth+1)
				if err != nil {
					return nil, err
				}
				arr = append(arr, x)
			}
			return arr, nil
		}
		obj := map[string]any{}
		var err error
		v.ForEach(func(k, val lua.LValue) {
			if err != nil {
				return
			}
			var x any
			if x, err = luaToGo(val, depth+1); err == nil {
				obj[k.String()] = x
			}
		})
		return obj, err
	}
	return nil, fmt.Errorf("can't save a %s", v.Type())
}

func goToLua(L *lua.LState, v any) lua.LValue {
	switch v := v.(type) {
	case nil:
		return lua.LNil
	case bool:
		return lua.LBool(v)
	case float64:
		return lua.LNumber(v)
	case string:
		return lua.LString(v)
	case []any:
		t := L.NewTable()
		for _, x := range v {
			t.Append(goToLua(L, x))
		}
		return t
	case map[string]any:
		t := L.NewTable()
		keys := make([]string, 0, len(v))
		for k := range v {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			t.RawSetString(k, goToLua(L, v[k]))
		}
		return t
	}
	return lua.LNil
}

// entityBySid finds the entity a script's table names.
func (s *serverInterface) luaSelfEntity(L *lua.LState) *Entity {
	t := L.CheckTable(1)
	sid, _ := t.RawGetString("_sid").(lua.LNumber)
	return s.entityInstances[int64(sid)]
}

func (s *serverInterface) installWorldAPI(L *lua.LState, api *lua.LTable) {
	emethods := L.SetFuncs(L.NewTable(), map[string]lua.LGFunction{
		// e:set_state(s): change its state (doors watching it react).
		"set_state": func(L *lua.LState) int {
			if e := s.luaSelfEntity(L); e != nil {
				s.setEntityState(e, L.CheckString(2))
				L.Push(lua.LTrue)
				return 1
			}
			L.Push(lua.LFalse)
			return 1
		},
		// e:set_prop(k, v): change a property (e.g. a sign's msg).
		"set_prop": func(L *lua.LState) int {
			if e := s.luaSelfEntity(L); e != nil {
				if e.Properties == nil {
					e.Properties = map[string]string{}
				}
				e.Properties[L.CheckString(2)] = L.CheckString(3)
			}
			return 0
		},
		// e:remove(): take it out of the world.
		"remove": func(L *lua.LState) int {
			if e := s.luaSelfEntity(L); e != nil && !s.isPlayerEntity(e) {
				s.despawnEntity(e.ServerId)
			}
			return 0
		},
	})
	emeta := L.NewTable()
	emeta.RawSetString("__index", emethods)
	L.SetField(L.Get(lua.RegistryIndex), "greyvar.entity", emeta)

	pmeta, _ := L.GetField(L.Get(lua.RegistryIndex), "greyvar.player").(*lua.LTable)
	if pmeta != nil {
		pm := pmeta.RawGetString("__index").(*lua.LTable)
		L.SetFuncs(pm, map[string]lua.LGFunction{
			// p:get(key): a value saved for this player.
			"get": func(L *lua.LState) int {
				id := lua.LVAsString(L.CheckTable(1).RawGetString("id"))
				L.Push(goToLua(L, s.modeState().Players[id][L.CheckString(2)]))
				return 1
			},
			// p:set(key, value): save a value for this player.
			"set": func(L *lua.LState) int {
				id := lua.LVAsString(L.CheckTable(1).RawGetString("id"))
				v, err := luaToGo(L.Get(3), 0)
				if err != nil {
					L.ArgError(3, err.Error())
				}
				st := s.modeState()
				if st.Players[id] == nil {
					st.Players[id] = map[string]any{}
				}
				st.Players[id][L.CheckString(2)] = v
				s.saveModeState()
				return 0
			},
		})
	}

	L.SetFuncs(api, map[string]lua.LGFunction{
		"entities": func(L *lua.LState) int {
			f := L.OptTable(1, L.NewTable())
			str := func(k string) string { return lua.LVAsString(f.RawGetString(k)) }
			world, grid, typ, id := str("world"), str("grid"), str("type"), str("id")
			var list []*Entity
			for _, e := range s.entityInstances {
				if s.isPlayerEntity(e) || (world != "" && e.WorldId != world) || (grid != "" && e.GridId != grid) ||
					(typ != "" && e.Definition != typ) || (id != "" && entityID(e) != id) {
					continue
				}
				list = append(list, e)
			}
			sort.Slice(list, func(i, j int) bool { return list[i].ServerId < list[j].ServerId })
			t := L.NewTable()
			for _, e := range list {
				t.Append(s.luaEntity(L, e))
			}
			L.Push(t)
			return 1
		},
		"spawn": func(L *lua.LState) int {
			f := L.CheckTable(1)
			typ := lua.LVAsString(f.RawGetString("type"))
			world, grid := lua.LVAsString(f.RawGetString("world")), lua.LVAsString(f.RawGetString("grid"))
			s.loadEntdef(typ)
			def := s.entityDefinitions[typ]
			if def == nil {
				L.ArgError(1, "unknown entity type "+typ)
			}
			w, err := s.ensureWorldLoaded(world)
			if err != nil || w.Grids[grid] == nil {
				L.ArgError(1, "unknown world or grid")
			}
			x, _ := f.RawGetString("x").(lua.LNumber)
			y, _ := f.RawGetString("y").(lua.LNumber)
			e := &Entity{Definition: typ, State: def.InitialState, ServerId: s.nextEntityId(), X: int32(x) * 16, Y: int32(y) * 16,
				WorldId: world, GridId: grid, Spawned: true, Properties: map[string]string{}}
			if props, ok := f.RawGetString("props").(*lua.LTable); ok {
				props.ForEach(func(k, v lua.LValue) { e.Properties[k.String()] = v.String() })
			}
			s.setupNPC(e, def)
			s.entityInstances[e.ServerId] = e
			L.Push(s.luaEntity(L, e))
			return 1
		},
		"after": func(L *lua.LState) int { return s.addTimer(L, false) },
		"every": func(L *lua.LState) int { return s.addTimer(L, true) },
		"cancel": func(L *lua.LState) int {
			id := L.CheckInt(1)
			for i, t := range s.mode.timers {
				if t.id == id {
					s.mode.timers = append(s.mode.timers[:i], s.mode.timers[i+1:]...)
					break
				}
			}
			return 0
		},
		"get": func(L *lua.LState) int {
			L.Push(goToLua(L, s.modeState().World[L.CheckString(1)]))
			return 1
		},
		"set": func(L *lua.LState) int {
			v, err := luaToGo(L.Get(2), 0)
			if err != nil {
				L.ArgError(2, err.Error())
			}
			s.modeState().World[L.CheckString(1)] = v
			s.saveModeState()
			return 0
		},
	})
}

func (s *serverInterface) addTimer(L *lua.LState, repeat bool) int {
	sec := float64(L.CheckNumber(1))
	fn := L.CheckFunction(2)
	if sec < 0.05 {
		sec = 0.05
	}
	m := s.mode
	m.nextTimer++
	t := &luaTimer{id: m.nextTimer, at: s.frameTime + int64(sec*1e9), fn: fn}
	if repeat {
		t.everyNs = int64(sec * 1e9)
	}
	m.timers = append(m.timers, t)
	L.Push(lua.LNumber(t.id))
	return 1
}

// tickLuaTimers runs the mode's timers that are due.
func (s *serverInterface) tickLuaTimers(now int64) {
	m := s.mode
	if m == nil || len(m.timers) == 0 {
		return
	}
	var due []*luaTimer
	keep := m.timers[:0]
	for _, t := range m.timers {
		if t.at <= now {
			due = append(due, t)
			if t.everyNs > 0 {
				t.at = now + t.everyNs
				keep = append(keep, t)
			}
		} else {
			keep = append(keep, t)
		}
	}
	m.timers = keep
	for _, t := range due {
		s.callLua(fmt.Sprintf("timer %d", t.id), t.fn)
	}
}
