package greyvarserver

import (
	"testing"
	"time"

	pb "github.com/jamesread/greyvar/server/gen/greyvarprotocol"
)

func TestSavedRiftResumeAndAbandon(t *testing.T) {
	s, ann, _ := partyServer(t)
	portal := isleRiftPortal(t, s)
	onPortal := func() {
		stepOn(s, ann, portal.X, portal.Y+40) // off it first
		ann.currentFrame = &pb.ServerUpdate{}
		stepOn(s, ann, portal.X, portal.Y)
	}
	choose := func(node string, option int32) {
		ann.currentFrame = &pb.ServerUpdate{}
		processDialogChoiceRequest(s, ann, &pb.DialogChoiceRequest{EntityId: portal.ServerId, Node: node, Option: option})
	}

	onPortal()
	inst := s.riftFor(ann.CurrentWorldId)
	if inst == nil {
		t.Fatal("ann should be in a rift")
	}
	// Change something in the rift: it must still be so after coming back.
	var lever *Entity
	for _, e := range s.entitiesOnGrid(inst.id, "0.0.tmj") {
		if e.Definition == "lever" {
			lever = e
		}
	}
	if lever != nil {
		s.setEntityState(lever, "on")
	}

	if err := s.leaveRift(ann); err != nil {
		t.Fatal(err)
	}
	if s.riftState().instances[inst.id] == nil || s.savedRift(inst.key) != inst {
		t.Fatal("a portal rift left unfinished should be saved")
	}

	onPortal()
	if d := ann.currentFrame.Dialog; d == nil || d.Speaker != "Rift Portal" || len(d.Options) != 3 {
		t.Fatalf("stepping on the portal should offer resume/abandon: %+v", d)
	}
	choose("saved", 0)
	if s.riftFor(ann.CurrentWorldId) != inst {
		t.Fatalf("resume should go back into the same rift, ann is in %s", ann.CurrentWorldId)
	}
	if lever != nil && lever.State != "on" {
		t.Fatal("the rift should be as ann left it")
	}

	if err := s.leaveRift(ann); err != nil {
		t.Fatal(err)
	}
	onPortal()
	choose("saved", 1)
	if s.riftState().instances[inst.id] != nil {
		t.Fatal("abandon should close the saved rift")
	}
	if d := ann.currentFrame.Dialog; d == nil || d.Node != "gone" {
		t.Fatalf("abandon should say the rift collapsed: %+v", d)
	}
	onPortal()
	if next := s.riftFor(ann.CurrentWorldId); next == nil || next == inst {
		t.Fatal("after abandoning, the portal opens a new rift")
	}
}

func TestSavedRiftExpiresAndClearedRiftCloses(t *testing.T) {
	s, ann, _ := partyServer(t)
	portal := isleRiftPortal(t, s)
	stepOn(s, ann, portal.X, portal.Y)
	inst := s.riftFor(ann.CurrentWorldId)
	_ = s.leaveRift(ann)
	s.sweepSavedRifts(time.Now().Add(10 * time.Minute))
	if s.riftState().instances[inst.id] == nil {
		t.Fatal("a saved rift should wait for its party")
	}
	s.sweepSavedRifts(time.Now().Add(riftSaveTTL + time.Minute))
	if s.riftState().instances[inst.id] != nil {
		t.Fatal("a saved rift nobody returned to should close")
	}

	stepOn(s, ann, portal.X, portal.Y+40)
	stepOn(s, ann, portal.X, portal.Y)
	inst = s.riftFor(ann.CurrentWorldId)
	if inst == nil {
		t.Fatal("a new rift should open")
	}
	s.completeRift(ann)
	if s.riftState().instances[inst.id] != nil {
		t.Fatal("a cleared rift should close when empty")
	}
}
