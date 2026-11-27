package greyvarserver

// Resource deposits (GDD section 4): entities whose entdef has a deposit
// (server/dat/entdefs/deposit_*.yml). The use key gathers the deposit's
// amount (deposit.amount, default 1) by hand; machines (machines.go) are for
// quantity.
//
// Some deposits need a tool in the bag (deposit.tool): a pickaxe for large
// and medium rocks and ore. Nothing a tool is made from needs that tool:
// loose stones and stumps are gathered by hand, so a player who has lost
// their tools can always make new ones. Rocks break (deposit.breaks): one smash gives the whole
// amount and the rock is gone for good, saved in state/broken.json so it
// stays gone after a restart. Other deposits rest for gatherCooldownMs
// before the same player can gather from them again.
//
// A tool swing lands on its last frame, not when the key is pressed (see
// pendingBreak). Some deposits take an optional tool (deposit.with): carry
// an axe and you chop a stump, a shovel and you dig sand or clay; the
// amount is the same as by hand. Bigger rocks take several hits (deposit.hits): each one
// cracks the rock a little more (states crack1, crack2) and the last breaks
// it and hands over its stone. Loose stones are picked up at once.

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	log "github.com/sirupsen/logrus"
)

const gatherCooldownMs = 6000

// gatherReady reports whether rp may gather from ent now.
func (rp *RemotePlayer) gatherReady(ent *Entity, now int64) bool {
	return now-rp.gatheredAt[ent.ServerId] >= gatherCooldownMs
}

// hasTool reports whether rp carries the tool a deposit needs (or it needs none).
func (rp *RemotePlayer) hasTool(tool string) bool {
	return tool == "" || rp.inventoryCount(tool) > 0
}

// pendingBreak: a deposit being worked with a tool, whose swing lands at
// `at` (ms), its last frame: a rock is hit (hitRock), anything else
// gathered (gather) for `by`.
type pendingBreak struct {
	ent    *Entity
	by     *RemotePlayer
	at     int64
	gather bool
	dig    bool // digging it up (deposit.digUp)
}

// breakingDeposit reports whether ent is already being smashed.
func (s *serverInterface) breakingDeposit(ent *Entity) bool {
	for _, b := range s.breaking {
		if b.ent == ent {
			return true
		}
	}
	return false
}

// swingLastFrameMs is how long after it starts rp's swing of tool at target
// reaches its last frame (the player's rig's clip for it, e.g. chop<Facing>,
// falling back to the pickaxe's swing<Facing>, else 0).
func (s *serverInterface) swingLastFrameMs(rp *RemotePlayer, target *Entity, tool string) int64 {
	r := s.rigFor(rp.Entity.Appearance)
	if r == nil {
		return 0
	}
	facing := facingToward(rp.Entity, target)
	for _, clip := range []string{swingTools[tool] + facing, swingTools[tool] + "Down", "swing" + facing, "swingDown"} {
		if ms, ok := r.LastFrameAtMs(clip); ok {
			return int64(ms)
		}
	}
	return 0
}

// tickBreaking lands the swings that have reached their last frame.
func (s *serverInterface) tickBreaking(now int64) {
	keep := s.breaking[:0]
	for _, b := range s.breaking {
		if now < b.at {
			keep = append(keep, b)
			continue
		}
		if s.entityInstances[b.ent.ServerId] != b.ent {
			continue
		}
		if b.dig {
			s.finishDigUp(b.by, b.ent)
		} else if b.gather {
			s.gather(b.by, b.ent)
		} else {
			s.hitRock(b.by, b.ent)
		}
	}
	s.breaking = keep
}

// hitRock lands one tool hit on a rock: it cracks, or on its last hit
// breaks (finishBreak).
func (s *serverInterface) hitRock(rp *RemotePlayer, ent *Entity) {
	def := s.entityDefinitions[ent.Definition]
	if def == nil || def.Deposit == nil {
		return
	}
	hits := max(def.Deposit.Hits, 1)
	ent.damage++
	if ent.damage >= hits {
		s.finishBreak(rp, ent)
		return
	}
	// Crack stages 1 and 2 spread over the hits before the last.
	stage := (ent.damage*2 + hits - 1) / hits // ceil(damage*2/hits)
	s.setEntityState(ent, fmt.Sprintf("crack%d", min(max(stage, 1), 2)))
}

// finishBreak hands rp the rock's amount and takes it out for good.
func (s *serverInterface) finishBreak(rp *RemotePlayer, ent *Entity) {
	def := s.entityDefinitions[ent.Definition]
	if def == nil || def.Deposit == nil {
		return
	}
	n := def.Deposit.GatherAmount()
	rp.addInventoryItem(def.Deposit.Item, n)
	got := []string{"+" + itemAmount(def.Deposit.Item, n)}
	// and what else it drops (a felled tree's seeds)
	for _, item := range sortedKeys(def.Deposit.Drops) {
		if c := def.Deposit.Drops[item]; c > 0 {
			rp.addInventoryItem(item, int32(c))
			got = append(got, "+"+itemAmount(item, c))
		}
	}
	rp.PendingInventoryUpdate = true
	sayAt(rp, ent, strings.Join(got, " "))
	// Last state before it goes, for the sound (client SoundEffects): a rock
	// broken with a tool, or loose stones picked up by hand.
	if def.Deposit.Tool != "" {
		s.setEntityState(ent, "broken")
	} else {
		s.setEntityState(ent, "picked")
	}
	if isPlanted(ent) {
		// grown from a seed: its stump takes its place in planted.json
		s.despawnEntity(ent.ServerId)
		s.setPlanted(ent.WorldId, ent.GridId, ent.X, ent.Y, def.Deposit.Becomes)
		if def.Deposit.Becomes != "" {
			s.spawnPlanted(ent.WorldId, ent.GridId, ent.X, ent.Y, def.Deposit.Becomes)
		}
		return
	}
	s.breakDeposit(ent)
	s.leaveRemains(ent.WorldId, ent.GridId, ent.X, ent.Y, def.Deposit.Becomes)
}

// digsUp: rp holds the tool that digs ent out (deposit.digUp).
func (s *serverInterface) digsUp(rp *RemotePlayer, ent *Entity) bool {
	def := s.entityDefinitions[ent.Definition]
	return def != nil && def.Deposit != nil && def.Deposit.DigUp != "" && rp.heldItem() == def.Deposit.DigUp
}

// finishDigUp hands rp what digging ent out gives and takes it away for good
// (state/broken.json, dugKey): the ground is clear.
func (s *serverInterface) finishDigUp(rp *RemotePlayer, ent *Entity) {
	def := s.entityDefinitions[ent.Definition]
	if def == nil || def.Deposit == nil {
		return
	}
	n := max(def.Deposit.DigAmount, 1)
	rp.addInventoryItem(def.Deposit.Item, int32(n))
	rp.PendingInventoryUpdate = true
	sayAt(rp, ent, "+"+itemAmount(def.Deposit.Item, n))
	s.setEntityState(ent, "dug")
	if isPlanted(ent) {
		s.despawnEntity(ent.ServerId)
		s.setPlanted(ent.WorldId, ent.GridId, ent.X, ent.Y, "")
		return
	}
	s.brokenDeposits()[dugKey(ent.WorldId, ent.GridId, ent.X, ent.Y)] = true
	s.despawnEntity(ent.ServerId)
	s.saveBroken()
}

// leaveRemains puts what a broken deposit leaves (deposit.becomes: a felled
// tree's stump) where it stood. Nothing for "".
func (s *serverInterface) leaveRemains(worldId, gridId string, x, y int32, becomes string) *Entity {
	if becomes == "" {
		return nil
	}
	// Entdefs load as maps use them: the stump's may not be in yet.
	s.loadEntdef(becomes)
	def := s.entityDefinitions[becomes]
	if def == nil {
		return nil
	}
	ent := &Entity{Definition: becomes, State: def.InitialState, ServerId: s.nextEntityId(), X: x, Y: y,
		WorldId: worldId, GridId: gridId, Spawned: true, Properties: map[string]string{}}
	s.entityInstances[ent.ServerId] = ent
	return ent
}

// gatherDeposit hands rp the deposit's amount, or says what's missing.
func (s *serverInterface) gatherDeposit(rp *RemotePlayer, ent *Entity) bool {
	def := s.entityDefinitions[ent.Definition]
	if def == nil || def.Deposit == nil {
		return false
	}
	if s.breakingDeposit(ent) {
		return true // mid-swing: it breaks on the swing's last frame
	}
	dep := def.Deposit
	// Holding its dig tool (a shovel at a stump): dig it out.
	if s.digsUp(rp, ent) {
		now := nowMs()
		s.broadcastSwing(rp, ent, dep.DigUp)
		if ms := s.swingLastFrameMs(rp, ent, dep.DigUp); ms > 0 {
			s.breaking = append(s.breaking, pendingBreak{ent: ent, by: rp, at: now + ms, dig: true})
			return true
		}
		s.finishDigUp(rp, ent)
		return true
	}
	if !rp.hasTool(dep.Tool) {
		sayAt(rp, ent, fmt.Sprintf("You need %s for this. Make one at a workbench.", withArticle(strings.ToLower(itemTitle(s, dep.Tool)))))
		return true
	}
	now := nowMs()
	if !dep.Breaks && !rp.gatherReady(ent, now) {
		sayAt(rp, ent, "Nothing more to gather by hand just yet.")
		return true
	}
	if tool := dep.ToolFor(rp.hasTool); swingTools[tool] != "" {
		s.broadcastSwing(rp, ent, tool)
		if ms := s.swingLastFrameMs(rp, ent, tool); ms > 0 {
			s.breaking = append(s.breaking, pendingBreak{ent: ent, by: rp, at: now + ms, gather: !dep.Breaks})
			return true
		}
	}
	if dep.Breaks {
		s.hitRock(rp, ent)
		return true
	}
	s.gather(rp, ent)
	return true
}

// gather hands rp a resting deposit's amount; it then rests.
func (s *serverInterface) gather(rp *RemotePlayer, ent *Entity) {
	def := s.entityDefinitions[ent.Definition]
	if def == nil || def.Deposit == nil {
		return
	}
	dep := def.Deposit
	now := nowMs()
	n := dep.GatherAmount()
	rp.addInventoryItem(dep.Item, n)
	rp.PendingInventoryUpdate = true
	sayAt(rp, ent, "+"+itemAmount(dep.Item, n))
	if rp.gatheredAt == nil {
		rp.gatheredAt = map[int64]int64{}
	}
	rp.gatheredAt[ent.ServerId] = now
}

// withArticle is "a pickaxe", "an axe".
func withArticle(title string) string {
	if title == "" {
		return "a tool"
	}
	switch title[0] {
	case 'A', 'E', 'I', 'O', 'U', 'a', 'e', 'i', 'o', 'u':
		return "an " + title
	}
	return "a " + title
}

// --- broken deposits ---------------------------------------------------------

func brokenPath() string { return filepath.Join(stateDir(), "broken.json") }

func brokenKey(world, grid string, x, y int32) string {
	return fmt.Sprintf("%s/%s/%d,%d", world, grid, x, y)
}

// dugKey marks a deposit dug out there (a stump, placed or left by a
// felled tree): nothing stands there any more.
func dugKey(world, grid string, x, y int32) string {
	return brokenKey(world, grid, x, y) + "#dug"
}

// brokenDeposits is the set of smashed deposits (brokenKey), loaded once.
func (s *serverInterface) brokenDeposits() map[string]bool {
	if s.broken != nil {
		return s.broken
	}
	s.broken = map[string]bool{}
	if data, err := os.ReadFile(brokenPath()); err == nil {
		var keys []string
		if err := json.Unmarshal(data, &keys); err != nil {
			log.Warnf("Cannot read %s: %v", brokenPath(), err)
		}
		for _, k := range keys {
			s.broken[k] = true
		}
	}
	return s.broken
}

// breakDeposit takes a smashed deposit out of the world for good.
func (s *serverInterface) breakDeposit(ent *Entity) {
	s.brokenDeposits()[brokenKey(ent.WorldId, ent.GridId, ent.X, ent.Y)] = true
	s.despawnEntity(ent.ServerId)
	s.saveBroken()
}

func (s *serverInterface) saveBroken() {
	keys := make([]string, 0, len(s.broken))
	for k := range s.broken {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	data, err := json.MarshalIndent(keys, "", "  ")
	if err == nil {
		err = os.MkdirAll(stateDir(), 0o755)
	}
	if err == nil {
		tmp := brokenPath() + ".tmp"
		if err = os.WriteFile(tmp, data, 0o644); err == nil {
			err = os.Rename(tmp, brokenPath())
		}
	}
	if err != nil {
		log.Warnf("Cannot save broken deposits: %v", err)
	}
}

// forgetBrokenDeposits clears the smashed deposits of a world that is gone
// (a closed rift), so a later world with the same id starts whole.
func (s *serverInterface) forgetBrokenDeposits(worldId string) {
	broken := s.brokenDeposits()
	prefix := worldId + "/"
	changed := false
	for k := range broken {
		if strings.HasPrefix(k, prefix) {
			delete(broken, k)
			changed = true
		}
	}
	if changed {
		s.saveBroken()
	}
}

// removeBrokenDeposits drops a grid's smashed and dug-out deposits as it
// loads, leaving their remains (a felled tree's stump) unless those were
// dug out too.
func (s *serverInterface) removeBrokenDeposits(worldId, gridId string) {
	broken := s.brokenDeposits()
	if len(broken) == 0 {
		return
	}
	for _, e := range s.entitiesOnGrid(worldId, gridId) {
		def := s.entityDefinitions[e.Definition]
		if def == nil || def.Deposit == nil {
			continue
		}
		dug := broken[dugKey(worldId, gridId, e.X, e.Y)]
		switch {
		case def.Deposit.Breaks && broken[brokenKey(worldId, gridId, e.X, e.Y)]:
			// Its remains (a felled tree's stump), unless dug out since.
			delete(s.entityInstances, e.ServerId)
			if !dug {
				s.leaveRemains(worldId, gridId, e.X, e.Y, def.Deposit.Becomes)
			}
		case dug:
			delete(s.entityInstances, e.ServerId) // a placed stump, dug out
		}
	}
}

// --- starter tools -------------------------------------------------------------

// starterTools are handed to every player once: rocks need a pickaxe and
// wood an axe, and making either at a workbench needs stone and wood.
var starterTools = []string{"pickaxe", "axe"}

// giveStarterTools hands rp the starter tools, once per profile.
func (s *serverInterface) giveStarterTools(rp *RemotePlayer) {
	if rp.hadStarterTools {
		return
	}
	for _, t := range starterTools {
		if s.itemDefinitions[t] != nil && rp.inventoryCount(t) == 0 {
			rp.addInventoryItem(t, 1)
		}
	}
	rp.hadStarterTools = true
	rp.PendingInventoryUpdate = true
}
