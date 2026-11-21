package greyvarserver

import (
	"strings"
	"testing"

	pb "github.com/jamesread/greyvar/server/gen/greyvarprotocol"
	lua "github.com/yuin/gopher-lua"
)

func TestAreasAndMarkers(t *testing.T) {
	s := modeServer(t, map[string]string{"main.lua": `
		log = {}
		local function add(s) log[#log + 1] = s end
		local beach = greyvar.marker("beach")
		marker_at = beach.grid .. " " .. beach.x .. "," .. beach.y
		greyvar.area{name = "beach", marker = "beach", radius = 1,
			on_enter = function(ev) add("enter " .. ev.area .. " " .. ev.player.id) end,
			on_leave = function(ev) add("leave " .. ev.area) end}
		greyvar.area{name = "forge yard", world = "isleOfStarting_dev_tiled", grid = "1.2.tmj", x = 9, y = 11, w = 5, h = 2,
			on_enter = function(ev) add("enter " .. ev.area) end}
		greyvar.on("area_enter", function(ev) add("event " .. ev.area) end)
	`})
	if luaGlobal(s, "marker_at") != lua.LString("1.0.tmj 10,9") {
		t.Fatalf("marker: %v", luaGlobal(s, "marker_at"))
	}
	rp := playerOn(s, "1.0.tmj", 12*16, 11*16)
	rp.Username = "p-area1"
	s.checkAreas()
	// From outside the area, onto the marker (walk-through).
	s.checkAreas()
	rp.Entity.X, rp.Entity.Y = 11*16, 9*16
	for i := 0; i < 4; i++ {
		s.frameTime += 70_000_000
		processMoveRequest(s, rp, &pb.MoveRequest{X: -1})
		s.checkAreas()
	}
	if (rp.Entity.X+8)/16 > 10 {
		t.Fatalf("the marker should not block: at x=%d", rp.Entity.X)
	}
	for _, e := range s.markers("beach") {
		if e.State != "idle" {
			t.Fatalf("a marker is not a plate: state %q", e.State)
		}
	}
	// Away again, then into the rect area on another map.
	rp.Entity.X, rp.Entity.Y = 14*16, 12*16
	s.checkAreas()
	rp.CurrentGridId, rp.Entity.GridId = "1.2.tmj", "1.2.tmj"
	rp.Entity.X, rp.Entity.Y = 10*16, 11*16
	s.checkAreas()
	s.checkAreas()

	got := luaLog(s)
	for _, want := range []string{"enter beach p-area1", "event beach", "leave beach", "enter forge yard", "event forge yard"} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %q:\n%s", want, got)
		}
	}
	if strings.Count(got, "enter beach") != 1 || strings.Count(got, "enter forge yard") != 1 {
		t.Errorf("each entry fires once:\n%s", got)
	}
}
