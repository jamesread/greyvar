package greyvarserver

import (
	"path/filepath"
	"testing"

	pb "github.com/jamesread/greyvar/server/gen/greyvarprotocol"
)

// The village: from 1.2's houses a lane runs south into 2.2, the craft
// quarter, where the workbench, kiln and forge each stand in their own
// workshop (a door in, the way out back to the door).
func TestVillageLaneAndWorkshops(t *testing.T) {
	dat, _ := filepath.Abs(filepath.Join("..", "..", "dat"))
	res, _ := filepath.Abs(filepath.Join("..", "..", "..", "res"))
	t.Setenv("GREYVAR_DAT_DIR", dat)
	t.Setenv("GREYVAR_RES_DIR", res)
	t.Setenv("GREYVAR_STATE_DIR", t.TempDir())
	t.Setenv("GREYVAR_WORLD", "isleOfStarting_dev_tiled")
	s := newTestServer(t)
	const world = "isleOfStarting_dev_tiled"
	player := &Entity{ServerId: s.nextEntityId(), Definition: "player", WorldId: world, State: "idle"}
	s.entityInstances[player.ServerId] = player
	rp := &RemotePlayer{Username: "guest", Entity: player, CurrentWorldId: world,
		KnownEntities: map[int64]*Entity{}, KnownEntdefs: map[string]bool{}, currentFrame: &pb.ServerUpdate{}}
	s.remotePlayers = map[string]*RemotePlayer{"guest": rp}
	place := func(grid string, col, row int32) {
		rp.CurrentGridId, player.GridId = grid, grid
		player.X, player.Y = col*16, row*16
	}
	walk := func(dy int32, steps int) {
		from := rp.CurrentGridId
		for i := 0; i < steps && rp.CurrentGridId == from; i++ {
			s.frameTime += 70_000_000
			processMoveRequest(s, rp, &pb.MoveRequest{X: 0, Y: dy})
		}
	}

	// Down the lane from 1.2 into 2.2.
	place("1.2.tmj", 7, 12)
	walk(+1, 30)
	if rp.CurrentGridId != "2.2.tmj" {
		t.Fatalf("the lane should lead south into 2.2, still on %s at (%d,%d)", rp.CurrentGridId, player.X, player.Y)
	}

	for _, w := range []struct {
		house, station string
		col, row       int32 // the cell in front of its door on 2.2
	}{
		{"2.2.carpentry.tmj", "workbench", 3, 7},
		{"2.2.pottery.tmj", "kiln", 11, 7},
		{"2.2.smithy.tmj", "forge", 7, 15},
	} {
		place("2.2.tmj", w.col, w.row)
		walk(-1, 12)
		if rp.CurrentGridId != w.house {
			t.Fatalf("%s: walking into its door should go inside, on %s at (%d,%d)", w.house, rp.CurrentGridId, player.X/16, player.Y/16)
		}
		station := entityOn(t, s, w.house, w.station)
		player.X, player.Y = station.X, station.Y+16 // in front of it, facing it
		rp.faceX, rp.faceY = 0, -1
		rp.NeedsGridUpdate = false // the next frame sends the inside
		if h := s.useHint(rp); h.Label != "Craft" || h.EntityId != station.ServerId {
			t.Fatalf("%s: by the %s: %+v", w.house, w.station, h)
		}
		// Back out through the doorway (from just inside it).
		player.X, player.Y = 6*16, 10*16
		walk(+1, 12)
		if rp.CurrentGridId != "2.2.tmj" || player.X != w.col*16 || player.Y != w.row*16 {
			t.Fatalf("%s: walking out should put you in front of its door (%d,%d), got %s (%d,%d)",
				w.house, w.col, w.row, rp.CurrentGridId, player.X/16, player.Y/16)
		}
	}
}

// The island tapers into the sea: east of the village (where the town wall
// was) the land runs on onto 1.3 and 2.3, and south of the smithy onto
// 3.2's beach; past them is sea.
func TestIslandShoreRunsOn(t *testing.T) {
	dat, _ := filepath.Abs(filepath.Join("..", "..", "dat"))
	res, _ := filepath.Abs(filepath.Join("..", "..", "..", "res"))
	t.Setenv("GREYVAR_DAT_DIR", dat)
	t.Setenv("GREYVAR_RES_DIR", res)
	t.Setenv("GREYVAR_STATE_DIR", t.TempDir())
	t.Setenv("GREYVAR_WORLD", "isleOfStarting_dev_tiled")
	s := newTestServer(t)
	const world = "isleOfStarting_dev_tiled"
	for _, w := range []struct {
		from     string
		col, row int32
		dx, dy   int32
		to       string
	}{
		{"1.2.tmj", 14, 10, 1, 0, "1.3.tmj"},
		{"2.2.tmj", 14, 3, 1, 0, "2.3.tmj"},
		{"2.2.tmj", 4, 15, 0, 1, "3.2.tmj"},
	} {
		player := &Entity{ServerId: s.nextEntityId(), Definition: "player", WorldId: world, State: "idle", GridId: w.from, X: w.col * 16, Y: w.row * 16}
		s.entityInstances[player.ServerId] = player
		rp := &RemotePlayer{Username: "p-" + w.to, Entity: player, CurrentWorldId: world, CurrentGridId: w.from,
			KnownEntities: map[int64]*Entity{}, KnownEntdefs: map[string]bool{}, currentFrame: &pb.ServerUpdate{}}
		s.remotePlayers[rp.Username] = rp
		for i := 0; i < 40 && rp.CurrentGridId == w.from; i++ {
			s.frameTime += 70_000_000
			processMoveRequest(s, rp, &pb.MoveRequest{X: w.dx, Y: w.dy})
		}
		if rp.CurrentGridId != w.to {
			t.Errorf("from %s (%d,%d) heading (%d,%d): should reach %s, stopped on %s at (%d,%d)",
				w.from, w.col, w.row, w.dx, w.dy, w.to, rp.CurrentGridId, player.X, player.Y)
		}
	}
}
