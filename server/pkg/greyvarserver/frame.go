package greyvarserver;

import (
	"context"
	"encoding/json"
	"time"

	"github.com/coder/websocket"
	pb "github.com/jamesread/greyvar/server/gen/greyvarprotocol"
	log "github.com/sirupsen/logrus"
)

func (s *serverInterface) frame() {
	start := time.Now()
	s.frameTime = start.UnixNano();

	s.processPlayerRequests();
	tRequests := time.Now()

	s.tickEvents(s.frameTime)
	s.checkAreas()
	s.tickLuaTimers(s.frameTime)

	s.tickCrops(nowMs())

	s.tickNPCs(nowMs())

	s.tickTimers(nowMs())

	s.sweepSavedRifts(time.Unix(0, s.frameTime))
	s.mountEndlessMaps() // maps prepared in the background (endless.go)
	tTicks := time.Now()

	s.createServerUpdates();
	tUpdates := time.Now()

	s.sendServerUpdates();

	s.noteSlowFrame(start, []framePhase{
		{"requests", tRequests.Sub(start)},
		{"ticks", tTicks.Sub(tRequests)},
		{"updates", tUpdates.Sub(tTicks)},
		{"send", time.Since(tUpdates)},
	})
}

// slowFrame is how long a frame may take before it is logged: a third of
// the frame interval, so a late frame is noticed long before ticks are lost.
const slowFrame = 20 * time.Millisecond

// slowFrameLogEvery rate-limits the warning.
const slowFrameLogEvery = 5 * time.Second

type framePhase struct {
	name string
	took time.Duration
}

// noteSlowFrame warns (at most every few seconds) when a frame ran long,
// naming its slowest phase; movement stutters for everyone when it does.
func (s *serverInterface) noteSlowFrame(start time.Time, phases []framePhase) {
	total := time.Since(start)
	if total < slowFrame {
		return
	}
	s.slowFrames++
	if time.Since(s.slowFrameLoggedAt) < slowFrameLogEvery {
		return
	}
	slowest := phases[0]
	fields := log.Fields{"took": total.Round(time.Millisecond), "slowFramesSinceLast": s.slowFrames}
	for _, p := range phases {
		fields[p.name] = p.took.Round(100 * time.Microsecond)
		if p.took > slowest.took {
			slowest = p
		}
	}
	fields["slowest"] = slowest.name
	log.WithFields(fields).Warn("Slow server frame: movement will stutter")
	s.slowFrameLoggedAt = time.Now()
	s.slowFrames = 0
}

// maxDeferredMoves caps queued moves per player (see processPlayerRequests).
const maxDeferredMoves = 3

func (s *serverInterface) processPlayerRequests() {
	// Allocate every frame before processing anyone's requests: a request can
	// queue updates for other players (e.g. a bump), which must not be wiped
	// when the loop reaches them.
	for _, p := range s.remotePlayers {
		p.currentFrame = &pb.ServerUpdate{}
	}

	for _, p := range s.remotePlayers {
		// One move per player per frame (that is the walking speed); later
		// moves wait for the next frame rather than being dropped.
		var deferred []*pb.ClientRequests
		// Being ejected from a portal uses the frame's move; the player's
		// own moves meanwhile are dropped, not queued.
		ejecting := s.tickEjection(p)
		moved := ejecting

		for len(p.pendingRequests) > 0 {
			req := p.pendingRequests[0]
			p.pendingRequests = p.pendingRequests[1:]

			// A move key takes over from click-to-walk.
			if req.MoveRequest != nil && (req.MoveRequest.X != 0 || req.MoveRequest.Y != 0) {
				p.walk = nil
			}

			if req.WalkToRequest != nil {
				processWalkToRequest(s, p, req.WalkToRequest)
			}

			// A held key: walk that way every frame until released
			// (taken below, after the frame's other requests).
			if mr := req.MoveRequest; mr != nil && mr.Hold {
				if mr.X == 0 && mr.Y == 0 {
					p.heldMove = nil
				} else {
					held := &pb.MoveRequest{X: mr.X, Y: mr.Y}
					p.heldMove, p.heldStepOwed = held, held
				}
			}

			// Moves made while being ejected are dropped, not queued.
			if req.MoveRequest != nil && !req.MoveRequest.Hold && !ejecting {
				if moved {
					deferred = append(deferred, &pb.ClientRequests{MoveRequest: req.MoveRequest})
				} else {
					processMoveRequest(s, p, req.MoveRequest);
					moved = true
				}
			}

			if req.WorldListRequest != nil {
				processWorldListRequest(s, p)
			}

			if req.WorldLoadRequest != nil {
				processWorldLoadRequest(s, p, req.WorldLoadRequest)
			}

			if req.InteractRequest != nil {
				processInteractRequest(s, p, req.InteractRequest)
			}

			if req.CraftRequest != nil {
				processCraftRequest(s, p, req.CraftRequest)
			}

			if req.WorldReloadRequest != nil {
				processWorldReloadRequest(s, p, req.WorldReloadRequest)
			}

			if req.AppearanceRequest != nil {
				processAppearanceRequest(s, p, req.AppearanceRequest)
			}

			if req.DialogChoiceRequest != nil {
				processDialogChoiceRequest(s, p, req.DialogChoiceRequest)
			}

			if req.RiftRequest != nil {
				processRiftRequest(s, p, req.RiftRequest)
			}

			if req.CheatRequest != nil {
				processCheatRequest(s, p, req.CheatRequest)
			}
		}

		// A client should send about one move per frame; keep a little slack
		// for network bunching but never let a flood build up.
		if len(deferred) > maxDeferredMoves {
			deferred = deferred[len(deferred)-maxDeferredMoves:]
		}
		p.pendingRequests = append(deferred, p.pendingRequests...)

		// A held key takes this frame's step (or the one step a tap owes).
		if held := p.heldMove; !moved {
			if held == nil {
				held = p.heldStepOwed
			}
			if held != nil {
				processMoveRequest(s, p, held)
				moved = true
			}
		}
		if !ejecting {
			p.heldStepOwed = nil
		}

		// A click/tap walk takes this frame's step if nothing else did.
		if !moved {
			s.tickWalk(p)
		}

		// Then any portal nearby pulls them in (portal_gravity.go).
		s.tickPortalGravity(p)

	}
}

func (s *serverInterface) createServerUpdates() {
	for _, p := range s.remotePlayers {
		frameNewEntdefs(s, p)
		frameSpawnPlayer(s, p)
		frameEntityDespawns(s, p)
		frameGridUpdates(s, p)
		frameSpawnEntities(s, p)
		frameEntityPositions(s, p);
		frameAppearanceChanges(s, p)
		frameTileChanges(s, p)
		frameConsoleMessages(s, p)
		frameHudMessages(s, p)
		frameInventoryUpdates(s, p)
		frameUseHint(s, p)
		frameQuestLog(p)
		frameItemDefinitions(s, p)
		frameRecipeDefinitions(s, p)
	}
}

func (s *serverInterface) sendServerUpdates() {
	for _, player := range s.remotePlayers {
		s.sendServerFrameForPlayer(player)
	}
}

func (s *serverInterface) sendServerFrameForPlayer(p *RemotePlayer) {
	s.sendServerFrame(p.currentFrame, p)
}

// Frames are written by one goroutine per player (writeFrames), so a slow
// connection never holds up the frame loop, which runs under the server
// lock: the frame is encoded here and queued. A client that falls
// writeQueue frames behind, or whose write fails or takes writeTimeout, is
// disconnected (its read loop ends and onDisconnected removes it).
const (
	writeQueue   = 32 // about two seconds of frames
	writeTimeout = 5 * time.Second
)

func (s *serverInterface) sendServerFrame(frame *pb.ServerUpdate, p *RemotePlayer) {
	if p.Connection == nil || p.writeFailed {
		return
	}
	// The same JSON wsjson wrote (client ServerConnection.onMessage).
	data, err := json.Marshal(frame)
	if err != nil {
		log.Errorf("Could not encode frame for %v: %v", p.Username, err)
		return
	}
	if p.out == nil {
		p.out = make(chan []byte, writeQueue)
		go writeFrames(p.Connection, p.out, p.Username)
	}
	select {
	case p.out <- data:
	default:
		log.WithField("player", p.Username).Warn("Client is not keeping up with frames: disconnecting it")
		p.writeFailed = true
		_ = p.Connection.CloseNow()
	}
}

// writeFrames sends a player's queued frames until the queue is closed
// (removePlayer) or a write fails.
func writeFrames(c *websocket.Conn, out <-chan []byte, player string) {
	for data := range out {
		ctx, cancel := context.WithTimeout(context.Background(), writeTimeout)
		err := c.Write(ctx, websocket.MessageText, data)
		cancel()
		if err != nil {
			log.WithField("player", player).Warnf("Frame write failed: %v", err)
			_ = c.CloseNow()
			return
		}
	}
}

func frameEntityDespawns(s *serverInterface, p *RemotePlayer) {
	if len(p.PendingDespawns) == 0 {
		return
	}

	p.currentFrame.EntityDespawns = append(p.currentFrame.EntityDespawns, p.PendingDespawns...)
	p.PendingDespawns = nil
}

// frameEntityPositions sends the positions that changed since this player
// was last told; everything is sent again after spawning or changing grid.
func frameEntityPositions(s *serverInterface, p *RemotePlayer) {
	if grid := p.CurrentWorldId + "/" + p.CurrentGridId; grid != p.sentPositionsGrid {
		p.sentPositions = nil
		p.sentPositionsGrid = grid
	}
	sent := make(map[int64][2]int32, len(p.sentPositions))
	for _, ve := range s.visibleEntities(p) {
		ent := ve.e
		pos := [2]int32{ent.X + ve.dx, ent.Y + ve.dy}
		sent[ent.ServerId] = pos
		if last, ok := p.sentPositions[ent.ServerId]; ok && last == pos {
			continue
		}
		p.currentFrame.EntityPositions = append(p.currentFrame.EntityPositions, &pb.EntityPosition{
			X:        pos[0],
			Y:        pos[1],
			EntityId: ent.ServerId,
		})
	}
	p.sentPositions = sent
}
