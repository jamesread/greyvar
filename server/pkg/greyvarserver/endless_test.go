package greyvarserver

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	pb "github.com/jamesread/greyvar/server/gen/greyvarprotocol"
	"github.com/jamesread/greyvar/server/pkg/worlds"
	"github.com/jamesread/greyvar/world-generator/pkg/gridgen"
)

const exploreWorld = "endless_exploration"

// explorer is a player standing on the endless world's spawn.
func explorer(t *testing.T, s *serverInterface, name string) *RemotePlayer {
	t.Helper()
	world := s.loadedWorlds[exploreWorld]
	gridId, x, y, ok := worlds.PlayerSpawnLocation(world)
	if !ok || gridId != endlessOrigin {
		t.Fatalf("spawn on the origin map: %q %v", gridId, ok)
	}
	rp := playerOnFor(s, name)
	rp.CurrentWorldId, rp.CurrentGridId = exploreWorld, gridId
	rp.Entity.WorldId, rp.Entity.GridId = exploreWorld, gridId
	rp.Entity.X, rp.Entity.Y = x, y
	// As onConnected does: the first map goes in the connection frame,
	// straight from generateGridUpdate (not frameGridUpdates).
	if g := generateGridUpdate(s, rp); g == nil {
		t.Fatal("no map for a joining player")
	}
	return rp
}

// walkOff moves rp off its map's edge in one direction (dRow, dCol), at
// the first spot along that edge where there is open ground on both sides
// (walking off onto water is refused).
func walkOff(t *testing.T, s *serverInterface, rp *RemotePlayer, dRow, dCol int32) {
	t.Helper()
	grid := s.gridForPlayer(rp)
	_, _, maxX, maxY := gridPixelBounds(grid)
	from := rp.CurrentGridId
	mr := &pb.MoveRequest{X: dCol, Y: dRow}
	crossed := false
	for along := int32(0); along <= max(maxX, maxY) && !crossed; along += 4 {
		x, y := along, along
		switch {
		case dRow < 0:
			y = 0
		case dRow > 0:
			y = maxY
		case dCol < 0:
			x = 0
		default:
			x = maxX
		}
		if x > maxX || y > maxY || !s.isTraversableOnGrid(rp.CurrentWorldId, from, x, y) {
			continue
		}
		rp.Entity.X, rp.Entity.Y = x, y
		crossed = s.tryEdgeTransition(rp, mr, x+dCol*4, y+dRow*4)
	}
	if !crossed {
		t.Fatalf("walking (%d,%d) off %s found no map", dRow, dCol, from)
	}
	rp.currentFrame = &pb.ServerUpdate{}
	frameGridUpdates(s, rp)
	if rp.currentFrame.Grid == nil {
		t.Fatalf("no map sent after walking off %s", from)
	}
}

func TestExplorationModeGrowsTheWorld(t *testing.T) {
	s := exampleModeServer(t, "exploration")
	if s.defaultWorldId != exploreWorld {
		t.Fatalf("players start in the endless world, not %q", s.defaultWorldId)
	}
	generated := map[string]string{}
	s.on("map_generated", func(ev *Event) bool { generated[ev.Grid] = ev.State; return false })
	rp := explorer(t, s, "p-explore1")
	world := s.loadedWorlds[exploreWorld]
	if len(world.Grids) != 9 {
		t.Fatalf("arriving makes the 8 maps around the origin: %d maps", len(world.Grids))
	}
	// Two maps west and two north: into negative coordinates.
	for _, d := range [][2]int32{{0, -1}, {0, -1}, {-1, 0}, {-1, 0}, {1, 0}, {0, 1}} {
		walkOff(t, s, rp, d[0], d[1])
	}
	if rp.CurrentGridId != "-1.-1.tmj" {
		t.Fatalf("ended on %s, want -1.-1.tmj", rp.CurrentGridId)
	}
	if world.Grids["-3.-3.tmj"] == nil || world.Grids["-2.-2.tmj"] == nil {
		t.Fatal("the maps around every map visited exist")
	}
	if dx, dy, ok := worlds.ScrollDeltaBetween(world, "-1.-1.tmj", "-1.0.tmj"); !ok || dx != 256 || dy != 0 {
		t.Fatalf("maps are laid out side by side: %d,%d %v", dx, dy, ok)
	}
	// The origin was made before the listener (at startup); the rest raise it.
	if len(generated) != len(world.Grids)-1 || generated["-3.-3.tmj"] != "new" {
		t.Fatalf("map_generated for each new map: %d events, %d maps", len(generated), len(world.Grids))
	}
	if s.mode.errors != 0 {
		t.Fatalf("script errors: %d", s.mode.errors)
	}
	if err := s.reloadWorld(exploreWorld); err != errEndlessReload {
		t.Fatalf("reloading an endless world is refused: %v", err)
	}
}

// The same world comes back after a restart: seed kept, maps read from disk.
func TestEndlessWorldPersists(t *testing.T) {
	s := exampleModeServer(t, "exploration")
	explorer(t, s, "p-explore2")
	dir := endlessDir(exploreWorld)
	before, err := os.ReadFile(filepath.Join(dir, "1.1.tmj"))
	if err != nil {
		t.Fatal(err)
	}
	seed := s.endless[exploreWorld].seed
	drainEndless(t, s) // the first server's worker is done with the files

	// A second server on the same state directory.
	t.Setenv("GREYVAR_STATE_DIR", filepath.Dir(filepath.Dir(dir)))
	s2 := newTestServer(t)
	t.Cleanup(s2.stopEndlessWorkers)
	if s2.endless[exploreWorld] == nil || s2.endless[exploreWorld].seed != seed {
		t.Fatal("the restarted world keeps its seed")
	}
	explorer(t, s2, "p-explore3")
	after, _ := os.ReadFile(filepath.Join(dir, "1.1.tmj"))
	if string(before) != string(after) {
		t.Fatal("a saved map is read back, not remade")
	}
}

// GDD rules "connected maps" and "no forced failure": from the spawn, a
// player can walk out of the 7x7 maps around it on every side.
func TestMeadowLetsYouWalkAway(t *testing.T) {
	s := exampleModeServer(t, "exploration")
	ew, world := s.endless[exploreWorld], s.loadedWorlds[exploreWorld]
	const r = 3
	for row := -r; row <= r; row++ {
		for col := -r; col <= r; col++ {
			if err := s.ensureEndlessMap(ew, world, row, col); err != nil {
				t.Fatal(err)
			}
		}
	}
	type cell struct{ row, col int } // world cells
	const n = 16
	walkable := func(c cell) bool {
		mr, mc := floorDiv(c.row, n), floorDiv(c.col, n)
		if mr < -r || mr > r || mc < -r || mc > r {
			return false
		}
		grid := gridgen.MapName(mr, mc)
		return s.isTraversableOnGrid(exploreWorld, grid, int32((c.col-mc*n)*16), int32((c.row-mr*n)*16))
	}
	_, x, y, _ := worlds.PlayerSpawnLocation(world)
	start := cell{int(y) / 16, int(x) / 16}
	seen := map[cell]bool{start: true}
	queue := []cell{start}
	edges := map[string]bool{}
	for len(queue) > 0 {
		c := queue[0]
		queue = queue[1:]
		switch {
		case c.row == -r*n:
			edges["north"] = true
		case c.row == (r+1)*n-1:
			edges["south"] = true
		}
		switch {
		case c.col == -r*n:
			edges["west"] = true
		case c.col == (r+1)*n-1:
			edges["east"] = true
		}
		for _, d := range []cell{{-1, 0}, {1, 0}, {0, -1}, {0, 1}} {
			next := cell{c.row + d.row, c.col + d.col}
			if !seen[next] && walkable(next) {
				seen[next] = true
				queue = append(queue, next)
			}
		}
	}
	if len(edges) != 4 {
		t.Fatalf("from the spawn you can reach only %v of the region's edges (%d cells)", edges, len(seen))
	}
}

func floorDiv(a, b int) int {
	q := a / b
	if a%b != 0 && (a < 0) != (b < 0) {
		q--
	}
	return q
}

// The script counts each player's maps in their Quests menu and greets
// whoever first walks onto a newly made map.
func TestExplorationTally(t *testing.T) {
	s := exampleModeServer(t, "exploration")
	rp := explorer(t, s, "p-explore4")
	s.publish(&Event{Name: "player_join", Player: rp})
	if got := questLine(rp, "explore"); got != "Explore > Maps explored: 0" {
		t.Fatalf("on join: %q", got)
	}
	enter := func(grid string) {
		rp.PendingHudMessage = nil
		s.publish(&Event{Name: "player_enter_grid", Player: rp, World: exploreWorld, Grid: grid})
	}
	enter("0.0.tmj")
	enter("0.1.tmj")
	if rp.PendingHudMessage == nil || *rp.PendingHudMessage != "You are the first to set foot here." {
		t.Fatalf("first onto a new map: %v", rp.PendingHudMessage)
	}
	enter("0.1.tmj") // again: no double count
	if got := questLine(rp, "explore"); got != "Explore > Maps explored: 2" {
		t.Fatalf("after two maps: %q", got)
	}
	if s.mode.errors != 0 {
		t.Fatalf("script errors: %d", s.mode.errors)
	}
}

// How long making one endless map live takes on the frame loop (generate,
// write, read back, mount): the cost of each map growEndless adds.
func BenchmarkEnsureEndlessMap(b *testing.B) {
	dat, _ := filepath.Abs(filepath.Join("..", "..", "dat"))
	res, _ := filepath.Abs(filepath.Join("..", "..", "..", "res"))
	modes, _ := filepath.Abs(filepath.Join("..", "..", "dat", "modes"))
	for k, v := range map[string]string{
		"GREYVAR_DAT_DIR": dat, "GREYVAR_RES_DIR": res, "GREYVAR_STATE_DIR": b.TempDir(),
		"GREYVAR_WORLD": "isleOfStarting_dev_tiled", "GREYVAR_MODES_DIR": modes, "GREYVAR_GAME_MODE": "exploration",
	} {
		b.Setenv(k, v)
	}
	s := newTestServer(b)
	b.Cleanup(s.stopEndlessWorkers)
	ew, world := s.endless[exploreWorld], s.loadedWorlds[exploreWorld]
	b.Run("generate", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			if err := s.ensureEndlessMap(ew, world, 100+i, 0); err != nil {
				b.Fatal(err)
			}
		}
	})
	b.Run("saved", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			name := gridgen.MapName(100+i%50, 0)
			s.purgeEndlessGridForBench(world, name)
			if err := s.ensureEndlessMap(ew, world, 100+i%50, 0); err != nil {
				b.Fatal(err)
			}
		}
	})
}

// purgeEndlessGridForBench forgets a live map so it is read back from disk.
func (s *serverInterface) purgeEndlessGridForBench(world *worlds.World, name string) {
	delete(world.Grids, name)
	for id, e := range s.entityInstances {
		if e.WorldId == world.ID && e.GridId == name {
			delete(s.entityInstances, id)
		}
	}
}

// drainEndless waits until the background worker has nothing in hand and
// everything it prepared is mounted.
func drainEndless(t *testing.T, s *serverInterface) {
	t.Helper()
	ew, world := s.endless[exploreWorld], s.loadedWorlds[exploreWorld]
	deadline := time.Now().Add(10 * time.Second)
	for len(ew.pending) > 0 {
		if time.Now().After(deadline) {
			t.Fatalf("background maps not ready: %d pending", len(ew.pending))
		}
		s.mountPreparedEndless(ew, world, true)
	}
}

// The ring beyond a player's neighbours is prepared in the background, so
// crossing into it makes nothing on the frame loop.
func TestEndlessPrefetchKeepsCrossingsOffTheFrameLoop(t *testing.T) {
	s := exampleModeServer(t, "exploration")
	rp := explorer(t, s, "p-explore5")
	ew, world := s.endless[exploreWorld], s.loadedWorlds[exploreWorld]
	drainEndless(t, s)
	if len(world.Grids) != 25 {
		t.Fatalf("the 5x5 round the origin is ready: %d maps", len(world.Grids))
	}
	ew.syncMade = 0
	walkOff(t, s, rp, 0, 1)
	walkOff(t, s, rp, 1, 0)
	if ew.syncMade != 0 {
		t.Fatalf("crossings made %d maps on the frame loop", ew.syncMade)
	}
}
