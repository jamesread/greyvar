package greyvarserver

// Ladders: the steps up a hill cliff (tile type steps, and the generated
// cliff faces that extend them downwards; gridfiles Tile.Ladder). A player
// whose centre is on a ladder cell climbs: their state is "climb" (the
// client plays the climbing clip, seen from behind, instead of walking)
// and they are centred on the ladder (the rails leave a gap at x 4..14 of
// the cell; the 8px hitbox fits it at the cell's left edge). Stepping off
// at the top or bottom puts them back to "idle".

const climbState = "climb"

// ladderCellAt is the ladder cell under a player's centre at (x, y), if any.
func (s *serverInterface) ladderCellAt(rp *RemotePlayer, x, y int32) (row, col uint32, ok bool) {
	grid := s.gridForPlayer(rp)
	if grid == nil {
		return 0, 0, false
	}
	row, col = tileCoordsFromPixels(x+entitySizePx/2, y+entitySizePx/2)
	return row, col, grid.LadderAt(row, col)
}

// updateClimbing centres rp on the ladder it stands on and sets its climb
// state, or puts it back to idle once off. Called after every move.
func (s *serverInterface) updateClimbing(rp *RemotePlayer) {
	if rp == nil || rp.Entity == nil || rp.seat != nil {
		return
	}
	ent := rp.Entity
	_, col, on := s.ladderCellAt(rp, ent.X, ent.Y)
	if on {
		if x := int32(col) * entitySizePx; x != ent.X && s.isTraversableAt(rp, x, ent.Y) {
			ent.X = x
		}
		if ent.State != climbState {
			s.setPlayerState(rp, climbState)
		}
		return
	}
	if ent.State == climbState {
		s.setPlayerState(rp, "idle")
	}
}
