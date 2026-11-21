package greyvarserver

// The greyvar Lua API beyond on/log (modes.go): players, entities, areas,
// timers, state, dialogs and the world generator, added by later tasks of
// the game modes epic (server/dat/modes/README.md).

import (
	"fmt"

	lua "github.com/yuin/gopher-lua"
)

func (s *serverInterface) installLuaAPI(L *lua.LState, api *lua.LTable) {}

// luaPlayer is a player for scripts: id, name, world, grid, x, y (cells).
func (s *serverInterface) luaPlayer(L *lua.LState, rp *RemotePlayer) lua.LValue {
	t := L.NewTable()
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
// type, state, world, grid, x, y (cells), and its map properties.
func (s *serverInterface) luaEntity(L *lua.LState, e *Entity) lua.LValue {
	t := L.NewTable()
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
