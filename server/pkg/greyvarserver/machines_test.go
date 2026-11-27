package greyvarserver

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/jamesread/greyvar/datlib/rigs"
	pb "github.com/jamesread/greyvar/server/gen/greyvarprotocol"
)

func holding(rp *RemotePlayer, item string, n int32) {
	rp.addInventoryItem(item, n)
	if rp.Entity.Appearance == nil {
		rp.Entity.Appearance = &rigs.Appearance{}
	}
	rp.Entity.Appearance.HeldItem = item
}

func useOn(s *serverInterface, rp *RemotePlayer, ent *Entity) string {
	rp.currentFrame = &pb.ServerUpdate{}
	rp.PendingHudMessage = nil
	processInteractRequest(s, rp, &pb.InteractRequest{EntityId: ent.ServerId, Facing: "Up"})
	if rp.PendingHudMessage != nil {
		return *rp.PendingHudMessage
	}
	return ""
}

func TestBuildAndRunAMachine(t *testing.T) {
	s := tailorServer(t)
	state := t.TempDir()
	t.Setenv("GREYVAR_STATE_DIR", state)
	wood := entityOn(t, s, "1.0.tmj", "deposit_wood")
	rp := playerOn(s, "1.0.tmj", wood.X, wood.Y+16)
	holding(rp, "kit_woodcutter", 1)
	if h := s.useHint(rp); h.Label != "Build Woodcutter" {
		t.Fatalf("holding a woodcutter kit by the woodpile: %+v", h)
	}
	useOn(s, rp, wood)
	cutter := entityOn(t, s, "1.0.tmj", "woodcutter")
	if cutter.X != wood.X || cutter.Y != wood.Y || rp.inventoryCount("kit_woodcutter") != 0 {
		t.Fatal("the woodcutter should stand where the woodpile was, and use the kit")
	}
	for _, e := range s.entitiesOnGrid("isleOfStarting_dev_tiled", "1.0.tmj") {
		if e.Definition == "deposit_wood" {
			t.Fatal("the deposit should be replaced")
		}
	}
	m := s.machineFor(cutter)
	rp.Entity.Appearance.HeldItem = ""

	// Three cycles' worth of time: three wood (cycle 20s).
	m.LastAt -= 65_000
	if h := s.useHint(rp); h.Label != "To depot (3)" {
		t.Fatalf("after 65s: %+v", h)
	}
	useOn(s, rp, cutter)
	if s.depot("isleOfStarting_dev_tiled").Items["wood"] != 3 || m.Stored != 0 {
		t.Fatalf("checking the machine should send 3 wood to the depot: %v", s.depot("isleOfStarting_dev_tiled").Items)
	}
	if msg := useOn(s, rp, cutter); !strings.Contains(msg, "0/20") {
		t.Fatalf("an empty machine reports its state: %q", msg)
	}
	// Away for hours: it stops at its storage.
	m.LastAt -= 5 * 3600_000
	s.produce(m, nowMs())
	if m.Stored != 20 {
		t.Fatalf("storage caps production: %d", m.Stored)
	}

	// After a restart it is still there, and made more while it was down.
	m.Stored = 0
	m.LastAt = nowMs() - 100_000
	s.saveMachines()
	s3 := newTestServer(t)
	c2 := entityOn(t, s3, "1.0.tmj", "woodcutter")
	m2 := s3.machineFor(c2)
	if m2 == nil {
		t.Fatalf("machines should come back after a restart (state %s)", filepath.Join(state, "machines.json"))
	}
	s3.produce(m2, nowMs())
	if m2.Stored == 0 {
		t.Fatal("it kept producing while the server was down")
	}
}

func TestDrillRunsOnWaterAndUpgrades(t *testing.T) {
	s := tailorServer(t)
	iron := entityOn(t, s, "2.0.tmj", "deposit_iron")
	rp := playerOn(s, "2.0.tmj", iron.X, iron.Y+16)
	holding(rp, "kit_drill", 1)
	useOn(s, rp, iron)
	drill := entityOn(t, s, "2.0.tmj", "drill")
	m := s.machineFor(drill)
	rp.Entity.Appearance.HeldItem = ""
	m.LastAt -= 200_000
	if msg := useOn(s, rp, drill); !strings.Contains(msg, "needs Water") {
		t.Fatalf("a dry drill says what it needs: %q", msg)
	}
	holding(rp, "water", 3)
	if h := s.useHint(rp); h.Label != "Load Water" {
		t.Fatalf("holding water by the drill: %+v", h)
	}
	useOn(s, rp, drill)
	if m.Input != 3 || rp.inventoryCount("water") != 0 {
		t.Fatalf("loading water: input %d", m.Input)
	}
	rp.Entity.Appearance.HeldItem = ""
	m.LastAt = nowMs() - 5*40_000 // five cycles' time, three waters
	s.produce(m, nowMs())
	if m.Stored != 3 || m.Input != 0 {
		t.Fatalf("one water per cycle: stored %d input %d", m.Stored, m.Input)
	}

	// Upgrades: efficiency halves the water; slots run out.
	holding(rp, "upgrade_efficiency", 1)
	if h := s.useHint(rp); h.Label != "Upgrade" {
		t.Fatalf("holding an upgrade: %+v", h)
	}
	useOn(s, rp, drill)
	holding(rp, "upgrade_speed", 3)
	useOn(s, rp, drill)
	useOn(s, rp, drill)
	if msg := useOn(s, rp, drill); !strings.Contains(msg, "No free upgrade slots") || len(m.Upgrades) != 3 {
		t.Fatalf("three slots: %q %v", msg, m.Upgrades)
	}
	cycle, _, _, inputHalf := s.machineStats(m)
	if inputHalf != 1 || cycle >= 40_000*3/4 {
		t.Fatalf("efficiency + 2x speed: cycle %d inputHalf %d", cycle, inputHalf)
	}

	// Efficiency on a machine without fuel is refused.
	rp2, row, col := sandSpot(t, s, "1.0.tmj")
	holding(rp2, "kit_sifter", 1)
	useCell(s, rp2, row, col)
	sifter := entityOn(t, s, "1.0.tmj", "sifter")
	rp2.Entity.X, rp2.Entity.Y = sifter.X, sifter.Y+16
	holding(rp2, "upgrade_efficiency", 1)
	if msg := useOn(s, rp2, sifter); !strings.Contains(msg, "uses no fuel") {
		t.Fatalf("efficiency on a sifter: %q", msg)
	}
}
