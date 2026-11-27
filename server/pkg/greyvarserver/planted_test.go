package greyvarserver

import (
	"testing"

	"github.com/jamesread/greyvar/datlib/rigs"
	pb "github.com/jamesread/greyvar/server/gen/greyvarprotocol"
)

// findCell is the first cell of a grid with that ground where rp could
// plant def (standing just below it, facing up).
func findCell(t *testing.T, s *serverInterface, grid, ground string, ok func(rp *RemotePlayer, row, col uint32) bool) (uint32, uint32) {
	t.Helper()
	g := s.gridById("isleOfStarting_dev_tiled", grid)
	for row := uint32(1); row+1 < g.RowCount; row++ {
		for col := uint32(1); col+1 < g.ColCount; col++ {
			if s.groundAt(g, row, col) != ground {
				continue
			}
			rp := playerOn(s, grid, int32(col)*16, int32(row+1)*16)
			delete(s.entityInstances, rp.Entity.ServerId)
			if ok(rp, row, col) {
				return row, col
			}
		}
	}
	t.Fatalf("no %s cell on %s to try", ground, grid)
	return 0, 0
}

func holdItem(rp *RemotePlayer, item string) {
	if rp.Entity.Appearance == nil {
		rp.Entity.Appearance = &rigs.Appearance{}
	}
	rp.Entity.Appearance.HeldItem = item
}

func plantAt(s *serverInterface, grid string, row, col uint32, seed string) *RemotePlayer {
	rp := playerOn(s, grid, int32(col)*16, int32(row+1)*16)
	rp.faceX, rp.faceY = 0, -1
	rp.addInventoryItem(seed, 1)
	holdItem(rp, seed)
	rp.PendingHudMessage = nil
	processInteractRequest(s, rp, &pb.InteractRequest{Cell: &pb.CellTarget{Row: row, Col: col}})
	return rp
}

// Where saplings take: the cell's top terrain, grass or a hill's grass top.
func TestGroundAtCells(t *testing.T) {
	s := treeServer(t)
	seen := map[string]bool{}
	for _, grid := range []string{"1.0.tmj", "1.1.tmj", "0.0.tmj"} {
		g := s.gridById("isleOfStarting_dev_tiled", grid)
		for row := uint32(0); row < g.RowCount; row++ {
			for col := uint32(0); col < g.ColCount; col++ {
				seen[s.groundAt(g, row, col)] = true
			}
		}
	}
	for _, want := range []string{"grass", "high", "sand", ""} {
		if !seen[want] {
			t.Errorf("no cell with ground %q found: %v", want, seen)
		}
	}
}

// An acorn planted in grass grows (sprout, sapling, young tree) into an
// oak, which an axe fells for wood and more acorns; its stump digs out.
// Every step survives a restart (planted.json).
func TestAcornGrowsIntoAnOak(t *testing.T) {
	s := treeServer(t)
	const world, grid = "isleOfStarting_dev_tiled", "1.3.tmj"
	oak := s.crops.defs["oak"]
	if oak == nil || oak.GrowsInto != "tree_oak" {
		t.Fatalf("the oak crop should load: %+v", oak)
	}
	// Not on sand.
	sr, sc := findCell(t, s, grid, "sand", func(rp *RemotePlayer, row, col uint32) bool { return s.cellPlantable(rp, row, col) })
	rp := plantAt(s, grid, sr, sc, "acorn")
	if _, planted := s.crops.world(world)[cropKey{grid, sr, sc}]; planted || rp.PendingHudMessage == nil {
		t.Fatalf("an acorn on sand should not take, and say so: %v", rp.PendingHudMessage)
	}
	// In grass, away from the oaks.
	row, col := findCell(t, s, grid, "grass", func(rp *RemotePlayer, row, col uint32) bool { return s.cropPlantable(rp, row, col, oak) })
	rp = plantAt(s, grid, row, col, "acorn")
	k := cropKey{grid, row, col}
	cell := s.crops.world(world)[k]
	if cell == nil || cell.Crop != "oak" || rp.inventoryCount("acorn") != 0 {
		t.Fatalf("the acorn should be planted: %+v (%v)", cell, rp.PendingHudMessage)
	}

	// Grown, but someone stands on it: it waits.
	cell.StageAt = nowMs() - 10*60*60*1000
	blocker := playerOn(s, grid, int32(col)*16, int32(row)*16)
	s.tickCrops(nowMs())
	if s.crops.world(world)[k] == nil || entityAt(s, world, grid, "tree_oak", int32(col)*16, int32(row)*16) != nil {
		t.Fatal("with someone standing on it the sapling waits")
	}
	if tile := s.crops.netTile(k, s.crops.world(world)[k]); tile.FrameIndex != int32(s.crops.stageTiles["oak"][2]) {
		t.Fatalf("waiting, it shows as the young tree: frame %d", tile.FrameIndex)
	}
	delete(s.entityInstances, blocker.Entity.ServerId)
	s.tickCrops(nowMs())
	tree := entityAt(s, world, grid, "tree_oak", int32(col)*16, int32(row)*16)
	if tree == nil || s.crops.world(world)[k] != nil {
		t.Fatal("grown, the sapling becomes an oak")
	}

	// Still there after a restart.
	s2 := newTestServer(t)
	if entityAt(s2, world, grid, "tree_oak", tree.X, tree.Y) == nil {
		t.Fatal("the grown oak should still stand after a restart")
	}

	// Fell it: wood, acorns, its stump.
	lumber := playerOn(s2, grid, tree.X, tree.Y+16)
	tree2 := entityAt(s2, world, grid, "tree_oak", tree.X, tree.Y)
	s2.finishBreak(lumber, tree2)
	if lumber.inventoryCount("acorn") != 2 || lumber.inventoryCount("wood") != 5 {
		t.Fatalf("felling the oak gives 5 wood and 2 acorns: %d %d", lumber.inventoryCount("wood"), lumber.inventoryCount("acorn"))
	}
	if entityAt(s2, world, grid, "deposit_wood", tree.X, tree.Y) == nil {
		t.Fatal("the felled oak leaves its stump")
	}
	s3 := newTestServer(t)
	stump := entityAt(s3, world, grid, "deposit_wood", tree.X, tree.Y)
	if stump == nil || entityAt(s3, world, grid, "tree_oak", tree.X, tree.Y) != nil {
		t.Fatal("after a restart: the stump, not the tree")
	}
	digger := playerOn(s3, grid, tree.X, tree.Y+16)
	s3.finishDigUp(digger, stump)
	s4 := newTestServer(t)
	if entityAt(s4, world, grid, "deposit_wood", tree.X, tree.Y) != nil {
		t.Fatal("the dug-out stump stays gone")
	}
}

// Pine cones take on a hill's grass top too.
func TestPineConeOnHillGrass(t *testing.T) {
	s := treeServer(t)
	const world = "isleOfStarting_dev_tiled"
	pine := s.crops.defs["pine"]
	row, col := findCell(t, s, "1.0.tmj", "high", func(rp *RemotePlayer, row, col uint32) bool { return s.cropPlantable(rp, row, col, pine) })
	rp := plantAt(s, "1.0.tmj", row, col, "pine_cone")
	if cell := s.crops.world(world)[cropKey{"1.0.tmj", row, col}]; cell == nil || cell.Crop != "pine" {
		t.Fatalf("a pine cone on the hill's grass should take: %v", rp.PendingHudMessage)
	}
	// Not right by a trunk (a pine's on 1.1): too close to grow.
	tree := entityOn(t, s, "1.1.tmj", "tree")
	tr, tc := uint32(tree.Y/16), uint32(tree.X/16)+1
	near := plantAt(s, "1.1.tmj", tr, tc, "pine_cone")
	if _, ok := s.crops.world(world)[cropKey{"1.1.tmj", tr, tc}]; ok {
		t.Fatal("a pine cone right by a trunk should not take")
	}
	if near.PendingHudMessage == nil {
		t.Fatal("and should say why")
	}
}

// New players get a couple of each tree's seeds to start with.
func TestStarterTreeSeeds(t *testing.T) {
	s := treeServer(t)
	rp := playerOnFor(s, "p-seeds")
	rp.Inventory = nil
	s.giveStarterSeeds(rp)
	if rp.inventoryCount("acorn") != 2 || rp.inventoryCount("pine_cone") != 2 {
		t.Fatalf("starter seeds: %d acorns, %d pine cones", rp.inventoryCount("acorn"), rp.inventoryCount("pine_cone"))
	}
}
