package greyvarserver

import (
	"math"
	"strconv"
	"strings"

	"github.com/jamesread/greyvar/datlib/tiled"
	pb "github.com/jamesread/greyvar/server/gen/greyvarprotocol"
	log "github.com/sirupsen/logrus"
)

const DISTANCE_PER_REQUEST = 6

// diagonalStep is ≈ DISTANCE_PER_REQUEST / √2 so diagonal speed matches cardinal.
const diagonalStep = 4

// entityTriggerMarginPx: player AABB must come this close to touch-collision
// shapes to trigger. Players are blocked by those shapes, so triggers use
// proximity rather than overlap.
const entityTriggerMarginPx = 3

// entityTriggerOriginPx: fallback chebyshev proximity for touch entities with
// no tileset collision shapes.
const entityTriggerOriginPx = 12

func processMoveRequest(s *serverInterface, rp *RemotePlayer, mr *pb.MoveRequest) {
	fields := log.Fields{
		"player":   rp.Username,
		"entityId": rp.Entity.ServerId,
		"gridId":   rp.CurrentGridId,
		"fromX":    rp.Entity.X,
		"fromY":    rp.Entity.Y,
		"deltaX":   mr.X,
		"deltaY":   mr.Y,
	}

	if mr.X < -1 || mr.X > 1 || mr.Y < -1 || mr.Y > 1 {
		log.WithFields(fields).Debug("MoveRequest rejected: delta out of range")
		return
	}

	if mr.X == 0 && mr.Y == 0 {
		return
	}

	rp.faceX, rp.faceY = mr.X, mr.Y

	// Seated: the move only gets them up (sit.go).
	if rp.seat != nil {
		s.standUp(rp)
		rp.TimeOfLastMoveRequest = s.frameTime
		return
	}

	step := int32(DISTANCE_PER_REQUEST)
	if mr.X != 0 && mr.Y != 0 {
		step = diagonalStep
	}

	newX := rp.Entity.X + (mr.X * step)
	newY := rp.Entity.Y + (mr.Y * step)
	fields["toX"] = newX
	fields["toY"] = newY

	// continuous-pan walks across edges as ordinary moves (crossSeam
	// below); map-pan changes map at the edge.
	if !s.continuousPan() && s.tryEdgeTransition(rp, mr, newX, newY) {
		rp.TimeOfLastMoveRequest = s.frameTime
		log.WithFields(fields).Debug("MoveRequest triggered grid transition")
		s.processEntityInteractions(rp)
		return
	}

	destX, destY, ok := s.resolveMoveDestination(rp, newX, newY)
	if !ok {
		log.WithFields(fields).Debug("MoveRequest blocked")
		rp.TimeOfLastMoveRequest = s.frameTime
		if s.continuousPan() {
			s.lockedSeamMessage(rp, newX, newY)
		}
		s.brokenBridgeBump(rp)
		if s.tryPush(rp, mr.X, mr.Y) {
			log.WithFields(fields).Debug("MoveRequest pushed a block")
		}
		s.broadcastBump(rp, mr.X, mr.Y)
		s.processEntityInteractions(rp)
		return
	}

	rp.Entity.X = destX
	rp.Entity.Y = destY
	rp.TimeOfLastMoveRequest = s.frameTime
	s.resetPush(rp)
	fields["toX"] = destX
	fields["toY"] = destY

	log.WithFields(fields).Debug("MoveRequest accepted")

	if s.continuousPan() && s.crossSeam(rp) {
		log.WithFields(fields).Debug("MoveRequest crossed a map seam")
	}
	// On a ladder: centred on it, climbing (ladder.go).
	s.updateClimbing(rp)

	s.processEntityInteractions(rp)

	if s.tryTeleportTile(rp) {
		log.WithFields(fields).Debug("MoveRequest triggered teleport tile")
	}
}

// resolveMoveDestination prefers the full step. If blocked, walks as far as
// possible along the intended vector so the player AABB ends flush with
// colliders (0px gap). On diagonal blocks, falls back to per-axis slides.
func (s *serverInterface) resolveMoveDestination(rp *RemotePlayer, newX, newY int32) (int32, int32, bool) {
	fromX := rp.Entity.X
	fromY := rp.Entity.Y
	dx := newX - fromX
	dy := newY - fromY

	if destX, destY, ok := s.farthestWalkableAlong(rp, fromX, fromY, dx, dy); ok {
		return destX, destY, true
	}

	if dx != 0 && dy != 0 {
		if destX, destY, ok := s.farthestWalkableAlong(rp, fromX, fromY, dx, 0); ok {
			return destX, destY, true
		}
		if destX, destY, ok := s.farthestWalkableAlong(rp, fromX, fromY, 0, dy); ok {
			return destX, destY, true
		}
	}

	if (dx == 0) != (dy == 0) {
		if destX, destY, ok := s.cornerSlide(rp, fromX, fromY, dx, dy); ok {
			return destX, destY, true
		}
	}

	return fromX, fromY, false
}

// cornerSlidePx is how far to the side a blocked straight move looks for an
// opening (a doorway the player is slightly misaligned with).
const cornerSlidePx = 8

// cornerSlide is classic Zelda corner sliding: when a straight move is
// blocked but stepping forward would work a few pixels to the side, nudge the
// player sideways toward that spot (at most one step per request), so
// one-tile doorways do not need pixel-perfect alignment.
func (s *serverInterface) cornerSlide(rp *RemotePlayer, fromX, fromY, dx, dy int32) (int32, int32, bool) {
	fwdX, fwdY := sign32(dx), sign32(dy)
	step := absInt32(dx) + absInt32(dy)
	for off := int32(1); off <= cornerSlidePx; off++ {
		for _, side := range []int32{-1, 1} {
			sideX, sideY := fwdY*side*off, fwdX*side*off // perpendicular to the move
			if !s.canMoveTo(rp, rp.Entity, fromX+sideX, fromY+sideY) {
				continue
			}
			if !s.canMoveTo(rp, rp.Entity, fromX+sideX+fwdX, fromY+sideY+fwdY) {
				continue
			}
			nudge := off
			if nudge > step {
				nudge = step
			}
			return s.farthestWalkableAlong(rp, fromX, fromY, fwdY*side*nudge, fwdX*side*nudge)
		}
	}
	return fromX, fromY, false
}

func sign32(v int32) int32 {
	switch {
	case v > 0:
		return 1
	case v < 0:
		return -1
	}
	return 0
}

// farthestWalkableAlong returns the farthest position from (fromX,fromY) toward
// (fromX+dx, fromY+dy) that is still walkable. For diagonals, dx/dy shrink
// together so movement stays on the intended diagonal.
func (s *serverInterface) farthestWalkableAlong(rp *RemotePlayer, fromX, fromY, dx, dy int32) (int32, int32, bool) {
	if dx == 0 && dy == 0 {
		return fromX, fromY, false
	}

	absX := absInt32(dx)
	absY := absInt32(dy)
	steps := absX
	if absY > steps {
		steps = absY
	}
	if absX != 0 && absY != 0 {
		// Keep diagonal moves on the intended 45° line.
		steps = absX
		if absY < steps {
			steps = absY
		}
	}

	signX := int32(0)
	signY := int32(0)
	if dx != 0 {
		signX = dx / absX
	}
	if dy != 0 {
		signY = dy / absY
	}

	// Diagonal: advance both axes by k. Cardinal: advance the non-zero axis by k.
	for k := steps; k >= 1; k-- {
		tx := fromX + signX*k
		ty := fromY + signY*k
		if s.moveBlockReason(rp, rp.Entity, tx, ty) == "" {
			return tx, ty, true
		}
	}

	return fromX, fromY, false
}

func absInt32(v int32) int32 {
	if v < 0 {
		return -v
	}
	return v
}

type entityContact struct {
	ent  *Entity
	vis  tiled.TypedTileVisual
	ct   tiled.CollisionType
	dist float64
}

// processEntityInteractions evaluates touch / pressure / pickup contacts after
// movement (or when blocked against a touch entity).
func (s *serverInterface) processEntityInteractions(rp *RemotePlayer) {
	if rp == nil || rp.Entity == nil {
		return
	}
	if rp.ActiveEntityIds == nil {
		rp.ActiveEntityIds = make(map[int64]bool)
	}

	current := make(map[int64]entityContact)
	for _, ent := range s.entitiesOnGrid(rp.CurrentWorldId, rp.CurrentGridId) {
		if ent.Definition == "player" || ent.ServerId == rp.Entity.ServerId {
			continue
		}
		vis, ct, ok := s.entityVisualInfo(ent)
		if !ok {
			continue
		}
		triggered, dist := s.entityContactTriggered(rp.Entity, ent, vis, ct)
		if !triggered {
			continue
		}
		current[ent.ServerId] = entityContact{ent: ent, vis: vis, ct: ct, dist: dist}
	}

	// Pickups: majority overlap → inventory + despawn (handle before HUD/state).
	for id, contact := range current {
		if contact.ct != tiled.CollisionPickup {
			continue
		}
		if rp.ActiveEntityIds[id] {
			continue // already processed
		}
		s.pickupEntity(rp, contact.ent)
		delete(current, id)
	}

	// Leave events.
	for id := range rp.ActiveEntityIds {
		if _, still := current[id]; still {
			continue
		}
		ent := s.entityInstances[id]
		if ent != nil {
			s.onEntityContactLeave(rp, ent)
		}
		delete(rp.ActiveEntityIds, id)
	}

	// Enter / stay events.
	var nearestTouchMsg *entityContact
	skipTouchHud := false
	for id, contact := range current {
		entered := !rp.ActiveEntityIds[id]
		rp.ActiveEntityIds[id] = true

		if contact.ct == tiled.CollisionTouch {
			msg := entityProp(contact.ent, contact.vis, "msg")
			if msg != "" {
				if nearestTouchMsg == nil || contact.dist < nearestTouchMsg.dist {
					c := contact
					nearestTouchMsg = &c
				}
			} else if entered {
				s.activateEntity(rp, contact.ent, contact.vis)
			}
			continue
		}

		if contact.ct == tiled.CollisionPressure && entered {
			if isRiftPortal(contact.ent) {
				s.useRiftPortal(rp, contact.ent, contact.vis)
				skipTouchHud = true
				continue
			}
			// Teleport pads, and anything else with a destination (doors).
			if contact.ent.Definition == "teleportPad" || entityProp(contact.ent, contact.vis, "teleport_destination") != "" {
				s.tryTeleportPad(rp, contact.ent, contact.vis)
				// Keep teleport success/error HUD; updateTouchHud would clear it.
				skipTouchHud = true
				continue
			}
			s.refreshPlate(contact.ent)
		}
	}

	if !skipTouchHud {
		s.updateTouchHud(rp, nearestTouchMsg)
	}
}

func (s *serverInterface) entityContactTriggered(player, ent *Entity, vis tiled.TypedTileVisual, ct tiled.CollisionType) (bool, float64) {
	if isRiftPortal(ent) && ct == tiled.CollisionPressure {
		// Only at its centre: its gravity draws you there (portal_gravity.go).
		_, _, d := portalDistance(player, ent)
		return d <= portalCapturePx, d
	}
	rects := triggerRectsForVisual(vis)
	switch ct {
	case tiled.CollisionPressure, tiled.CollisionPickup:
		if len(rects) == 0 {
			return false, math.Inf(1)
		}
		ok := playerMajorityOverlaps(player.X, player.Y, rects, ent.X, ent.Y)
		pl, pt, pw, ph := moverBox(player.X, player.Y)
		dist := aabbDistanceToCollisionRects(pl, pt, pw, ph, rects, ent.X, ent.Y)
		return ok, dist
	default: // touch
		if len(rects) > 0 {
			pl, pt, pw, ph := moverBox(player.X, player.Y)
			dist := aabbDistanceToCollisionRects(pl, pt, pw, ph, rects, ent.X, ent.Y)
			return dist <= float64(entityTriggerMarginPx), dist
		}
		dX := math.Abs(float64(player.X - ent.X))
		dY := math.Abs(float64(player.Y - ent.Y))
		chebyshev := math.Max(dX, dY)
		// touch_range (px) widens it, e.g. a shop sign above a door whose
		// name shows while you stand at the door.
		reach := float64(entityTriggerOriginPx)
		if r, err := strconv.Atoi(strings.TrimSpace(entityProp(ent, vis, "touch_range"))); err == nil && r > 0 {
			reach = float64(r)
		}
		return chebyshev < reach, chebyshev
	}
}

func triggerRectsForVisual(vis tiled.TypedTileVisual) []tiled.CollisionRect {
	if len(vis.Collision) > 0 {
		return vis.Collision
	}
	if vis.CollisionType.OrDefault() == tiled.CollisionPressure || vis.CollisionType.OrDefault() == tiled.CollisionPickup {
		w := float64(vis.TileWidth)
		h := float64(vis.TileHeight)
		if w <= 0 {
			w = float64(entitySizePx)
		}
		if h <= 0 {
			h = float64(entitySizePx)
		}
		return []tiled.CollisionRect{{X: 0, Y: 0, W: w, H: h}}
	}
	return nil
}

func playerMajorityOverlaps(playerX, playerY int32, rects []tiled.CollisionRect, originX, originY int32) bool {
	px, py, pw, ph := moverBox(playerX, playerY)
	playerArea := pw * ph
	if playerArea <= 0 {
		return false
	}
	var overlap float64
	for _, rect := range rects {
		bx := float64(originX) + rect.X
		by := float64(originY) + rect.Y
		overlap += aabbIntersectionArea(px, py, pw, ph, bx, by, rect.W, rect.H)
	}
	return overlap > playerArea*0.5
}

func aabbIntersectionArea(ax, ay, aw, ah, bx, by, bw, bh float64) float64 {
	left := math.Max(ax, bx)
	right := math.Min(ax+aw, bx+bw)
	top := math.Max(ay, by)
	bottom := math.Min(ay+ah, by+bh)
	if right <= left || bottom <= top {
		return 0
	}
	return (right - left) * (bottom - top)
}

func (s *serverInterface) entityVisualInfo(ent *Entity) (tiled.TypedTileVisual, tiled.CollisionType, bool) {
	if s == nil || ent == nil {
		return tiled.TypedTileVisual{}, tiled.CollisionTouch, false
	}
	entdef := s.entityDefinitions[ent.Definition]
	title := ent.Definition
	initial := ""
	if entdef != nil {
		if entdef.Title != "" {
			title = entdef.Title
		}
		initial = entdef.InitialState
	}
	vis, ok := s.entityVisuals.ResolveState(title, ent.State, initial)
	if !ok {
		return tiled.TypedTileVisual{}, tiled.CollisionTouch, false
	}
	ct := vis.CollisionType.OrDefault()
	return vis, ct, true
}

func entityProp(ent *Entity, vis tiled.TypedTileVisual, key string) string {
	if ent != nil && ent.Properties != nil {
		if v := ent.Properties[key]; v != "" {
			return v
		}
	}
	if vis.TileProps != nil {
		return vis.TileProps[key]
	}
	return ""
}

func (s *serverInterface) activateEntity(rp *RemotePlayer, ent *Entity, vis tiled.TypedTileVisual) {
	log.Infof("Entity activated %s id=%d by %s", ent.Definition, ent.ServerId, rp.Username)

	next := entityProp(ent, vis, "collision_transition")
	if next == "" {
		next = "pressed"
	}
	s.setEntityState(ent, next)
}

func (s *serverInterface) onEntityContactLeave(rp *RemotePlayer, ent *Entity) {
	vis, ct, ok := s.entityVisualInfo(ent)
	if !ok || ct != tiled.CollisionPressure {
		return
	}
	// Plates stay down while another player or a push block holds them.
	if !isTeleporter(ent, vis) {
		s.refreshPlate(ent)
		return
	}
	entdef := s.entityDefinitions[ent.Definition]
	initial := "unpressed"
	if entdef != nil && entdef.InitialState != "" {
		initial = entdef.InitialState
	}
	transition := entityProp(ent, vis, "collision_transition")
	if transition == "" {
		transition = "pressed"
	}
	if ent.State != transition || ent.State == initial {
		return
	}
	s.setEntityState(ent, initial)
}

func (s *serverInterface) pickupEntity(rp *RemotePlayer, ent *Entity) {
	log.Infof("Pickup %s id=%d by %s", ent.Definition, ent.ServerId, rp.Username)

	itemID := s.resolvePickupItemID(ent)
	rp.addInventoryItem(itemID, 1)
	rp.PendingInventoryUpdate = true
	s.publish(&Event{Name: "pickup", Player: rp, Entity: ent, Item: itemID, Count: 1, World: ent.WorldId, Grid: ent.GridId})

	label := itemTitle(s, itemID)
	text := "Picked up " + label
	rp.PendingHudMessage = &text
	rp.PendingHudEntityId = ent.ServerId

	s.despawnEntity(ent.ServerId)
}

func (s *serverInterface) updateTouchHud(rp *RemotePlayer, nearest *entityContact) {
	msg := ""
	id := int64(0)
	if nearest != nil {
		id = nearest.ent.ServerId
		msg = entityProp(nearest.ent, nearest.vis, "msg")
	}

	if id == rp.ActiveSignEntityId && msg == rp.ActiveSignMsg {
		return
	}

	rp.ActiveSignEntityId = id
	rp.ActiveSignMsg = msg
	text := msg
	rp.PendingHudMessage = &text
	rp.PendingHudEntityId = id
	// A sign's text stays while you stand there; clearSignHud removes it.
	rp.pendingHudSticky = &text
}

func clearSignHud(rp *RemotePlayer) {
	if rp == nil {
		return
	}
	if rp.ActiveSignEntityId == 0 && rp.ActiveSignMsg == "" {
		return
	}
	rp.ActiveSignEntityId = 0
	rp.ActiveSignMsg = ""
	empty := ""
	rp.PendingHudMessage = &empty
	rp.PendingHudEntityId = 0
	if rp.ActiveEntityIds != nil {
		clear(rp.ActiveEntityIds)
	}
}

func aabbDistanceToCollisionRects(ax, ay, aw, ah float64, rects []tiled.CollisionRect, originX, originY int32) float64 {
	best := math.Inf(1)
	for _, rect := range rects {
		bx := float64(originX) + rect.X
		by := float64(originY) + rect.Y
		dist := aabbSeparation(ax, ay, aw, ah, bx, by, rect.W, rect.H)
		if dist < best {
			best = dist
		}
	}
	return best
}

func aabbSeparation(ax, ay, aw, ah, bx, by, bw, bh float64) float64 {
	dx := math.Max(ax-(bx+bw), bx-(ax+aw))
	dy := math.Max(ay-(by+bh), by-(ay+ah))
	if dx < 0 && dy < 0 {
		return 0
	}
	if dx < 0 {
		return dy
	}
	if dy < 0 {
		return dx
	}
	return math.Hypot(dx, dy)
}
