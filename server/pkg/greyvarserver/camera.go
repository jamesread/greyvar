package greyvarserver

// Camera modes (CAMERA_MODE):
//
//	continuous-pan  (default) the camera stays centred on the player and the
//	                maps around the current one are drawn around it, so the
//	                world reads as one map; walking off an edge re-centres
//	                seamlessly.
//	map-pan         the client shows one map at a time; walking off an edge
//	                scrolls to the next map.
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

	"github.com/jamesread/greyvar/datlib/gridfiles"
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
	case cameraMapPan:
		return cameraMapPan
	case "", cameraContinuousPan, "continious-pan", "continuous":
		return cameraContinuousPan
	}
	log.Warnf("Unknown CAMERA_MODE %q: using %s", v, cameraContinuousPan)
	return cameraContinuousPan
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

// viewRadius is how many maps out from the player's map are shown in
// continuous-pan: two, so a view up to 512px either side of the player
// (whatever their spot on their map) never runs past the maps sent. The
// client keeps its zoom within that (webclient camera/zoom.js
// minZoomForView).
const viewRadius = 2

// visibleGrids is the player's grid and, in continuous-pan, the outdoor
// maps around it (viewRadius out, nearest first).
func (s *serverInterface) visibleGrids(p *RemotePlayer) []visibleGrid {
	out := []visibleGrid{{gridId: p.CurrentGridId}}
	if !s.continuousPan() || !outdoorGrid(p.CurrentGridId) {
		return out
	}
	world := s.loadedWorlds[p.CurrentWorldId]
	if world == nil {
		return out
	}
	for _, d := range viewRing {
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

// viewRing is every (row, col) step within viewRadius but (0, 0), the
// nearest first (the 3x3 ring, then the next).
var viewRing = func() [][2]int {
	var out [][2]int
	for r := 1; r <= viewRadius; r++ {
		for dr := -r; dr <= r; dr++ {
			for dc := -r; dc <= r; dc++ {
				if max(abs(dr), abs(dc)) == r {
					out = append(out, [2]int{dr, dc})
				}
			}
		}
	}
	return out
}()

func abs(v int) int {
	if v < 0 {
		return -v
	}
	return v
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

// traversableAcross is isTraversableOnGrid for continuous-pan on an
// outdoor map: the player may stand across an edge (x from -15 to width-1),
// each part of their box colliding with the map it is over. A missing,
// locked or indoor neighbour is a wall. This is what lets the map change
// at the seam without a jump (crossSeam).
func (s *serverInterface) traversableAcross(worldId, gridId string, grid *gridfiles.Grid, x, y int32) bool {
	w, h, _, _ := gridPixelBounds(grid)
	if x <= -entitySizePx || y <= -entitySizePx || x >= w || y >= h {
		return false
	}
	world := s.loadedWorlds[worldId]
	hb := playerHitbox
	floorDiv := func(a, b int32) int32 {
		q := a / b
		if a%b != 0 && a < 0 {
			q--
		}
		return q
	}
	minRow, maxRow := floorDiv(y+hb.Y, tileSizePx), floorDiv(y+hb.Y+hb.H-1, tileSizePx)
	minCol, maxCol := floorDiv(x+hb.X, tileSizePx), floorDiv(x+hb.X+hb.W-1, tileSizePx)
	rows, cols := int32(grid.RowCount), int32(grid.ColCount)
	for row := minRow; row <= maxRow; row++ {
		for col := minCol; col <= maxCol; col++ {
			dRow, dCol := int32(0), int32(0)
			if row < 0 {
				dRow = -1
			} else if row >= rows {
				dRow = 1
			}
			if col < 0 {
				dCol = -1
			} else if col >= cols {
				dCol = 1
			}
			g, gid := grid, gridId
			if dRow != 0 || dCol != 0 {
				if world == nil {
					return false
				}
				id, ok := worlds.AdjacentGridId(world, gridId, int(dRow), int(dCol))
				if !ok || !outdoorGrid(id) || s.gridLocked(worldId, id) != "" {
					return false
				}
				g, gid = world.Grids[id], id
				if g == nil || int32(g.RowCount) != rows || int32(g.ColCount) != cols {
					return false
				}
			}
			_ = gid
			lr, lc := row-dRow*rows, col-dCol*cols
			tile := s.tileAtGridCell(g, uint32(lr), uint32(lc))
			// The neighbour's tile, with the player in its coordinates.
			if tileBlocksEntity(tile, uint32(lr), uint32(lc), x-dCol*cols*tileSizePx, y-dRow*rows*tileSizePx) {
				return false
			}
		}
	}
	return true
}

// lockedSeamMessage (continuous-pan): a step blocked at a map's edge by a
// neighbour still closed by a project (traversableAcross makes it a wall)
// says why, as map-pan's edge transition does.
func (s *serverInterface) lockedSeamMessage(rp *RemotePlayer, x, y int32) {
	grid := s.gridForPlayer(rp)
	world := s.worldForPlayer(rp)
	if grid == nil || world == nil || !outdoorGrid(rp.CurrentGridId) {
		return
	}
	w, h, _, _ := gridPixelBounds(grid)
	hb := playerHitbox
	dRow, dCol := 0, 0
	switch {
	case x+hb.X < 0:
		dCol = -1
	case x+hb.X+hb.W > w:
		dCol = 1
	}
	switch {
	case y+hb.Y < 0:
		dRow = -1
	case y+hb.Y+hb.H > h:
		dRow = 1
	}
	if dRow == 0 && dCol == 0 {
		return
	}
	id, ok := worlds.AdjacentGridId(world, rp.CurrentGridId, dRow, dCol)
	if !ok {
		return
	}
	if msg := s.gridLocked(rp.CurrentWorldId, id); msg != "" {
		rp.PendingHudMessage = &msg
		rp.PendingHudEntityId = 0
	}
}

// crossSeam (continuous-pan): once the player's centre is over the next
// map, they move onto it at exactly the same spot in its coordinates, so
// nothing on screen moves.
func (s *serverInterface) crossSeam(rp *RemotePlayer) bool {
	grid := s.gridForPlayer(rp)
	world := s.worldForPlayer(rp)
	if grid == nil || world == nil || !outdoorGrid(rp.CurrentGridId) {
		return false
	}
	w, h, _, _ := gridPixelBounds(grid)
	cx, cy := rp.Entity.X+entitySizePx/2, rp.Entity.Y+entitySizePx/2
	dRow, dCol := 0, 0
	switch {
	case cx < 0:
		dCol = -1
	case cx >= w:
		dCol = 1
	}
	switch {
	case cy < 0:
		dRow = -1
	case cy >= h:
		dRow = 1
	}
	if dRow == 0 && dCol == 0 {
		return false
	}
	dest, ok := worlds.AdjacentGridId(world, rp.CurrentGridId, dRow, dCol)
	if !ok {
		return false
	}
	return s.crossToGrid(rp, dest, rp.Entity.X-int32(dCol)*w, rp.Entity.Y-int32(dRow)*h)
}

// worldOrigin is a grid's top-left in the world layout (continuous-pan
// clients place maps and entities by it).
func (s *serverInterface) worldOrigin(worldId, gridId string) (int32, int32) {
	world := s.loadedWorlds[worldId]
	if world == nil {
		return 0, 0
	}
	pl, ok := worlds.PlacementForGrid(world, gridId)
	if !ok {
		return 0, 0
	}
	return int32(pl.X), int32(pl.Y)
}

// crossToGrid is continuous-pan's change of map at a seam: the player keeps
// their exact spot (in the new map's coordinates), the entities they know
// stay known (no despawn and respawn), and the client keeps what it drew.
func (s *serverInterface) crossToGrid(rp *RemotePlayer, destId string, x, y int32) bool {
	if msg := s.gridLocked(rp.CurrentWorldId, destId); msg != "" {
		rp.PendingHudMessage = &msg
		rp.PendingHudEntityId = 0
		return false
	}
	world := s.worldForPlayer(rp)
	if world == nil || world.Grids[destId] == nil {
		return false
	}
	from := rp.CurrentGridId
	dx, dy, _ := worlds.ScrollDeltaBetween(world, from, destId)
	rp.PendingGridTransition = &GridTransitionInfo{FromGridId: from, ScrollDeltaX: dx, ScrollDeltaY: dy}
	rp.CurrentGridId = destId
	rp.Entity.GridId = destId
	rp.Entity.X, rp.Entity.Y = x, y
	rp.NeedsGridUpdate = true
	rp.keepKnownEntities = true
	clearSignHud(rp)
	rp.ActiveEntityIds = make(map[int64]bool)
	log.WithFields(log.Fields{"player": rp.Username, "fromGrid": from, "toGrid": destId, "x": x, "y": y}).Info("Player crossed a map seam")
	return true
}
