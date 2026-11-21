package greyvarserver

import (
	"strings"
	"testing"

	lua "github.com/yuin/gopher-lua"
)

func TestLuaGenerate(t *testing.T) {
	t.Setenv("GREYVAR_STATE_DIR", t.TempDir())
	s := modeServer(t, map[string]string{"main.lua": `
		cleared = ""
		greyvar.on("rift_cleared", function(ev) cleared = cleared .. ev.player.id .. "@" .. ev.level end)
		function make()
			r = greyvar.generate{level = 4, seed = 7, mechanics = {"lever"}, rooms = 2}
			info = r.world .. " rooms=" .. r.rooms .. " level=" .. r.level
		end
		function go_in(a, b)
			ok_a, err_a = r:enter(greyvar.player(a))
			ok_b = r:enter(greyvar.player(b))
		end
		bad_level = pcall(greyvar.generate, {level = 0})
		bad_rooms = pcall(greyvar.generate, {level = 1, rooms = 4})
		bad_mech, bad_msg = pcall(greyvar.generate, {level = 1, mechanics = {"lava"}})
	`})
	call := func(fn string, args ...lua.LValue) {
		s.callLua(fn, s.mode.L.GetGlobal(fn).(*lua.LFunction), args...)
	}
	g := func(n string) lua.LValue { return luaGlobal(s, n) }
	if g("bad_level") != lua.LFalse || g("bad_rooms") != lua.LFalse || g("bad_mech") != lua.LFalse {
		t.Fatalf("parameters are validated: %v %v %v", g("bad_level"), g("bad_rooms"), g("bad_mech"))
	}
	if !strings.Contains(g("bad_msg").String(), "lava") {
		t.Errorf("the error names the mechanic: %v", g("bad_msg"))
	}
	call("make")
	if !strings.HasSuffix(g("info").String(), "rooms=2 level=4") {
		t.Fatalf("generate: %v", g("info"))
	}
	a := playerOnFor(s, "p-gen1")
	b := playerOnFor(s, "p-gen2")
	call("go_in", lua.LString("p-gen1"), lua.LString("p-gen2"))
	world := strings.Fields(g("info").String())[0]
	if g("ok_a") != lua.LTrue || a.CurrentWorldId != world || b.CurrentWorldId != world {
		t.Fatalf("both players should share the mode rift %s: %v %v %s %s", world, g("ok_a"), g("err_a"), a.CurrentWorldId, b.CurrentWorldId)
	}
	inst := s.riftFor(world)
	if inst == nil || len(inst.spec.Locks) != 1 || inst.spec.Locks[0].Mechanics[0] != "lever" {
		t.Fatalf("a two-room lever rift: %+v", inst)
	}
	s.completeRift(a)
	if !strings.Contains(g("cleared").String(), "p-gen1@4") {
		t.Fatalf("rift_cleared reaches the mode: %v", g("cleared"))
	}
}
