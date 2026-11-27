package greyvarserver

import (
	"strings"
	"testing"
)

func isleTotem(t *testing.T, s *serverInterface) *Entity {
	t.Helper()
	return entityOn(t, s, "1.1.tmj", riftTotemDef)
}

// The totem stands in front of the portal and takes a rift coin from the
// bag; using it again gives the coin back.
func TestRiftTotemTakesAndGivesBackACoin(t *testing.T) {
	s, ann, _ := partyServer(t)
	portal := isleRiftPortal(t, s)
	totem := isleTotem(t, s)
	if s.portalTotem(portal) != totem {
		t.Fatal("the totem on 1.1 should belong to the portal")
	}
	if totem.Y <= portal.Y {
		t.Fatalf("the totem should stand in front of (below) the portal: totem %d,%d portal %d,%d", totem.X, totem.Y, portal.X, portal.Y)
	}
	ann.Entity.X, ann.Entity.Y = totem.X, totem.Y+16
	if msg := useOn(s, ann, totem); !strings.Contains(msg, "puzzle rift") || !strings.Contains(msg, "rift coin") {
		t.Fatalf("an empty totem, nothing to place, says what it does: %q", msg)
	}
	if h := s.useHint(ann); h.Label != "Look" {
		t.Fatalf("by the totem with no coin: %+v", h)
	}
	ann.addInventoryItem("rift_coin", 2)
	if h := s.useHint(ann); h.Label != "Place" || h.EntityId != totem.ServerId {
		t.Fatalf("by the totem with a coin: %+v", h)
	}
	useOn(s, ann, totem)
	if ann.inventoryCount("rift_coin") != 1 || totem.State != "offered" || s.totemOffering(totem) != "rift_coin" {
		t.Fatalf("placing: coins %d, state %q, offering %q", ann.inventoryCount("rift_coin"), totem.State, s.totemOffering(totem))
	}
	if kind, _ := s.portalRiftKind(portal); kind != riftKindResource {
		t.Fatalf("a coin on the totem: the portal opens %q", kind)
	}
	if h := s.useHint(ann); h.Label != "Take back" {
		t.Fatalf("by the totem holding a coin: %+v", h)
	}
	useOn(s, ann, totem)
	if ann.inventoryCount("rift_coin") != 2 || totem.State != "empty" {
		t.Fatal("using it again gives the coin back")
	}
	if kind, _ := s.portalRiftKind(portal); kind != riftKindPuzzle {
		t.Fatalf("an empty totem: the portal opens %q", kind)
	}

	// The offering survives a restart.
	useOn(s, ann, totem)
	s2 := newTestServer(t)
	t2 := isleTotem(t, s2)
	if s2.totemOffering(t2) != "rift_coin" || t2.State != "offered" {
		t.Fatalf("after a restart: offering %q, state %q", s2.totemOffering(t2), t2.State)
	}
}

// A coin on the totem: the portal opens a resource island instead of a
// puzzle, using the coin up; the party joins it; it closes when they leave.
func TestCoinOnTheTotemOpensAResourceRift(t *testing.T) {
	s, ann, bob := partyServer(t)
	portal := isleRiftPortal(t, s)
	totem := isleTotem(t, s)
	ann.addInventoryItem("rift_coin", 1)
	ann.Entity.X, ann.Entity.Y = totem.X, totem.Y+16
	useOn(s, ann, totem)

	stepOn(s, ann, portal.X, portal.Y)
	inst := s.riftFor(ann.CurrentWorldId)
	if inst == nil || inst.kind != riftKindResource {
		t.Fatalf("ann should be on a resource island, is in %s", ann.CurrentWorldId)
	}
	if s.totemOffering(totem) != "" || totem.State != "empty" || ann.inventoryCount("rift_coin") != 0 {
		t.Fatal("opening the rift uses the coin up")
	}
	stepOn(s, bob, portal.X, portal.Y)
	if bob.CurrentWorldId != inst.id {
		t.Fatalf("bob should join ann on the island, is in %s", bob.CurrentWorldId)
	}

	// A variety of resources, and the way home under your feet.
	kinds := map[string]bool{}
	var entry *Entity
	for _, e := range s.entitiesOnGrid(inst.id, ann.CurrentGridId) {
		if d := s.entityDefinitions[e.Definition]; d != nil && d.Deposit != nil {
			kinds[d.Deposit.Item] = true
		}
		if e.Definition == "teleportPad" && e.Properties["rift_exit"] == "leave" {
			entry = e
		}
	}
	for _, item := range []string{"wood", "stone", "iron_ore", "water"} {
		if !kinds[item] {
			t.Errorf("the island should have %s: %v", item, kinds)
		}
	}
	if len(kinds) < 5 {
		t.Errorf("the island should have a variety of resources: %v", kinds)
	}
	if entry == nil || entry.X != ann.Entity.X || entry.Y != ann.Entity.Y {
		t.Fatalf("players arrive on the island's teleporter home (%v, ann at %d,%d)", entry, ann.Entity.X, ann.Entity.Y)
	}

	// Smash a rock there, then everyone leaves: the island closes (it isn't
	// saved like a puzzle) and its broken rocks are forgotten.
	for _, e := range s.entitiesOnGrid(inst.id, ann.CurrentGridId) {
		if d := s.entityDefinitions[e.Definition]; d != nil && d.Deposit != nil && d.Deposit.Breaks {
			s.breakDeposit(e)
			break
		}
	}
	if err := s.leaveRift(ann); err != nil {
		t.Fatal(err)
	}
	if s.riftFor(inst.id) == nil {
		t.Fatal("the island stays open while bob is on it")
	}
	if err := s.leaveRift(bob); err != nil {
		t.Fatal(err)
	}
	if s.riftFor(inst.id) != nil || s.loadedWorlds[inst.id] != nil {
		t.Fatal("the island closes when the last player leaves")
	}
	for k := range s.brokenDeposits() {
		if strings.HasPrefix(k, inst.id+"/") {
			t.Fatalf("a closed rift's broken rocks should be forgotten: %s", k)
		}
	}
	// No coin now: the portal opens puzzles again.
	stepOn(s, ann, portal.X, portal.Y+32)
	stepOn(s, ann, portal.X, portal.Y)
	if next := s.riftFor(ann.CurrentWorldId); next == nil || next.kind != riftKindPuzzle {
		t.Fatalf("with an empty totem the portal opens a puzzle, in %s", ann.CurrentWorldId)
	}
}

// Every island is an island: sea at the edge, the teleporter on grass with
// room around it, and resources reachable on land.
func TestResourceIslandShape(t *testing.T) {
	tailorServer(t)
	for seed := int64(1); seed <= 12; seed++ {
		f := resourceIslandField(seed)
		n := resourceIslandSize
		for i := 0; i <= n; i++ {
			for _, rc := range [][2]int{{0, i}, {n, i}, {i, 0}, {i, n}} {
				if f.At(rc[0], rc[1]) != islandWater {
					t.Fatalf("seed %d: corner %v on the edge is not sea", seed, rc)
				}
			}
		}
		land := 0
		for r := 0; r <= n; r++ {
			for c := 0; c <= n; c++ {
				if f.At(r, c) == islandGrass {
					land++
				}
			}
		}
		if land < 60 {
			t.Errorf("seed %d: only %d grass corners", seed, land)
		}
		dir := t.TempDir()
		world, err := generateResourceRift("rift_test", dir, seed)
		if err != nil {
			t.Fatalf("seed %d: %v", seed, err)
		}
		g := world.Grids["0.0.tmj"]
		mid := uint32(n / 2)
		for _, e := range g.Entities {
			if e.Definition == "spawn" || e.Definition == "teleportPad" {
				continue
			}
			if e.Row >= mid-1 && e.Row <= mid+1 && e.Col >= mid-1 && e.Col <= mid+1 {
				t.Errorf("seed %d: %s at %d,%d crowds the arrival teleporter", seed, e.Definition, e.Row, e.Col)
			}
		}
	}
}
