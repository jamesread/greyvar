package greyvarserver

// Quest logs, and the Lua libraries that ship with the server.
//
//	greyvar.quest_log(player, {{id=, title=, text=, done=, steps={{text=, done=}}}})
//
// sets what the player's Quests menu shows (sent next frame). Modes rarely
// call it themselves: require("quests") (lualib/quests.lua) keeps it up to
// date from quest definitions.

import (
	"embed"

	pb "github.com/jamesread/greyvar/server/gen/greyvarprotocol"
	lua "github.com/yuin/gopher-lua"
)

//go:embed lualib/*.lua
var luaLib embed.FS

// builtinLuaLib is the source of lualib/<name>.lua, or "".
func builtinLuaLib(name string) string {
	data, err := luaLib.ReadFile("lualib/" + name + ".lua")
	if err != nil {
		return ""
	}
	return string(data)
}

func (s *serverInterface) installQuestAPI(L *lua.LState, api *lua.LTable) {
	L.SetFuncs(api, map[string]lua.LGFunction{
		"quest_log": func(L *lua.LState) int {
			rp := s.playerByID(lua.LVAsString(L.CheckTable(1).RawGetString("id")))
			list := L.CheckTable(2)
			if rp == nil {
				return 0
			}
			log := &pb.QuestLog{}
			for i := 1; i <= list.Len(); i++ {
				q, ok := list.RawGetInt(i).(*lua.LTable)
				if !ok {
					continue
				}
				quest := &pb.Quest{
					Id:    lua.LVAsString(q.RawGetString("id")),
					Title: lua.LVAsString(q.RawGetString("title")),
					Text:  lua.LVAsString(q.RawGetString("text")),
					Done:  lua.LVAsBool(q.RawGetString("done")),
				}
				if steps, ok := q.RawGetString("steps").(*lua.LTable); ok {
					for j := 1; j <= steps.Len(); j++ {
						if st, ok := steps.RawGetInt(j).(*lua.LTable); ok {
							quest.Steps = append(quest.Steps, &pb.QuestStep{
								Text: lua.LVAsString(st.RawGetString("text")),
								Done: lua.LVAsBool(st.RawGetString("done")),
							})
						}
					}
				}
				log.Quests = append(log.Quests, quest)
			}
			rp.pendingQuestLog = log
			return 0
		},
	})
}

func frameQuestLog(p *RemotePlayer) {
	if p.pendingQuestLog != nil && p.currentFrame != nil {
		p.currentFrame.QuestLog = p.pendingQuestLog
		p.pendingQuestLog = nil
	}
}
