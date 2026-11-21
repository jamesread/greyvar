package greyvarserver

// The world generator from Lua:
//
//	local r = greyvar.generate{level = 3, seed = 42, mechanics = {"lever"}, rooms = 2}
//	r:enter(player)   -- send a player in (a party shares it)
//
// It opens a generated rift with the core rift machinery (rifts.go): the
// entry and exit teleporters, saving, rift_entered / rift_cleared /
// rift_left. The rift belongs to the mode (its own key, never a portal's);
// if it has closed when r:enter is called, the same level and seed are
// generated again.

import (
	"fmt"

	"github.com/jamesread/greyvar/world-generator/pkg/puzzlegen"
	lua "github.com/yuin/gopher-lua"
)

const maxModeRiftLevel = 20

func (s *serverInterface) installGenerateAPI(L *lua.LState, api *lua.LTable) {
	methods := L.SetFuncs(L.NewTable(), map[string]lua.LGFunction{
		"enter": func(L *lua.LState) int {
			r := L.CheckTable(1)
			pt := L.CheckTable(2)
			rp := s.playerByID(lua.LVAsString(pt.RawGetString("id")))
			if rp == nil {
				L.Push(lua.LFalse)
				return 1
			}
			req, err := luaRiftRequest(r)
			if err != nil {
				L.ArgError(1, err.Error())
			}
			req.Key = lua.LVAsString(r.RawGetString("key"))
			inst, err := s.enterRift(rp, req)
			if err != nil {
				L.Push(lua.LFalse)
				L.Push(lua.LString(err.Error()))
				return 2
			}
			r.RawSetString("world", lua.LString(inst.id))
			L.Push(lua.LTrue)
			return 1
		},
	})
	meta := L.NewTable()
	meta.RawSetString("__index", methods)

	L.SetFuncs(api, map[string]lua.LGFunction{
		"generate": func(L *lua.LState) int {
			spec := L.CheckTable(1)
			req, err := luaRiftRequest(spec)
			if err != nil {
				L.ArgError(1, err.Error())
			}
			if req.Seed == 0 {
				req.Seed = s.riftState().rng.Int63n(1<<31) + 1
			}
			ps, err2 := riftSpec(req.Level, req.Seed, req.Mechanics, req.Rooms)
			if err2 != nil {
				L.ArgError(1, err2.Error())
			}
			s.mode.nextRift++
			key := fmt.Sprintf("mode:%s:%d", s.mode.name, s.mode.nextRift)
			inst, err := s.openRift(ps, key)
			if err != nil {
				L.RaiseError("generate: %v", err)
			}
			t := L.NewTable()
			L.SetMetatable(t, meta)
			t.RawSetString("key", lua.LString(key))
			t.RawSetString("world", lua.LString(inst.id))
			t.RawSetString("level", lua.LNumber(req.Level))
			t.RawSetString("seed", lua.LNumber(req.Seed))
			t.RawSetString("rooms", lua.LNumber(ps.Rooms))
			mech := L.NewTable()
			for _, m := range req.Mechanics {
				mech.Append(lua.LString(m))
			}
			t.RawSetString("mechanics", mech)
			t.RawSetString("steps", lua.LNumber(inst.actions))
			L.Push(t)
			return 1
		},
	})
}

// luaRiftRequest reads level, seed, mechanics and rooms from a table.
func luaRiftRequest(t *lua.LTable) (RiftRequest, error) {
	var req RiftRequest
	lv, ok := t.RawGetString("level").(lua.LNumber)
	if !ok || lv < 1 || lv > maxModeRiftLevel {
		return req, fmt.Errorf("level must be 1..%d", maxModeRiftLevel)
	}
	req.Level = int(lv)
	if sd, ok := t.RawGetString("seed").(lua.LNumber); ok {
		req.Seed = int64(sd)
	}
	if rm, ok := t.RawGetString("rooms").(lua.LNumber); ok {
		req.Rooms = int(rm)
	}
	if mt, ok := t.RawGetString("mechanics").(*lua.LTable); ok {
		for i := 1; i <= mt.Len(); i++ {
			req.Mechanics = append(req.Mechanics, puzzlegen.Mechanic(mt.RawGetInt(i).String()))
		}
	}
	return req, nil
}
