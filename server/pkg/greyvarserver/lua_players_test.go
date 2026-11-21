package greyvarserver

import (
	"testing"

	lua "github.com/yuin/gopher-lua"
)

func TestLuaPlayerAPI(t *testing.T) {
	s := modeServer(t, map[string]string{"main.lua": `
		-- A house rule: whoever gains wood also gets a shard.
		greyvar.on("item_gained", function(ev)
			if ev.item == "wood" then ev.player:give("shard", 1) end
		end)
		function try(id)
			local p = greyvar.player(id)
			took = p:take("shard", 1)
			took_too_many = p:take("shard", 50)
			shards = p:count("shard")
			inv = p:inventory()
			p:say("Hello from Lua")
			teleported = p:teleport("isleOfStarting_dev_tiled", "0.0.professorHouse.tmj", 6, 9)
			into_wall = p:teleport("isleOfStarting_dev_tiled", "1.0.tmj", 0, 0)
			nowhere = p:teleport("no_such_world", "0.0.tmj", 1, 1)
			everyone = #greyvar.players()
			greyvar.broadcast("All hands")
		end
		function bad(id) greyvar.player(id):give("no_such_item", 1) end
	`})
	rp := playerOn(s, "1.0.tmj", 10*16, 9*16)
	rp.Username = "p-lua1"
	s.attachPlayerEvents(rp)
	rp.addInventoryItem("wood", 2)
	if rp.inventoryCount("shard") != 1 {
		t.Fatalf("gaining wood should give a shard (script rule), have %d", rp.inventoryCount("shard"))
	}
	rp.addInventoryItem("shard", 2) // 3 shards now
	s.callLua("try", s.mode.L.GetGlobal("try").(*lua.LFunction), lua.LString("p-lua1"))
	g := func(n string) lua.LValue { return luaGlobal(s, n) }
	if g("took") != lua.LTrue || g("took_too_many") != lua.LFalse || g("shards") != lua.LNumber(2) {
		t.Fatalf("take/count: took %v too_many %v shards %v", g("took"), g("took_too_many"), g("shards"))
	}
	if inv, ok := g("inv").(*lua.LTable); !ok || inv.RawGetString("wood") != lua.LNumber(2) {
		t.Fatal("inventory() should list wood x2")
	}
	if g("teleported") != lua.LTrue || rp.CurrentGridId != "0.0.professorHouse.tmj" || rp.Entity.X != 96 || rp.Entity.Y != 144 {
		t.Fatalf("teleport to Ivan's house: %v on %s at (%d,%d)", g("teleported"), rp.CurrentGridId, rp.Entity.X, rp.Entity.Y)
	}
	if g("into_wall") != lua.LFalse || g("nowhere") != lua.LFalse {
		t.Fatal("teleporting into a wall or an unknown world is refused")
	}
	if g("everyone") != lua.LNumber(1) || rp.PendingHudMessage == nil || *rp.PendingHudMessage != "All hands" {
		t.Fatalf("players/broadcast: %v %v", g("everyone"), rp.PendingHudMessage)
	}
	errs := s.mode.errors
	s.callLua("bad", s.mode.L.GetGlobal("bad").(*lua.LFunction), lua.LString("p-lua1"))
	if s.mode.errors != errs+1 || rp.inventoryCount("no_such_item") != 0 {
		t.Fatal("an unknown item is a script error, not an item")
	}
}
