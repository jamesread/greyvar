package greyvarserver

// The use hint: what the use key would do for a player right now, sent
// (ServerUpdate.useHint) whenever it changes so touch clients can show a
// Use button only when it would do something, labelled with what. The
// label follows the interact key's own order (frame_interact.go): stand up
// from a seat; an entity in reach (talk, read, try on, pull, use, open,
// close, take); a free seat (sit); the faced cell (harvest, plant). The
// entity is the one the hint is about, so the button acts on exactly it.

import (
	"strings"

	pb "github.com/jamesread/greyvar/server/gen/greyvarprotocol"
)

// entityUseLabel is what using ent would do, "" for nothing.
func (s *serverInterface) entityUseLabel(rp *RemotePlayer, ent *Entity) string {
	entdef := s.entityDefinitions[ent.Definition]
	if entdef == nil {
		return ""
	}
	if wear := entityWear(ent); len(wear) > 0 && ent.Appearance != nil {
		return "Try on"
	}
	if isRiftTotem(ent) {
		return s.totemUseLabel(rp, ent)
	}
	if entdef.Dialog != "" {
		switch {
		case entdef.Dialog == requestBoardDialog:
			return "Read"
		case strings.HasPrefix(entdef.Dialog, craftDialogPrefix):
			return "Craft"
		case entdef.Dialog == depotDialog:
			return "Open"
		case strings.HasPrefix(entdef.Dialog, projectDialogPrefix):
			return "Build"
		}
		return "Talk"
	}
	if entdef.Pushable {
		return "Pull"
	}
	if entdef.Deposit != nil {
		return s.depositUseLabel(rp, ent)
	}
	if m := s.machineFor(ent); m != nil {
		return s.machineUseLabel(rp, m)
	}
	if in := entdef.Interact; in != nil {
		switch {
		case len(in.Toggle) > 0:
			return "Use"
		case in.Open != "" && ent.State == in.Open:
			if in.Close == "" {
				return "" // opened for good
			}
			return "Close"
		case in.Open != "":
			return "Open"
		}
		return ""
	}
	if len(lootFor(ent, entdef)) > 0 {
		return "Take"
	}
	if s.entityUseMsg(ent) != "" {
		return useMsgLabel
	}
	return ""
}

// useHint works out the hint for rp.
func (s *serverInterface) useHint(rp *RemotePlayer) *pb.UseHint {
	if rp == nil || rp.Entity == nil || rp.dialog != nil || rp.NeedsGridUpdate {
		return &pb.UseHint{}
	}
	if rp.seat != nil {
		return &pb.UseHint{Label: "Stand"}
	}
	// The nearest entity in reach that using would do something with.
	var best *pb.UseHint
	bestD := int32(1 << 30)
	for _, ent := range s.entitiesOnGrid(rp.CurrentWorldId, rp.CurrentGridId) {
		if ent.ServerId == rp.Entity.ServerId || ent.Definition == "player" || !s.inInteractRange(rp.Entity, ent) {
			continue
		}
		label := s.entityUseLabel(rp, ent)
		if label == "" {
			continue
		}
		d := max(absInt32(ent.X-rp.Entity.X), absInt32(ent.Y-rp.Entity.Y))
		// Equally near: people first (talk, read) over things.
		people := label == "Talk" || label == "Read"
		if d < bestD || d == bestD && people && best != nil && best.Label != "Talk" && best.Label != "Read" {
			best, bestD = &pb.UseHint{Label: label, EntityId: ent.ServerId}, d
		}
	}
	if best != nil {
		return best
	}
	if _, ok := s.findSeat(rp); ok {
		return &pb.UseHint{Label: "Sit"}
	}
	if s.useMsgProp(rp) != nil {
		return &pb.UseHint{Label: useMsgLabel}
	}
	if label := s.brokenBridgeUseLabel(rp); label != "" {
		return &pb.UseHint{Label: label}
	}
	if row, col := facedCellOf(rp); s.sandUseLabel(rp, row, col) != "" {
		return &pb.UseHint{Label: s.sandUseLabel(rp, row, col)}
	}
	if label := s.cellUseLabel(rp); label != "" {
		return &pb.UseHint{Label: label}
	}
	return &pb.UseHint{}
}

// facedCellOf is the cell rp faces (as the client's facedCell.js: 12 px
// from its cell centre in the facing direction).
func facedCellOf(rp *RemotePlayer) (uint32, uint32) {
	fx, fy := rp.faceX, rp.faceY
	if fx == 0 && fy == 0 {
		fy = 1
	}
	cx := rp.Entity.X + 8 + fx*12
	cy := rp.Entity.Y + 8 + fy*12
	if cx < 0 {
		cx = 0
	}
	if cy < 0 {
		cy = 0
	}
	return uint32(cy / 16), uint32(cx / 16)
}

// cellUseLabel: harvest a ripe crop, or plant the held seeds, on the faced cell.
func (s *serverInterface) cellUseLabel(rp *RemotePlayer) string {
	c := s.crops
	if !c.enabled() {
		return ""
	}
	grid := s.gridForPlayer(rp)
	row, col := facedCellOf(rp)
	if grid == nil || row >= grid.RowCount || col >= grid.ColCount || !cellInReach(rp.Entity, row, col) {
		return ""
	}
	if cell, ok := c.world(rp.CurrentWorldId)[cropKey{rp.CurrentGridId, row, col}]; ok {
		def := c.defs[cell.Crop]
		advanceCrop(def, cell, nowMs())
		if cell.Stage >= def.RipeStage() {
			return "Harvest"
		}
		return ""
	}
	held := ""
	if rp.Entity.Appearance != nil {
		held = rp.Entity.Appearance.HeldItem
	}
	if cropId, isSeed := c.seedToCrop[held]; isSeed && s.cropPlantable(rp, row, col, c.defs[cropId]) {
		return "Plant"
	}
	return ""
}

// frameUseHint sends rp's hint when it changed.
func frameUseHint(s *serverInterface, p *RemotePlayer) {
	h := s.useHint(p)
	if p.useHint != nil && p.useHint.Label == h.Label && p.useHint.EntityId == h.EntityId {
		return
	}
	p.useHint = h
	if p.currentFrame != nil {
		p.currentFrame.UseHint = h
	}
}
