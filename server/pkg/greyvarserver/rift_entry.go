package greyvarserver

import (
	"fmt"
	"time"
	"strconv"
	"strings"

	"github.com/jamesread/greyvar/datlib/dialogs"
	"github.com/jamesread/greyvar/datlib/tiled"
	pb "github.com/jamesread/greyvar/server/gen/greyvarprotocol"
	"github.com/jamesread/greyvar/world-generator/pkg/puzzlegen"
	log "github.com/sirupsen/logrus"
)

// Ways into rifts (rifts.go): the console `rift` command and the riftPortal
// pad.

func processRiftRequest(s *serverInterface, rp *RemotePlayer, req *pb.RiftRequest) {
	say := func(msg string) { rp.PendingConsoleMessages = append(rp.PendingConsoleMessages, msg) }
	if req.GetLeave() {
		if err := s.leaveRift(rp); err != nil {
			say("rift leave failed: " + err.Error())
			return
		}
		say("left the rift")
		return
	}
	mechanics, err := parseMechanicsList(req.GetMechanics())
	if err != nil {
		say("rift failed: " + err.Error())
		return
	}
	inst, err := s.enterRift(rp, RiftRequest{Level: int(req.GetLevel()), Seed: req.GetSeed(), Mechanics: mechanics})
	if err != nil {
		say("rift failed: " + err.Error())
		return
	}
	say(fmt.Sprintf("entered rift level %d (world %s, seed %d, %d actions at best; best cleared so far: %d). `rift leave` to flee.",
		inst.spec.Level, inst.id, inst.spec.Seed, inst.actions, s.riftLevelCleared(rp.Username)))
}

// parseMechanicsList: nil (the level's own mix) for none.
func parseMechanicsList(raw []string) ([]puzzlegen.Mechanic, error) {
	var names []string
	for _, r := range raw {
		for _, n := range strings.Split(r, ",") {
			if n = strings.TrimSpace(n); n != "" {
				names = append(names, n)
			}
		}
	}
	if len(names) == 0 {
		return nil, nil
	}
	return puzzlegen.ParseMechanics(names)
}

func isRiftPortal(ent *Entity) bool { return ent != nil && ent.Definition == "riftPortal" }

// portalKey names a portal stably (across world reloads): its map position.
func portalKey(ent *Entity) string {
	return fmt.Sprintf("portal:%s/%s/%d,%d", ent.WorldId, ent.GridId, ent.X, ent.Y)
}

// useRiftPortal: a player stepped onto a rift portal. They join the party
// in the rift open from it, or open one at one level above their best (or
// the portal's rift_level).
func (s *serverInterface) useRiftPortal(rp *RemotePlayer, ent *Entity, vis tiled.TypedTileVisual) {
	req := RiftRequest{Key: portalKey(ent)}
	// A rift its party left is waiting: resume it, or abandon it?
	if s.savedRift(req.Key) != nil {
		s.startDialog(rp, ent, riftPortalDialog+req.Key)
		return
	}
	if lvl, err := strconv.Atoi(strings.TrimSpace(entityProp(ent, vis, "rift_level"))); err == nil && lvl > 0 {
		req.Level = lvl
	}
	if raw := entityProp(ent, vis, "rift_mechanics"); raw != "" {
		ms, err := parseMechanicsList([]string{raw})
		if err != nil {
			log.Warnf("riftPortal %d: %v", ent.ServerId, err)
		}
		req.Mechanics = ms
	}
	if _, err := s.enterRift(rp, req); err != nil {
		msg := "The portal fizzles: " + err.Error()
		rp.PendingHudMessage = &msg
		rp.PendingHudEntityId = ent.ServerId
		log.WithFields(log.Fields{"player": rp.Username, "error": err.Error()}).Warn("Rift portal failed")
	}
}

// settleContacts marks what the player is standing on as already touched,
// so arriving on a pad (on a rift's entry teleporter, or back on the portal
// after a rift) does not
// set it off until they step off and on again.
func (s *serverInterface) settleContacts(rp *RemotePlayer) {
	if rp == nil || rp.Entity == nil {
		return
	}
	if rp.ActiveEntityIds == nil {
		rp.ActiveEntityIds = map[int64]bool{}
	}
	for _, ent := range s.entitiesOnGrid(rp.CurrentWorldId, rp.CurrentGridId) {
		if ent.Definition == "player" {
			continue
		}
		vis, ct, ok := s.entityVisualInfo(ent)
		if !ok || ct != tiled.CollisionPressure {
			continue
		}
		if hit, _ := s.entityContactTriggered(rp.Entity, ent, vis, ct); hit {
			rp.ActiveEntityIds[ent.ServerId] = true
		}
	}
}

// riftPortalDialog (+ the portal's key) is the choice a portal offers when
// the rift its party left is still saved.
const riftPortalDialog = "@rift:"

func (s *serverInterface) riftPortalChoice(key string) *dialogs.Dialog {
	d := &dialogs.Dialog{Speaker: "Rift Portal", Start: "saved", Nodes: map[string]*dialogs.Node{}}
	inst := s.savedRift(key)
	if inst == nil {
		d.Nodes["saved"] = &dialogs.Node{Text: "The portal hums quietly.", Options: []dialogs.Option{{Label: "Step back"}}}
		return d
	}
	left := riftSaveTTL - time.Since(inst.emptySince)
	d.Nodes["saved"] = &dialogs.Node{
		Text: fmt.Sprintf("The rift you left is still open: level %d. It closes in %d minutes if nobody goes back.%s",
			inst.spec.Level, int(left.Minutes())+1, s.riftNeedsNote(inst)),
		Options: []dialogs.Option{
			{Label: fmt.Sprintf("Go back in (level %d)", inst.spec.Level), Action: "rift:resume"},
			{Label: "Abandon it", Action: "rift:abandon", Goto: "gone"},
			{Label: "Not now"},
		},
	}
	d.Nodes["gone"] = &dialogs.Node{Text: "The rift collapses. Step on the portal again to open a new one.", Options: []dialogs.Option{{Label: "OK"}}}
	return d
}

// riftNeedsNote lists what a saved rift still needs (its item locks); ""
// when nothing.
func (s *serverInterface) riftNeedsNote(inst *rift) string { return "" }

// riftDialogAction runs a portal choice.
func (s *serverInterface) riftDialogAction(rp *RemotePlayer, ent *Entity, action string) {
	key := portalKey(ent)
	switch action {
	case "rift:resume":
		if _, err := s.enterRift(rp, RiftRequest{Key: key}); err != nil {
			msg := "The portal fizzles: " + err.Error()
			rp.PendingHudMessage = &msg
		}
	case "rift:abandon":
		if inst := s.savedRift(key); inst != nil {
			s.abandonRift(inst)
		}
	}
}
