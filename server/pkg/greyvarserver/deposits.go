package greyvarserver

// Resource deposits (GDD section 4): entities whose entdef has a deposit
// (server/dat/entdefs/deposit_*.yml). The use key gathers one of the
// deposit's item by hand, then that deposit needs gatherCooldownMs before
// the same player can gather from it again: enough to get started or top up,
// while machines (machines.go) are for quantity.

import "fmt"

const gatherCooldownMs = 6000

// gatherReady reports whether rp may gather from ent now.
func (rp *RemotePlayer) gatherReady(ent *Entity, now int64) bool {
	return now-rp.gatheredAt[ent.ServerId] >= gatherCooldownMs
}

// gatherDeposit hands rp one of the deposit's item, or says to wait.
func (s *serverInterface) gatherDeposit(rp *RemotePlayer, ent *Entity) bool {
	def := s.entityDefinitions[ent.Definition]
	if def == nil || def.Deposit == nil {
		return false
	}
	now := nowMs()
	if !rp.gatherReady(ent, now) {
		sayAt(rp, ent, "Nothing more to gather by hand just yet.")
		return true
	}
	if rp.gatheredAt == nil {
		rp.gatheredAt = map[int64]int64{}
	}
	rp.gatheredAt[ent.ServerId] = now
	rp.addInventoryItem(def.Deposit.Item, 1)
	rp.PendingInventoryUpdate = true
	sayAt(rp, ent, fmt.Sprintf("+1 %s", itemTitle(s, def.Deposit.Item)))
	return true
}
