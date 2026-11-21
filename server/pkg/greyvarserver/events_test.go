package greyvarserver

import (
	"strings"
	"testing"

	pb "github.com/jamesread/greyvar/server/gen/greyvarprotocol"
	lua "github.com/yuin/gopher-lua"
)

// luaLog is the script's event log (a Lua array of strings).
func luaLog(s *serverInterface) string {
	var out []string
	if t, ok := s.mode.L.GetGlobal("log").(*lua.LTable); ok {
		t.ForEach(func(_, v lua.LValue) { out = append(out, v.String()) })
	}
	return strings.Join(out, "\n")
}

func TestCoreEventsReachTheMode(t *testing.T) {
	s := modeServer(t, map[string]string{"main.lua": `
		log = {}
		local function add(s) log[#log + 1] = s end
		for _, name in ipairs({"player_join", "player_enter_grid", "item_gained", "item_lost", "pickup", "entity_state",
				"dialog_choice", "rift_entered", "rift_cleared", "rift_left"}) do
			greyvar.on(name, function(ev)
				add(name .. " " .. (ev.player and ev.player.id or "-") .. " " .. (ev.item or "") .. " " .. tostring(ev.count or "") ..
					" " .. (ev.grid or "") .. " " .. (ev.entity and ev.entity.type or "") .. " " .. (ev.state or "") .. " " ..
					(ev.choice or "") .. " " .. tostring(ev.level or ""))
			end)
		end
		ticks = 0
		greyvar.on("tick", function(ev) ticks = ticks + 1 end)
		-- A script can take over a use: the stone outcrop says hello instead.
		greyvar.on("interact", function(ev)
			if ev.entity.type == "deposit_stone" then add("interact taken " .. ev.player.id) return true end
		end)
	`})
	rp := playerOn(s, "1.0.tmj", 0, 0)
	rp.Username = "p-events1"
	s.attachPlayerEvents(rp)
	s.publish(&Event{Name: "player_join", Player: rp})

	// Gathering wood: item_gained.
	wood := entityOn(t, s, "1.0.tmj", "deposit_wood")
	rp.Entity.X, rp.Entity.Y = wood.X, wood.Y+16
	processInteractRequest(s, rp, &pb.InteractRequest{EntityId: wood.ServerId})
	// The stone outcrop: the script takes the use over, so no stone.
	stone := entityOn(t, s, "1.0.tmj", "deposit_stone")
	rp.Entity.X, rp.Entity.Y = stone.X, stone.Y+16
	processInteractRequest(s, rp, &pb.InteractRequest{EntityId: stone.ServerId})
	if rp.inventoryCount("stone") != 0 {
		t.Fatal("a script that handles interact replaces the core's action")
	}
	// Spending: item_lost.
	rp.removeInventoryItem("wood", 1)

	// A rift: entered, a lever changes state, a pickup, left.
	inst, err := s.enterRift(rp, RiftRequest{Level: 1, Seed: 1})
	if err != nil {
		t.Fatal(err)
	}
	s.tickEvents(1)
	for _, e := range s.entityInstances {
		if e.WorldId == inst.id && e.Definition == "lever" {
			s.setEntityState(e, "flickedRight")
			break
		}
	}
	for _, e := range s.entityInstances {
		if e.WorldId == inst.id && e.Definition == "riftCoin" {
			s.pickupEntity(rp, e)
			break
		}
	}
	_ = s.leaveRift(rp)
	if _, err := s.enterRift(rp, RiftRequest{Level: 1, Seed: 2}); err != nil {
		t.Fatal(err)
	}
	s.completeRift(rp)

	// A dialog choice (Herman: "Just looking.").
	herman := entityOn(t, s, "0.1.hermanHouse.tmj", "herman")
	rp2 := playerOn(s, "0.1.hermanHouse.tmj", herman.X+16, herman.Y)
	rp2.Username = "p-events2"
	processEntityInteract(s, rp2, herman.ServerId)
	processDialogChoiceRequest(s, rp2, &pb.DialogChoiceRequest{EntityId: herman.ServerId, Node: "hello", Option: 3})

	// Ticks: about four a second.
	s.tickEvents(1)
	s.tickEvents(1 + 300_000_000)
	s.tickEvents(1 + 600_000_000)

	got := luaLog(s)
	for _, want := range []string{
		"player_join p-events1",
		"item_gained p-events1 wood 1 1.0.tmj",
		"interact taken p-events1",
		"item_lost p-events1 wood 1",
		"rift_entered p-events1",
		"player_enter_grid p-events1",
		"entity_state - ", // lever
		"pickup p-events1 rift_coin 1",
		"rift_left p-events1",
		"rift_cleared p-events1",
		"dialog_choice p-events2",
		"Just looking.",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %q in event log:\n%s", want, got)
		}
	}
	if !strings.Contains(got, "flickedRight") {
		t.Errorf("the lever's new state should be in its entity_state:\n%s", got)
	}
	if n := luaGlobal(s, "ticks"); n != lua.LNumber(2) {
		t.Errorf("ticks: %v", n)
	}
}
