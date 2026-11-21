package greyvarserver

// The depot (GDD sections 5 and 10): the world's shared stockpile. Machines
// belong to everyone, so their output goes here rather than to whoever
// collects first: opening the depot (or checking a machine) sweeps every
// machine's output in. Anyone can take what they need or put in what they
// carry, and a ledger records who put in and took out what, so freeloading
// is visible. Kept per world in $GREYVAR_STATE_DIR/depot.json.
//
// The depot entity's dialog is "@depot" (entdefs/depot.yml).

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/jamesread/greyvar/datlib/dialogs"
	log "github.com/sirupsen/logrus"
)

const (
	depotDialog   = "@depot"
	ledgerEntries = 30
)

type ledgerEntry struct {
	At   int64  `json:"at"` // unix ms
	Who  string `json:"who"`
	Item string `json:"item"`
	N    int    `json:"n"` // + put in, - taken out
}

type depotStock struct {
	Items  map[string]int `json:"items"`
	Ledger []ledgerEntry  `json:"ledger"`
}

func depotPath() string { return filepath.Join(stateDir(), "depot.json") }

// depot is a world's stock, loaded on first use.
func (s *serverInterface) depot(worldId string) *depotStock {
	if s.depots == nil {
		s.depots = map[string]*depotStock{}
		if data, err := os.ReadFile(depotPath()); err == nil {
			if err := json.Unmarshal(data, &s.depots); err != nil {
				log.Warnf("Cannot read %s: %v", depotPath(), err)
			}
		}
	}
	d := s.depots[worldId]
	if d == nil {
		d = &depotStock{Items: map[string]int{}}
		s.depots[worldId] = d
	}
	if d.Items == nil {
		d.Items = map[string]int{}
	}
	return d
}

func (s *serverInterface) saveDepots() {
	data, err := json.MarshalIndent(s.depots, "", "  ")
	if err == nil {
		err = os.MkdirAll(stateDir(), 0o755)
	}
	if err == nil {
		tmp := depotPath() + ".tmp"
		if err = os.WriteFile(tmp, data, 0o644); err == nil {
			err = os.Rename(tmp, depotPath())
		}
	}
	if err != nil {
		log.Warnf("Cannot save depots: %v", err)
	}
}

func (d *depotStock) record(who, item string, n int) {
	d.Ledger = append(d.Ledger, ledgerEntry{At: time.Now().UnixMilli(), Who: who, Item: item, N: n})
	if len(d.Ledger) > ledgerEntries {
		d.Ledger = d.Ledger[len(d.Ledger)-ledgerEntries:]
	}
}

// sweepMachines moves every machine's output in a world into its depot.
func (s *serverInterface) sweepMachines(worldId string) int {
	now := nowMs()
	d := s.depot(worldId)
	moved := 0
	for _, m := range s.machineStore().machines {
		if m.World != worldId {
			continue
		}
		s.produce(m, now)
		if m.Stored > 0 {
			d.Items[m.Item] += m.Stored
			d.record("machines", m.Item, m.Stored)
			moved += m.Stored
			m.Stored = 0
		}
	}
	if moved > 0 {
		s.saveMachines()
		s.saveDepots()
	}
	return moved
}

// playerLabel is how the ledger names a player.
func playerLabel(username string) string {
	if strings.HasPrefix(username, "p-") && len(username) > 6 {
		return "Player " + username[2:6]
	}
	return username
}

func (s *serverInterface) depotDialogFor(rp *RemotePlayer) *dialogs.Dialog {
	s.sweepMachines(rp.CurrentWorldId)
	d := s.depot(rp.CurrentWorldId)
	dlg := &dialogs.Dialog{Speaker: "Depot", Start: "depot", Nodes: map[string]*dialogs.Node{}}

	var lines []string
	items := make([]string, 0, len(d.Items))
	for it, n := range d.Items {
		if n > 0 {
			items = append(items, it)
		}
	}
	sort.Strings(items)
	for _, it := range items {
		lines = append(lines, fmt.Sprintf("%s x%d", itemTitle(s, it), d.Items[it]))
	}
	stock := "Empty."
	if len(lines) > 0 {
		stock = strings.Join(lines, ", ")
	}
	text := "Shared by everyone; the machines send their output here.\n" + stock
	if rp.shopNote != "" {
		text = rp.shopNote + "\n" + stock
		rp.shopNote = ""
	}
	node := &dialogs.Node{Text: text}
	for _, it := range items {
		node.Options = append(node.Options, dialogs.Option{
			Label: fmt.Sprintf("Take %s (%d)", itemTitle(s, it), d.Items[it]), Action: "depot:take:" + it, Goto: "depot"})
	}
	if s.carriedResources(rp) > 0 {
		node.Options = append(node.Options, dialogs.Option{Label: "Put in what I carry", Action: "depot:put", Goto: "depot"})
	}
	node.Options = append(node.Options, dialogs.Option{Label: "Ledger", Goto: "ledger"}, dialogs.Option{Label: "Leave"})
	dlg.Nodes["depot"] = node

	var entries []string
	for i := len(d.Ledger) - 1; i >= 0 && len(entries) < 8; i-- {
		e := d.Ledger[i]
		verb := "put in"
		n := e.N
		if n < 0 {
			verb, n = "took", -n
		}
		entries = append(entries, fmt.Sprintf("%s %s %s x%d", playerLabel(e.Who), verb, itemTitle(s, e.Item), n))
	}
	ledger := "Nothing yet."
	if len(entries) > 0 {
		ledger = strings.Join(entries, "\n")
	}
	dlg.Nodes["ledger"] = &dialogs.Node{Text: "Latest first:\n" + ledger, Options: []dialogs.Option{{Label: "Back", Goto: "depot"}, {Label: "Leave"}}}
	return dlg
}

// depotItem: items that go in a depot (resources and crafted materials).
func (s *serverInterface) depotItem(item string) bool {
	def := s.itemDefinitions[item]
	return def != nil && (def.Category == "material" || def.Category == "crafted")
}

func (s *serverInterface) carriedResources(rp *RemotePlayer) int {
	n := 0
	for _, it := range rp.Inventory {
		if s.depotItem(it.Definition) {
			n += int(it.Count)
		}
	}
	return n
}

// depotAction: "depot:take:<item>" takes all of it; "depot:put" puts in
// every resource carried.
func (s *serverInterface) depotAction(rp *RemotePlayer, action string) {
	d := s.depot(rp.CurrentWorldId)
	switch {
	case strings.HasPrefix(action, "depot:take:"):
		it := strings.TrimPrefix(action, "depot:take:")
		n := d.Items[it]
		if n <= 0 {
			return
		}
		d.Items[it] = 0
		rp.addInventoryItem(it, int32(n))
		rp.PendingInventoryUpdate = true
		d.record(rp.Username, it, -n)
		rp.shopNote = fmt.Sprintf("(Took %s x%d.)", itemTitle(s, it), n)
	case action == "depot:put":
		var put []string
		for _, inv := range append([]InventoryItem(nil), rp.Inventory...) {
			if !s.depotItem(inv.Definition) || inv.Count <= 0 {
				continue
			}
			rp.removeInventoryItem(inv.Definition, inv.Count)
			d.Items[inv.Definition] += int(inv.Count)
			d.record(rp.Username, inv.Definition, int(inv.Count))
			put = append(put, fmt.Sprintf("%s x%d", itemTitle(s, inv.Definition), inv.Count))
		}
		rp.PendingInventoryUpdate = true
		rp.shopNote = "(Put in " + strings.Join(put, ", ") + ".)"
	default:
		return
	}
	s.saveDepots()
}
