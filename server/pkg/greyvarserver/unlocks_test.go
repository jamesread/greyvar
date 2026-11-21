package greyvarserver

import (
	"strings"
	"testing"

	pb "github.com/jamesread/greyvar/server/gen/greyvarprotocol"
)

func TestRebuildTheCausewayToOpenTheSouth(t *testing.T) {
	s := tailorServer(t)
	const world = "isleOfStarting_dev_tiled"
	state := t.TempDir()
	t.Setenv("GREYVAR_STATE_DIR", state)

	// Walking south off 1.0 is refused while the south is closed.
	walker := playerOn(s, "1.0.tmj", 13*16, 15*16)
	processMoveRequest(s, walker, &pb.MoveRequest{Y: 1})
	if walker.CurrentGridId != "1.0.tmj" || walker.PendingHudMessage == nil || !strings.Contains(*walker.PendingHudMessage, "washed out") {
		t.Fatalf("the south should be closed: on %s, msg %v", walker.CurrentGridId, walker.PendingHudMessage)
	}

	site := entityOn(t, s, "1.0.tmj", "causeway")
	rp := playerOn(s, "1.0.tmj", site.X+16, site.Y)
	if h := s.useHint(rp); h.Label != "Build" {
		t.Fatalf("by the causeway: %+v", h)
	}
	rp.addInventoryItem("planks", 12)
	rp.addInventoryItem("rope", 4)
	s.depot(world).Items["stone"] = 10
	processEntityInteract(s, rp, site.ServerId)
	if !strings.Contains(rp.currentFrame.Dialog.Text, "{item:planks:12:ok} 0/12") {
		t.Fatalf("project text: %q", rp.currentFrame.Dialog.Text)
	}
	give := func() string {
		rp.currentFrame = &pb.ServerUpdate{}
		processDialogChoiceRequest(s, rp, &pb.DialogChoiceRequest{EntityId: site.ServerId, Node: "project", Option: 0})
		return rp.currentFrame.Dialog.Text
	}
	text := give()
	if rp.inventoryCount("planks") != 0 || s.depot(world).Items["stone"] != 0 || !strings.Contains(text, "Gave") {
		t.Fatalf("giving takes carried items and depot stock: %q", text)
	}
	// Everything is in, but nobody has cleared rift level 2 yet.
	if s.unlockProgressFor("south").Done || s.gridLocked(world, "2.0.tmj") == "" {
		t.Fatal("the rift level is still needed")
	}
	s.riftState().progress["someone"] = 2
	s.checkUnlock("south")
	if !s.unlockProgressFor("south").Done || s.gridLocked(world, "2.0.tmj") != "" || site.State != "built" {
		t.Fatalf("now it opens and the site is built (state %q)", site.State)
	}
	walker.PendingHudMessage = nil
	processMoveRequest(s, walker, &pb.MoveRequest{Y: 1})
	if walker.CurrentGridId != "2.0.tmj" {
		t.Fatalf("the way south is open, walker on %s", walker.CurrentGridId)
	}

	// After a restart it stays open and built.
	s2 := newServer()
	if s2.gridLocked(world, "2.1.tmj") != "" || entityOn(t, s2, "1.0.tmj", "causeway").State != "built" {
		t.Fatal("the unlock should survive a restart")
	}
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
