package greyvarserver

// Sitting: the use key on a seat (a prop with `seats`, e.g. a bench or a
// chair; res/sprites/interiors/props.yml) sits the player on it, facing
// south (seats are drawn from the front), in the rig's `sit` state. A seat
// for n has n places side by side across its canvas; the nearest free one
// within reach is taken. Any move or the use key again stands them up,
// back where they stood.

import (
	"math"

	"github.com/jamesread/greyvar/datlib/gridfiles"
	pb "github.com/jamesread/greyvar/server/gen/greyvarprotocol"
)

const (
	// sitReachPx: how far (feet to the seat's front edge) a seat can be used from.
	sitReachPx = 24.0
	// sitFeetAbovePx: the seated feet sit this far above the seat's base, so
	// the legs come down in front of it (the client sorts a seated
	// character just in front of its seat).
	sitFeetAbovePx = 2
)

// seat is where a seated player sits and where they get up to.
type seat struct {
	grid           string
	x, y           int32 // the player's position while seated
	standX, standY int32
}

// seatPlaces are a seat prop's places: the feet positions (centre, base).
func seatPlaces(p gridfiles.Prop) [][2]int32 {
	w := p.CW
	if w <= 0 {
		w = p.W
	}
	base := p.Y + p.H
	var out [][2]int32
	for i := int32(0); i < p.Seats; i++ {
		out = append(out, [2]int32{p.X + w*(2*i+1)/(2*p.Seats), base})
	}
	return out
}

// feet is where a player's feet are: the anchor, centre bottom of its cell.
func feet(e *Entity) (int32, int32) { return e.X + 8, e.Y + 16 }

// trySit sits rp on the nearest free seat place within reach.
func (s *serverInterface) trySit(rp *RemotePlayer) bool {
	best, ok := s.findSeat(rp)
	if !ok {
		return false
	}
	st := &seat{grid: rp.CurrentGridId, x: best[0] - 8, y: best[1] - sitFeetAbovePx - 16,
		standX: rp.Entity.X, standY: rp.Entity.Y}
	rp.seat = st
	rp.Entity.X, rp.Entity.Y = st.x, st.y
	s.setPlayerState(rp, "sit")
	return true
}

// findSeat is the nearest free seat place (feet position) within reach.
func (s *serverInterface) findSeat(rp *RemotePlayer) ([2]int32, bool) {
	g := s.gridForPlayer(rp)
	if g == nil || rp.Entity == nil {
		return [2]int32{}, false
	}
	fx, fy := feet(rp.Entity)
	best, bestD := [2]int32{}, math.Inf(1)
	for _, p := range g.Props {
		if p.Seats <= 0 {
			continue
		}
		for _, pl := range seatPlaces(p) {
			d := math.Hypot(float64(pl[0]-fx), float64(pl[1]-fy))
			if d < bestD && d <= sitReachPx && !s.seatTaken(rp, pl) {
				best, bestD = pl, d
			}
		}
	}
	return best, !math.IsInf(bestD, 1)
}

func (s *serverInterface) seatTaken(rp *RemotePlayer, place [2]int32) bool {
	for _, o := range s.remotePlayers {
		if o != rp && o.seat != nil && o.CurrentWorldId == rp.CurrentWorldId && o.seat.grid == rp.CurrentGridId &&
			o.seat.x == place[0]-8 && o.seat.y == place[1]-sitFeetAbovePx-16 {
			return true
		}
	}
	return false
}

// standUp gets a seated player up, back where they stood.
func (s *serverInterface) standUp(rp *RemotePlayer) {
	st := rp.seat
	if st == nil {
		return
	}
	rp.seat = nil
	if rp.CurrentGridId == st.grid {
		rp.Entity.X, rp.Entity.Y = st.standX, st.standY
	}
	s.setPlayerState(rp, "idle")
}

// setPlayerState changes rp's state for everyone who can see them,
// themselves included.
func (s *serverInterface) setPlayerState(rp *RemotePlayer, state string) {
	ent := rp.Entity
	if _, known := rp.KnownEntities[ent.ServerId]; !known && ent.State != state && rp.currentFrame != nil {
		rp.currentFrame.EntityStateChanges = append(rp.currentFrame.EntityStateChanges,
			&pb.EntityStateChange{EntityId: ent.ServerId, NewState: state})
	}
	s.setEntityState(ent, state)
}
