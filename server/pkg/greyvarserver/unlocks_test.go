package greyvarserver

import (
	"strings"
	"testing"

	pb "github.com/jamesread/greyvar/server/gen/greyvarprotocol"
)

// The broken bridge on the 1.0 beach (dat/unlocks.yml "south" repairs
// 1.0.tmj) is the way to the south island (2.0): its broken span blocks
// and says why, using it opens the project, and when the project is done it
// is whole again (and stays so after a restart) and carries you over. No
// map is closed: the sea keeps the island apart (TestSouthIslandOnlyByBridge).
const bridgeRow, bridgeCol = 13, 12

func TestRepairTheBridgeToOpenTheSouth(t *testing.T) {
	s := tailorServer(t)
	const world = "isleOfStarting_dev_tiled"
	state := t.TempDir()
	t.Setenv("GREYVAR_STATE_DIR", state)
	if repairedBridge(s, world) {
		t.Fatal("the broken span should block")
	}

	if s.gridLocked(world, "2.0.tmj") != "" || s.gridLocked(world, "2.1.tmj") != "" {
		t.Fatal("no map is closed: the broken bridge is the gate")
	}
	// Walking onto the bridge stops at the broken span, and says why.
	walker := playerOn(s, "1.0.tmj", bridgeCol*16, (bridgeRow-2)*16)
	for i := 0; i < 20; i++ {
		processMoveRequest(s, walker, &pb.MoveRequest{Y: 1})
	}
	if walker.Entity.Y >= bridgeRow*16 || walker.PendingHudMessage == nil || !strings.Contains(*walker.PendingHudMessage, "washed out") {
		t.Fatalf("the broken span should stop you and say so: at y %d, msg %v", walker.Entity.Y, walker.PendingHudMessage)
	}

	// On the bridge's north end, facing the broken span.
	rp := playerOn(s, "1.0.tmj", bridgeCol*16, (bridgeRow-1)*16)
	rp.faceX, rp.faceY = 0, 1
	if h := s.useHint(rp); h.Label != "Repair" {
		t.Fatalf("facing the broken span: %+v", h)
	}
	rp.addInventoryItem("planks", 12)
	rp.addInventoryItem("rope", 4)
	s.depot(world).Items["stone"] = 10
	processInteractRequest(s, rp, &pb.InteractRequest{Cell: &pb.CellTarget{Row: bridgeRow, Col: bridgeCol}})
	if d := rp.currentFrame.Dialog; d == nil || !strings.Contains(d.Text, "{item:planks:12:ok} 0/12") {
		t.Fatalf("project text: %+v", d)
	}
	give := func() string {
		rp.currentFrame = &pb.ServerUpdate{}
		processDialogChoiceRequest(s, rp, &pb.DialogChoiceRequest{Node: "project", Option: 0})
		return rp.currentFrame.Dialog.GetText()
	}
	text := give()
	if rp.inventoryCount("planks") != 0 || s.depot(world).Items["stone"] != 0 || !strings.Contains(text, "Gave") {
		t.Fatalf("giving takes carried items and depot stock: %q", text)
	}
	// Everything is in, but nobody has cleared rift level 2 yet.
	if s.unlockProgressFor("south").Done || repairedBridge(s, world) {
		t.Fatal("the rift level is still needed")
	}
	s.riftState().progress["someone"] = 2
	rp.currentFrame = &pb.ServerUpdate{}
	s.checkUnlock("south")
	if !s.unlockProgressFor("south").Done {
		t.Fatal("now the south opens")
	}
	if !repairedBridge(s, world) {
		t.Fatal("the bridge should be whole")
	}
	sent := false
	for _, c := range rp.PendingTileChanges {
		sent = sent || (c.Row == bridgeRow && c.Col == bridgeCol && c.Tile != nil)
	}
	if !sent {
		t.Fatal("players on the map are sent the whole tile")
	}
	if h := s.useHint(rp); h.Label == "Repair" {
		t.Fatal("nothing left to repair")
	}
	// Across the bridge and on south onto the island (2.0).
	crosser := playerOn(s, "1.0.tmj", bridgeCol*16, (bridgeRow-1)*16) // on the north end
	for i := 0; i < 80 && crosser.CurrentGridId == "1.0.tmj"; i++ {
		crosser.currentFrame = &pb.ServerUpdate{}
		processMoveRequest(s, crosser, &pb.MoveRequest{Y: 1})
	}
	if crosser.CurrentGridId != "2.0.tmj" {
		t.Fatalf("the bridge should carry you over to the island, stopped on %s at %d,%d", crosser.CurrentGridId, crosser.Entity.X, crosser.Entity.Y)
	}

	// After a restart it stays open and whole.
	s2 := newTestServer(t)
	if !repairedBridge(s2, world) {
		t.Fatal("the repair should survive a restart")
	}
}

// A map closed by a project refuses you at the edge and says why, in both
// camera modes (continuous-pan makes it a wall at the seam).
func TestClosedMapSaysWhy(t *testing.T) {
	for _, mode := range []string{cameraMapPan, cameraContinuousPan} {
		s := tailorServer(t)
		s.cameraMode = mode
		t.Setenv("GREYVAR_STATE_DIR", t.TempDir())
		s.unlockDefs()["test"] = &unlockDef{World: "isleOfStarting_dev_tiled", Grids: []string{"2.0.tmj"}, Blocked: "Closed for the test."}
		walker := playerOn(s, "1.0.tmj", 13*16, 15*16)
		for i := 0; i < 10; i++ {
			processMoveRequest(s, walker, &pb.MoveRequest{Y: 1})
		}
		if walker.CurrentGridId != "1.0.tmj" || walker.PendingHudMessage == nil || *walker.PendingHudMessage != "Closed for the test." {
			t.Fatalf("%s: the closed map should refuse you and say so: on %s at y %d, msg %v", mode, walker.CurrentGridId, walker.Entity.Y, walker.PendingHudMessage)
		}
	}
}

// The south island (2.0) is reached only over the bridge: with it broken,
// walking west off the sandy cove (2.1) or 1.1's shore (beside the spit
// the island sends up into 1.0) never lands on it, in either camera mode.
// (1.0's beach and the spit share a map: the sea between them is plain
// collision, and only the bridge spans it.)
func TestSouthIslandOnlyByBridge(t *testing.T) {
	for _, mode := range []string{cameraMapPan, cameraContinuousPan} {
		s := tailorServer(t)
		s.cameraMode = mode
		t.Setenv("GREYVAR_STATE_DIR", t.TempDir())
		const world = "isleOfStarting_dev_tiled"
		for _, w := range []struct {
			grid   string
			dx, dy int32
		}{{"2.1.tmj", -1, 0}, {"1.1.tmj", -1, 0}} {
			for along := int32(0); along <= 240; along += 4 {
				x, y := along, along
				if w.dx < 0 {
					x = 0
				}
				if !s.isTraversableOnGrid(world, w.grid, x, y) {
					continue
				}
				rp := playerOn(s, w.grid, x, y)
				for i := 0; i < 12 && rp.CurrentGridId == w.grid; i++ {
					processMoveRequest(s, rp, &pb.MoveRequest{X: w.dx, Y: w.dy})
				}
				if rp.CurrentGridId == "2.0.tmj" || (rp.CurrentGridId == "1.0.tmj" && rp.Entity.Y >= 14*16) {
					t.Errorf("%s: walking (%d,%d) off %s at (%d,%d) reached the south island", mode, w.dx, w.dy, w.grid, x, y)
				}
			}
		}
	}
}

// repairedBridge: no broken tile left at the bridge's span, and it lets you on.
func repairedBridge(s *serverInterface, world string) bool {
	grid := s.gridById(world, "1.0.tmj")
	for _, l := range grid.Layers {
		if t := l.TileAt(bridgeRow, bridgeCol); t != nil && t.Repaired != nil {
			return false
		}
	}
	for _, r := range grid.CollisionTileAt(bridgeRow, bridgeCol).Collision {
		if r.X <= 8 && r.X+r.W > 8 && r.Y <= 8 && r.Y+r.H > 8 {
			return false // the middle of the deck blocks
		}
	}
	return true
}

// Every material a hub project needs must be obtainable before it opens:
// from a tier 1 deposit, a crop, or a recipe whose inputs are (no deadlock
// where the south's own materials are needed to reach the south).
func TestHubProjectsUseHubMaterials(t *testing.T) {
	s := tailorServer(t)
	hub := map[string]bool{"hay": true, "hay_seeds": true}
	for _, e := range s.entityDefinitions {
		if e.Deposit != nil && e.Deposit.Tier <= 1 {
			hub[e.Deposit.Item] = true
		}
	}
	for grown := true; grown; {
		grown = false
		for _, r := range s.recipeDefinitions {
			ok := true
			for _, in := range r.Inputs {
				ok = ok && hub[in.Item]
			}
			for _, o := range r.Outputs {
				if ok && !hub[o.Item] {
					hub[o.Item] = true
					grown = true
				}
			}
		}
	}
	for name, u := range s.unlockDefs() {
		for item := range u.Needs {
			if !hub[item] {
				t.Errorf("unlock %s needs %s, which can't be made before it opens", name, item)
			}
		}
	}
}
