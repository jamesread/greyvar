package greyvarserver

import (
	"fmt"
	"sort"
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
	req := s.portalRequest(ent, vis)
	// A rift its party left is waiting: resume it, or abandon it?
	if s.savedRift(req.Key) != nil {
		s.startDialog(rp, ent, riftPortalDialog+req.Key)
		return
	}
	ps := s.riftState()
	// The totem in front of the portal chooses a new rift's kind, and the
	// offering on it is used up when that rift opens (rift_totem.go).
	if ps.instances[ps.byKey[req.Key]] == nil {
		if kind, totem := s.portalRiftKind(ent); kind != riftKindPuzzle {
			req.Kind = kind
			if _, err := s.enterRift(rp, req); err != nil {
				msg := "The portal fizzles: " + err.Error()
				rp.PendingHudMessage = &msg
				rp.PendingHudEntityId = ent.ServerId
				log.WithFields(log.Fields{"player": rp.Username, "kind": kind, "error": err.Error()}).Warn("Rift portal failed")
				return
			}
			s.setTotemOffering(totem, "")
			return
		}
	}
	// A new rift that needs supplies: say what to bring before going in.
	needs, shortcuts := s.portalSupplies(rp, req)
	if ps.instances[ps.byKey[req.Key]] == nil && (len(needs)+len(shortcuts) > 0 || s.portalDark(rp, req)) {
		s.startDialog(rp, ent, riftPortalDialog+req.Key)
		return
	}
	s.enterPortalRift(rp, ent, req)
}

// portalSupplies is what the rift rp would open from a portal needs, and
// what it can optionally use as a shortcut.
func (s *serverInterface) portalSupplies(rp *RemotePlayer, req RiftRequest) (needs, shortcuts map[string]int) {
	level := req.Level
	if level <= 0 {
		level = s.riftLevelCleared(rp.Username) + 1
	}
	spec := puzzlegen.Curve(level, 1, req.Mechanics)
	return spec.Needs(), spec.Shortcuts()
}

// portalDark: whether the rift rp would open has a dark room.
func (s *serverInterface) portalDark(rp *RemotePlayer, req RiftRequest) bool {
	level := req.Level
	if level <= 0 {
		level = s.riftLevelCleared(rp.Username) + 1
	}
	return len(puzzlegen.Curve(level, 1, req.Mechanics).DarkRooms) > 0
}

// portalRequest is the rift a portal opens (its key, level, mechanics).
func (s *serverInterface) portalRequest(ent *Entity, vis tiled.TypedTileVisual) RiftRequest {
	req := RiftRequest{Key: portalKey(ent)}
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
	return req
}

func (s *serverInterface) enterPortalRift(rp *RemotePlayer, ent *Entity, req RiftRequest) {
	// A new rift is generated off the frame loop (rift_async.go).
	if err := s.enterRiftSoon(rp, req); err != nil {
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

func (s *serverInterface) riftPortalChoice(rp *RemotePlayer, key string) *dialogs.Dialog {
	d := &dialogs.Dialog{Speaker: "Rift Portal", Start: "saved", Nodes: map[string]*dialogs.Node{}}
	d.Nodes["gone"] = &dialogs.Node{Text: "The rift collapses. Step on the portal again to open a new one.", Options: []dialogs.Option{{Label: "OK"}}}
	inst := s.savedRift(key)
	if inst == nil {
		// A new rift: what it needs, before going in.
		text := "The portal hums quietly."
		options := []dialogs.Option{{Label: "Step back"}}
		if portal := s.portalByKey(key); portal != nil {
			vis, _, _ := s.entityVisualInfo(portal)
			req := s.portalRequest(portal, vis)
			needs, shortcuts := s.portalSupplies(rp, req)
			list := func(m map[string]int) string {
				var lines []string
				for _, it := range sortedKeys(m) {
					lines = append(lines, fmt.Sprintf("%s (you carry %d)", s.supplyLineFor(it, m[it], rp.inventoryCount(it)), rp.inventoryCount(it)))
				}
				return strings.Join(lines, "\n")
			}
			switch {
			case len(needs) > 0:
				text = "The next rift has a supply cart to load. Bring:\n" + list(needs) +
					"\nYou can leave and come back for them: the rift waits for you."
			case len(shortcuts) > 0:
				text = "The next rift has a supply cart: loading it opens a door without solving that room. Optional:\n" + list(shortcuts) +
					"\nSolving it the hard way pays more."
			}
			if s.portalDark(rp, req) {
				dark := "One of its rooms is dark: carry a lantern to see further (forge on 1.2)."
				if len(needs)+len(shortcuts) == 0 {
					text = dark
				} else {
					text += "\n" + dark
				}
			}
			if len(needs)+len(shortcuts) > 0 || s.portalDark(rp, req) {
				options = []dialogs.Option{{Label: "Enter the rift", Action: "rift:enter"}, {Label: "Not now"}}
			}
		}
		d.Nodes["saved"] = &dialogs.Node{Text: text, Options: options}
		return d
	}
	left := riftSaveTTL - time.Since(inst.emptySince)
	d.Nodes["saved"] = &dialogs.Node{
		Text: fmt.Sprintf("The rift you left is still open: level %d. It closes in %d minutes if nobody goes back.%s",
			inst.spec.Level, int(left.Minutes())+1, s.riftNeedsNote(rp, inst)),
		Options: []dialogs.Option{
			{Label: fmt.Sprintf("Go back in (level %d)", inst.spec.Level), Action: "rift:resume"},
			{Label: "Abandon it", Action: "rift:abandon", Goto: "gone"},
			{Label: "Not now"},
		},
	}
	return d
}

// riftNeedsNote lists what a saved rift still needs: its supply carts not
// yet loaded. "" when nothing.
func (s *serverInterface) riftNeedsNote(rp *RemotePlayer, inst *rift) string {
	var need []string
	for _, e := range s.entityInstances {
		if e.WorldId == inst.id && e.Definition == "supplyCart" && e.State != "loaded" {
			for _, l := range parseLoot(e.Properties[propRequires]) {
				need = append(need, itemNeed(l.Item, max(l.Count, 1), rp.inventoryCount(l.Item)))
			}
		}
	}
	if len(need) == 0 {
		return ""
	}
	sort.Strings(need)
	return "\nIts supply cart still needs: " + strings.Join(need, ", ") + "."
}

// portalByKey finds the portal entity a key names.
func (s *serverInterface) portalByKey(key string) *Entity {
	for _, e := range s.entityInstances {
		if isRiftPortal(e) && portalKey(e) == key {
			return e
		}
	}
	return nil
}

// riftDialogAction runs a portal choice.
func (s *serverInterface) riftDialogAction(rp *RemotePlayer, ent *Entity, action string) {
	key := portalKey(ent)
	switch action {
	case "rift:enter":
		vis, _, _ := s.entityVisualInfo(ent)
		s.enterPortalRift(rp, ent, s.portalRequest(ent, vis))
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
