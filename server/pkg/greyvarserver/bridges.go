package greyvarserver

// Broken bridges (res/sprites/bridges): map tiles with a whole counterpart
// (tile property repaired; gridfiles Tile.Repaired) block until the repair
// project for their map is done. A project lists the maps it repairs
// (dat/unlocks.yml `repairs`); using a broken tile there opens that
// project, and once it is done every broken tile on those maps is swapped
// for its whole one: live for the players there, and again whenever the
// world is loaded (after a restart).

import (
	"slices"

	pb "github.com/jamesread/greyvar/server/gen/greyvarprotocol"
)

// repairProjectFor is the project that repairs the broken tiles of a map, "".
func (s *serverInterface) repairProjectFor(worldId, gridId string) string {
	for _, name := range s.sortedUnlockNames() {
		u := s.unlockDefs()[name]
		if u.World == worldId && slices.Contains(u.Repairs, gridId) {
			return name
		}
	}
	return ""
}

func (s *serverInterface) sortedUnlockNames() []string {
	names := make([]string, 0, len(s.unlockDefs()))
	for name := range s.unlockDefs() {
		names = append(names, name)
	}
	slices.Sort(names)
	return names
}

// brokenAt reports whether any layer of the player's map has a broken tile
// at a cell.
func (s *serverInterface) brokenAt(rp *RemotePlayer, row, col uint32) bool {
	grid := s.gridForPlayer(rp)
	if grid == nil || row >= grid.RowCount || col >= grid.ColCount {
		return false
	}
	for _, l := range grid.Layers {
		if t := l.TileAt(row, col); t != nil && t.Repaired != nil {
			return true
		}
	}
	return false
}

// brokenBridgeProject is the project to open for the faced cell: a broken
// tile in reach, on a map a project repairs. "" otherwise.
func (s *serverInterface) brokenBridgeProject(rp *RemotePlayer, row, col uint32) string {
	if rp.Entity == nil || !cellInReach(rp.Entity, row, col) || !s.brokenAt(rp, row, col) {
		return ""
	}
	return s.repairProjectFor(rp.CurrentWorldId, rp.CurrentGridId)
}

// tryBrokenBridge opens the repair project when rp uses a broken tile.
func (s *serverInterface) tryBrokenBridge(rp *RemotePlayer, row, col uint32) bool {
	name := s.brokenBridgeProject(rp, row, col)
	if name == "" {
		return false
	}
	return s.startCellDialog(rp, row, col, projectDialogPrefix+name)
}

// brokenBridgeBump: walking into a broken tile says why it won't carry you
// (the project's `blocked`), until it is repaired.
func (s *serverInterface) brokenBridgeBump(rp *RemotePlayer) {
	row, col := facedCellOf(rp)
	name := s.brokenBridgeProject(rp, row, col)
	if name == "" {
		return
	}
	if msg := s.unlockDefs()[name].Blocked; msg != "" {
		rp.PendingHudMessage = &msg
		rp.PendingHudEntityId = 0
	}
}

// brokenBridgeUseLabel: "Repair" when facing a broken tile of a project.
func (s *serverInterface) brokenBridgeUseLabel(rp *RemotePlayer) string {
	row, col := facedCellOf(rp)
	if s.brokenBridgeProject(rp, row, col) == "" {
		return ""
	}
	return "Repair"
}

// repairGrids swaps every broken tile on a project's maps for its whole one,
// telling the players there when live.
func (s *serverInterface) repairGrids(name string, live bool) int {
	u := s.unlockDefs()[name]
	if u == nil {
		return 0
	}
	repaired := 0
	for _, gridId := range u.Repairs {
		grid := s.gridById(u.World, gridId)
		if grid == nil {
			continue
		}
		var changes []*pb.TileChange
		for li, l := range grid.Layers {
			for row, cols := range l.Tiles {
				for col, t := range cols {
					if t == nil || t.Repaired == nil {
						continue
					}
					whole := grid.RepairAt(li, row, col)
					if whole == nil {
						continue
					}
					repaired++
					changes = append(changes, &pb.TileChange{Layer: l.Name, Row: row, Col: col, Tile: netTileFromMem(whole)})
				}
			}
		}
		if len(changes) > 0 {
			s.touchGrid(u.World, gridId)
		}
		if !live {
			continue
		}
		for _, p := range s.remotePlayers {
			if p.CurrentWorldId == u.World && p.CurrentGridId == gridId {
				p.PendingTileChanges = append(p.PendingTileChanges, changes...)
			}
		}
	}
	return repaired
}

// applyDoneRepairs repairs a freshly loaded world's maps whose projects are
// already done.
func (s *serverInterface) applyDoneRepairs(worldId string) {
	for _, name := range s.sortedUnlockNames() {
		if u := s.unlockDefs()[name]; u.World == worldId && len(u.Repairs) > 0 && s.unlockProgressFor(name).Done {
			s.repairGrids(name, false)
		}
	}
}
