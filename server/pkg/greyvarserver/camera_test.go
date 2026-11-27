package greyvarserver

import (
	"testing"

	pb "github.com/jamesread/greyvar/server/gen/greyvarprotocol"
)

func TestCameraModeFromEnv(t *testing.T) {
	for v, want := range map[string]string{"": cameraContinuousPan, "map-pan": cameraMapPan, "continuous-pan": cameraContinuousPan, "continious-pan": cameraContinuousPan, "nonsense": cameraContinuousPan} {
		t.Setenv("CAMERA_MODE", v)
		if got := cameraModeFromEnv(); got != want {
			t.Errorf("CAMERA_MODE=%q: %s, want %s", v, got, want)
		}
	}
}

func spawnsByDef(rp *RemotePlayer) map[string]*pb.EntitySpawn {
	out := map[string]*pb.EntitySpawn{}
	for _, sp := range rp.currentFrame.EntitySpawns {
		out[sp.Definition] = sp
	}
	return out
}

func TestContinuousPanShowsNeighbouringMaps(t *testing.T) {
	s := tailorServer(t)
	s.cameraMode = cameraContinuousPan
	rp := playerOnFor(s, "p-cam1") // on 1.1, the plaza
	rp.KnownEntities = map[int64]*Entity{}

	g := generateGridUpdate(s, rp)
	offsets := map[string][2]int32{}
	for _, n := range g.Neighbours {
		offsets[n.Grid.GridId] = [2]int32{n.OffsetX, n.OffsetY}
		if len(n.Grid.Neighbours) != 0 || len(n.Grid.Layers) == 0 {
			t.Errorf("%s: a neighbour has its tiles and no neighbours of its own", n.Grid.GridId)
		}
	}
	for id, want := range map[string][2]int32{"1.0.tmj": {-256, 0}, "1.2.tmj": {256, 0}, "0.1.tmj": {0, -256}, "2.1.tmj": {0, 256}, "0.0.tmj": {-256, -256}} {
		if offsets[id] != want {
			t.Errorf("%s at %v, want %v (all: %v)", id, offsets[id], want, offsets)
		}
	}
	if _, ok := offsets["1.1.debugCave.tmj"]; ok {
		t.Error("interiors are not neighbours")
	}

	// Entities next door come shifted into the plaza's coordinates.
	frameSpawnEntities(s, rp)
	depot := entityOn(t, s, "1.0.tmj", "depot")
	sp := spawnsByDef(rp)["depot"]
	if sp == nil || sp.X != depot.X-256 || sp.Y != depot.Y {
		t.Fatalf("the depot on 1.0 should show at x-256: %+v vs (%d,%d)", sp, depot.X, depot.Y)
	}
	frameEntityPositions(s, rp)
	for _, pos := range rp.currentFrame.EntityPositions {
		if pos.EntityId == depot.ServerId && pos.X != depot.X-256 {
			t.Fatalf("positions are shifted too: %d", pos.X)
		}
	}
	// A state change next door reaches this player.
	rp.currentFrame = &pb.ServerUpdate{}
	lever := &Entity{ServerId: s.nextEntityId(), Definition: "lever", State: "a", WorldId: rp.CurrentWorldId, GridId: "1.2.tmj"}
	s.entityInstances[lever.ServerId] = lever
	rp.KnownEntities[lever.ServerId] = lever
	s.setEntityState(lever, "b")
	if len(rp.currentFrame.EntityStateChanges) != 1 {
		t.Fatal("state changes on a neighbouring map are sent")
	}
	// Something that leaves for a map out of sight goes.
	rp.currentFrame = &pb.ServerUpdate{}
	lever.GridId = "1.1.debugCave.tmj"
	frameSpawnEntities(s, rp)
	if _, known := rp.KnownEntities[lever.ServerId]; known || len(rp.PendingDespawns) == 0 {
		t.Fatal("out of sight: despawned")
	}

	// Inside a house: just the house.
	rp.CurrentGridId, rp.Entity.GridId = "1.2.salon.tmj", "1.2.salon.tmj"
	if g := generateGridUpdate(s, rp); len(g.Neighbours) != 0 {
		t.Fatal("interiors show alone")
	}
}

func TestMapPanIsUnchanged(t *testing.T) {
	s := tailorServer(t)
	rp := playerOnFor(s, "p-cam2")
	rp.KnownEntities = map[int64]*Entity{}
	if g := generateGridUpdate(s, rp); len(g.Neighbours) != 0 {
		t.Fatal("map-pan sends one map")
	}
	frameSpawnEntities(s, rp)
	if spawnsByDef(rp)["depot"] != nil {
		t.Fatal("map-pan doesn't show the next map's entities")
	}
}

// Walking east across the plaza's edge in continuous-pan: the world
// position goes up by one step per move, with no jump at the seam; the map
// changes when the centre crosses, entities stay known, and maps already
// sent come as cached stubs.
func TestContinuousPanSeamIsSmooth(t *testing.T) {
	s := tailorServer(t)
	s.cameraMode = cameraContinuousPan
	rp := playerOnFor(s, "p-seam")
	rp.Entity.X, rp.Entity.Y = 226, 118
	rp.KnownEntities = map[int64]*Entity{}
	g0 := generateGridUpdate(s, rp)
	if g0.OriginX != 256 || g0.OriginY != 256 {
		t.Fatalf("1.1's world origin: %d,%d", g0.OriginX, g0.OriginY)
	}
	frameSpawnEntities(s, rp)
	known := len(rp.KnownEntities)

	worldX := func() int32 { ox, _ := s.worldOrigin(rp.CurrentWorldId, rp.CurrentGridId); return ox + rp.Entity.X }
	last := worldX()
	crossedAt := int32(-1)
	for i := 0; i < 20; i++ {
		s.frameTime += 70_000_000
		processMoveRequest(s, rp, &pb.MoveRequest{X: 1})
		now := worldX()
		if now-last != int32(DISTANCE_PER_REQUEST) {
			t.Fatalf("move %d: world x %d -> %d on %s (x=%d)", i, last, now, rp.CurrentGridId, rp.Entity.X)
		}
		last = now
		if rp.CurrentGridId == "1.2.tmj" && crossedAt < 0 {
			crossedAt = rp.Entity.X
		}
	}
	if crossedAt < -entitySizePx/2 || crossedAt > 0 {
		t.Fatalf("the map should change as the centre crosses (x just below 0), got %d", crossedAt)
	}
	if !rp.keepKnownEntities || !rp.NeedsGridUpdate {
		t.Fatal("a crossing keeps the entities")
	}
	frameGridUpdates(s, rp)
	if len(rp.KnownEntities) < known/2 {
		t.Fatalf("known entities kept over the seam: %d of %d", len(rp.KnownEntities), known)
	}
	g := rp.currentFrame.Grid
	cached := 0
	for _, n := range g.Neighbours {
		if n.Cached {
			cached++
		}
	}
	if g.OriginX != 512 || cached < 4 {
		t.Fatalf("1.2 at 512 with the maps already sent cached: origin %d, %d cached", g.OriginX, cached)
	}
	// Walking back crosses back at the same line.
	for i := 0; i < 20 && rp.CurrentGridId == "1.2.tmj"; i++ {
		s.frameTime += 70_000_000
		processMoveRequest(s, rp, &pb.MoveRequest{X: -1})
	}
	if rp.CurrentGridId != "1.1.tmj" || rp.Entity.X < 240 {
		t.Fatalf("back on 1.1 at its east edge: %s x=%d", rp.CurrentGridId, rp.Entity.X)
	}
}

// A neighbour sent before goes as its id only (the client has it), unless
// its tiles changed since (a crop planted there): then it is sent again, as
// tile changes reach only the players on that map.
func TestChangedNeighbourIsSentAgain(t *testing.T) {
	s := tailorServer(t)
	s.cameraMode = cameraContinuousPan
	rp := playerOnFor(s, "p-cam-stale") // on 1.1
	cached := func() map[string]bool {
		out := map[string]bool{}
		for _, n := range generateGridUpdate(s, rp).Neighbours {
			out[n.Grid.GridId] = n.Cached
		}
		return out
	}
	if c := cached(); c["1.0.tmj"] {
		t.Fatal("first time: sent in full")
	}
	if c := cached(); !c["1.0.tmj"] || !c["1.2.tmj"] {
		t.Fatalf("then cached: %v", c)
	}
	s.touchGrid(rp.CurrentWorldId, "1.0.tmj")
	if c := cached(); c["1.0.tmj"] || !c["1.2.tmj"] {
		t.Fatalf("changed since: sent again, the rest cached: %v", c)
	}
}

// The ring of maps shown goes two out, nearest first.
func TestViewRing(t *testing.T) {
	if len(viewRing) != 24 {
		t.Fatalf("5x5 less the middle: %d", len(viewRing))
	}
	for i, d := range viewRing {
		if r := max(abs(d[0]), abs(d[1])); (i < 8) != (r == 1) {
			t.Fatalf("%d: %v out of order", i, d)
		}
	}
}
