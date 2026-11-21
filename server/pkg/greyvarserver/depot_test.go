package greyvarserver

import (
	"strings"
	"testing"

	pb "github.com/jamesread/greyvar/server/gen/greyvarprotocol"
)

func TestDepotCollectsMachinesAndKeepsALedger(t *testing.T) {
	s := tailorServer(t)
	const world = "isleOfStarting_dev_tiled"
	wood := entityOn(t, s, "1.0.tmj", "deposit_wood")
	builder := playerOn(s, "1.0.tmj", wood.X, wood.Y+16)
	holding(builder, "kit_woodcutter", 1)
	useOn(s, builder, wood)
	m := s.machineFor(entityOn(t, s, "1.0.tmj", "woodcutter"))
	m.LastAt -= 45_000 // two cycles

	depot := entityOn(t, s, "1.0.tmj", "depot")
	rp := playerOn(s, "1.0.tmj", depot.X, depot.Y+16)
	rp.Username = "p-abcdef12"
	rp.addInventoryItem("stone", 4)
	rp.addInventoryItem("rift_coin", 9)
	if h := s.useHint(rp); h.Label != "Talk" && h.Label != "Read" && h.EntityId != depot.ServerId {
		t.Fatalf("by the depot: %+v", h)
	}
	if !processEntityInteract(s, rp, depot.ServerId) {
		t.Fatal("the depot should open")
	}
	d := rp.currentFrame.Dialog
	if d.Speaker != "Depot" || !strings.Contains(d.Text, "{item:wood:2}") {
		t.Fatalf("opening the depot sweeps machine output in: %+v", d)
	}
	pick := func(prefix string) *pb.Dialog {
		for i, o := range rp.currentFrame.Dialog.Options {
			if strings.HasPrefix(o.Label, prefix) {
				node := rp.currentFrame.Dialog.Node
				rp.currentFrame = &pb.ServerUpdate{}
				processDialogChoiceRequest(s, rp, &pb.DialogChoiceRequest{EntityId: depot.ServerId, Node: node, Option: int32(i)})
				return rp.currentFrame.Dialog
			}
		}
		t.Fatalf("no %q in %+v", prefix, rp.currentFrame.Dialog.Options)
		return nil
	}
	pick("Put in what I carry")
	if rp.inventoryCount("stone") != 0 || rp.inventoryCount("rift_coin") != 9 || s.depot(world).Items["stone"] != 4 {
		t.Fatal("putting in takes resources, not coins")
	}
	pick("Take Wood ({item:wood:2})")
	if rp.inventoryCount("wood") != 2 || s.depot(world).Items["wood"] != 0 {
		t.Fatal("taking wood")
	}
	d = pick("Ledger")
	for _, want := range []string{"machines put in {item:wood:2}", "Player abcd put in {item:stone:4}", "Player abcd took {item:wood:2}"} {
		if !strings.Contains(d.Text, want) {
			t.Fatalf("ledger missing %q:\n%s", want, d.Text)
		}
	}
}
