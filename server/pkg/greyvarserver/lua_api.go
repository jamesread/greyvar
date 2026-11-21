package greyvarserver

// The greyvar Lua API beyond on/log (modes.go): players, entities, areas,
// timers, state, dialogs and the world generator, added by later tasks of
// the game modes epic (server/dat/modes/README.md).

import (
	"fmt"
	"sort"

	lua "github.com/yuin/gopher-lua"
)

func (s *serverInterface) installLuaAPI(L *lua.LState, api *lua.LTable) {
	s.installPlayerAPI(L, api)
	s.installAreaAPI(L, api)
	s.installWorldAPI(L, api)
	s.installDialogAPI(L, api)
	s.installGenerateAPI(L, api)
	s.installQuestAPI(L, api)
}

// playerByID finds a connected player by id (username).
func (s *serverInterface) playerByID(id string) *RemotePlayer {
	for _, p := range s.remotePlayers {
		if p.Username == id {
			return p
		}
	}
	return nil
}

// installPlayerAPI: greyvar.players(), greyvar.player(id),
// greyvar.broadcast(text), and the methods on player tables.
func (s *serverInterface) installPlayerAPI(L *lua.LState, api *lua.LTable) {
	// The player whose table is the method's self, if still connected.
	self := func(L *lua.LState) *RemotePlayer {
		t := L.CheckTable(1)
		return s.playerByID(lua.LVAsString(t.RawGetString("id")))
	}
	item := func(L *lua.LState, n int) string {
		it := L.CheckString(n)
		if s.itemDefinitions[it] == nil {
			L.ArgError(n, "unknown item "+it)
		}
		return it
	}
	count := func(L *lua.LState, n int) int32 {
		c := L.OptInt(n, 1)
		if c < 1 || c > 9999 {
			L.ArgError(n, "count must be 1..9999")
		}
		return int32(c)
	}
	methods := L.SetFuncs(L.NewTable(), map[string]lua.LGFunction{
		// player:count(item): how many they carry.
		"count": func(L *lua.LState) int {
			rp := self(L)
			if rp == nil {
				L.Push(lua.LNumber(0))
				return 1
			}
			L.Push(lua.LNumber(rp.inventoryCount(L.CheckString(2))))
			return 1
		},
		// player:inventory(): {item = count, ...}
		"inventory": func(L *lua.LState) int {
			t := L.NewTable()
			if rp := self(L); rp != nil {
				for _, it := range rp.Inventory {
					t.RawSetString(it.Definition, lua.LNumber(it.Count))
				}
			}
			L.Push(t)
			return 1
		},
		// player:give(item, n): adds to their inventory (raises item_gained).
		"give": func(L *lua.LState) int {
			rp := self(L)
			it, n := item(L, 2), count(L, 3)
			if rp == nil {
				L.Push(lua.LFalse)
				return 1
			}
			rp.addInventoryItem(it, n)
			rp.PendingInventoryUpdate = true
			L.Push(lua.LTrue)
			return 1
		},
		// player:take(item, n): removes them if they have them; true if so.
		"take": func(L *lua.LState) int {
			rp := self(L)
			it, n := item(L, 2), count(L, 3)
			ok := rp != nil && rp.removeInventoryItem(it, n)
			if ok {
				rp.PendingInventoryUpdate = true
			}
			L.Push(lua.LBool(ok))
			return 1
		},
		// player:say(text): a message over their head (the HUD).
		"say": func(L *lua.LState) int {
			if rp := self(L); rp != nil {
				msg := L.CheckString(2)
				rp.PendingHudMessage = &msg
				rp.PendingHudEntityId = 0
			}
			return 0
		},
		// player:teleport(world, grid, x, y): to a cell on any map; false if
		// the map is unknown or the cell blocked.
		"teleport": func(L *lua.LState) int {
			rp := self(L)
			world, grid := L.CheckString(2), L.CheckString(3)
			x, y := int32(L.CheckInt(4))*16, int32(L.CheckInt(5))*16
			if rp == nil {
				L.Push(lua.LFalse)
				return 1
			}
			w, err := s.ensureWorldLoaded(world)
			if err != nil || w.Grids[grid] == nil || !s.isTraversableOnGrid(world, grid, x, y) {
				L.Push(lua.LFalse)
				return 1
			}
			rp.walk, rp.seat = nil, nil
			if err := s.placePlayer(rp, world, grid, x, y); err != nil {
				L.Push(lua.LFalse)
				return 1
			}
			L.Push(lua.LTrue)
			return 1
		},
	})
	meta := L.NewTable()
	meta.RawSetString("__index", methods)
	L.SetField(L.Get(lua.RegistryIndex), "greyvar.player", meta)

	L.SetFuncs(api, map[string]lua.LGFunction{
		// greyvar.players(): every connected player.
		"players": func(L *lua.LState) int {
			t := L.NewTable()
			for _, p := range s.sortedPlayers() {
				t.Append(s.luaPlayer(L, p))
			}
			L.Push(t)
			return 1
		},
		// greyvar.player(id): one player, or nil.
		"player": func(L *lua.LState) int {
			if rp := s.playerByID(L.CheckString(1)); rp != nil {
				L.Push(s.luaPlayer(L, rp))
				return 1
			}
			L.Push(lua.LNil)
			return 1
		},
		// greyvar.broadcast(text): a message for everyone.
		"broadcast": func(L *lua.LState) int {
			msg := L.CheckString(1)
			for _, p := range s.remotePlayers {
				m := msg
				p.PendingHudMessage = &m
				p.PendingHudEntityId = 0
			}
			return 0
		},
	})
}

func (s *serverInterface) sortedPlayers() []*RemotePlayer {
	out := make([]*RemotePlayer, 0, len(s.remotePlayers))
	for _, p := range s.remotePlayers {
		out = append(out, p)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Username < out[j].Username })
	return out
}

// luaPlayer is a player for scripts: id, name, world, grid, x, y (cells),
// with the methods above.
func (s *serverInterface) luaPlayer(L *lua.LState, rp *RemotePlayer) lua.LValue {
	t := L.NewTable()
	if meta, ok := L.GetField(L.Get(lua.RegistryIndex), "greyvar.player").(*lua.LTable); ok {
		L.SetMetatable(t, meta)
	}
	t.RawSetString("id", lua.LString(rp.Username))
	t.RawSetString("name", lua.LString(playerLabel(rp.Username)))
	t.RawSetString("world", lua.LString(rp.CurrentWorldId))
	t.RawSetString("grid", lua.LString(rp.CurrentGridId))
	if rp.Entity != nil {
		t.RawSetString("x", lua.LNumber((rp.Entity.X+8)/16))
		t.RawSetString("y", lua.LNumber((rp.Entity.Y+8)/16))
	}
	return t
}

// luaEntity is an entity for scripts: id (map id property, else server id),
// type, state, world, grid, x, y (cells), and its map properties, with the
// methods in lua_world.go.
func (s *serverInterface) luaEntity(L *lua.LState, e *Entity) lua.LValue {
	t := L.NewTable()
	if meta, ok := L.GetField(L.Get(lua.RegistryIndex), "greyvar.entity").(*lua.LTable); ok {
		L.SetMetatable(t, meta)
	}
	t.RawSetString("_sid", lua.LNumber(e.ServerId))
	id := entityID(e)
	if id == "" {
		id = fmt.Sprint(e.ServerId)
	}
	t.RawSetString("id", lua.LString(id))
	t.RawSetString("type", lua.LString(e.Definition))
	t.RawSetString("state", lua.LString(e.State))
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
