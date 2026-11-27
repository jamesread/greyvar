package greyvarserver

import (
	"testing"
)

func TestGatherFromADeposit(t *testing.T) {
	s := tailorServer(t)
	wood := entityOn(t, s, "1.0.tmj", "deposit_wood")
	rp := playerOn(s, "1.0.tmj", wood.X, wood.Y+16)
	if s.canMoveTo(rp, rp.Entity, wood.X, wood.Y) {
		t.Fatal("a deposit should be solid")
	}
	if h := s.useHint(rp); h.Label != "Gather" || h.EntityId != wood.ServerId {
		t.Fatalf("by the stump: %+v", h)
	}
	useOn(s, rp, wood)
	if rp.inventoryCount("wood") != 1 {
		t.Fatalf("a stump gives one wood by hand (no axe): %+v", rp.Inventory)
	}
	useOn(s, rp, wood)
	if rp.inventoryCount("wood") != 1 {
		t.Fatal("gathering again straight away should give nothing")
	}
	if h := s.useHint(rp); h.Label == "Gather" {
		t.Fatal("no Gather hint while the stump is resting")
	}
	rp.gatheredAt[wood.ServerId] -= gatherCooldownMs
	useOn(s, rp, wood)
	if rp.inventoryCount("wood") != 2 {
		t.Fatal("after the wait, gathering works again")
	}
	for _, d := range []struct{ grid, def, item string }{{"1.0.tmj", "deposit_stone", "stone"}, {"1.0.tmj", "deposit_water", "water"}, {"2.0.tmj", "deposit_iron", "iron_ore"}, {"2.0.tmj", "deposit_coal", "coal"}, {"2.0.tmj", "deposit_clay", "clay"}, {"2.0.tmj", "deposit_copper", "copper_ore"}} {
		e := entityOn(t, s, d.grid, d.def)
		if def := s.entityDefinitions[e.Definition]; def.Deposit == nil || def.Deposit.Item != d.item {
			t.Errorf("%s should give %s", d.def, d.item)
		}
		if s.itemDefinitions[d.item] == nil {
			t.Errorf("no item definition for %s", d.item)
		}
	}
}

// Bigger rocks give more stone (entdef deposit.amount), and every rock
// needs a pickaxe and breaks for good.
func TestPickaxeSmashesRocksForGood(t *testing.T) {
	s := tailorServer(t)
	for def, want := range map[string]int32{"deposit_stone": 3, "deposit_stone_medium": 2, "deposit_stone_small": 1, "deposit_wood": 1} {
		s.loadEntdef(def)
		d := s.entityDefinitions[def]
		if d == nil || d.Deposit == nil {
			t.Fatalf("no deposit entdef %s", def)
		}
		if got := d.Deposit.GatherAmount(); got != want {
			t.Errorf("%s: %d a gather, want %d", def, got, want)
		}
	}
	for _, def := range []string{"deposit_stone", "deposit_stone_medium", "deposit_iron", "deposit_coal", "deposit_copper"} {
		s.loadEntdef(def)
		if d := s.entityDefinitions[def].Deposit; d.Tool != "pickaxe" || !d.Breaks {
			t.Errorf("%s: a rock should need a pickaxe and break (tool %q, breaks %v)", def, d.Tool, d.Breaks)
		}
	}
	if d := s.entityDefinitions["deposit_stone_small"].Deposit; d.Tool != "" || !d.Breaks {
		t.Errorf("loose stones are picked up by hand and gone (tool %q, breaks %v)", d.Tool, d.Breaks)
	}

	stone := entityOn(t, s, "1.0.tmj", "deposit_stone")
	rp := playerOn(s, "1.0.tmj", stone.X, stone.Y+16)
	if h := s.useHint(rp); h.Label != "Smash" {
		t.Fatalf("by the rock: %+v", h)
	}
	useOn(s, rp, stone)
	if rp.inventoryCount("stone") != 0 || s.entityInstances[stone.ServerId] == nil {
		t.Fatal("no pickaxe: the rock should stay and give nothing")
	}
	rp.addInventoryItem("pickaxe", 1)
	useOn(s, rp, stone)
	// It breaks on the last frame of the swing, not straight away.
	wait := s.swingLastFrameMs(rp, stone, "pickaxe")
	if wait <= 0 {
		t.Fatal("the player's rig should have a swing to time the break to")
	}
	if rp.inventoryCount("stone") != 0 || s.entityInstances[stone.ServerId] == nil {
		t.Fatal("mid-swing the rock is still whole")
	}
	if h := s.useHint(rp); h.EntityId == stone.ServerId {
		t.Fatalf("no use hint on a rock mid-swing: %+v", h)
	}
	useOn(s, rp, stone) // pressing again mid-swing does nothing more
	s.tickBreaking(nowMs() + wait - 50)
	if stone.State != "idle" {
		t.Fatal("the swing hit the rock before its last frame")
	}
	// A large rock takes three hits: it cracks, cracks more, then breaks.
	for hit, want := range []string{"crack1", "crack2"} {
		s.tickBreaking(nowMs() + wait + 50)
		if stone.State != want || s.entityInstances[stone.ServerId] == nil || rp.inventoryCount("stone") != 0 {
			t.Fatalf("after hit %d the rock should be whole and %s, is %q (stone %d)", hit+1, want, stone.State, rp.inventoryCount("stone"))
		}
		useOn(s, rp, stone)
	}
	s.tickBreaking(nowMs() + wait + 50)
	if rp.inventoryCount("stone") != 3 {
		t.Fatalf("the large rock should give three stone, once: %+v", rp.Inventory)
	}
	if s.entityInstances[stone.ServerId] != nil {
		t.Fatal("the smashed rock should be gone")
	}
	if rp.inventoryCount("pickaxe") != 1 {
		t.Fatal("the pickaxe is a tool: not used up")
	}

	// Still gone after a restart (state/broken.json).
	s2 := newTestServer(t)
	for _, e := range s2.entitiesOnGrid("isleOfStarting_dev_tiled", "1.0.tmj") {
		if e.X == stone.X && e.Y == stone.Y && e.Definition == "deposit_stone" {
			t.Fatal("a smashed rock came back after a restart")
		}
	}
}

// The island has enough stone for its first project (no forced failure).
func TestIslandHasStoneForTheCauseway(t *testing.T) {
	s := tailorServer(t)
	total := int32(0)
	for _, e := range s.entitiesOnGrid("isleOfStarting_dev_tiled", "1.0.tmj") {
		if d := s.entityDefinitions[e.Definition]; d != nil && d.Deposit != nil && d.Deposit.Item == "stone" {
			total += d.Deposit.GatherAmount()
		}
	}
	need := int32(0)
	for _, p := range s.unlockDefs() {
		need += int32(p.Needs["stone"])
	}
	if total < need+3 {
		t.Errorf("1.0 has %d stone in rocks; projects need %d (plus a pickaxe's 3)", total, need)
	}
}

func TestNewPlayersGetStarterToolsOnce(t *testing.T) {
	s := tailorServer(t)
	rp := &RemotePlayer{Username: "p-starter-tools", persistent: true}
	s.giveStarterTools(rp)
	if rp.inventoryCount("pickaxe") != 1 || rp.inventoryCount("axe") != 1 || rp.inventoryCount("shovel") != 0 {
		t.Fatalf("starter tools: %+v", rp.Inventory)
	}
	rp.removeInventoryItem("pickaxe", 1)
	s.saveProfile(rp)
	back := &RemotePlayer{Username: "p-starter-tools", persistent: true}
	if !s.loadProfile(back) {
		t.Fatal("profile did not load")
	}
	s.giveStarterTools(back)
	if back.inventoryCount("pickaxe") != 0 {
		t.Fatal("starter tools are handed out once per profile")
	}
	for _, id := range []string{"pickaxe", "axe", "shovel"} {
		if it := s.itemDefinitions[id]; it == nil || it.Category != "tool" || it.StackMax != 1 {
			t.Errorf("%s: want a tool item, got %+v", id, it)
		}
	}
}

// Nothing a tool is made from needs that tool: a player with no tools can
// gather, on the starting island, everything the pickaxe and axe recipes
// take (loose stones and stumps by hand).
func TestToolsCanBeMadeWithoutTools(t *testing.T) {
	s := tailorServer(t)
	// What the island gives by hand: endless (a resting deposit) or a total.
	byHand := map[string]int32{}
	endless := map[string]bool{}
	var small *Entity
	for _, grid := range []string{"1.0.tmj", "1.1.tmj", "1.2.tmj"} {
		for _, e := range s.entitiesOnGrid("isleOfStarting_dev_tiled", grid) {
			d := s.entityDefinitions[e.Definition]
			if d == nil || d.Deposit == nil || d.Deposit.Tool != "" {
				continue
			}
			if d.Deposit.Breaks {
				byHand[d.Deposit.Item] += d.Deposit.GatherAmount()
				if e.Definition == "deposit_stone_small" && small == nil {
					small = e
				}
			} else {
				endless[d.Deposit.Item] = true
			}
		}
	}
	for _, id := range []string{"craft_pickaxe", "craft_axe"} {
		r := s.recipeDefinitions[id]
		if r == nil {
			t.Fatalf("no recipe %s", id)
		}
		for _, in := range r.Inputs {
			if !endless[in.Item] && byHand[in.Item] < int32(in.Count) {
				t.Errorf("%s needs %d %s, but only %d can be gathered by hand on the island", id, in.Count, in.Item, byHand[in.Item])
			}
		}
	}
	// And picking up a loose stone really needs nothing.
	if small == nil {
		t.Fatal("the island should have loose stones")
	}
	rp := playerOn(s, small.GridId, small.X, small.Y+16)
	if label := s.entityUseLabel(rp, small); label != "Pick up" {
		t.Fatalf("loose stones: use says %q", label)
	}
	useOn(s, rp, small)
	if rp.inventoryCount("stone") != 1 || s.entityInstances[small.ServerId] != nil {
		t.Fatalf("picking up loose stones by hand: %+v", rp.Inventory)
	}
}

// Carrying an axe, a player chops a stump; a shovel, they dig clay
// (deposit.with). (Sand is dug from the ground: sand_holes_test.go.) The tool is swung (chop<Facing>, dig<Facing>) and the
// resource arrives on the swing's last frame; by hand it is the same amount.
func TestChopAndDigWithOptionalTools(t *testing.T) {
	s := tailorServer(t)
	for _, c := range []struct{ grid, def, tool, item, label, clip string }{
		{"1.0.tmj", "deposit_wood", "axe", "wood", "Chop", "chop"},
		{"2.0.tmj", "deposit_clay", "shovel", "clay", "Dig", "dig"},
	} {
		ent := entityOn(t, s, c.grid, c.def)
		// Stand on a side of it whose use hint is the deposit (not a
		// neighbour such as an NPC).
		rp := playerOn(s, c.grid, ent.X, ent.Y+16)
		for _, d := range [][2]int32{{0, 16}, {0, -16}, {-16, 0}, {16, 0}} {
			rp.Entity.X, rp.Entity.Y = ent.X+d[0], ent.Y+d[1]
			if s.useHint(rp).EntityId == ent.ServerId {
				break
			}
		}
		if h := s.useHint(rp); h.Label != "Gather" {
			t.Fatalf("%s without a %s: %+v", c.def, c.tool, h)
		}
		rp.addInventoryItem(c.tool, 1)
		if h := s.useHint(rp); h.Label != c.label || h.EntityId != ent.ServerId {
			t.Fatalf("%s with a %s: %+v", c.def, c.tool, h)
		}
		useOn(s, rp, ent)
		var swung string
		for _, ch := range rp.currentFrame.EntityStateChanges {
			if ch.EntityId == rp.Entity.ServerId {
				swung = ch.NewState
			}
		}
		if want := c.clip + facingToward(rp.Entity, ent); swung != want {
			t.Fatalf("%s: the player should swing %s, got %q", c.def, want, swung)
		}
		wait := s.swingLastFrameMs(rp, ent, c.tool)
		if wait <= 0 {
			t.Fatalf("%s: no %s clip to time the swing to", c.def, c.clip)
		}
		if rp.inventoryCount(c.item) != 0 {
			t.Fatalf("%s: the %s arrives on the swing's last frame, not before", c.def, c.item)
		}
		s.tickBreaking(nowMs() + wait + 50)
		if rp.inventoryCount(c.item) != 1 || s.entityInstances[ent.ServerId] == nil {
			t.Fatalf("%s: one %s, and the deposit stays: %+v", c.def, c.item, rp.Inventory)
		}
		if h := s.useHint(rp); h.Label == c.label && h.EntityId == ent.ServerId {
			t.Fatalf("%s rests after being worked: %+v", c.def, h)
		}
	}
}
