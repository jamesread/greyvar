package greyvarserver

// Unlocks (GDD section 7): areas the players open together. A project
// (server/dat/unlocks.yml) closes some grids: walking off an edge into them
// is refused until it is done. Players contribute its materials at the
// site entity ("@project:<name>"), from what they carry then the depot,
// and it also needs someone in the world to have cleared a rift level.
// Progress is kept in $GREYVAR_STATE_DIR/unlocks.json.

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	common "github.com/jamesread/greyvar/datlib/common"
	"github.com/jamesread/greyvar/datlib/dialogs"
	log "github.com/sirupsen/logrus"
	"gopkg.in/yaml.v3"
)

const projectDialogPrefix = "@project:"

type unlockDef struct {
	Title     string         `yaml:"title"`
	World     string         `yaml:"world"`
	Grids     []string       `yaml:"grids"`
	Needs     map[string]int `yaml:"needs"`
	RiftLevel int            `yaml:"riftLevel"`
	Blocked   string         `yaml:"blocked"`
	// Repairs: maps whose broken tiles (broken bridges) this project
	// repairs; using one opens the project (bridges.go).
	Repairs []string `yaml:"repairs"`
}

type unlockProgress struct {
	Given map[string]int `json:"given"`
	Done  bool           `json:"done"`
}

func unlocksPath() string { return filepath.Join(stateDir(), "unlocks.json") }

func (s *serverInterface) unlockDefs() map[string]*unlockDef {
	if s.unlocks == nil {
		var file struct {
			Unlocks map[string]*unlockDef `yaml:"unlocks"`
		}
		data, err := os.ReadFile(filepath.Join(common.DatDir(), "unlocks.yml"))
		if err == nil {
			err = yaml.Unmarshal(data, &file)
		}
		if err != nil && !os.IsNotExist(err) {
			log.Warnf("Cannot read unlocks.yml: %v", err)
		}
		s.unlocks = file.Unlocks
		if s.unlocks == nil {
			s.unlocks = map[string]*unlockDef{}
		}
		s.unlockState = map[string]*unlockProgress{}
		if data, err := os.ReadFile(unlocksPath()); err == nil {
			if err := json.Unmarshal(data, &s.unlockState); err != nil {
				log.Warnf("Cannot read %s: %v", unlocksPath(), err)
			}
		}
	}
	return s.unlocks
}

func (s *serverInterface) unlockProgressFor(name string) *unlockProgress {
	s.unlockDefs()
	p := s.unlockState[name]
	if p == nil {
		p = &unlockProgress{Given: map[string]int{}}
		s.unlockState[name] = p
	}
	if p.Given == nil {
		p.Given = map[string]int{}
	}
	return p
}

func (s *serverInterface) saveUnlocks() {
	data, err := json.MarshalIndent(s.unlockState, "", "  ")
	if err == nil {
		err = os.MkdirAll(stateDir(), 0o755)
	}
	if err == nil {
		tmp := unlocksPath() + ".tmp"
		if err = os.WriteFile(tmp, data, 0o644); err == nil {
			err = os.Rename(tmp, unlocksPath())
		}
	}
	if err != nil {
		log.Warnf("Cannot save unlocks: %v", err)
	}
}

// gridLocked is the message for a grid still closed by a project, "" if open.
func (s *serverInterface) gridLocked(worldId, gridId string) string {
	for name, u := range s.unlockDefs() {
		if u.World != worldId || s.unlockProgressFor(name).Done {
			continue
		}
		for _, g := range u.Grids {
			if g == gridId {
				return u.Blocked
			}
		}
	}
	return ""
}

// bestRiftLevel is the highest rift level anyone has cleared.
func (s *serverInterface) bestRiftLevel() int {
	best := 0
	for _, lvl := range s.riftState().progress {
		best = max(best, lvl)
	}
	return best
}

func sortedKeys(m map[string]int) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

func (s *serverInterface) projectDialog(rp *RemotePlayer, name string) *dialogs.Dialog {
	u := s.unlockDefs()[name]
	d := &dialogs.Dialog{Speaker: "Project", Start: "project", Nodes: map[string]*dialogs.Node{}}
	if u == nil {
		d.Nodes["project"] = &dialogs.Node{Text: "Nothing to build here.", Options: []dialogs.Option{{Label: "Leave"}}}
		return d
	}
	d.Speaker = u.Title
	p := s.unlockProgressFor(name)
	if s.freeBuild && !p.Done {
		d.Nodes["project"] = &dialogs.Node{
			Text: "Free build is on (impulse 102): nothing is needed.",
			Options: []dialogs.Option{
				{Label: "Build it", Action: "project:give:" + name, Goto: "project"},
				{Label: "Leave"},
			},
		}
		return d
	}
	var lines []string
	for _, it := range sortedKeys(u.Needs) {
		// Green: what's still needed, you can give; red: you can't (yet).
		left := u.Needs[it] - p.Given[it]
		if left <= 0 {
			lines = append(lines, fmt.Sprintf("%s %d/%d (done)", itemNeed(it, u.Needs[it], u.Needs[it]), p.Given[it], u.Needs[it]))
			continue
		}
		lines = append(lines, fmt.Sprintf("%s %d/%d (you can give %d)", itemNeed(it, left, s.haveFor(rp, it)), p.Given[it], u.Needs[it], s.haveFor(rp, it)))
	}
	text := "Rebuild it together: everyone's materials count.\n" + strings.Join(lines, "\n")
	if u.RiftLevel > 0 {
		text += fmt.Sprintf("\nAlso needs someone to have cleared rift level %d (best so far: %d).", u.RiftLevel, s.bestRiftLevel())
	}
	if p.Done {
		text = "Rebuilt. " + u.Title + " is open."
	}
	if rp.shopNote != "" {
		text = rp.shopNote + "\n" + text
		rp.shopNote = ""
	}
	node := &dialogs.Node{Text: text}
	if !p.Done {
		node.Options = append(node.Options, dialogs.Option{Label: "Give what I can", Action: "project:give:" + name, Goto: "project"})
	}
	node.Options = append(node.Options, dialogs.Option{Label: "Leave"})
	d.Nodes["project"] = node
	return d
}

// projectAction contributes rp's materials ("project:give:<name>").
func (s *serverInterface) projectAction(rp *RemotePlayer, action string) {
	name := strings.TrimPrefix(action, "project:give:")
	u := s.unlockDefs()[name]
	if u == nil {
		return
	}
	p := s.unlockProgressFor(name)
	if p.Done {
		return
	}
	if s.freeBuild {
		s.checkUnlock(name)
		s.saveUnlocks()
		return
	}
	dep := s.depot(rp.CurrentWorldId)
	var gave []string
	for _, it := range sortedKeys(u.Needs) {
		want := u.Needs[it] - p.Given[it]
		if want <= 0 {
			continue
		}
		fromHand := min(want, int(rp.inventoryCount(it)))
		if fromHand > 0 {
			rp.removeInventoryItem(it, int32(fromHand))
			rp.PendingInventoryUpdate = true
		}
		fromDepot := min(want-fromHand, dep.Items[it])
		if fromDepot > 0 {
			dep.Items[it] -= fromDepot
			dep.record(rp.Username, it, -fromDepot)
		}
		if n := fromHand + fromDepot; n > 0 {
			p.Given[it] += n
			gave = append(gave, itemAmount(it, n))
		}
	}
	if len(gave) == 0 {
		rp.shopNote = "(You have none of what it needs yet.)"
	} else {
		rp.shopNote = "(Gave " + strings.Join(gave, ", ") + ".)"
		s.saveDepots()
	}
	s.checkUnlock(name)
	s.saveUnlocks()
}

// checkUnlock completes a project once everything is in.
func (s *serverInterface) checkUnlock(name string) {
	u := s.unlockDefs()[name]
	p := s.unlockProgressFor(name)
	if p.Done || u == nil {
		return
	}
	if !s.freeBuild {
		for it, n := range u.Needs {
			if p.Given[it] < n {
				return
			}
		}
		if s.bestRiftLevel() < u.RiftLevel {
			return
		}
	}
	p.Done = true
	s.saveUnlocks()
	s.showUnlockSites(name)
	msg := u.Title + " is open!"
	if s.repairGrids(name, true) > 0 {
		msg += " The bridge is repaired."
	}
	for _, other := range s.remotePlayers {
		if other.CurrentWorldId == u.World {
			m := msg
			other.PendingHudMessage = &m
			other.PendingHudEntityId = 0
		}
	}
	log.WithFields(log.Fields{"unlock": name}).Info("Unlocked")
}

// showUnlockSites sets the project's site entities to built.
func (s *serverInterface) showUnlockSites(name string) {
	for _, e := range s.entityInstances {
		if def := s.entityDefinitions[e.Definition]; def != nil && def.Dialog == projectDialogPrefix+name {
			s.setEntityState(e, "built")
		}
	}
}
