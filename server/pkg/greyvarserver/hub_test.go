package greyvarserver

import (
	"path/filepath"
	"strings"
	"testing"
	"time"

	pb "github.com/jamesread/greyvar/server/gen/greyvarprotocol"
)

// hubServer is a bare server reading the real dat dir, with a fresh state
// dir, an NPC entity and a player standing beside it.
func hubServer(t *testing.T) (*serverInterface, *RemotePlayer, *Entity) {
	t.Helper()
	dat, _ := filepath.Abs(filepath.Join("..", "..", "dat"))
	t.Setenv("GREYVAR_DAT_DIR", dat)
	t.Setenv("GREYVAR_STATE_DIR", t.TempDir())
	s := &serverInterface{entityInstances: map[int64]*Entity{}}
	npc := &Entity{ServerId: 1, Definition: "noticeBoard", X: 64, Y: 64, WorldId: "w", GridId: "g"}
	me := &Entity{ServerId: 2, Definition: "player", X: 64, Y: 80, WorldId: "w", GridId: "g"}
	s.entityInstances[1], s.entityInstances[2] = npc, me
	rp := &RemotePlayer{Username: "p-testplayer", persistent: true, Entity: me, CurrentWorldId: "w", CurrentGridId: "g",
		currentFrame: &pb.ServerUpdate{}}
	return s, rp, npc
}

func TestProfileKeepsInventoryAcrossReconnects(t *testing.T) {
	s, rp, _ := hubServer(t)
	rp.addInventoryItem("rift_coin", 7)
	rp.addInventoryItem("shard", 2)
	rp.studied = map[string]int{"shard": 4}
	s.saveProfile(rp)

	name, ok := s.usernameFor("testplayer", 99)
	if !ok || name != "p-testplayer" {
		t.Fatalf("a saved id should map to its username, got %q %v", name, ok)
	}
	back := &RemotePlayer{Username: name, persistent: true}
	if !s.loadProfile(back) || back.inventoryCount("rift_coin") != 7 || back.inventoryCount("shard") != 2 || back.studied["shard"] != 4 {
		t.Fatalf("profile not restored: %+v %v", back.Inventory, back.studied)
	}

	s.remotePlayers = map[string]*RemotePlayer{"x": back}
	if name, ok := s.usernameFor("testplayer", 99); ok || name != "player99" {
		t.Fatalf("an id already playing should get a guest, got %q", name)
	}
	if _, ok := s.usernameFor("bad id!", 5); ok {
		t.Fatal("a malformed id should get a guest")
	}
	guest := &RemotePlayer{Username: "player5"}
	guest.addInventoryItem("hay", 1)
	s.saveProfile(guest)
	if s.loadProfile(&RemotePlayer{Username: "player5"}) {
		t.Fatal("guests should not be saved")
	}
}

func TestIvanStudiesShardsAndUnlocksNotes(t *testing.T) {
	s, rp, ivan := hubServer(t)
	ivan.Definition = "ivan"
	rp.addInventoryItem("shard", 3)
	s.sendDialogNode(rp, ivan, "ivan", s.dialog("ivan"), "study")
	if rp.inventoryCount("shard") != 0 || rp.inventoryCount("rift_coin") != 6 || rp.studied["shard"] != 3 {
		t.Fatalf("studying 3 shards should pay 6 coins: %+v %v", rp.Inventory, rp.studied)
	}

	s.sendDialogNode(rp, ivan, "ivan", s.dialog("ivan"), "findings")
	opts := rp.currentFrame.Dialog.Options
	if strings.HasPrefix(opts[0].Label, "???") || !strings.HasPrefix(opts[1].Label, "??? (study 2 more") {
		t.Fatalf("note 1 should be open and note 2 locked: %v / %v", opts[0].Label, opts[1].Label)
	}
	rp.currentFrame = &pb.ServerUpdate{}
	processDialogChoiceRequest(s, rp, &pb.DialogChoiceRequest{EntityId: ivan.ServerId, Node: "findings", Option: 1})
	if d := rp.currentFrame.Dialog; d == nil || d.Node != "findings" {
		t.Fatalf("a locked note should leave you on the list, got %+v", d)
	}
	processDialogChoiceRequest(s, rp, &pb.DialogChoiceRequest{EntityId: ivan.ServerId, Node: "findings", Option: 0})
	if d := rp.currentFrame.Dialog; d == nil || d.Node != "lore1" {
		t.Fatalf("an open note should be shown, got %+v", d)
	}

	rp.currentFrame = &pb.ServerUpdate{}
	s.sendDialogNode(rp, ivan, "ivan", s.dialog("ivan"), "study")
	if !strings.Contains(rp.currentFrame.Dialog.Text, "no Crystal Shards") && !strings.Contains(rp.currentFrame.Dialog.Text, "no shards") {
		t.Fatalf("studying with no shards: %q", rp.currentFrame.Dialog.Text)
	}
}

func TestNoticeBoardRequests(t *testing.T) {
	s, rp, board := hubServer(t)
	clock := time.Date(2026, 11, 20, 9, 0, 0, 0, time.UTC)
	nowFunc = func() time.Time { return clock }
	t.Cleanup(func() { nowFunc = time.Now })

	b := s.requestDefs()
	daily, rotating := b.posted(clock)
	if daily == nil || len(rotating) != b.Rotating || b.Rotating == 0 {
		t.Fatalf("board should post a daily and %d rotating requests: %v %v", b.Rotating, daily, rotating)
	}
	seen := map[string]bool{}
	for _, r := range rotating {
		if seen[r.Id] {
			t.Fatalf("rotating request %s posted twice", r.Id)
		}
		seen[r.Id] = true
	}
	if !processEntityInteractDialog(s, rp, board) {
		t.Fatal("the board should open")
	}
	if d := rp.currentFrame.Dialog; d.Speaker != "Notice Board" || len(d.Options) != 1+b.Rotating+1 {
		t.Fatalf("board lists daily + rotating + leave: %+v", d)
	}

	choose := func(node string, option int32) *pb.Dialog {
		rp.currentFrame = &pb.ServerUpdate{}
		processDialogChoiceRequest(s, rp, &pb.DialogChoiceRequest{EntityId: board.ServerId, Node: node, Option: option})
		return rp.currentFrame.Dialog
	}
	page := choose("board", 0)
	if page == nil || page.Node != "req:"+daily.Id || page.Options[0].Label != "Hand it in" {
		t.Fatalf("daily request page: %+v", page)
	}
	if got := choose(page.Node, 0); !strings.Contains(got.Text, "You still need") {
		t.Fatalf("handing in without the items: %q", got.Text)
	}
	if len(rp.Inventory) != 0 {
		t.Fatalf("a failed hand-in should give nothing: %+v", rp.Inventory)
	}
	for _, w := range parseLoot(daily.Want) {
		rp.addInventoryItem(w.Item, w.Count)
	}
	choose("hand:"+daily.Id, 0) // back to the board
	choose("board", 0)
	if got := choose(page.Node, 0); !strings.Contains(got.Text, "Handed over") || !strings.Contains(got.Text, "Got") {
		t.Fatalf("handing in with the items: %q", got.Text)
	}
	for _, r := range parseLoot(daily.Reward) {
		if rp.inventoryCount(r.Item) < r.Count {
			t.Fatalf("reward %s missing: %+v", daily.Reward, rp.Inventory)
		}
	}
	if !s.requestDone(rp, daily.Id) || s.requestState(rp).Completed != 1 {
		t.Fatal("the daily request should be done")
	}
	choose("hand:"+daily.Id, 0)
	if got := choose("board", 0); got.Options[0].Label == "Hand it in" {
		t.Fatal("a done request should not offer a hand-in")
	}

	// Saved with the profile, and still done after a reconnect.
	back := &RemotePlayer{Username: rp.Username, persistent: true}
	if !s.loadProfile(back) || !s.requestDone(back, daily.Id) {
		t.Fatal("done requests should survive a reconnect")
	}

	// A new rotation keeps the daily done; the next day frees it.
	clock = clock.Add(time.Duration(b.RotationHours) * time.Hour)
	if !s.requestDone(rp, daily.Id) {
		t.Fatal("the daily stays done for the rest of the day")
	}
	clock = clock.Add(24 * time.Hour)
	if s.requestDone(rp, daily.Id) {
		t.Fatal("the next day's board is fresh")
	}
}

// processEntityInteractDialog opens ent's board dialog the way the
// interact key does for an entity with dialog "@requests".
func processEntityInteractDialog(s *serverInterface, rp *RemotePlayer, ent *Entity) bool {
	return s.startDialog(rp, ent, requestBoardDialog)
}

// The plaza on isleOfStarting 1.1: the board is used from the paving in
// front of it, and the way from spawn to the portal, the board and the
// paths out stays open around the fountain, benches and lamps.
func TestPlazaBoardAndPaths(t *testing.T) {
	s := tailorServer(t)
	const world, grid = "isleOfStarting_dev_tiled", "1.1.tmj"
	var board *Entity
	for _, e := range s.entitiesOnGrid(world, grid) {
		if e.Definition == "noticeBoard" {
			board = e
		}
	}
	if board == nil {
		t.Fatal("1.1 should have the notice board")
	}
	rp := playerOn(s, grid, board.X, board.Y+16)
	if !processEntityInteract(s, rp, board.ServerId) || rp.currentFrame.Dialog == nil || rp.currentFrame.Dialog.Speaker != "Notice Board" {
		t.Fatalf("using the board should open it: %+v", rp.currentFrame.Dialog)
	}

	type pos struct{ x, y int32 }
	spawn := pos{7 * 16, 7 * 16}
	seen := map[pos]bool{spawn: true}
	q := []pos{spawn}
	for len(q) > 0 {
		p := q[0]
		q = q[1:]
		for _, d := range []pos{{2, 0}, {-2, 0}, {0, 2}, {0, -2}} {
			n := pos{p.x + d.x, p.y + d.y}
			if n.x < 0 || n.y < 0 || n.x > 15*16 || n.y > 15*16 || seen[n] || !s.isTraversableAt(rp, n.x, n.y) {
				continue
			}
			seen[n] = true
			q = append(q, n)
		}
	}
	portal := isleRiftPortal(t, s)
	for name, want := range map[string]pos{
		"the portal": {portal.X, portal.Y}, "the board's front": {board.X, board.Y + 16},
		"the east path": {15 * 16, 7 * 16}, "the south path": {10 * 16, 11 * 16}, "the north gap": {8 * 16, 0},
	} {
		if !seen[want] {
			t.Errorf("%s at (%d,%d) cannot be reached from spawn", name, want.y/16, want.x/16)
		}
	}
}
