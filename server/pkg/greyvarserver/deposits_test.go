package greyvarserver

import (
	"testing"

	pb "github.com/jamesread/greyvar/server/gen/greyvarprotocol"
)

func TestGatherFromADeposit(t *testing.T) {
	s := tailorServer(t)
	wood := entityOn(t, s, "1.0.tmj", "deposit_wood")
	rp := playerOn(s, "1.0.tmj", wood.X, wood.Y+16)
	if s.canMoveTo(rp, rp.Entity, wood.X, wood.Y) {
		t.Fatal("a deposit should be solid")
	}
	if h := s.useHint(rp); h.Label != "Gather" || h.EntityId != wood.ServerId {
		t.Fatalf("by the woodpile: %+v", h)
	}
	use := func() {
		rp.currentFrame = &pb.ServerUpdate{}
		processInteractRequest(s, rp, &pb.InteractRequest{EntityId: wood.ServerId, Facing: "Up"})
	}
	use()
	if rp.inventoryCount("wood") != 1 {
		t.Fatalf("gathering should give one wood: %+v", rp.Inventory)
	}
	use()
	if rp.inventoryCount("wood") != 1 {
		t.Fatal("gathering again straight away should give nothing")
	}
	if h := s.useHint(rp); h.Label == "Gather" {
		t.Fatal("no Gather hint while the deposit is resting")
	}
	rp.gatheredAt[wood.ServerId] -= gatherCooldownMs
	use()
	if rp.inventoryCount("wood") != 2 {
		t.Fatal("after the wait, gathering works again")
	}
	for _, d := range []struct{ grid, def, item string }{{"1.0.tmj", "deposit_stone", "stone"}, {"1.0.tmj", "deposit_sand", "sand"}, {"1.0.tmj", "deposit_water", "water"}, {"2.0.tmj", "deposit_iron", "iron_ore"}, {"2.0.tmj", "deposit_coal", "coal"}, {"2.1.tmj", "deposit_clay", "clay"}, {"2.1.tmj", "deposit_copper", "copper_ore"}} {
		e := entityOn(t, s, d.grid, d.def)
		if def := s.entityDefinitions[e.Definition]; def.Deposit == nil || def.Deposit.Item != d.item {
			t.Errorf("%s should give %s", d.def, d.item)
		}
		if s.itemDefinitions[d.item] == nil {
			t.Errorf("no item definition for %s", d.item)
		}
	}
}
