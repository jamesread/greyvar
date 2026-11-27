package greyvarserver

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/jamesread/greyvar/datlib/dialogs"
	"github.com/jamesread/greyvar/datlib/rigs"
	pb "github.com/jamesread/greyvar/server/gen/greyvarprotocol"
	log "github.com/sirupsen/logrus"
)

// activeDialog is where a player is in a conversation with an NPC.
type activeDialog struct {
	entityId int64
	name     string
	node     string
	// cell anchors a dialog opened at a map cell, not an NPC (a broken
	// bridge's repair project): the player must stay in reach of it.
	cell *dialogCell
}

type dialogCell struct {
	grid     string
	row, col uint32
}

// startCellDialog opens a dialog at a map cell (no NPC; bridges.go).
func (s *serverInterface) startCellDialog(rp *RemotePlayer, row, col uint32, name string) bool {
	d := s.dialogFor(rp, name)
	if d == nil {
		return false
	}
	rp.dialog = &activeDialog{name: name, cell: &dialogCell{grid: rp.CurrentGridId, row: row, col: col}}
	s.sendDialogNode(rp, nil, name, d, d.Start)
	return true
}

func (s *serverInterface) dialog(name string) *dialogs.Dialog {
	if d, ok := s.dialogs[name]; ok {
		return d
	}
	d, err := dialogs.Read(name)
	if err != nil {
		log.Warnf("dialog %q: %v", name, err)
		return nil
	}
	if s.dialogs == nil {
		s.dialogs = map[string]*dialogs.Dialog{}
	}
	s.dialogs[name] = d
	return d
}

// startDialog opens an NPC's conversation for rp (interact key).
func (s *serverInterface) startDialog(rp *RemotePlayer, ent *Entity, name string) bool {
	d := s.dialogFor(rp, name)
	if d == nil {
		return false
	}
	s.faceTowards(ent, rp)
	s.sendDialogNode(rp, ent, name, d, d.Start)
	return true
}

func (s *serverInterface) sendDialogNode(rp *RemotePlayer, ent *Entity, name string, d *dialogs.Dialog, nodeName string) {
	node := d.Nodes[nodeName]
	// Effects first, so the text's balances and tallies include them.
	var notes []string
	if node.Deposit != "" {
		notes = append(notes, s.depositNote(rp, node.Deposit))
	}
	if node.Study != "" {
		notes = append(notes, s.studyNote(rp, node.Study, node.Pay))
	}
	give := node.Give != ""
	if node.Take != "" {
		note, ok := s.trade(rp, node.Take, node.Request)
		notes = append(notes, note)
		give = give && ok
	}
	if give {
		if got := s.grantLoot(rp, parseLoot(node.Give)); got != "" {
			notes = append(notes, "(Got "+got+")")
		}
	}
	text := dialogs.FillBalances(node.Text, func(item string) int64 {
		return s.accountBalance(rp.Username, item)
	})
	text = dialogs.FillStudied(text, func(item string) int { return rp.studied[item] })
	for _, n := range notes {
		if n != "" {
			text += "\n" + n
		}
	}
	text = strings.TrimPrefix(text, "\n")
	var entityId int64
	var cell *dialogCell
	if ent != nil {
		entityId = ent.ServerId
	} else if rp.dialog != nil && rp.dialog.name == name {
		cell = rp.dialog.cell
	}
	msg := &pb.Dialog{EntityId: entityId, Node: nodeName, Speaker: d.Speaker, Text: text}
	studied := rp.studied[d.Studied()]
	for _, o := range node.Options {
		label := o.Label
		if len(o.Wear) > 0 && s.wearing(rp, o.Wear) {
			label += " (wearing)"
		}
		if o.Research > studied {
			label = fmt.Sprintf("??? (study %d more %s)", o.Research-studied, itemTitle(s, d.Studied())+"s")
		}
		msg.Options = append(msg.Options, &pb.DialogOption{Label: label, Ends: o.Goto == "", Wear: o.Wear, Item: o.Item, Status: o.Status})
	}
	msg.Layout = node.Layout
	if node.ShowCoins {
		// What the player can spend: carried, then banked with Herman.
		carried, banked := s.coinsAvailable(rp)
		msg.ShowCoins, msg.Coins = true, carried+banked
	}
	rp.dialog = &activeDialog{entityId: entityId, name: name, node: nodeName, cell: cell}
	rp.currentFrame.Dialog = msg
}

// npcRiftGoto: a dialog option's goto that sends the player into a rift.
const npcRiftGoto = "@rift"

// processDialogChoiceRequest follows the picked option. The choice must be
// for the node this player was last shown, and the NPC still within reach.
func processDialogChoiceRequest(s *serverInterface, rp *RemotePlayer, req *pb.DialogChoiceRequest) {
	at := rp.dialog
	// A game mode's dialog (lua_dialogs.go): no NPC, no distance check.
	if at != nil && at.name == luaDialogName {
		s.luaDialogChoice(rp, req)
		return
	}
	if at == nil || at.entityId != req.GetEntityId() || at.node != req.GetNode() {
		return
	}
	d := s.dialogFor(rp, at.name)
	var ent *Entity
	if at.cell != nil {
		// Opened at a cell: still on that map, still in reach of it.
		if d == nil || rp.Entity == nil || rp.CurrentGridId != at.cell.grid || !cellInReach(rp.Entity, at.cell.row, at.cell.col) {
			rp.dialog = nil
			return
		}
	} else {
		ent = s.entityInstances[at.entityId]
		if ent == nil || d == nil || ent.WorldId != rp.CurrentWorldId || ent.GridId != rp.CurrentGridId || !s.inInteractRange(rp.Entity, ent) {
			rp.dialog = nil
			return
		}
	}
	node := d.Nodes[at.node]
	i := int(req.GetOption())
	if node == nil || i < 0 || i >= len(node.Options) {
		return
	}
	if node.Options[i].Research > rp.studied[d.Studied()] {
		// Still locked: show the same node again.
		s.sendDialogNode(rp, ent, at.name, d, at.node)
		return
	}
	if wear := node.Options[i].Wear; len(wear) > 0 {
		s.applyWear(rp, wear)
	}
	s.publish(&Event{Name: "dialog_choice", Player: rp, Entity: ent, Choice: node.Options[i].Label, Speaker: d.Speaker, Node: at.node,
		World: rp.CurrentWorldId, Grid: rp.CurrentGridId})
	next := node.Options[i].Goto
	if next == "" {
		rp.dialog = nil
	}
	if action := node.Options[i].Action; action != "" {
		switch {
		case strings.HasPrefix(action, "rift:"):
			s.riftDialogAction(rp, ent, action)
		case strings.HasPrefix(action, "shop:"):
			s.shopAction(rp, action)
		case strings.HasPrefix(action, "depot:"):
			s.depotAction(rp, action)
		case strings.HasPrefix(action, "craft:"):
			s.craftAction(rp, action)
		case strings.HasPrefix(action, "project:"):
			s.projectAction(rp, action)
		}
		// Generated dialogs show the result (balances, notes): rebuild.
		if nd := s.dialogFor(rp, at.name); nd != nil {
			d = nd
		}
	}
	if next == "" {
		return
	}
	// "@rift" (or "@rift:<level>"): the NPC sends the player into their
	// next puzzle rift; everyone sent by this NPC while it runs joins the
	// same one (a party), formed off the frame loop (rift_async.go).
	if (next == npcRiftGoto || strings.HasPrefix(next, npcRiftGoto+":")) && ent != nil {
		rp.dialog = nil
		req := RiftRequest{Key: "npc:" + ent.Definition}
		if lvl, err := strconv.Atoi(strings.TrimPrefix(next, npcRiftGoto+":")); err == nil && lvl > 0 {
			req.Level = lvl
		}
		if err := s.enterRiftSoon(rp, req); err != nil {
			msg := "Not now: " + err.Error()
			rp.PendingHudMessage = &msg
			rp.PendingHudEntityId = ent.ServerId
		}
		return
	}
	// "@shop:seeds": another dialog takes the conversation over (an NPC
	// who also keeps a shop).
	if strings.HasPrefix(next, "@") && ent != nil {
		if !s.startDialog(rp, ent, next) {
			rp.dialog = nil
		}
		return
	}
	if ent != nil {
		s.faceTowards(ent, rp)
	}
	s.sendDialogNode(rp, ent, at.name, d, next)
}

// splitWear sorts a dialog option's wear into rig layer variants (styles)
// and colour slot palettes. "hair" is both a layer and a colour slot, so the
// value decides: a variant of the layer (hair: long) is a style, anything
// else (hair: blonde) a colour.
func (s *serverInterface) splitWear(r *rigs.Rig, wear map[string]string) (parts, palettes map[string]string) {
	parts, palettes = map[string]string{}, map[string]string{}
	for k, v := range wear {
		if isLayerVariant(r, k, v) {
			parts[k] = v
		} else if _, ok := r.Palettes[k]; ok {
			palettes[k] = v
		} else {
			parts[k] = v // unknown: Apply reports it
		}
	}
	return parts, palettes
}

func isLayerVariant(r *rigs.Rig, layer, variant string) bool {
	for _, l := range r.Layers {
		if l.Name != layer {
			continue
		}
		for _, v := range l.Variants {
			if v == variant {
				return true
			}
		}
	}
	return false
}

func (s *serverInterface) currentLook(rp *RemotePlayer) rigs.Appearance {
	if rp.Entity != nil && rp.Entity.Appearance != nil {
		return *rp.Entity.Appearance
	}
	return s.defaultLook(rp.Username)
}

// applyWear changes rp's look (e.g. a tailor's new shirt) for everyone.
func (s *serverInterface) applyWear(rp *RemotePlayer, wear map[string]string) {
	if s.rigs == nil || rp.Entity == nil {
		return
	}
	look := s.currentLook(rp)
	r := s.rigFor(&look)
	// Keep what this size has (a child has no shoes layer): the rest of
	// the outfit still applies.
	wp, wpal := s.splitWear(r, wear)
	parts, palettes, dropped := knownOnly(r, wp, wpal)
	if len(dropped) > 0 {
		log.Debugf("wear %v on the %s rig: skipping %v", wear, r.Size, dropped)
	}
	next, err := r.Apply(look, parts, palettes)
	if err != nil {
		log.Warnf("dialog wear %v: %v", wear, err)
		return
	}
	setAppearance(s, rp, next)
}

// wearing reports whether rp already looks like wear.
func (s *serverInterface) wearing(rp *RemotePlayer, wear map[string]string) bool {
	if s.rigs == nil {
		return false
	}
	look := s.currentLook(rp)
	parts, palettes := s.splitWear(s.rigFor(&look), wear)
	for k, v := range parts {
		if look.Parts[k] != v {
			return false
		}
	}
	for k, v := range palettes {
		if look.Palettes[k] != v {
			return false
		}
	}
	return true
}

// dialogFor is the conversation name opens for rp: a generated one (the
// notice board, requests.go) or dat/dialogs/<name>.yml.
func (s *serverInterface) dialogFor(rp *RemotePlayer, name string) *dialogs.Dialog {
	if name == requestBoardDialog {
		return s.requestBoard(rp)
	}
	if key, ok := strings.CutPrefix(name, riftPortalDialog); ok {
		return s.riftPortalChoice(rp, key)
	}
	if station, ok := strings.CutPrefix(name, craftDialogPrefix); ok {
		return s.craftDialog(rp, station)
	}
	if project, ok := strings.CutPrefix(name, projectDialogPrefix); ok {
		return s.projectDialog(rp, project)
	}
	if name == depotDialog {
		return s.depotDialogFor(rp)
	}
	if shop, ok := strings.CutPrefix(name, shopDialogPrefix); ok {
		return s.shopDialog(rp, shop)
	}
	return s.dialog(name)
}

// trade takes the items in take from rp. With request set, it also marks
// that notice-board request done (and refuses if it already is).
func (s *serverInterface) trade(rp *RemotePlayer, take, request string) (string, bool) {
	if request != "" && s.requestDone(rp, request) {
		return "(You have already done this one.)", false
	}
	want := parseLoot(take)
	var short []string
	for _, w := range want {
		if have := rp.inventoryCount(w.Item); int64(have) < int64(w.Count) {
			short = append(short, itemAmount(w.Item, int64(w.Count)-int64(have)))
		}
	}
	if len(short) > 0 {
		return "(You still need " + strings.Join(short, ", ") + ".)", false
	}
	var gave []string
	for _, w := range want {
		rp.removeInventoryItem(w.Item, int32(w.Count))
		gave = append(gave, itemAmount(w.Item, w.Count))
	}
	rp.PendingInventoryUpdate = true
	if request != "" {
		s.markRequestDone(rp, request)
	}
	return "(Handed over " + strings.Join(gave, ", ") + ")", true
}

// studyNote hands every carried item to the NPC to study, paying pay for
// each, and adds them to the player's tally.
func (s *serverInterface) studyNote(rp *RemotePlayer, item, pay string) string {
	n := rp.inventoryCount(item)
	if n <= 0 || !rp.removeInventoryItem(item, n) {
		return fmt.Sprintf("(You have no %ss to study. Studied so far: %d)", itemTitle(s, item), rp.studied[item])
	}
	if rp.studied == nil {
		rp.studied = map[string]int{}
	}
	rp.studied[item] += int(n)
	rp.PendingInventoryUpdate = true
	note := fmt.Sprintf("(Handed over %s. Studied so far: %d)", itemAmount(item, n), rp.studied[item])
	if pay != "" {
		loot := parseLoot(pay)
		for i := range loot {
			loot[i].Count *= n
		}
		if got := s.grantLoot(rp, loot); got != "" {
			note += "\n(Got " + got + ")"
		}
	}
	s.saveProfile(rp)
	return note
}
