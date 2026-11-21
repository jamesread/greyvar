package greyvarserver

// Crafting stations (GDD section 6): workbench, kiln, forge. A recipe with a
// station (server/dat/recipes, `station:`) is made at that station: using
// the station opens its recipes ("@craft:<station>"). Ingredients come from
// what the player carries first, then from the world's depot (depot.go), so
// nobody has to fetch from the depot only to carry it to the bench.

import (
	"fmt"
	"sort"
	"strings"

	"github.com/jamesread/greyvar/datlib/dialogs"
	"github.com/jamesread/greyvar/datlib/recipes"
)

const craftDialogPrefix = "@craft:"

// stationRecipes are the recipes made at a station, by title.
func (s *serverInterface) stationRecipes(station string) []*recipes.RecipeDefinition {
	var out []*recipes.RecipeDefinition
	for _, r := range s.recipeDefinitions {
		if r.Station == station {
			out = append(out, r)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Title < out[j].Title })
	return out
}

// haveFor is how many of item rp can use: carried plus the depot.
func (s *serverInterface) haveFor(rp *RemotePlayer, item string) int {
	return int(rp.inventoryCount(item)) + s.depot(rp.CurrentWorldId).Items[item]
}

func (s *serverInterface) canCraft(rp *RemotePlayer, r *recipes.RecipeDefinition) bool {
	for _, in := range r.Inputs {
		if s.haveFor(rp, in.Item) < int(in.Count) {
			return false
		}
	}
	return true
}

// takeIngredients uses carried items first, then the depot's.
func (s *serverInterface) takeIngredients(rp *RemotePlayer, r *recipes.RecipeDefinition) {
	d := s.depot(rp.CurrentWorldId)
	usedDepot := false
	for _, in := range r.Inputs {
		need := int(in.Count)
		fromHand := min(need, int(rp.inventoryCount(in.Item)))
		if fromHand > 0 {
			rp.removeInventoryItem(in.Item, int32(fromHand))
		}
		if rest := need - fromHand; rest > 0 {
			d.Items[in.Item] -= rest
			d.record(rp.Username, in.Item, -rest)
			usedDepot = true
		}
	}
	rp.PendingInventoryUpdate = true
	if usedDepot {
		s.saveDepots()
	}
}

// recipeLine is "3x <planks> Planks: 2x <wood>", each ingredient green if
// rp has enough (carried plus the depot) and red if not.
func (s *serverInterface) recipeLine(rp *RemotePlayer, r *recipes.RecipeDefinition) string {
	var ins []string
	for _, in := range r.Inputs {
		ins = append(ins, itemNeed(in.Item, in.Count, s.haveFor(rp, in.Item)))
	}
	var outs []string
	for _, o := range r.Outputs {
		outs = append(outs, itemAmount(o.Item, o.Count)+" "+itemTitle(s, o.Item))
	}
	return strings.Join(outs, ", ") + ": " + strings.Join(ins, ", ")
}

func (s *serverInterface) craftDialog(rp *RemotePlayer, station string) *dialogs.Dialog {
	title := station
	if def := s.entityDefinitions[station]; def != nil && def.Title != "" {
		title = strings.ToUpper(station[:1]) + station[1:]
	}
	d := &dialogs.Dialog{Speaker: title, Start: "craft", Nodes: map[string]*dialogs.Node{}}
	text := "Uses what you carry first, then the depot's stock."
	if rp.shopNote != "" {
		text = rp.shopNote
		rp.shopNote = ""
	}
	// A grid of what this station makes (the client shows each as its icon,
	// green if you have what it needs, red if not; the label lists them).
	node := &dialogs.Node{Text: text, Layout: "grid"}
	for _, r := range s.stationRecipes(station) {
		status, item := "short", ""
		if s.canCraft(rp, r) {
			status = "ok"
		}
		if len(r.Outputs) > 0 {
			item = r.Outputs[0].Item
		}
		node.Options = append(node.Options, dialogs.Option{Label: s.recipeLine(rp, r), Action: "craft:" + r.ID, Goto: "craft", Item: item, Status: status})
	}
	node.Options = append(node.Options, dialogs.Option{Label: "Leave"})
	d.Nodes["craft"] = node
	return d
}

// craftAction makes one of a recipe ("craft:<id>") at the station in use.
func (s *serverInterface) craftAction(rp *RemotePlayer, action string) {
	r := s.recipeDefinitions[strings.TrimPrefix(action, "craft:")]
	if r == nil {
		return
	}
	if !s.canCraft(rp, r) {
		var short []string
		for _, in := range r.Inputs {
			if have := s.haveFor(rp, in.Item); have < int(in.Count) {
				short = append(short, itemAmount(in.Item, int(in.Count)-have))
			}
		}
		rp.shopNote = "(Still need " + strings.Join(short, ", ") + ".)"
		return
	}
	s.takeIngredients(rp, r)
	rp.grantOutputs(r.Outputs)
	var made []string
	for _, o := range r.Outputs {
		made = append(made, itemAmount(o.Item, o.Count))
	}
	rp.shopNote = fmt.Sprintf("(Made %s.)", strings.Join(made, ", "))
}

// nearStation reports whether a station of that kind is within reach.
func (s *serverInterface) nearStation(rp *RemotePlayer, station string) bool {
	for _, e := range s.entitiesOnGrid(rp.CurrentWorldId, rp.CurrentGridId) {
		if e.Definition == station && s.inInteractRange(rp.Entity, e) {
			return true
		}
	}
	return false
}
