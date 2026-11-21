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
