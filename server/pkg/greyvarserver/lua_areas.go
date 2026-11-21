package greyvarserver

// Markers and areas for game modes ("player stood at Y").
//
// A marker is an invisible, walk-through entity (entdefs/marker.yml) a map
// places with a `tag` property; modes find it by tag. An area is a
// rectangle of cells on one map, or the cells within `radius` of a marker;
// when a player steps in or out, its on_enter/on_leave run and
// area_enter/area_leave are raised (checked every frame, after moves).

import (
	"fmt"

	lua "github.com/yuin/gopher-lua"
)

type modeArea struct {
	id               int
	name             string
	world, grid      string
	x0, y0, x1, y1   int32 // cells, inclusive
	onEnter, onLeave *lua.LFunction
}

func (a *modeArea) contains(rp *RemotePlayer) bool {
	if rp.Entity == nil || rp.CurrentWorldId != a.world || rp.CurrentGridId != a.grid {
		return false
	}
	cx, cy := (rp.Entity.X+8)/16, (rp.Entity.Y+8)/16
	return cx >= a.x0 && cx <= a.x1 && cy >= a.y0 && cy <= a.y1
}

// markers are the loaded markers with a tag ("" for all).
func (s *serverInterface) markers(tag string) []*Entity {
	var out []*Entity
	for _, e := range s.entityInstances {
		if e.Definition == "marker" && (tag == "" || e.Properties["tag"] == tag) {
			out = append(out, e)
		}
	}
	return out
}

func (s *serverInterface) luaMarker(L *lua.LState, e *Entity) *lua.LTable {
	t := L.NewTable()
	t.RawSetString("tag", lua.LString(e.Properties["tag"]))
	t.RawSetString("world", lua.LString(e.WorldId))
	t.RawSetString("grid", lua.LString(e.GridId))
	t.RawSetString("x", lua.LNumber(e.X/16))
	t.RawSetString("y", lua.LNumber(e.Y/16))
	props := L.NewTable()
	for k, v := range e.Properties {
		props.RawSetString(k, lua.LString(v))
	}
	t.RawSetString("props", props)
	return t
}

func (s *serverInterface) installAreaAPI(L *lua.LState, api *lua.LTable) {
	L.SetFuncs(api, map[string]lua.LGFunction{
		// greyvar.marker(tag): the first marker with that tag, or nil.
		"marker": func(L *lua.LState) int {
			ms := s.markers(L.CheckString(1))
			if len(ms) == 0 {
				L.Push(lua.LNil)
				return 1
			}
			L.Push(s.luaMarker(L, ms[0]))
			return 1
		},
		// greyvar.markers(tag): every marker with that tag.
		"markers": func(L *lua.LState) int {
			t := L.NewTable()
			for _, e := range s.markers(L.OptString(1, "")) {
				t.Append(s.luaMarker(L, e))
			}
			L.Push(t)
			return 1
		},
		// greyvar.area{name=, world=, grid=, x=, y=, w=, h=} or
		// greyvar.area{name=, marker=tag, radius=n}, with on_enter/on_leave.
		"area": func(L *lua.LState) int {
			spec := L.CheckTable(1)
			a := &modeArea{id: len(s.areas) + 1, name: lua.LVAsString(spec.RawGetString("name"))}
			if fn, ok := spec.RawGetString("on_enter").(*lua.LFunction); ok {
				a.onEnter = fn
			}
			if fn, ok := spec.RawGetString("on_leave").(*lua.LFunction); ok {
				a.onLeave = fn
			}
			num := func(k string, def int32) int32 {
				if v, ok := spec.RawGetString(k).(lua.LNumber); ok {
					return int32(v)
				}
				return def
			}
			if tag := lua.LVAsString(spec.RawGetString("marker")); tag != "" {
				ms := s.markers(tag)
				if len(ms) == 0 {
					L.ArgError(1, fmt.Sprintf("no marker tagged %q", tag))
				}
				m, r := ms[0], num("radius", 0)
				a.world, a.grid = m.WorldId, m.GridId
				a.x0, a.y0, a.x1, a.y1 = m.X/16-r, m.Y/16-r, m.X/16+r, m.Y/16+r
			} else {
				a.world = lua.LVAsString(spec.RawGetString("world"))
				a.grid = lua.LVAsString(spec.RawGetString("grid"))
				if a.world == "" || a.grid == "" {
					L.ArgError(1, "an area needs world and grid (or marker)")
				}
				x, y := num("x", 0), num("y", 0)
				a.x0, a.y0, a.x1, a.y1 = x, y, x+num("w", 1)-1, y+num("h", 1)-1
			}
			if a.name == "" {
				a.name = fmt.Sprintf("area%d", a.id)
			}
			s.areas = append(s.areas, a)
			L.Push(lua.LNumber(a.id))
			return 1
		},
	})
}

// checkAreas runs area callbacks for players who stepped in or out.
func (s *serverInterface) checkAreas() {
	if len(s.areas) == 0 {
		return
	}
	for _, p := range s.sortedPlayers() {
		if p.inAreas == nil {
			p.inAreas = map[int]bool{}
		}
		for _, a := range s.areas {
			in := a.contains(p)
			if in == p.inAreas[a.id] {
				continue
			}
			p.inAreas[a.id] = in
			name, fn := "area_leave", a.onLeave
			if in {
				name, fn = "area_enter", a.onEnter
			}
			ev := &Event{Name: name, Player: p, Area: a.name, World: a.world, Grid: a.grid}
			if fn != nil && s.mode != nil {
				s.callLua(a.name, fn, s.luaEvent(s.mode.L, ev))
			}
			s.publish(ev)
		}
	}
}
