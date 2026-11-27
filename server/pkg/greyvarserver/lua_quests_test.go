package greyvarserver

import (
	"testing"

	lua "github.com/yuin/gopher-lua"
)

type lua_LFunction = lua.LFunction

func lstr(s string) lua.LValue { return lua.LString(s) }

const questModeScript = `
	local quests = require("quests")
	quests.define{
		id = "letter", title = "The lost letter", text = "Herman dropped a letter.", auto = true,
		steps = {
			{text = "Search the beach", area = "beach"},
			{text = "Gather wood", collect = {item = "wood", count = 2}},
			{text = "Visit the forge", grid = "1.2.tmj"},
			{text = "Bring Herman a plank of wood", talk = "herman", take = {item = "wood", count = 1}},
		},
		reward = function(p) p:give("rift_coin", 3) end,
	}
	quests.define{id = "next", title = "Onward", after = "letter",
		steps = {{text = "Carry 2 rift coins", have = {item = "rift_coin", count = 2}}, {text = "Clear a level 2 rift", rift = {level = 2}}}}
	greyvar.area{name = "beach", marker = "beach", radius = 1}
	function status(id) return quests.status(greyvar.player("p-quest1"), id) end
`

func TestQuestLibrary(t *testing.T) {
	t.Setenv("GREYVAR_STATE_DIR", t.TempDir())
	s := modeServer(t, map[string]string{"main.lua": questModeScript})
	rp := playerOn(s, "1.0.tmj", 14*16, 12*16)
	rp.Username = "p-quest1"
	s.attachPlayerEvents(rp)
	s.publish(&Event{Name: "player_join", Player: rp})
	log := func() []string {
		var out []string
		if rp.pendingQuestLog != nil {
			for _, q := range rp.pendingQuestLog.Quests {
				line := q.Title
				for _, st := range q.Steps {
					if st.Done {
						line += " [x] " + st.Text
					} else {
						line += " [ ] " + st.Text
					}
				}
				if q.Done {
					line += " DONE"
				}
				out = append(out, line)
			}
		}
		return out
	}
	if l := log(); len(l) != 1 || l[0] != "The lost letter [ ] Search the beach" {
		t.Fatalf("auto-started on join: %v", l)
	}
	// The beach (an area on a marker).
	s.checkAreas()
	rp.Entity.X, rp.Entity.Y = 10*16, 10*16
	s.checkAreas()
	rp.addInventoryItem("wood", 1)
	if l := log(); l[0] != "The lost letter [x] Search the beach [ ] Gather wood (1/2)" {
		t.Fatalf("beach found, wood counting: %v", l)
	}
	rp.addInventoryItem("wood", 1)
	// Another map, then Herman's house: talk takes a wood.
	rp.CurrentGridId, rp.Entity.GridId = "1.2.tmj", "1.2.tmj"
	s.tickEvents(s.frameTime)
	herman := entityOn(t, s, "0.1.hermanHouse.tmj", "herman")
	s.publish(&Event{Name: "interact", Player: rp, Entity: herman})
	if rp.inventoryCount("wood") != 1 || rp.inventoryCount("rift_coin") != 3 {
		t.Fatalf("Herman takes a wood, the reward is 3 coins: wood %d coins %d", rp.inventoryCount("wood"), rp.inventoryCount("rift_coin"))
	}
	// The follow-on starts, and its "have" step is already met.
	l := log()
	if len(l) != 2 || l[0] != "The lost letter [x] Search the beach [x] Gather wood [x] Visit the forge [x] Bring Herman a plank of wood DONE" ||
		l[1] != "Onward [x] Carry 2 rift coins [ ] Clear a level 2 rift" {
		t.Fatalf("log after the letter: %q", l)
	}
	s.publish(&Event{Name: "rift_cleared", Player: rp, Level: 1})
	if got := s.callLua("status", s.mode.L.GetGlobal("status").(*lua_LFunction), lstr("next")).String(); got != "active" {
		t.Fatalf("level 1 is not enough: %s", got)
	}
	s.publish(&Event{Name: "rift_cleared", Player: rp, Level: 3})

	// Progress survives a restart.
	s2 := newTestServer(t)
	rp2 := playerOn(s2, "1.0.tmj", 14*16, 12*16)
	rp2.Username = "p-quest1"
	if got := s2.callLua("status", s2.mode.L.GetGlobal("status").(*lua_LFunction), lstr("next")).String(); got != "done" {
		t.Fatalf("after restart: %s", got)
	}
}
