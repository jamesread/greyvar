package greyvarserver

// The rift totem (entdefs/riftTotem.yml) stands in front of a rift portal.
// Using it puts an accepted item from the bag on it (dat/rift_offerings.yml);
// using it again takes the item back. The next rift its portal opens follows
// the offering, which that uses up: a rift coin opens a resource rift
// (resource_rift.go). With no offering, the portal opens a puzzle rift.
//
// Offerings are kept in state/totems.json so a restart doesn't lose them.

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	common "github.com/jamesread/greyvar/datlib/common"
	log "github.com/sirupsen/logrus"
	"gopkg.in/yaml.v3"
)

const (
	riftTotemDef = "riftTotem"
	riftKindPuzzle   = ""
	riftKindResource = "resource"
)

// riftOffering is what an item placed on a totem does.
type riftOffering struct {
	Rift string `yaml:"rift"`
	Says string `yaml:"says"`
}

func isRiftTotem(ent *Entity) bool { return ent != nil && ent.Definition == riftTotemDef }

// riftOfferings is dat/rift_offerings.yml, loaded once.
func (s *serverInterface) riftOfferings() map[string]riftOffering {
	if s.offerings != nil {
		return s.offerings
	}
	var file struct {
		Offerings map[string]riftOffering `yaml:"offerings"`
	}
	path := filepath.Join(common.DatDir(), "rift_offerings.yml")
	if data, err := os.ReadFile(path); err == nil {
		if err := yaml.Unmarshal(data, &file); err != nil {
			log.Warnf("Cannot read %s: %v", path, err)
		}
	}
	s.offerings = file.Offerings
	if s.offerings == nil {
		s.offerings = map[string]riftOffering{}
	}
	return s.offerings
}

func totemsPath() string { return filepath.Join(stateDir(), "totems.json") }

func totemKey(ent *Entity) string {
	return fmt.Sprintf("%s/%s/%d,%d", ent.WorldId, ent.GridId, ent.X, ent.Y)
}

// totemStore: the item on each totem (by totemKey), loaded once.
func (s *serverInterface) totemStore() map[string]string {
	if s.totems != nil {
		return s.totems
	}
	s.totems = map[string]string{}
	if data, err := os.ReadFile(totemsPath()); err == nil {
		if err := json.Unmarshal(data, &s.totems); err != nil {
			log.Warnf("Cannot read %s: %v", totemsPath(), err)
		}
	}
	return s.totems
}

func (s *serverInterface) saveTotems() {
	data, err := json.MarshalIndent(s.totemStore(), "", "  ")
	if err == nil {
		err = os.MkdirAll(stateDir(), 0o755)
	}
	if err == nil {
		tmp := totemsPath() + ".tmp"
		if err = os.WriteFile(tmp, data, 0o644); err == nil {
			err = os.Rename(tmp, totemsPath())
		}
	}
	if err != nil {
		log.Warnf("Cannot save totems: %v", err)
	}
}

// totemOffering is the item on a totem, "" for none.
func (s *serverInterface) totemOffering(totem *Entity) string {
	return s.totemStore()[totemKey(totem)]
}

func (s *serverInterface) setTotemOffering(totem *Entity, item string) {
	if item == "" {
		delete(s.totemStore(), totemKey(totem))
		s.setEntityState(totem, "empty")
	} else {
		s.totemStore()[totemKey(totem)] = item
		s.setEntityState(totem, "offered")
	}
	s.saveTotems()
}

// showTotemOfferings sets a grid's totems' state from the store as it loads.
func (s *serverInterface) showTotemOfferings(worldId, gridId string) {
	for _, e := range s.entitiesOnGrid(worldId, gridId) {
		if isRiftTotem(e) && s.totemOffering(e) != "" {
			e.State = "offered"
		}
	}
}

// offeringToPlace is the accepted item rp would put on a totem: the held
// one if it is accepted, else the first accepted item they carry.
func (s *serverInterface) offeringToPlace(rp *RemotePlayer) string {
	offerings := s.riftOfferings()
	if held := rp.heldItem(); held != "" {
		if _, ok := offerings[held]; ok && rp.inventoryCount(held) > 0 {
			return held
		}
	}
	items := make([]string, 0, len(offerings))
	for it := range offerings {
		items = append(items, it)
	}
	sort.Strings(items)
	for _, it := range items {
		if rp.inventoryCount(it) > 0 {
			return it
		}
	}
	return ""
}

// useRiftTotem: place an offering, or take the one there back.
func (s *serverInterface) useRiftTotem(rp *RemotePlayer, totem *Entity) bool {
	if on := s.totemOffering(totem); on != "" {
		rp.addInventoryItem(on, 1)
		rp.PendingInventoryUpdate = true
		s.setTotemOffering(totem, "")
		sayAt(rp, totem, fmt.Sprintf("You take back the %s. The portal will open a puzzle rift.", itemTitle(s, on)))
		return true
	}
	item := s.offeringToPlace(rp)
	if item == "" {
		items := make([]string, 0, len(s.riftOfferings()))
		for it := range s.riftOfferings() {
			items = append(items, it)
		}
		sort.Strings(items)
		msg := "The totem's dish is empty, so the portal opens a puzzle rift."
		for _, it := range items {
			msg += fmt.Sprintf(" Place %s on it for a %s rift.", withArticle(strings.ToLower(itemTitle(s, it))), s.riftOfferings()[it].Rift)
		}
		sayAt(rp, totem, msg)
		return true
	}
	if !rp.removeInventoryItem(item, 1) {
		return false
	}
	rp.PendingInventoryUpdate = true
	s.setTotemOffering(totem, item)
	sayAt(rp, totem, s.riftOfferings()[item].Says)
	return true
}

// totemUseLabel is the use hint for a totem.
func (s *serverInterface) totemUseLabel(rp *RemotePlayer, totem *Entity) string {
	if s.totemOffering(totem) != "" {
		return "Take back"
	}
	if s.offeringToPlace(rp) != "" {
		return "Place"
	}
	return "Look"
}

// portalTotem is the portal's totem, or nil: the nearest totem on its map
// whose own nearest portal is this one. A totem can stand anywhere on the
// map (the plaza puts it at the foot of the dais); with two portals on a map,
// each totem serves the closer one.
func (s *serverInterface) portalTotem(portal *Entity) *Entity {
	ents := s.entitiesOnGrid(portal.WorldId, portal.GridId)
	nearest := func(from *Entity, want func(*Entity) bool) *Entity {
		var best *Entity
		var bestD int32
		for _, e := range ents {
			if e == from || !want(e) {
				continue
			}
			if d := max(absInt32(e.X-from.X), absInt32(e.Y-from.Y)); best == nil || d < bestD {
				best, bestD = e, d
			}
		}
		return best
	}
	totem := nearest(portal, isRiftTotem)
	if totem == nil || nearest(totem, isRiftPortal) != portal {
		return nil
	}
	return totem
}

// portalRiftKind is the kind of rift a portal would open now (its totem's
// offering), and the totem holding it.
func (s *serverInterface) portalRiftKind(portal *Entity) (string, *Entity) {
	totem := s.portalTotem(portal)
	if totem == nil {
		return riftKindPuzzle, nil
	}
	if on := s.totemOffering(totem); on != "" {
		if o, ok := s.riftOfferings()[on]; ok {
			return o.Rift, totem
		}
	}
	return riftKindPuzzle, nil
}
