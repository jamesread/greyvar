package greyvarserver

import (
	"path/filepath"
	"strings"
	"testing"

	pb "github.com/jamesread/greyvar/server/gen/greyvarprotocol"
)

// exampleModeServer runs one of the modes in server/dat/modes.
func exampleModeServer(t *testing.T, name string) *serverInterface {
	t.Helper()
	dir, _ := filepath.Abs(filepath.Join("..", "..", "dat", "modes"))
	t.Setenv("GREYVAR_MODES_DIR", dir)
	t.Setenv("GREYVAR_GAME_MODE", name)
	s := tailorServer(t)
	t.Cleanup(s.stopEndlessWorkers) // before the state dir is removed
	if s.mode == nil || s.mode.errors != 0 {
		t.Fatalf("mode %s should load cleanly", name)
	}
	return s
}

func questLine(rp *RemotePlayer, id string) string {
	if rp.pendingQuestLog == nil {
		return ""
	}
	for _, q := range rp.pendingQuestLog.Quests {
		if q.Id == id {
			var b strings.Builder
			b.WriteString(q.Title)
			for _, st := range q.Steps {
				if !st.Done {
					b.WriteString(" > " + st.Text)
				}
			}
			if q.Done {
				b.WriteString(" (done)")
			}
			return b.String()
		}
	}
	return ""
}

func TestIslandTourMode(t *testing.T) {
	s := exampleModeServer(t, "island_tour")
	rp := playerOnFor(s, "p-tour1")
	s.attachPlayerEvents(rp)
	s.publish(&Event{Name: "player_join", Player: rp})
	if got := questLine(rp, "welcome"); !strings.Contains(got, "Meet Ivan") {
		t.Fatalf("welcome starts on join: %q", got)
	}
	ivan := entityOn(t, s, "0.0.professorHouse.tmj", "ivan")
	s.publish(&Event{Name: "interact", Player: rp, Entity: ivan})
	// Down to the beach on 1.0, by the marker.
	rp.CurrentGridId, rp.Entity.GridId = "1.0.tmj", "1.0.tmj"
	rp.Entity.X, rp.Entity.Y = 10*16, 11*16
	s.checkAreas()
	// Wood, however it comes: two gathered, one from the depot.
	rp.addInventoryItem("wood", 2)
	rp.addInventoryItem("wood", 1)
	mabel := entityOn(t, s, "1.0.tmj", "machinist")
	s.publish(&Event{Name: "interact", Player: rp, Entity: mabel})
	if rp.inventoryCount("wood") != 1 || rp.inventoryCount("rift_coin") != 2 {
		t.Fatalf("Mabel takes 2 wood and gives 2 coins: wood %d coins %d", rp.inventoryCount("wood"), rp.inventoryCount("rift_coin"))
	}
	if got := questLine(rp, "first_rift"); !strings.Contains(got, "rift portal") {
		t.Fatalf("the rift quest follows: %q", got)
	}
	if _, err := s.enterRift(rp, RiftRequest{Level: 1, Seed: 3}); err != nil {
		t.Fatal(err)
	}
	s.completeRift(rp)
	if rp.inventoryCount("shard") != 1 || !strings.Contains(questLine(rp, "planks"), "Get 2 planks") {
		t.Fatalf("rift done: shard %d, planks quest %q", rp.inventoryCount("shard"), questLine(rp, "planks"))
	}
	rp.addInventoryItem("planks", 2)
	bill := entityOn(t, s, "1.2.redHouse.tmj", "bill")
	s.publish(&Event{Name: "interact", Player: rp, Entity: bill})
	if !strings.HasSuffix(questLine(rp, "planks"), "(done)") || rp.inventoryCount("planks") != 0 {
		t.Fatalf("planks for Bill: %q", questLine(rp, "planks"))
	}
	if s.mode.errors != 0 {
		t.Fatalf("script errors: %d", s.mode.errors)
	}
}

func TestRiftTrialsMode(t *testing.T) {
	s := exampleModeServer(t, "rift_trials")
	m := s.markers("trials")
	if len(m) != 1 || !s.isTraversableOnGrid(m[0].WorldId, m[0].GridId, m[0].X, m[0].Y) {
		t.Fatal("the trials marker should be on a walkable cell on 1.1")
	}
	rp := playerOnFor(s, "p-trial1") // on 1.1
	s.attachPlayerEvents(rp)
	rp.Entity.X, rp.Entity.Y = 13*16, 9*16
	s.checkAreas()
	rp.Entity.X, rp.Entity.Y = m[0].X, m[0].Y
	s.checkAreas()
	d := rp.currentFrame.Dialog
	if d == nil || !strings.HasPrefix(d.Text, "Trial 1 of 6") {
		t.Fatalf("stepping on the stone offers trial 1: %+v", d)
	}
	processDialogChoiceRequest(s, rp, &pb.DialogChoiceRequest{Node: d.Node, Option: 0})
	inst := s.riftFor(rp.CurrentWorldId)
	if inst == nil || inst.spec.Level != 1 || inst.spec.Seed != 7001 {
		t.Fatalf("in trial 1 (level 1, seed 7001): %+v", inst)
	}
	s.completeRift(rp)
	if rp.inventoryCount("rift_coin") < 1 {
		t.Fatal("passing a trial pays")
	}
	// Back by the stone: trial 2 is next.
	_ = s.leaveRift(rp)
	rp.CurrentWorldId, rp.CurrentGridId = m[0].WorldId, m[0].GridId
	rp.Entity.WorldId, rp.Entity.GridId = m[0].WorldId, m[0].GridId
	rp.Entity.X, rp.Entity.Y = 13*16, 9*16
	s.checkAreas()
	rp.currentFrame = &pb.ServerUpdate{}
	rp.Entity.X, rp.Entity.Y = m[0].X, m[0].Y
	s.checkAreas()
	if d := rp.currentFrame.Dialog; d == nil || !strings.HasPrefix(d.Text, "Trial 2 of 6") {
		t.Fatalf("then trial 2: %+v", d)
	}
	if s.mode.errors != 0 {
		t.Fatalf("script errors: %d", s.mode.errors)
	}
}
