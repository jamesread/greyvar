package greyvarserver

// The greyvar Lua API beyond on/log (modes.go): players, entities, areas,
// timers, state, dialogs and the world generator, added by later tasks of
// the game modes epic (server/dat/modes/README.md).

import lua "github.com/yuin/gopher-lua"

func (s *serverInterface) installLuaAPI(L *lua.LState, api *lua.LTable) {}
