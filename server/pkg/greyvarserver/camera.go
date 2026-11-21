package greyvarserver

// Camera modes (CAMERA_MODE):
//
//	map-pan         (default) the client shows one map at a time; walking
//	                off an edge scrolls to the next map.
//	continuous-pan  the camera stays centred on the player and the maps next
//	                to the current one are drawn around it, so the world reads
//	                as one map; walking off an edge re-centres seamlessly.
//
// In continuous-pan the player still belongs to one grid on the server
// (collision, use, transitions are unchanged); what changes is what they
// are sent: the neighbouring outdoor maps (Grid.neighbours) and the
// entities on them, with positions shifted into the current map's
// coordinates (the map's offset from the world layout, .world file).
// Interiors (e.g. 1.2.salon.tmj) and maps without a place in the layout
// show alone, as before.

import (
	"os"
	"strings"

	"github.com/jamesread/greyvar/server/pkg/worlds"
	log "github.com/sirupsen/logrus"
)

const (
	cameraMapPan        = "map-pan"
	cameraContinuousPan = "continuous-pan"
)

// cameraModeFromEnv reads CAMERA_MODE (accepting the spelling
// "continious-pan" too).
func cameraModeFromEnv() string {
	v := strings.ToLower(strings.TrimSpace(os.Getenv("CAMERA_MODE")))
	switch v {
	case "", cameraMapPan:
		return cameraMapPan
	case cameraContinuousPan, "continious-pan", "continuous":
		return cameraContinuousPan
	}
	log.Warnf("Unknown CAMERA_MODE %q: using %s", v, cameraMapPan)
	return cameraMapPan
}

func (s *serverInterface) continuousPan() bool {
	return s.cameraMode == cameraContinuousPan
}

// visibleGrid is a grid a player sees, and where it sits relative to their
// current grid (pixels).
type visibleGrid struct {
	gridId string
	dx, dy int32
}

// outdoorGrid is a plain row.col map (not an interior like 1.2.salon.tmj).
func outdoorGrid(gridId string) bool {
	stem := strings.TrimSuffix(strings.TrimSuffix(gridId, ".tmj"), ".grid")
	return len(strings.Split(stem, ".")) == 2
}

// visibleGrids is the player's grid and, in continuous-pan, its outdoor
// neighbours (all eight around it).
func (s *serverInterface) visibleGrids(p *RemotePlayer) []visibleGrid {
	out := []visibleGrid{{gridId: p.CurrentGridId}}
	if !s.continuousPan() || !outdoorGrid(p.CurrentGridId) {
		return out
	}
	world := s.loadedWorlds[p.CurrentWorldId]
	if world == nil {
		return out
	}
	for _, d := range [][2]int{{-1, -1}, {-1, 0}, {-1, 1}, {0, -1}, {0, 1}, {1, -1}, {1, 0}, {1, 1}} {
		id, ok := worlds.AdjacentGridId(world, p.CurrentGridId, d[0], d[1])
		if !ok || !outdoorGrid(id) {
			continue
		}
		dx, dy, ok := worlds.ScrollDeltaBetween(world, p.CurrentGridId, id)
		if !ok {
			continue
		}
		out = append(out, visibleGrid{gridId: id, dx: dx, dy: dy})
	}
	return out
}

// seesGrid says whether p is shown what happens on a grid, and its offset.
func (s *serverInterface) seesGrid(p *RemotePlayer, worldId, gridId string) (int32, int32, bool) {
	if p.CurrentWorldId != worldId {
		return 0, 0, false
	}
	if p.CurrentGridId == gridId {
		return 0, 0, true
	}
	if !s.continuousPan() {
		return 0, 0, false
	}
	for _, g := range s.visibleGrids(p) {
		if g.gridId == gridId {
			return g.dx, g.dy, true
		}
	}
	return 0, 0, false
}

// seesEntity: p is shown e (on their grid, or a visible neighbour).
func (s *serverInterface) seesEntity(p *RemotePlayer, e *Entity) bool {
	_, _, ok := s.seesGrid(p, e.WorldId, e.GridId)
	return ok
}

// visibleEntities are the entities p is shown, with their offsets.
func (s *serverInterface) visibleEntities(p *RemotePlayer) []visibleEntity {
	grids := s.visibleGrids(p)
	at := make(map[string]visibleGrid, len(grids))
	for _, g := range grids {
		at[g.gridId] = g
	}
	var out []visibleEntity
	for _, e := range s.entityInstances {
		if e.WorldId != p.CurrentWorldId {
			continue
		}
		if g, ok := at[e.GridId]; ok {
			out = append(out, visibleEntity{e: e, dx: g.dx, dy: g.dy})
		}
	}
	return out
}

type visibleEntity struct {
	e      *Entity
	dx, dy int32
}
