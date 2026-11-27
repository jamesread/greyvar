package greyvarserver

import (
	"path/filepath"
	"testing"

	"github.com/jamesread/greyvar/datlib/rigs"
	pb "github.com/jamesread/greyvar/server/gen/greyvarprotocol"
)

func treeServer(t *testing.T) *serverInterface {
	t.Helper()
	dat, _ := filepath.Abs(filepath.Join("..", "..", "dat"))
	res, _ := filepath.Abs(filepath.Join("..", "..", "..", "res"))
	t.Setenv("GREYVAR_DAT_DIR", dat)
	t.Setenv("GREYVAR_RES_DIR", res)
	t.Setenv("GREYVAR_STATE_DIR", t.TempDir())
	t.Setenv("GREYVAR_WORLD", "isleOfStarting_dev_tiled")
	return newTestServer(t)
}

// The trees on isleOfStarting 1.1 are tree entities (48x32 tile objects,
// standing on their trunk's cell): only the trunk blocks; you can walk
// behind it, under the canopy (which clients draw over you: entities are
// drawn by their cell's bottom).
func TestTreeTrunkBlocksCanopyDoesNot(t *testing.T) {
	saved := playerHitbox
	defer func() { playerHitbox = saved }()
	s := treeServer(t)
	const world, grid = "isleOfStarting_dev_tiled", "1.1.tmj"
	rp := &RemotePlayer{CurrentWorldId: world, CurrentGridId: grid, KnownEntities: map[int64]*Entity{}, currentFrame: &pb.ServerUpdate{}}

	trunks := map[[2]int32]bool{}
	for _, e := range s.entitiesOnGrid(world, grid) {
		if e.Definition == "tree" {
			trunks[[2]int32{e.X / 16, e.Y / 16}] = true
		}
	}
	// Where the old four-tile trees' trunks were (tiles at (3,1) and (1,2)).
	for _, cell := range [][2]int32{{1, 4}, {2, 2}} {
		if !trunks[cell] {
			t.Fatalf("a tree should stand on (%d,%d): %v", cell[0], cell[1], trunks)
		}
	}
	// Walking into the trunk is blocked; the tree at (1,4) has open ground
	// behind its trunk, under the canopy (the other's canopy hangs over
	// the cliff under the north wall).
	mover := &Entity{ServerId: -1, Definition: "player"}
	blocked := func(x, y int32) bool {
		hit, _ := s.solidEntityBlocks(world, grid, mover, x, y)
		return hit || !s.isTraversableAt(rp, x, y)
	}
	if !blocked(1*16, 4*16) {
		t.Error("walking into the trunk should be blocked")
	}
	if blocked(1*16, 3*16-4) {
		t.Error("just behind the trunk, under the canopy, should be open")
	}
}

// An axe cuts a tree down: it is notched twice, then falls for its wood
// and leaves its own kind of stump (drawn like its trunk) to gather wood
// from by hand, for good.
func TestCutATreeDownToAStump(t *testing.T) {
	for _, c := range []struct {
		tree, grid, stump, seed string
		wood                    int32
	}{{"tree", "1.1.tmj", "stump_pine", "pine_cone", 4}, {"tree_oak", "1.3.tmj", "deposit_wood", "acorn", 5}} {
		s := treeServer(t)
		const world = "isleOfStarting_dev_tiled"
		tree := entityOn(t, s, c.grid, c.tree)
		rp := playerOn(s, c.grid, tree.X, tree.Y+16)
		rp.faceX, rp.faceY = 0, -1
		rp.removeInventoryItem("axe", rp.inventoryCount("axe"))
		useOn(s, rp, tree)
		if rp.inventoryCount("wood") != 0 || tree.State != "idle" {
			t.Fatalf("%s: no axe: the tree stands and gives nothing", c.tree)
		}

		rp.addInventoryItem("axe", 1)
		if h := s.useHint(rp); h.Label != "Fell" || h.EntityId != tree.ServerId {
			t.Fatalf("%s: with an axe, the hint: %+v", c.tree, h)
		}
		wait := s.swingLastFrameMs(rp, tree, "axe")
		for _, want := range []string{"crack1", "crack2"} {
			useOn(s, rp, tree)
			s.tickBreaking(nowMs() + wait + 50)
			if tree.State != want || s.entityInstances[tree.ServerId] == nil || rp.inventoryCount("wood") != 0 {
				t.Fatalf("%s: should be standing, %s: %q, wood %d", c.tree, want, tree.State, rp.inventoryCount("wood"))
			}
		}
		useOn(s, rp, tree)
		s.tickBreaking(nowMs() + wait + 50)
		if rp.inventoryCount("wood") != c.wood || s.entityInstances[tree.ServerId] != nil {
			t.Fatalf("%s: the third swing fells it for %d wood: wood %d", c.tree, c.wood, rp.inventoryCount("wood"))
		}
		if rp.inventoryCount(c.seed) < 2 {
			t.Fatalf("%s: felled, it drops 2 %s: %d", c.tree, c.seed, rp.inventoryCount(c.seed))
		}
		stump := entityAt(s, world, c.grid, c.stump, tree.X, tree.Y)
		if stump == nil {
			t.Fatalf("%s: a %s should be left where it stood", c.tree, c.stump)
		}
		// The stump gives wood by hand.
		rp.removeInventoryItem("axe", 1)
		useOn(s, rp, stump)
		if rp.inventoryCount("wood") <= c.wood {
			t.Fatalf("%s: gathering from the stump by hand: wood %d", c.tree, rp.inventoryCount("wood"))
		}

		// After a restart the tree is still down, its stump in its place.
		s2 := newTestServer(t)
		if entityAt(s2, world, c.grid, c.tree, tree.X, tree.Y) != nil {
			t.Fatalf("%s: a felled tree came back after a restart", c.tree)
		}
		if entityAt(s2, world, c.grid, c.stump, tree.X, tree.Y) == nil {
			t.Fatalf("%s: its stump should still be there after a restart", c.tree)
		}
	}
}

// Holding a shovel, a stump is dug out for good, for its roots' wood: the
// one on the 1.0 hill, and one a felled tree left.
func TestDigUpAStump(t *testing.T) {
	s := treeServer(t)
	const world = "isleOfStarting_dev_tiled"
	hold := func(rp *RemotePlayer, item string) {
		if rp.Entity.Appearance == nil {
			rp.Entity.Appearance = &rigs.Appearance{}
		}
		rp.Entity.Appearance.HeldItem = item
	}
	dig := func(grid string, stump *Entity) {
		t.Helper()
		rp := playerOn(s, grid, stump.X, stump.Y+16)
		rp.faceX, rp.faceY = 0, -1
		if h := s.useHint(rp); h.Label == "Dig up" {
			t.Fatal("not holding a shovel: no digging")
		}
		rp.addInventoryItem("shovel", 1)
		hold(rp, "shovel")
		if h := s.useHint(rp); h.Label != "Dig up" || h.EntityId != stump.ServerId {
			t.Fatalf("holding a shovel by the %s: %+v", stump.Definition, h)
		}
		before := rp.inventoryCount("wood")
		useOn(s, rp, stump)
		s.tickBreaking(nowMs() + s.swingLastFrameMs(rp, stump, "shovel") + 50)
		if s.entityInstances[stump.ServerId] != nil || rp.inventoryCount("wood") != before+2 {
			t.Fatalf("the %s should be dug out for 2 wood: still there %v, wood %d -> %d",
				stump.Definition, s.entityInstances[stump.ServerId] != nil, before, rp.inventoryCount("wood"))
		}
	}

	hill := entityOn(t, s, "1.0.tmj", "deposit_wood")
	dig("1.0.tmj", hill)

	tree := entityOn(t, s, "1.1.tmj", "tree")
	lumber := playerOn(s, "1.1.tmj", tree.X, tree.Y+16)
	s.finishBreak(lumber, tree)
	stump := entityAt(s, world, "1.1.tmj", "stump_pine", tree.X, tree.Y)
	if stump == nil {
		t.Fatal("the felled pine should leave its stump")
	}
	dig("1.1.tmj", stump)

	// After a restart both are gone, and the felled tree leaves no stump.
	s2 := newTestServer(t)
	if entityAt(s2, world, "1.0.tmj", "deposit_wood", hill.X, hill.Y) != nil {
		t.Fatal("the dug-out hill stump came back")
	}
	if entityAt(s2, world, "1.1.tmj", "stump_pine", tree.X, tree.Y) != nil || entityAt(s2, world, "1.1.tmj", "tree", tree.X, tree.Y) != nil {
		t.Fatal("the felled and dug-out pine came back (as a tree or a stump)")
	}
}

func entityAt(s *serverInterface, world, grid, def string, x, y int32) *Entity {
	for _, e := range s.entitiesOnGrid(world, grid) {
		if e.Definition == def && e.X == x && e.Y == y {
			return e
		}
	}
	return nil
}
