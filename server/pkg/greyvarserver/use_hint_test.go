package greyvarserver

import (
	"testing"

	"github.com/jamesread/greyvar/datlib/rigs"
	pb "github.com/jamesread/greyvar/server/gen/greyvarprotocol"
)

// entityOn is the first def on grid, in map order (the lowest server id),
// so tests are stable when a map has several.
func entityOn(t *testing.T, s *serverInterface, grid, def string) *Entity {
	t.Helper()
	var first *Entity
	for _, e := range s.entitiesOnGrid("isleOfStarting_dev_tiled", grid) {
		if e.Definition == def && (first == nil || e.ServerId < first.ServerId) {
			first = e
		}
	}
	if first == nil {
		t.Fatalf("no %s on %s", def, grid)
	}
	return first
}

func TestUseHint(t *testing.T) {
	s := tailorServer(t)

	ivan := entityOn(t, s, "0.0.professorHouse.tmj", "ivan")
	rp := playerOn(s, "0.0.professorHouse.tmj", ivan.X+16, ivan.Y)
	if h := s.useHint(rp); h.Label != "Talk" || h.EntityId != ivan.ServerId {
		t.Fatalf("beside Ivan: %+v", h)
	}

	board := entityOn(t, s, "1.1.tmj", "noticeBoard")
	rp = playerOn(s, "1.1.tmj", board.X, board.Y+16)
	if h := s.useHint(rp); h.Label != "Read" || h.EntityId != board.ServerId {
		t.Fatalf("at the notice board: %+v", h)
	}

	// A park bench: Sit, and once seated, Stand.
	var places [][2]int32
	for _, p := range s.gridById("isleOfStarting_dev_tiled", "1.1.tmj").Props {
		if p.Name == "park_bench" {
			places = seatPlaces(p)
		}
	}
	probe := playerOn(s, "1.1.tmj", 0, 0)
	var sx, sy int32
	found := false
	for dy := int32(0); dy <= 20 && !found; dy += 2 {
		if x, y := places[0][0]-8, places[0][1]-16+dy; s.isTraversableAt(probe, x, y) {
			sx, sy, found = x, y, true
		}
	}
	rp = playerOn(s, "1.1.tmj", sx, sy)
	if h := s.useHint(rp); h.Label != "Sit" && h.EntityId == 0 {
		t.Fatalf("by the bench: %+v", h)
	}
	if !s.trySit(rp) {
		t.Fatal("should sit")
	}
	if h := s.useHint(rp); h.Label != "Stand" {
		t.Fatalf("seated: %+v", h)
	}

	// Open ground far from anything: nothing to do, and the hint is only
	// sent when it changes.
	rp = playerOn(s, "1.0.tmj", 7*16, 12*16)
	if h := s.useHint(rp); h.Label != "" {
		t.Fatalf("on open sand: %+v", h)
	}
	rp.currentFrame = &pb.ServerUpdate{}
	frameUseHint(s, rp)
	rp.currentFrame = &pb.ServerUpdate{}
	frameUseHint(s, rp)
	if rp.currentFrame.UseHint != nil {
		t.Fatal("an unchanged hint should not be sent again")
	}

	// Holding seeds, facing open grass (east of the rift totem): Plant.
	rp = playerOn(s, "1.1.tmj", 10*16, 11*16)
	rp.Entity.Appearance = &rigs.Appearance{HeldItem: "hay_seeds"}
	rp.faceX, rp.faceY = 0, 1
	if h := s.useHint(rp); h.Label != "Plant" {
		t.Fatalf("holding seeds on grass: %+v", h)
	}
}
