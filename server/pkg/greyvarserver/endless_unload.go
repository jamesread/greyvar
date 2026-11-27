package greyvarserver

// Unloading endless maps nobody is near (endless.go): every generated map
// used to stay live, with its entities, for the server's lifetime, so a
// long exploration grew memory and every entity loop without bound. Maps
// further than endlessUnloadRadius (in maps, either way) from every player
// in their world are taken down now and then: their entities go, and the
// map leaves the world (its tiles stay saved in the state dir, as they were
// written). Coming back, growEndless reads it back from there like any
// saved map; what changes on a map is saved apart from it (broken rocks,
// machines, crops, planted trees), so it returns as it was left.

import (
	"sort"
	"time"

	"github.com/jamesread/greyvar/server/pkg/worlds"
	log "github.com/sirupsen/logrus"
)

const (
	// endlessUnloadRadius: well beyond what players see (camera.go
	// viewRadius 2) and what is prefetched (endlessPrefetch 2), so maps are
	// never unloaded and remade as someone walks back and forth.
	endlessUnloadRadius = endlessPrefetch + 2
	endlessUnloadEvery  = 5 * time.Second
)

// unloadFarEndlessMaps takes down the endless maps nobody is near (each
// frame; it looks every endlessUnloadEvery).
func (s *serverInterface) unloadFarEndlessMaps(now time.Time) {
	if len(s.endless) == 0 || now.Sub(s.endlessUnloadedAt) < endlessUnloadEvery {
		return
	}
	s.endlessUnloadedAt = now
	for id, ew := range s.endless {
		world := s.loadedWorlds[id]
		if world == nil {
			continue
		}
		var near [][2]int
		for _, p := range s.remotePlayers {
			if p.CurrentWorldId != id {
				continue
			}
			if r, c, ok := worlds.ParseGridCoords(p.CurrentGridId); ok {
				near = append(near, [2]int{r, c})
			}
		}
		var far []string
		for name := range world.Grids {
			r, c, ok := worlds.ParseGridCoords(name)
			if !ok || ew.pending[name] {
				continue
			}
			close := false
			for _, n := range near {
				close = close || max(absInt(r-n[0]), absInt(c-n[1])) <= endlessUnloadRadius
			}
			if !close {
				far = append(far, name)
			}
		}
		sort.Strings(far)
		for _, name := range far {
			s.unloadEndlessMap(world, name)
		}
		if len(far) > 0 {
			log.WithFields(log.Fields{"world": id, "unloaded": len(far), "live": len(world.Grids)}).Info("Endless world: unloaded maps nobody is near")
		}
	}
}

// unloadEndlessMap takes one map out of the world, with its entities.
func (s *serverInterface) unloadEndlessMap(world *worlds.World, name string) {
	for id, ent := range s.entityInstances {
		if ent != nil && ent.WorldId == world.ID && ent.GridId == name && !s.isPlayerEntity(ent) {
			s.despawnEntity(id)
		}
	}
	delete(world.Grids, name)
	maps := world.Definition.Maps[:0]
	for _, m := range world.Definition.Maps {
		if m.FileName != name {
			maps = append(maps, m)
		}
	}
	world.Definition.Maps = maps
}

func absInt(v int) int {
	if v < 0 {
		return -v
	}
	return v
}
