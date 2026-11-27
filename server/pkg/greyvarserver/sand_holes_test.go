package greyvarserver

import (
	"strings"
	"testing"

	pb "github.com/jamesread/greyvar/server/gen/greyvarprotocol"
)

// sandSpot finds a regular sand cell on a grid with a free cell south of it
// to stand on, and puts a player there facing it (north).
func sandSpot(t *testing.T, s *serverInterface, grid string) (rp *RemotePlayer, row, col uint32) {
	t.Helper()
	rp = playerOn(s, grid, 0, 0)
	g := s.gridForPlayer(rp)
	for r := uint32(1); r+1 < g.RowCount; r++ {
		for c := uint32(0); c < g.ColCount; c++ {
			if !s.regularSand(rp, r, c) || !s.sandCellFree(rp, r, c) {
				continue
			}
			rp.Entity.X, rp.Entity.Y = int32(c)*16, int32(r+1)*16
			if !s.isTraversableAt(rp, rp.Entity.X, rp.Entity.Y) || !s.sandCellFree(rp, r+1, c) {
				continue
			}
			rp.faceX, rp.faceY = 0, -1
			if fr, fc := facedCellOf(rp); fr == r && fc == c && s.useHint(rp).EntityId == 0 {
				return rp, r, c
			}
		}
	}
	t.Fatalf("no sand to dig on %s", grid)
	return nil, 0, 0
}

func useCell(s *serverInterface, rp *RemotePlayer, row, col uint32) string {
	rp.currentFrame = &pb.ServerUpdate{}
	rp.PendingHudMessage = nil
	processInteractRequest(s, rp, &pb.InteractRequest{Facing: "Up", Cell: &pb.CellTarget{Row: row, Col: col}})
	if rp.PendingHudMessage != nil {
		return *rp.PendingHudMessage
	}
	return ""
}

// Sand is dug from the beach with a shovel: a hole that fills in over five
// minutes, then the sand can be dug again.
func TestDigSandLeavesAHoleThatFillsIn(t *testing.T) {
	s := tailorServer(t)
	t.Setenv("GREYVAR_STATE_DIR", t.TempDir())
	if !s.sandHoles.enabled() {
		t.Fatal("sand holes should load (tileset and the sand terrain)")
	}
	if _, ok := s.entityDefinitions["deposit_sand"]; ok {
		t.Fatal("sand comes from digging, not deposits")
	}
	rp, row, col := sandSpot(t, s, "1.0.tmj")
	if h := s.useHint(rp); h.Label != "" {
		t.Fatalf("no shovel, nothing to do on sand: %+v", h)
	}
	useCell(s, rp, row, col)
	if rp.inventoryCount("sand") != 0 {
		t.Fatal("no sand by hand")
	}
	rp.addInventoryItem("shovel", 1)
	if h := s.useHint(rp); h.Label != "Dig" {
		t.Fatalf("with a shovel, facing sand: %+v", h)
	}
	useCell(s, rp, row, col)
	var swung string
	for _, ch := range rp.currentFrame.EntityStateChanges {
		if ch.EntityId == rp.Entity.ServerId {
			swung = ch.NewState
		}
	}
	if swung != "digUp" {
		t.Fatalf("the spade swings at the sand: %q", swung)
	}
	if rp.inventoryCount("sand") != 0 {
		t.Fatal("the sand comes on the swing's last frame")
	}
	start := nowMs()
	wait := s.swingLastFrameMs(rp, &Entity{X: int32(col) * 16, Y: int32(row) * 16}, "shovel")
	s.tickSandHoles(start + wait + 50)
	k := cropKey{"1.0.tmj", row, col}
	hole := s.sandHoles.world(rp.CurrentWorldId)[k]
	if rp.inventoryCount("sand") != 1 || hole == nil {
		t.Fatalf("one sand and a hole: sand %d, hole %v", rp.inventoryCount("sand"), hole)
	}
	if !hasTileChange(rp, k, 0) {
		t.Fatal("players on the grid see the fresh hole")
	}
	// The hole is on the grid's sand_holes layer for anyone arriving.
	if l := sandLayerOf(s, rp); l == nil || len(l.Tiles) != 1 || l.Tiles[0].FrameIndex != 0 {
		t.Fatalf("grid update layer: %+v", l)
	}
	if h := s.useHint(rp); h.Label == "Dig" {
		t.Fatal("a hole can't be dug again")
	}
	if msg := useCell(s, rp, row, col); !strings.Contains(msg, "filling in") || rp.inventoryCount("sand") != 1 {
		t.Fatalf("digging a hole again: %q, sand %d", msg, rp.inventoryCount("sand"))
	}

	// It fills in, stage by stage, and is sand again after five minutes.
	hole.DugAt = start - sandHoleRestoreMs/2
	rp.currentFrame = &pb.ServerUpdate{}
	rp.PendingTileChanges = nil
	s.tickSandHoles(start)
	if !hasTileChange(rp, k, s.sandHoles.stages/2) {
		t.Fatalf("half way, stage %d: %+v", s.sandHoles.stages/2, rp.PendingTileChanges)
	}
	hole.DugAt = start - sandHoleRestoreMs
	rp.PendingTileChanges = nil
	s.tickSandHoles(start)
	if _, ok := s.sandHoles.world(rp.CurrentWorldId)[k]; ok || !hasTileChange(rp, k, -1) {
		t.Fatal("after five minutes the hole is gone")
	}
	if h := s.useHint(rp); h.Label != "Dig" {
		t.Fatalf("restored sand can be dug again: %+v", h)
	}

	// Holes are saved, so they keep filling in over a restart.
	useCell(s, rp, row, col)
	s.tickSandHoles(nowMs() + wait + 50)
	s.tickSandHoles(nowMs() + 2000)
	s2 := newTestServer(t)
	if _, ok := s2.sandHoles.world(rp.CurrentWorldId)[k]; !ok {
		t.Fatal("the hole should survive a restart")
	}
}

// Only regular sand is dug: not grass.
func TestDigOnlyOnSand(t *testing.T) {
	s := tailorServer(t)
	wood := entityOn(t, s, "1.0.tmj", "deposit_wood")
	rp := playerOn(s, "1.0.tmj", wood.X+32, wood.Y)
	rp.addInventoryItem("shovel", 1)
	row, col := uint32(wood.Y/16), uint32(wood.X/16+1)
	if s.regularSand(rp, row, col) {
		t.Skip("the stump stands by sand")
	}
	if useCell(s, rp, row, col); rp.inventoryCount("sand") != 0 || len(s.digging) != 0 {
		t.Fatal("grass isn't dug")
	}
}

// A sifter kit builds on sand ground.
func TestSifterBuildsOnSand(t *testing.T) {
	s := tailorServer(t)
	t.Setenv("GREYVAR_STATE_DIR", t.TempDir())
	rp, row, col := sandSpot(t, s, "1.0.tmj")
	holding(rp, "kit_sifter", 1)
	if h := s.useHint(rp); h.Label != "Build Sifter" {
		t.Fatalf("holding a sifter kit facing sand: %+v", h)
	}
	useCell(s, rp, row, col)
	sifter := entityOn(t, s, "1.0.tmj", "sifter")
	if sifter.X != int32(col)*16 || sifter.Y != int32(row)*16 || rp.inventoryCount("kit_sifter") != 0 {
		t.Fatalf("sifter at %d,%d, want cell %d,%d", sifter.X, sifter.Y, row, col)
	}
	if m := s.machineFor(sifter); m == nil || m.Item != "sand" {
		t.Fatalf("the sifter makes sand: %+v", m)
	}
}

func hasTileChange(rp *RemotePlayer, k cropKey, stage int) bool {
	for _, c := range rp.PendingTileChanges {
		if c.Layer != sandHolesLayer || c.Row != k.Row || c.Col != k.Col {
			continue
		}
		if stage < 0 && c.Tile == nil || c.Tile != nil && int(c.Tile.FrameIndex) == stage {
			return true
		}
	}
	return false
}

func sandLayerOf(s *serverInterface, rp *RemotePlayer) *pb.GridLayer {
	g := &pb.Grid{}
	s.addSandHolesToGridUpdate(g, rp.CurrentWorldId, rp.CurrentGridId)
	for _, l := range g.Layers {
		if l.Name == sandHolesLayer {
			return l
		}
	}
	return nil
}
