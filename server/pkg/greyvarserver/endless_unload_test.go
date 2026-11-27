package greyvarserver

import (
	"testing"
	"time"

	"github.com/jamesread/greyvar/datlib/gridfiles"
	"github.com/jamesread/greyvar/server/pkg/worlds"
	"github.com/jamesread/greyvar/world-generator/pkg/gridgen"
)

// Maps nobody is near are unloaded (with their entities) and read back from
// the state dir on return; the ones around players stay.
func TestEndlessUnloadsMapsNobodyIsNear(t *testing.T) {
	s := exampleModeServer(t, "exploration")
	rp := explorer(t, s, "p-far")
	world := s.loadedWorlds[exploreWorld]
	entitiesOn := func(grid string) int {
		n := 0
		for _, e := range s.entityInstances {
			if e.WorldId == exploreWorld && e.GridId == grid && !s.isPlayerEntity(e) {
				n++
			}
		}
		return n
	}
	originEntities := entitiesOn(endlessOrigin)
	var origin *gridfiles.Grid = world.Grids[endlessOrigin]

	// Six maps east: the origin is far behind.
	for i := 0; i < 6; i++ {
		walkOff(t, s, rp, 0, 1)
	}
	s.mountEndlessMaps()
	live := len(world.Grids)
	now := time.Now()
	s.unloadFarEndlessMaps(now)
	if world.Grids[endlessOrigin] != nil || entitiesOn(endlessOrigin) != 0 {
		t.Fatal("the origin, six maps behind, should be unloaded with its entities")
	}
	if len(world.Grids) >= live {
		t.Fatalf("maps should have been unloaded: %d live, were %d", len(world.Grids), live)
	}
	for name := range world.Grids {
		mr, mc, _ := worlds.ParseGridCoords(name)
		pr, pc, _ := worlds.ParseGridCoords(rp.CurrentGridId)
		if max(absInt(mr-pr), absInt(mc-pc)) > endlessUnloadRadius {
			t.Fatalf("%s is far from the player and should be gone", name)
		}
	}
	r, c, _ := worlds.ParseGridCoords(rp.CurrentGridId)
	// (ring 1 exists on arrival; ring 2 may still be forming in the background)
	for dr := -1; dr <= 1; dr++ {
		for dc := -1; dc <= 1; dc++ {
			name := gridName(r+dr, c+dc)
			if world.Grids[name] == nil {
				t.Fatalf("%s, near the player, should stay live", name)
			}
		}
	}
	for _, m := range world.Definition.Maps {
		if m.FileName == endlessOrigin {
			t.Fatal("the unloaded map should leave the world's layout too")
		}
	}

	// Not again until it's time.
	s.unloadedCheck(t, now)

	// Back home: it is read back from the state dir, entities and all.
	for i := 0; i < 6; i++ {
		walkOff(t, s, rp, 0, -1)
	}
	if world.Grids[endlessOrigin] == nil || world.Grids[endlessOrigin] == origin {
		t.Fatal("coming back, the origin should be read back (a fresh copy)")
	}
	if got := entitiesOn(endlessOrigin); got != originEntities {
		t.Fatalf("its entities come back: %d, were %d", got, originEntities)
	}
}

func gridName(r, c int) string { return gridgen.MapName(r, c) }

// unloadedCheck: a second look within endlessUnloadEvery does nothing.
func (s *serverInterface) unloadedCheck(t *testing.T, at time.Time) {
	t.Helper()
	before := s.endlessUnloadedAt
	s.unloadFarEndlessMaps(at.Add(endlessUnloadEvery / 2))
	if s.endlessUnloadedAt != before {
		t.Fatal("it looks only every endlessUnloadEvery")
	}
}
