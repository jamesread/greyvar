package greyvarserver

import (
	"strings"
	"testing"

	"github.com/jamesread/greyvar/datlib/itemdefs"
	pb "github.com/jamesread/greyvar/server/gen/greyvarprotocol"
)

func TestImpulse101FillsResourcesToStackMax(t *testing.T) {
	s := &serverInterface{itemDefinitions: map[string]*itemdefs.ItemDefinition{
		"wood":   {ID: "wood", Category: "material", StackMax: 999},
		"gem":    {ID: "gem", Category: "material", StackMax: 20},
		"hay":    {ID: "hay", Category: "material"},
		"planks": {ID: "planks", Category: "crafted", StackMax: 99},
	}}
	rp := &RemotePlayer{}
	rp.addInventoryItem("wood", 5)
	rp.addInventoryItem("gem", 30) // over the max already: left alone

	processCheatRequest(s, rp, &pb.CheatRequest{Impulse: 101})

	for item, want := range map[string]int32{"wood": 999, "gem": 30, "hay": defaultStackMax, "planks": 0} {
		if got := rp.inventoryCount(item); got != want {
			t.Errorf("%s: got %d, want %d", item, got, want)
		}
	}
	if !rp.PendingInventoryUpdate {
		t.Error("inventory update not queued")
	}
	if len(rp.PendingConsoleMessages) != 1 {
		t.Errorf("console messages: %v", rp.PendingConsoleMessages)
	}
}

func TestImpulse102BuildsTheCausewayForFree(t *testing.T) {
	s := tailorServer(t)
	const world = "isleOfStarting_dev_tiled"
	site := entityOn(t, s, "1.0.tmj", "causeway")
	rp := playerOn(s, "1.0.tmj", site.X+16, site.Y) // carries nothing, no rift cleared

	processCheatRequest(s, rp, &pb.CheatRequest{Impulse: 102})
	if !s.freeBuild {
		t.Fatal("impulse 102 should turn free build on")
	}
	processEntityInteract(s, rp, site.ServerId)
	if d := rp.currentFrame.Dialog; !strings.Contains(d.Text, "nothing is needed") {
		t.Fatalf("project text: %q", d.Text)
	}
	processDialogChoiceRequest(s, rp, &pb.DialogChoiceRequest{EntityId: site.ServerId, Node: "project", Option: 0})
	if !s.unlockProgressFor("south").Done || s.gridLocked(world, "2.0.tmj") != "" || site.State != "built" {
		t.Fatalf("the causeway should be built (state %q)", site.State)
	}

	processCheatRequest(s, rp, &pb.CheatRequest{Impulse: 102})
	if s.freeBuild {
		t.Fatal("impulse 102 again should turn free build off")
	}
}

func TestUnknownImpulseChangesNothing(t *testing.T) {
	s := &serverInterface{itemDefinitions: map[string]*itemdefs.ItemDefinition{
		"wood": {ID: "wood", Category: "material", StackMax: 999},
	}}
	rp := &RemotePlayer{}
	processCheatRequest(s, rp, &pb.CheatRequest{Impulse: 9})
	if rp.inventoryCount("wood") != 0 || rp.PendingInventoryUpdate {
		t.Fatalf("unknown impulse changed the inventory: %+v", rp.Inventory)
	}
}
