package greyvarserver

import (
	"strings"
	"testing"

	pb "github.com/jamesread/greyvar/server/gen/greyvarprotocol"
)

func TestSupplyCartRift(t *testing.T) {
	s, ann, _ := partyServer(t)
	portal := isleRiftPortal(t, s)
	s.riftState().progress["ann"] = 3 // next: level 4, which needs planks
	onPortal := func() {
		stepOn(s, ann, portal.X, portal.Y+40)
		ann.currentFrame = &pb.ServerUpdate{}
		stepOn(s, ann, portal.X, portal.Y)
	}
	choose := func(option int32) {
		node := ann.currentFrame.Dialog.Node
		ann.currentFrame = &pb.ServerUpdate{}
		processDialogChoiceRequest(s, ann, &pb.DialogChoiceRequest{EntityId: portal.ServerId, Node: node, Option: option})
	}

	onPortal()
	d := ann.currentFrame.Dialog
	if d == nil || !strings.Contains(d.Text, "{item:planks:3:short}: workbench in the carpenter's workshop (2.2)") || !strings.Contains(d.Text, "(you carry 0)") {
		t.Fatalf("the portal should say what level 4 needs: %+v", d)
	}
	choose(0) // Enter the rift
	inst := s.riftFor(ann.CurrentWorldId)
	if inst == nil || inst.spec.Level != 4 {
		t.Fatal("ann should be in level 4")
	}
	var cart *Entity
	for _, e := range s.entityInstances {
		if e.WorldId == inst.id && e.Definition == "supplyCart" {
			cart = e
		}
	}
	if cart == nil || cart.Properties[propRequires] != "planks:3" {
		t.Fatalf("level 4 has a cart wanting 3 planks: %+v", cart)
	}
	ann.Entity.X, ann.Entity.Y = cart.X+16, cart.Y
	ann.PendingHudMessage = nil
	processEntityInteract(s, ann, cart.ServerId)
	if cart.State == "loaded" || ann.PendingHudMessage == nil || !strings.Contains(*ann.PendingHudMessage, "needs 3 planks") {
		t.Fatalf("without planks the cart says what it needs: %v", ann.PendingHudMessage)
	}

	// Off to fetch them: the rift waits, and says what is missing.
	if err := s.leaveRift(ann); err != nil {
		t.Fatal(err)
	}
	onPortal()
	if d := ann.currentFrame.Dialog; d == nil || !strings.Contains(d.Text, "supply cart still needs: {item:planks:3:short}") {
		t.Fatalf("the saved rift lists the missing supplies: %+v", d)
	}
	ann.addInventoryItem("planks", 3)
	choose(0) // Go back in
	ann.Entity.X, ann.Entity.Y = cart.X+16, cart.Y
	processEntityInteract(s, ann, cart.ServerId)
	if cart.State != "loaded" || ann.inventoryCount("planks") != 0 {
		t.Fatalf("loading the cart takes the planks (state %q)", cart.State)
	}
	// Its door watches it (with level 4's key chest: both are needed).
	watched := false
	for _, e := range s.entityInstances {
		if e.WorldId == inst.id && strings.Contains(e.Properties["open_when"], cart.Properties["id"]+"=loaded") {
			watched = true
		}
	}
	if !watched {
		t.Fatal("a door should watch the cart")
	}
}

// Abandoning a rift whose cart was loaded hands the supplies back.
func TestAbandonedRiftRefundsSupplies(t *testing.T) {
	s, ann, _ := partyServer(t)
	s.riftState().progress["ann"] = 3
	inst, err := s.enterRift(ann, RiftRequest{Level: 4, Key: "portal-test"})
	if err != nil {
		t.Fatal(err)
	}
	var cart *Entity
	for _, e := range s.entityInstances {
		if e.WorldId == inst.id && e.Definition == "supplyCart" {
			cart = e
		}
	}
	ann.addInventoryItem("planks", 3)
	ann.Entity.X, ann.Entity.Y = cart.X+16, cart.Y
	processEntityInteract(s, ann, cart.ServerId)
	if cart.State != "loaded" || ann.inventoryCount("planks") != 0 {
		t.Fatal("cart should be loaded")
	}
	_ = s.leaveRift(ann)
	s.abandonRift(inst)
	if ann.inventoryCount("planks") != 3 {
		t.Fatalf("abandoning should give the planks back, have %d", ann.inventoryCount("planks"))
	}

	// Offline: into the depot.
	inst2, _ := s.enterRift(ann, RiftRequest{Level: 4, Key: "portal-test2"})
	inst2.loads = append(inst2.loads, supplyLoad{Who: "p-gone1234", Item: "rope", N: 2})
	_ = s.leaveRift(ann)
	s.abandonRift(inst2)
	if s.depot(s.defaultWorldId).Items["rope"] != 2 {
		t.Fatal("an offline player's supplies go to the depot")
	}
}

// Clearing level 3 says what level 4's cart wants and where it comes from.
func TestClearingTeachesTheNextSupplies(t *testing.T) {
	s, ann, _ := partyServer(t)
	if _, err := s.enterRift(ann, RiftRequest{Level: 3, Seed: 1}); err != nil {
		t.Fatal(err)
	}
	s.completeRift(ann)
	if ann.PendingHudMessage == nil || !strings.Contains(*ann.PendingHudMessage, "Level 4 has a supply cart. Bring {item:planks:3}: workbench") {
		t.Fatalf("clear message %v", ann.PendingHudMessage)
	}
}

// Past level 8 a cart is a shortcut: loading it opens its door even though
// the door's own puzzle is unsolved.
func TestShortcutCartOpensItsDoor(t *testing.T) {
	s, ann, _ := partyServer(t)
	inst, err := s.enterRift(ann, RiftRequest{Level: 9, Seed: 2, Key: "k9"})
	if err != nil {
		t.Fatal(err)
	}
	var cart, door *Entity
	for _, e := range s.entityInstances {
		if e.WorldId != inst.id {
			continue
		}
		if e.Definition == "supplyCart" {
			cart = e
		}
	}
	for _, e := range s.entityInstances {
		if e.WorldId == inst.id && strings.Contains(e.Properties["open_when"], "| "+cart.Properties["id"]+"=loaded") {
			door = e
		}
	}
	if cart == nil || door == nil || door.State == "open" {
		t.Fatalf("a shortcut cart and its closed door: %+v %+v", cart, door)
	}
	for item, n := range inst.spec.Shortcuts() {
		ann.addInventoryItem(item, int32(n))
	}
	ann.Entity.X, ann.Entity.Y = cart.X+16, cart.Y
	processEntityInteract(s, ann, cart.ServerId)
	if cart.State != "loaded" || door.State != "open" {
		t.Fatalf("loading the shortcut cart should open its door: cart %q door %q", cart.State, door.State)
	}
}

// Clearing a shortcut level without the cart pays a bonus; with it, not.
func TestHardWayBonus(t *testing.T) {
	s, ann, _ := partyServer(t)
	inst, _ := s.enterRift(ann, RiftRequest{Level: 10, Seed: 1})
	s.completeRift(ann)
	if want := 3 + 10/2; ann.inventoryCount("rift_coin") != int32(want) || !strings.Contains(*ann.PendingHudMessage, "Solved the hard way") {
		t.Fatalf("hard way bonus: coins %d msg %v", ann.inventoryCount("rift_coin"), ann.PendingHudMessage)
	}
	_ = inst

	inst2, _ := s.enterRift(ann, RiftRequest{Level: 10, Seed: 2})
	for _, e := range s.entityInstances {
		if e.WorldId == inst2.id && e.Definition == "supplyCart" {
			e.State = "loaded"
		}
	}
	before := ann.inventoryCount("rift_coin")
	s.completeRift(ann)
	if ann.inventoryCount("rift_coin") != before || strings.Contains(*ann.PendingHudMessage, "hard way") {
		t.Fatal("using the shortcut earns no bonus")
	}
}

// A rift with a dark room sends it to the client with the grid.
func TestDarkRoomSentWithTheGrid(t *testing.T) {
	s, ann, _ := partyServer(t)
	inst, err := s.enterRift(ann, RiftRequest{Level: 7, Seed: 1})
	if err != nil {
		t.Fatal(err)
	}
	g := generateGridUpdate(s, ann)
	if len(g.DarkAreas) != 1 {
		t.Fatalf("level 7 has one dark room, got %v", g.DarkAreas)
	}
	r := inst.result.Puzzle.Rooms[inst.spec.DarkRooms[0]]
	if d := g.DarkAreas[0]; d.X != int32(r.C0*16) || d.Y != int32(r.R0*16) || d.W <= 0 || d.H <= 0 {
		t.Fatalf("dark area %+v for room %+v", d, r)
	}
}
