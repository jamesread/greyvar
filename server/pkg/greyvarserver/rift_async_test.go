package greyvarserver

import (
	"testing"
	"time"

	"github.com/jamesread/greyvar/datlib/dialogs"
	pb "github.com/jamesread/greyvar/server/gen/greyvarprotocol"
)

// waitForRifts runs the frame loop's rift mounting until cond holds.
func waitForRifts(t *testing.T, s *serverInterface, cond func() bool) {
	t.Helper()
	deadline := time.Now().Add(20 * time.Second)
	for !cond() {
		if time.Now().After(deadline) {
			t.Fatal("the rift never formed")
		}
		time.Sleep(10 * time.Millisecond)
		s.mountReadyRifts()
	}
}

// A new rift opened at a portal forms off the frame loop: the players who
// asked wait (told so), and both go into the same rift once it is ready.
func TestPortalRiftFormsInTheBackground(t *testing.T) {
	s := tailorServer(t)
	s.riftGenSync = false
	t.Setenv("GREYVAR_STATE_DIR", t.TempDir())
	portal := entityOn(t, s, "1.1.tmj", "riftPortal")
	vis, _, _ := s.entityVisualInfo(portal)
	req := s.portalRequest(portal, vis)
	ann := playerOnFor(s, "p-ann")
	bob := playerOnFor(s, "p-bob")

	s.enterPortalRift(ann, portal, req)
	if s.riftFor(ann.CurrentWorldId) != nil || ann.PendingHudMessage == nil || *ann.PendingHudMessage != riftForming {
		t.Fatalf("Ann should wait, told it is forming: in %s, %v", ann.CurrentWorldId, ann.PendingHudMessage)
	}
	s.enterPortalRift(bob, portal, req) // the same portal, while it forms
	if len(s.riftGens) != 1 || len(s.riftGens[req.Key].waiters) != 2 {
		t.Fatalf("Bob should wait for the same rift: %d generating", len(s.riftGens))
	}
	waitForRifts(t, s, func() bool { return s.riftFor(ann.CurrentWorldId) != nil })
	if ann.CurrentWorldId != bob.CurrentWorldId {
		t.Fatalf("both should be in the same rift: %s and %s", ann.CurrentWorldId, bob.CurrentWorldId)
	}
	if len(s.riftGens) != 0 {
		t.Fatal("nothing left generating")
	}
}

// Everyone who asked left the game while it formed: the rift is closed,
// not left mounted for nobody.
func TestRiftFormedForNobodyCloses(t *testing.T) {
	s := tailorServer(t)
	s.riftGenSync = false
	t.Setenv("GREYVAR_STATE_DIR", t.TempDir())
	portal := entityOn(t, s, "1.1.tmj", "riftPortal")
	vis, _, _ := s.entityVisualInfo(portal)
	rp := playerOnFor(s, "p-gone")
	s.enterPortalRift(rp, portal, s.portalRequest(portal, vis))
	delete(s.remotePlayers, playerKey(rp)) // left the game
	waitForRifts(t, s, func() bool { return len(s.riftGens) == 0 })
	if n := len(s.riftState().instances); n != 0 {
		t.Fatalf("the rift formed for nobody should be closed: %d open", n)
	}
}

// An NPC can send players into their next puzzle rift (an option with goto
// "@rift"); two sent by the same NPC go in together.
func TestNPCSendsPlayersIntoARift(t *testing.T) {
	s := tailorServer(t)
	t.Setenv("GREYVAR_STATE_DIR", t.TempDir())
	bill := entityOn(t, s, "1.2.redHouse.tmj", "bill")
	s.dialogs = map[string]*dialogs.Dialog{"bill": {Speaker: "Bill", Start: "hello", Nodes: map[string]*dialogs.Node{
		"hello": {Text: "Fancy a challenge?", Options: []dialogs.Option{{Label: "Send me in!", Goto: "@rift:2"}, {Label: "No"}}},
	}}}
	enter := func(name string) *RemotePlayer {
		rp := playerOnFor(s, name)
		rp.CurrentWorldId, rp.CurrentGridId = bill.WorldId, bill.GridId
		rp.Entity.WorldId, rp.Entity.GridId, rp.Entity.X, rp.Entity.Y = bill.WorldId, bill.GridId, bill.X+16, bill.Y
		if !processEntityInteract(s, rp, bill.ServerId) {
			t.Fatal("Bill should talk")
		}
		processDialogChoiceRequest(s, rp, &pb.DialogChoiceRequest{EntityId: bill.ServerId, Node: "hello", Option: 0})
		return rp
	}
	ann, bob := enter("p-ann2"), enter("p-bob2")
	inst := s.riftFor(ann.CurrentWorldId)
	if inst == nil || inst.spec.Level != 2 || ann.CurrentWorldId != bob.CurrentWorldId {
		t.Fatalf("both should be in Bill's level 2 rift: %s / %s", ann.CurrentWorldId, bob.CurrentWorldId)
	}
}
