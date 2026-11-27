package greyvarserver

import (
	"testing"

	lua "github.com/yuin/gopher-lua"
)

const worldModeScript = `
	fired = 0
	repeats = 0
	greyvar.after(1, function() fired = fired + 1 end)
	local every = greyvar.every(0.5, function() repeats = repeats + 1 end)
	function stop_repeats() greyvar.cancel(every) end

	function use_entities(id)
		local boards = greyvar.entities{type = "noticeBoard"}
		board_count = #boards
		local bench = greyvar.entities{type = "workbench", grid = "2.2.carpentry.tmj"}[1]
		bench_where = bench.grid .. " " .. bench.x .. "," .. bench.y
		local coin = greyvar.spawn{type = "riftCoin", world = "isleOfStarting_dev_tiled", grid = "1.0.tmj", x = 9, y = 9, props = {note = "lucky"}}
		coin_note = coin.props.note
		coin_found = #greyvar.entities{type = "riftCoin", grid = "1.0.tmj"}
		coin:remove()
		coin_gone = #greyvar.entities{type = "riftCoin", grid = "1.0.tmj"}
	end

	function save(id)
		greyvar.set("visits", (greyvar.get("visits") or 0) + 1)
		greyvar.set("nested", {a = 1, list = {"x", "y"}})
		greyvar.player(id):set("quest", {step = 2, done = false})
		save_bad = pcall(greyvar.set, "f", function() end)
	end

	function load(id)
		visits = greyvar.get("visits")
		nested_y = greyvar.get("nested").list[2]
		local q = greyvar.player(id):get("quest")
		quest_step = q.step
	end
`

func TestLuaEntitiesTimersAndState(t *testing.T) {
	s := modeServer(t, map[string]string{"main.lua": worldModeScript})
	state := t.TempDir()
	t.Setenv("GREYVAR_STATE_DIR", state)
	call := func(s *serverInterface, fn string, args ...lua.LValue) {
		s.callLua(fn, s.mode.L.GetGlobal(fn).(*lua.LFunction), args...)
	}
	g := func(s *serverInterface, n string) lua.LValue { return luaGlobal(s, n) }

	// Timers on the frame clock.
	start := s.frameTime
	s.tickLuaTimers(start + 600_000_000)
	s.tickLuaTimers(start + 1_200_000_000)
	if g(s, "fired") != lua.LNumber(1) || g(s, "repeats") != lua.LNumber(2) {
		t.Fatalf("timers: fired %v repeats %v", g(s, "fired"), g(s, "repeats"))
	}
	call(s, "stop_repeats")
	s.tickLuaTimers(start + 3_000_000_000)
	if g(s, "fired") != lua.LNumber(1) || g(s, "repeats") != lua.LNumber(2) {
		t.Fatal("after: once; cancelled: no more")
	}

	call(s, "use_entities")
	if g(s, "board_count") != lua.LNumber(1) || g(s, "bench_where") != lua.LString("2.2.carpentry.tmj 6,5") {
		t.Fatalf("entities: %v %v", g(s, "board_count"), g(s, "bench_where"))
	}
	if g(s, "coin_note") != lua.LString("lucky") || g(s, "coin_found") != lua.LNumber(1) || g(s, "coin_gone") != lua.LNumber(0) {
		t.Fatalf("spawn/remove: %v %v %v", g(s, "coin_note"), g(s, "coin_found"), g(s, "coin_gone"))
	}

	rp := playerOn(s, "1.0.tmj", 10*16, 9*16)
	rp.Username = "p-state1"
	call(s, "save", lua.LString("p-state1"))
	if g(s, "save_bad") != lua.LFalse {
		t.Fatal("a function can't be saved")
	}

	// A restart reads the saved state back.
	s2 := newTestServer(t)
	rp2 := playerOn(s2, "1.0.tmj", 10*16, 9*16)
	rp2.Username = "p-state1"
	call(s2, "load", lua.LString("p-state1"))
	if g(s2, "visits") != lua.LNumber(1) || g(s2, "nested_y") != lua.LString("y") || g(s2, "quest_step") != lua.LNumber(2) {
		t.Fatalf("state after restart: visits %v nested %v quest %v", g(s2, "visits"), g(s2, "nested_y"), g(s2, "quest_step"))
	}
}
