package greyvarserver

// Rifts generated off the frame loop. Generating a puzzle rift takes up to
// about 0.2 s for the hardest levels; done inside the 15 Hz frame (under
// the server lock) it froze every player for that long. A player opening
// a new rift at a portal now waits ("The rift is forming...") while it is
// generated in a goroutine (puzzlegen and the world loader touch no server
// state); the next frame mounts it (mountReadyRifts) and sends in everyone
// who asked for it meanwhile. Others using the same portal while it forms
// wait for the same rift. The console `rift` command and game modes still
// open rifts at once (enterRift), as do tests (riftGenSync).

import (
	"os"
	"time"

	"github.com/jamesread/greyvar/server/pkg/worlds"
	"github.com/jamesread/greyvar/world-generator/pkg/puzzlegen"
	log "github.com/sirupsen/logrus"
)

// riftForming is what a waiting player is told.
const riftForming = "The rift is forming..."

type riftGen struct {
	genKey  string // its portal key, or "private:<player>"
	id, dir string
	key     string
	spec    puzzlegen.Spec
	started time.Time
	waiters []*RemotePlayer

	world *worlds.World
	res   *puzzlegen.Result
	err   error
}

// enterRiftSoon sends rp into the rift req names: at once if it is
// running, else once it has been generated in the background. It reports
// an error only if it cannot even start.
func (s *serverInterface) enterRiftSoon(rp *RemotePlayer, req RiftRequest) error {
	ps := s.riftState()
	if s.riftGenSync || req.Kind == riftKindResource || (req.Key != "" && ps.instances[ps.byKey[req.Key]] != nil) {
		_, err := s.enterRift(rp, req)
		return err
	}
	if s.riftFor(rp.CurrentWorldId) != nil {
		_, err := s.enterRift(rp, req) // the same refusal as enterRift's
		return err
	}
	genKey := req.Key
	if genKey == "" {
		genKey = "private:" + rp.Username
	}
	if s.riftGens == nil {
		s.riftGens = map[string]*riftGen{}
		s.riftsDone = make(chan *riftGen, 16)
	}
	say := func() {
		msg := riftForming
		rp.PendingHudMessage = &msg
		rp.PendingHudEntityId = 0
	}
	if g := s.riftGens[genKey]; g != nil {
		for _, w := range g.waiters {
			if w == rp {
				say()
				return nil
			}
		}
		g.waiters = append(g.waiters, rp)
		say()
		return nil
	}
	spec, err := s.riftSpecFor(rp, req)
	if err != nil {
		return err
	}
	id, dir := s.reserveRiftId()
	g := &riftGen{genKey: genKey, id: id, dir: dir, key: req.Key, spec: spec, started: time.Now(), waiters: []*RemotePlayer{rp}}
	s.riftGens[genKey] = g
	done := s.riftsDone
	go func() {
		g.world, g.res, g.err = generateRift(g.id, g.dir, g.spec)
		done <- g
	}()
	say()
	return nil
}

// mountReadyRifts mounts the rifts generated since the last frame and sends
// in the players waiting for them (frame.go).
func (s *serverInterface) mountReadyRifts() {
	if s.riftsDone == nil {
		return
	}
	for {
		select {
		case g := <-s.riftsDone:
			s.mountReadyRift(g)
		default:
			return
		}
	}
}

func (s *serverInterface) mountReadyRift(g *riftGen) {
	delete(s.riftGens, g.genKey)
	if g.err != nil {
		_ = os.RemoveAll(g.dir)
		log.WithFields(log.Fields{"world": g.id, "error": g.err.Error()}).Warn("Rift generation failed")
		for _, rp := range g.waiters {
			msg := "The portal fizzles: " + g.err.Error()
			rp.PendingHudMessage = &msg
		}
		return
	}
	inst := s.registerRift(g.id, g.dir, g.spec, g.key, g.world, g.res, g.started)
	entered := 0
	for _, rp := range g.waiters {
		// Still here, and not gone into another rift meanwhile.
		if s.remotePlayers[playerKey(rp)] != rp || s.riftFor(rp.CurrentWorldId) != nil {
			continue
		}
		if err := s.enterInstance(rp, inst); err != nil {
			msg := "The portal fizzles: " + err.Error()
			rp.PendingHudMessage = &msg
			continue
		}
		entered++
	}
	if entered == 0 {
		s.closeRift(inst) // everyone who asked has gone: nobody to save it for
	}
}
