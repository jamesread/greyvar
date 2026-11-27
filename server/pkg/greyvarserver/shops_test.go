package greyvarserver

import (
	"strings"
	"testing"

	pb "github.com/jamesread/greyvar/server/gen/greyvarprotocol"
)

func TestMachinistSellsKitsForCarriedAndBankedCoins(t *testing.T) {
	s := tailorServer(t)
	mabel := entityOn(t, s, "1.0.tmj", "machinist")
	rp := playerOn(s, "1.0.tmj", mabel.X+16, mabel.Y)
	rp.Username = "shopper"
	rp.addInventoryItem("rift_coin", 5)
	s.accountBook()["shopper"] = map[string]int64{"rift_coin": 20}
	if h := s.useHint(rp); h.Label != "Talk" || h.EntityId != mabel.ServerId {
		t.Fatalf("beside Mabel: %+v", h)
	}
	if !processEntityInteract(s, rp, mabel.ServerId) {
		t.Fatal("talking to Mabel should open her shop")
	}
	d := rp.currentFrame.Dialog
	if d.Speaker != "Mabel the Machinist" || !strings.Contains(d.Text, "25 rift coins (5 carried, 20 banked)") {
		t.Fatalf("shop: %+v", d)
	}
	pick := func(label string) *pb.Dialog {
		for i, o := range rp.currentFrame.Dialog.Options {
			if strings.HasPrefix(o.Label, label) {
				node := rp.currentFrame.Dialog.Node
				rp.currentFrame = &pb.ServerUpdate{}
				processDialogChoiceRequest(s, rp, &pb.DialogChoiceRequest{EntityId: mabel.ServerId, Node: node, Option: int32(i)})
				return rp.currentFrame.Dialog
			}
		}
		t.Fatalf("no option %q in %+v", label, rp.currentFrame.Dialog.Options)
		return nil
	}
	d = pick("Woodcutter Kit: {item:rift_coin:12:ok}")
	if rp.inventoryCount("kit_woodcutter") != 1 || rp.inventoryCount("rift_coin") != 0 || s.accountBalance("shopper", "rift_coin") != 13 {
		t.Fatalf("paying 12 from 5 carried + 20 banked: carried %d banked %d", rp.inventoryCount("rift_coin"), s.accountBalance("shopper", "rift_coin"))
	}
	if !strings.Contains(d.Text, "Bought Woodcutter Kit") {
		t.Fatalf("purchase note: %q", d.Text)
	}
	d = pick("Drill Kit: {item:rift_coin:30:short}")
	if rp.inventoryCount("kit_drill") != 0 || !strings.Contains(d.Text, "Not enough rift coins") {
		t.Fatalf("can't afford the drill: %q", d.Text)
	}
}

// Bill the farmer also sells tree seeds: from his conversation ("Got any
// tree seeds?") his shop takes over, and the seeds cost rift coins.
func TestBillSellsTreeSeeds(t *testing.T) {
	s := tailorServer(t)
	bill := entityOn(t, s, "1.2.redHouse.tmj", "bill")
	rp := playerOn(s, "1.2.redHouse.tmj", bill.X+16, bill.Y)
	rp.Username = "planter"
	rp.addInventoryItem("rift_coin", 10)
	rp.removeInventoryItem("acorn", rp.inventoryCount("acorn"))
	rp.removeInventoryItem("pine_cone", rp.inventoryCount("pine_cone"))
	if !processEntityInteract(s, rp, bill.ServerId) {
		t.Fatal("talking to Bill should start his conversation")
	}
	pick := func(label string) *pb.Dialog {
		t.Helper()
		for i, o := range rp.currentFrame.Dialog.Options {
			if strings.HasPrefix(o.Label, label) {
				node := rp.currentFrame.Dialog.Node
				rp.currentFrame = &pb.ServerUpdate{}
				processDialogChoiceRequest(s, rp, &pb.DialogChoiceRequest{EntityId: bill.ServerId, Node: node, Option: int32(i)})
				return rp.currentFrame.Dialog
			}
		}
		t.Fatalf("no option %q in %+v", label, rp.currentFrame.Dialog.Options)
		return nil
	}
	if rp.currentFrame.Dialog.ShowCoins {
		t.Fatal("his ordinary conversation shows no coins")
	}
	d := pick("Got any tree seeds?")
	if d == nil || d.Speaker != "Bill" || d.Node != "shop" || !strings.Contains(d.Text, "Tree seeds?") {
		t.Fatalf("his seed shop should open: %+v", d)
	}
	if !d.ShowCoins || d.Coins != 10 {
		t.Fatalf("a shop shows the player's coins (10): %v %d", d.ShowCoins, d.Coins)
	}
	d = pick("Acorn: {item:rift_coin:3:ok}")
	if d.Coins != 7 {
		t.Fatalf("after buying, the coins shown: %d", d.Coins)
	}
	if rp.inventoryCount("acorn") != 1 || rp.inventoryCount("rift_coin") != 7 || !strings.Contains(d.Text, "Bought Acorn") {
		t.Fatalf("buying an acorn for 3: acorns %d coins %d, %q", rp.inventoryCount("acorn"), rp.inventoryCount("rift_coin"), d.Text)
	}
	pick("Pine Cone: {item:rift_coin:2:ok}")
	pick("Pine Cone: {item:rift_coin:2:ok}") // again, straight away
	if rp.inventoryCount("pine_cone") != 2 || rp.inventoryCount("rift_coin") != 3 {
		t.Fatalf("two pine cones for 2 each: %d, coins %d", rp.inventoryCount("pine_cone"), rp.inventoryCount("rift_coin"))
	}
	// His hay seeds are still a gift.
	processEntityInteract(s, rp, bill.ServerId)
	before := rp.inventoryCount("hay_seeds")
	pick("Got any seeds to spare?")
	if rp.inventoryCount("hay_seeds") != before+5 {
		t.Fatal("Bill still gives hay seeds away")
	}
}
