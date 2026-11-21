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
	if d == nil || !strings.Contains(d.Text, "3 Planks (you carry 0)") {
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
	if d := ann.currentFrame.Dialog; d == nil || !strings.Contains(d.Text, "supply cart still needs: 3 Planks") {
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
