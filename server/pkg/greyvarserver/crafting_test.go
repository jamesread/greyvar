package greyvarserver

import (
	"strings"
	"testing"

	pb "github.com/jamesread/greyvar/server/gen/greyvarprotocol"
)

// Each station stands in its workshop on 2.2, the craft quarter.
var stationHouse = map[string]string{"workbench": "2.2.carpentry.tmj", "kiln": "2.2.pottery.tmj", "forge": "2.2.smithy.tmj"}

func TestCraftAtTheWorkbench(t *testing.T) {
	s := tailorServer(t)
	const world = "isleOfStarting_dev_tiled"
	// The workbench is in the carpenter's workshop (2.2, the craft quarter).
	bench := entityOn(t, s, "2.2.carpentry.tmj", "workbench")
	rp := playerOn(s, "2.2.carpentry.tmj", bench.X, bench.Y+16)
	rp.addInventoryItem("wood", 1)
	s.depot(world).Items["wood"] = 3
	if h := s.useHint(rp); h.Label != "Craft" || h.EntityId != bench.ServerId {
		t.Fatalf("by the workbench: %+v", h)
	}
	processEntityInteract(s, rp, bench.ServerId)
	d := rp.currentFrame.Dialog
	pick := func(prefix string) *pb.Dialog {
		for i, o := range rp.currentFrame.Dialog.Options {
			if strings.HasPrefix(o.Label, prefix) {
				node := rp.currentFrame.Dialog.Node
				rp.currentFrame = &pb.ServerUpdate{}
				processDialogChoiceRequest(s, rp, &pb.DialogChoiceRequest{EntityId: bench.ServerId, Node: node, Option: int32(i)})
				return rp.currentFrame.Dialog
			}
		}
		t.Fatalf("no %q in %+v", prefix, rp.currentFrame.Dialog.Options)
		return nil
	}
	if d.Speaker != "Workbench" {
		t.Fatalf("speaker %q", d.Speaker)
	}
	for _, o := range d.Options {
		// A grid cell: its icon, red when something is missing.
		if strings.HasPrefix(o.Label, "{item:ladder:1} Ladder") && (o.Status != "short" || o.Item != "ladder") {
			t.Fatalf("ladder needs planks and rope: %+v", o)
		}
		if strings.HasPrefix(o.Label, "{item:planks:3} Planks") && o.Status != "ok" {
			t.Fatalf("planks can be made: %+v", o)
		}
	}
	d = pick("{item:planks:3} Planks")
	if rp.inventoryCount("planks") != 3 || rp.inventoryCount("wood") != 0 || s.depot(world).Items["wood"] != 2 {
		t.Fatalf("planks from 1 carried + 1 depot wood: planks %d wood %d depot %d", rp.inventoryCount("planks"), rp.inventoryCount("wood"), s.depot(world).Items["wood"])
	}
	if !strings.Contains(d.Text, "Made {item:planks:3}") {
		t.Fatalf("note %q", d.Text)
	}
	d = pick("{item:ladder:1} Ladder")
	if !strings.Contains(d.Text, "Still need {item:planks:1}, {item:rope:1}") {
		t.Fatalf("missing note %q", d.Text)
	}

	// The crafting menu can't make station recipes away from the station.
	far := playerOn(s, "2.2.tmj", 7*16, 7*16) // the square outside
	far.addInventoryItem("wood", 2)
	processCraftRequest(s, far, &pb.CraftRequest{RecipeId: "craft_planks"})
	if far.inventoryCount("planks") != 0 || far.PendingHudMessage == nil || !strings.Contains(*far.PendingHudMessage, "workbench") {
		t.Fatal("planks must be made at a workbench")
	}

	// Every station recipe's items exist.
	for _, st := range []string{"workbench", "kiln", "forge"} {
		rs := s.stationRecipes(st)
		if len(rs) == 0 {
			t.Errorf("%s has no recipes", st)
		}
		for _, r := range rs {
			for _, in := range r.Inputs {
				if s.itemDefinitions[in.Item] == nil {
					t.Errorf("%s: unknown input %s", r.ID, in.Item)
				}
			}
			for _, o := range r.Outputs {
				if s.itemDefinitions[o.Item] == nil {
					t.Errorf("%s: unknown output %s", r.ID, o.Item)
				}
			}
		}
		entityOn(t, s, stationHouse[st], st)
	}
}
