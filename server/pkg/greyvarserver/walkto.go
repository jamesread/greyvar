package greyvarserver

// Click/tap to walk. The client sends the map pixel the player tapped
// (WalkToRequest); the server finds a path on the player's current map and
// walks them along it, one step a frame, through the same collision as the
// move keys (resolveMoveDestination) and the same contacts (plates,
// teleporters, pickups) afterwards. Walks stay on one map: a target within
// walkEdgePx of an edge that leads to another map means "go there", so the
// walk ends by stepping off that edge, which makes the usual map transition.
//
// The path is a breadth-first search over player positions on a
// walkLatticePx lattice (8 directions, no corner cutting), shortened by
// skipping waypoints that are in straight sight of each other. A move key
// cancels the walk; so does getting stuck (a moving NPC is in the way
// after one replan), a menu or dialog, or leaving the map.

import (
	"math"

	pb "github.com/jamesread/greyvar/server/gen/greyvarprotocol"
	"github.com/jamesread/greyvar/server/pkg/worlds"
)

const (
	walkLatticePx  = 2
	walkMaxNodes   = 40000
	walkEdgePx     = 12 // a tap this close to an exit edge means "leave this way"
	walkStepPx     = DISTANCE_PER_REQUEST
	walkDiagStepPx = diagonalStep
	walkStuckLimit = 3
)

// The player's position is the top-left of their cell; their feet are at
// (+8, +16). A tap is where the feet should go.
const (
	feetOffsetX = 8
	feetOffsetY = 14
)

type walkPoint struct{ x, y int32 }

type autoWalk struct {
	path    []walkPoint // waypoints still to reach
	exitDX  int32       // after the path: keep walking off this edge (map transition)
	exitDY  int32
	stuck   int
	replans int
	targetX int32
	targetY int32
}

func processWalkToRequest(s *serverInterface, rp *RemotePlayer, req *pb.WalkToRequest) {
	if rp == nil || rp.Entity == nil || req == nil {
		return
	}
	if rp.seat != nil {
		s.standUp(rp)
	}
	s.startWalk(rp, req.GetX(), req.GetY())
}

// startWalk plans a walk to the tapped pixel (tx, ty) on the current map.
func (s *serverInterface) startWalk(rp *RemotePlayer, tx, ty int32) bool {
	rp.walk = nil
	grid := s.gridForPlayer(rp)
	if grid == nil || rp.eject != nil {
		return false
	}
	widthPx, heightPx, maxX, maxY := gridPixelBounds(grid)
	w := &autoWalk{targetX: tx, targetY: ty}

	// Near an edge with a map beyond it: walk to the edge, then off it.
	if dx, dy, ok := s.exitEdge(rp, tx, ty, widthPx, heightPx); ok {
		w.exitDX, w.exitDY = dx, dy
		switch {
		case dy < 0:
			ty = feetOffsetY
		case dy > 0:
			ty = maxY + feetOffsetY
		case dx < 0:
			tx = feetOffsetX
		case dx > 0:
			tx = maxX + feetOffsetX
		}
	}
	goal := walkPoint{clamp32(tx-feetOffsetX, 0, maxX), clamp32(ty-feetOffsetY, 0, maxY)}
	// Leaving: aim for the reachable spot on that edge nearest the tap.
	var onEdge func(walkPoint) bool
	switch {
	case w.exitDY < 0:
		onEdge = func(p walkPoint) bool { return p.y <= 0 }
	case w.exitDY > 0:
		onEdge = func(p walkPoint) bool { return p.y >= maxY }
	case w.exitDX < 0:
		onEdge = func(p walkPoint) bool { return p.x <= 0 }
	case w.exitDX > 0:
		onEdge = func(p walkPoint) bool { return p.x >= maxX }
	}
	path, reachedEdge := s.findWalkPath(rp, goal, maxX, maxY, onEdge)
	if onEdge != nil && !reachedEdge {
		w.exitDX, w.exitDY = 0, 0 // no way off that edge from here
	}
	if path == nil {
		if onEdge != nil && reachedEdge {
			rp.walk = w // already on the edge: just step off
			return true
		}
		return false
	}
	w.path = path
	rp.walk = w
	return true
}

// exitEdge is the direction off the map a tap at (tx, ty) asks for: the
// nearest edge within walkEdgePx that has a map beyond it.
func (s *serverInterface) exitEdge(rp *RemotePlayer, tx, ty, widthPx, heightPx int32) (int32, int32, bool) {
	world := s.worldForPlayer(rp)
	if world == nil {
		return 0, 0, false
	}
	type edge struct {
		dist           int32
		dx, dy, dr, dc int32
	}
	best := edge{dist: walkEdgePx + 1}
	for _, e := range []edge{
		{ty, 0, -1, -1, 0},
		{heightPx - 1 - ty, 0, 1, 1, 0},
		{tx, -1, 0, 0, -1},
		{widthPx - 1 - tx, 1, 0, 0, 1},
	} {
		if e.dist > walkEdgePx || e.dist >= best.dist {
			continue
		}
		if _, ok := worlds.AdjacentGridId(world, rp.CurrentGridId, int(e.dr), int(e.dc)); ok {
			best = e
		}
	}
	return best.dx, best.dy, best.dist <= walkEdgePx
}

// findWalkPath searches from the player to goal (or, if it can't be
// reached, the reachable spot nearest it). nil when there's nowhere to go.
// With onEdge, a reachable position on that edge (nearest the goal) wins;
// the bool says whether the path ends on it.
func (s *serverInterface) findWalkPath(rp *RemotePlayer, goal walkPoint, maxX, maxY int32, onEdge func(walkPoint) bool) ([]walkPoint, bool) {
	start := walkPoint{rp.Entity.X, rp.Entity.Y}
	// The lattice is anchored on the player, so the goal snaps onto it.
	snap := func(v, from int32) int32 { return from + (v-from)/walkLatticePx*walkLatticePx }
	target := walkPoint{snap(goal.x, start.x), snap(goal.y, start.y)}

	free := map[walkPoint]bool{}
	ok := func(p walkPoint) bool {
		if p.x < 0 || p.y < 0 || p.x > maxX || p.y > maxY {
			return false
		}
		v, seen := free[p]
		if !seen {
			// As real moves see it: tiles, solid entities (NPCs, deposits,
			// machines) and other players.
			v = s.canMoveTo(rp, rp.Entity, p.x, p.y)
			free[p] = v
		}
		return v
	}
	prev := map[walkPoint]walkPoint{start: start}
	queue := []walkPoint{start}
	best, bestD := start, dist2(start, target)
	edgeBest, edgeD, edgeFound := start, int64(0), false
	if onEdge != nil && onEdge(start) {
		edgeD, edgeFound = dist2(start, target), true
	}
	l := int32(walkLatticePx)
	dirs := []walkPoint{{l, 0}, {-l, 0}, {0, l}, {0, -l}, {l, l}, {l, -l}, {-l, l}, {-l, -l}}
	for len(queue) > 0 && len(prev) < walkMaxNodes {
		cur := queue[0]
		queue = queue[1:]
		d := dist2(cur, target)
		if onEdge != nil && onEdge(cur) && (!edgeFound || d < edgeD) {
			edgeBest, edgeD, edgeFound = cur, d, true
		}
		if d < bestD {
			best, bestD = cur, d
			if d == 0 && onEdge == nil {
				break
			}
		}
		for _, d := range dirs {
			n := walkPoint{cur.x + d.x, cur.y + d.y}
			if _, seen := prev[n]; seen || !ok(n) {
				continue
			}
			// Diagonals only where both straight steps are free (no corner cutting).
			if d.x != 0 && d.y != 0 && (!ok(walkPoint{cur.x + d.x, cur.y}) || !ok(walkPoint{cur.x, cur.y + d.y})) {
				continue
			}
			prev[n] = cur
			queue = append(queue, n)
		}
	}
	if edgeFound {
		best = edgeBest
	}
	if best == start {
		return nil, edgeFound
	}
	var rev []walkPoint
	for p := best; p != start; p = prev[p] {
		rev = append(rev, p)
	}
	path := make([]walkPoint, 0, len(rev))
	for i := len(rev) - 1; i >= 0; i-- {
		path = append(path, rev[i])
	}
	return s.smoothWalkPath(start, path, ok), edgeFound
}

// smoothWalkPath keeps only the waypoints needed: from each one, jump to the
// furthest later one in straight, clear sight.
func (s *serverInterface) smoothWalkPath(start walkPoint, path []walkPoint, ok func(walkPoint) bool) []walkPoint {
	clear := func(a, b walkPoint) bool {
		n := int(math.Max(math.Abs(float64(b.x-a.x)), math.Abs(float64(b.y-a.y)))) / walkLatticePx
		for i := 1; i <= n; i++ {
			p := walkPoint{a.x + (b.x-a.x)*int32(i)/int32(n), a.y + (b.y-a.y)*int32(i)/int32(n)}
			if !ok(p) {
				return false
			}
		}
		return true
	}
	var out []walkPoint
	from := start
	for i := 0; i < len(path); {
		j := len(path) - 1
		for j > i && !clear(from, path[j]) {
			j--
		}
		out = append(out, path[j])
		from = path[j]
		i = j + 1
	}
	return out
}

// tickWalk takes one step of rp's walk; true if it used the frame's move.
func (s *serverInterface) tickWalk(rp *RemotePlayer) bool {
	w := rp.walk
	if w == nil {
		return false
	}
	if rp.Entity == nil || rp.eject != nil || rp.seat != nil || rp.NeedsGridUpdate || rp.dialog != nil {
		rp.walk = nil
		return false
	}
	if len(w.path) == 0 {
		if w.exitDX == 0 && w.exitDY == 0 {
			rp.walk = nil
			return false
		}
		// Off the edge: the move keys' own map transition.
		from := rp.CurrentGridId
		processMoveRequest(s, rp, &pb.MoveRequest{X: w.exitDX, Y: w.exitDY})
		if rp.CurrentGridId != from || rp.NeedsGridUpdate {
			rp.walk = nil
			return true
		}
		w.stuck++
		if w.stuck > walkStuckLimit {
			rp.walk = nil
		}
		return true
	}

	next := w.path[0]
	dx, dy := next.x-rp.Entity.X, next.y-rp.Entity.Y
	step := int32(walkStepPx)
	if dx != 0 && dy != 0 {
		step = walkDiagStepPx
	}
	sx := clamp32(dx, -step, step)
	sy := clamp32(dy, -step, step)
	x, y, ok := s.resolveMoveDestination(rp, rp.Entity.X+sx, rp.Entity.Y+sy)
	if !ok || (x == rp.Entity.X && y == rp.Entity.Y) {
		// Something moved into the way (an NPC, a player): plan again once.
		w.stuck++
		if w.stuck > walkStuckLimit {
			if w.replans > 0 || !s.replanWalk(rp, w) {
				rp.walk = nil
			}
		}
		return true
	}
	w.stuck = 0
	rp.faceX, rp.faceY = sign32(x-rp.Entity.X), sign32(y-rp.Entity.Y)
	rp.Entity.X, rp.Entity.Y = x, y
	rp.TimeOfLastMoveRequest = s.frameTime
	s.resetPush(rp)
	if x == next.x && y == next.y {
		w.path = w.path[1:]
	}
	s.processEntityInteractions(rp)
	s.tryTeleportTile(rp)
	if rp.walk == w && (rp.CurrentGridId == "" || rp.NeedsGridUpdate) {
		rp.walk = nil // a plate or teleporter took them somewhere
	}
	return true
}

func (s *serverInterface) replanWalk(rp *RemotePlayer, w *autoWalk) bool {
	exitDX, exitDY, replans := w.exitDX, w.exitDY, w.replans
	if !s.startWalk(rp, w.targetX, w.targetY) {
		return false
	}
	rp.walk.exitDX, rp.walk.exitDY, rp.walk.replans = exitDX, exitDY, replans+1
	return true
}

func dist2(a, b walkPoint) int64 {
	dx, dy := int64(a.x-b.x), int64(a.y-b.y)
	return dx*dx + dy*dy
}

func clamp32(v, lo, hi int32) int32 {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}
