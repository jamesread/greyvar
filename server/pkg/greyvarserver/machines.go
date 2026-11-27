package greyvarserver

// Machines (GDD section 5): built from a kit on a resource deposit, they
// make the deposit's item on their own, by timestamps like crops, so they
// keep producing while everyone is away, until their storage is full. They
// belong to the world (anyone may collect, load or upgrade) and are saved in
// $GREYVAR_STATE_DIR/machines.json. Building one replaces the deposit
// entity with the machine entity on the same cell; loading the world puts
// saved machines back in place of their deposits.
//
// Rules per kind are in server/dat/machines.yml.

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"

	common "github.com/jamesread/greyvar/datlib/common"
	"github.com/jamesread/greyvar/datlib/entdefs"
	log "github.com/sirupsen/logrus"
	"gopkg.in/yaml.v3"
)

type machineKind struct {
	Title        string   `yaml:"title"`
	Kit          string   `yaml:"kit"`
	Works        []string `yaml:"works"`
	CycleSec     int      `yaml:"cycleSec"`
	Yield        int      `yaml:"yield"`
	Storage      int      `yaml:"storage"`
	Input        string   `yaml:"input"`
	InputStorage int      `yaml:"inputStorage"`
}

// machine is one built machine.
type machine struct {
	World, Grid string
	X, Y        int32
	Kind        string
	Deposit     string // the deposit entdef it was built on (restored when loading)
	Item        string
	Stored      int
	Input       int
	LastAt      int64    // unix ms production is counted from
	Upgrades    []string `json:",omitempty"`
	entityId    int64
}

type machineStore struct {
	kinds    map[string]*machineKind
	machines map[string]*machine // by machineKey
}

func machineKey(world, grid string, x, y int32) string {
	return fmt.Sprintf("%s/%s/%d,%d", world, grid, x, y)
}

func machinesPath() string { return filepath.Join(stateDir(), "machines.json") }

func (s *serverInterface) machineStore() *machineStore {
	if s.machinesData != nil {
		return s.machinesData
	}
	ms := &machineStore{kinds: map[string]*machineKind{}, machines: map[string]*machine{}}
	var file struct {
		Machines map[string]*machineKind `yaml:"machines"`
	}
	if data, err := os.ReadFile(filepath.Join(common.DatDir(), "machines.yml")); err == nil {
		if err := yaml.Unmarshal(data, &file); err != nil {
			log.Warnf("Cannot read machines.yml: %v", err)
		}
		for k, v := range file.Machines {
			if v.CycleSec <= 0 {
				v.CycleSec = 30
			}
			if v.Yield <= 0 {
				v.Yield = 1
			}
			ms.kinds[k] = v
		}
	}
	if data, err := os.ReadFile(machinesPath()); err == nil {
		var saved []*machine
		if err := json.Unmarshal(data, &saved); err != nil {
			log.Warnf("Cannot read %s: %v", machinesPath(), err)
		}
		for _, m := range saved {
			ms.machines[machineKey(m.World, m.Grid, m.X, m.Y)] = m
		}
	}
	s.machinesData = ms
	return ms
}

func (s *serverInterface) saveMachines() {
	ms := s.machineStore()
	list := make([]*machine, 0, len(ms.machines))
	for _, m := range ms.machines {
		list = append(list, m)
	}
	sort.Slice(list, func(i, j int) bool {
		return machineKey(list[i].World, list[i].Grid, list[i].X, list[i].Y) < machineKey(list[j].World, list[j].Grid, list[j].X, list[j].Y)
	})
	data, err := json.MarshalIndent(list, "", "  ")
	if err == nil {
		err = os.MkdirAll(stateDir(), 0o755)
	}
	if err == nil {
		tmp := machinesPath() + ".tmp"
		if err = os.WriteFile(tmp, data, 0o644); err == nil {
			err = os.Rename(tmp, machinesPath())
		}
	}
	if err != nil {
		log.Warnf("Cannot save machines: %v", err)
	}
}

// machineFor is the machine an entity is, if any.
func (s *serverInterface) machineFor(ent *Entity) *machine {
	if ent == nil {
		return nil
	}
	m := s.machineStore().machines[machineKey(ent.WorldId, ent.GridId, ent.X, ent.Y)]
	if m == nil || m.entityId != ent.ServerId {
		return nil
	}
	return m
}

// kindForKit is the machine a kit builds, and whether it works item.
func (s *serverInterface) kindForKit(kit string) (string, *machineKind) {
	for name, k := range s.machineStore().kinds {
		if k.Kit == kit {
			return name, k
		}
	}
	return "", nil
}

func (k *machineKind) works(item string) bool {
	for _, w := range k.Works {
		if w == item {
			return true
		}
	}
	return false
}

// machineStats are a machine's numbers with its upgrades applied
// (upgrades.go); inputHalf is input used per cycle in half units.
func (s *serverInterface) machineStats(m *machine) (cycleMs int64, yield, storage, inputHalf int) {
	k := s.machineStore().kinds[m.Kind]
	if k == nil {
		return 60000, 1, 10, 0
	}
	perCycle := 0
	if k.Input != "" {
		perCycle = 1
	}
	return applyUpgrades(m.Upgrades, int64(k.CycleSec)*1000, k.Yield, k.Storage, perCycle)
}

// produce brings a machine's output up to now.
func (s *serverInterface) produce(m *machine, now int64) {
	cycleMs, yield, storage, inputHalf := s.machineStats(m)
	if m.LastAt == 0 || now < m.LastAt {
		m.LastAt = now
		return
	}
	cycles := int((now - m.LastAt) / cycleMs)
	if cycles <= 0 {
		return
	}
	if inputHalf > 0 && cycles > m.Input*2/inputHalf {
		cycles = m.Input * 2 / inputHalf
	}
	room := (storage - m.Stored + yield - 1) / yield
	if cycles > room {
		cycles = room
	}
	m.Stored += cycles * yield
	if m.Stored > storage {
		m.Stored = storage
	}
	m.Input -= (cycles*inputHalf + 1) / 2
	if m.Input < 0 {
		m.Input = 0
	}
	// Full or out of input: the clock restarts when it can run again.
	if m.Stored >= storage || (inputHalf > 0 && m.Input*2 < inputHalf) {
		m.LastAt = now
	} else {
		m.LastAt += int64(cycles) * cycleMs
	}
}

// spawnMachineEntity puts a machine's entity on its cell.
func (s *serverInterface) spawnMachineEntity(m *machine) *Entity {
	s.loadEntdef(m.Kind)
	def := s.entityDefinitions[m.Kind]
	state := "idle"
	if def != nil {
		state = def.InitialState
	}
	ent := &Entity{Definition: m.Kind, State: state, ServerId: s.nextEntityId(), X: m.X, Y: m.Y,
		GridId: m.Grid, WorldId: m.World, Spawned: true, Properties: map[string]string{}}
	s.entityInstances[ent.ServerId] = ent
	m.entityId = ent.ServerId
	return ent
}

// restoreMachines puts saved machines on a freshly loaded grid in place of
// the deposits they were built on.
func (s *serverInterface) restoreMachines(worldId, gridId string) {
	for _, m := range s.machineStore().machines {
		if m.World != worldId || m.Grid != gridId {
			continue
		}
		for _, e := range s.entitiesOnGrid(worldId, gridId) {
			if e.X == m.X && e.Y == m.Y && e.Definition == m.Deposit {
				delete(s.entityInstances, e.ServerId)
			}
		}
		s.spawnMachineEntity(m)
	}
}

// buildMachine builds the kit's machine on a deposit.
func (s *serverInterface) buildMachine(rp *RemotePlayer, dep *Entity, kit string) bool {
	def := s.entityDefinitions[dep.Definition]
	name, kind := s.kindForKit(kit)
	if def == nil || def.Deposit == nil || kind == nil {
		return false
	}
	if !kind.works(def.Deposit.Item) {
		sayAt(rp, dep, fmt.Sprintf("A %s can't work this.", kind.Title))
		return true
	}
	if !rp.removeInventoryItem(kit, 1) {
		return false
	}
	rp.PendingInventoryUpdate = true
	m := &machine{World: dep.WorldId, Grid: dep.GridId, X: dep.X, Y: dep.Y, Kind: name,
		Deposit: dep.Definition, Item: def.Deposit.Item, LastAt: nowMs()}
	s.machineStore().machines[machineKey(m.World, m.Grid, m.X, m.Y)] = m
	s.despawnEntity(dep.ServerId)
	ent := s.spawnMachineEntity(m)
	s.saveMachines()
	sayAt(rp, ent, fmt.Sprintf("Built a %s. It makes %s on its own.", kind.Title, itemTitle(s, m.Item)))
	return true
}

func (rp *RemotePlayer) heldItem() string {
	if rp.Entity != nil && rp.Entity.Appearance != nil {
		return rp.Entity.Appearance.HeldItem
	}
	return ""
}

// useMachine: load its input (holding it), add an upgrade (holding one,
// upgrades.go), send its output to the depot (depot.go), or say how it is
// doing.
func (s *serverInterface) useMachine(rp *RemotePlayer, ent *Entity, m *machine) bool {
	kind := s.machineStore().kinds[m.Kind]
	now := nowMs()
	s.produce(m, now)
	held := rp.heldItem()
	if kind != nil && kind.Input != "" && held == kind.Input {
		room := kind.InputStorage - m.Input
		n := int(rp.inventoryCount(held))
		if n > room {
			n = room
		}
		if n <= 0 {
			sayAt(rp, ent, fmt.Sprintf("The %s has all the %s it can hold.", kind.Title, itemTitle(s, held)))
			return true
		}
		rp.removeInventoryItem(held, int32(n))
		rp.PendingInventoryUpdate = true
		m.Input += n
		s.saveMachines()
		sayAt(rp, ent, fmt.Sprintf("Loaded %s (%d/%d).", itemAmount(held, n), m.Input, kind.InputStorage))
		return true
	}
	if isUpgradeItem(held) {
		return s.applyUpgradeItem(rp, ent, m, held)
	}
	if m.Stored > 0 {
		n := m.Stored
		s.sweepMachines(m.World)
		sayAt(rp, ent, fmt.Sprintf("Sent %s to the depot.", itemAmount(m.Item, n)))
		return true
	}
	sayAt(rp, ent, s.machineStatus(m, now))
	return true
}

func (s *serverInterface) machineStatus(m *machine, now int64) string {
	kind := s.machineStore().kinds[m.Kind]
	cycleMs, _, storage, inputHalf := s.machineStats(m)
	title := m.Kind
	if kind != nil {
		title = kind.Title
	}
	if inputHalf > 0 && m.Input*2 < inputHalf {
		return fmt.Sprintf("The %s needs %s to run.", title, itemTitle(s, kind.Input))
	}
	next := (cycleMs - (now-m.LastAt)%cycleMs + 999) / 1000
	return fmt.Sprintf("%s: %d/%d %s, next in %ds.", title, m.Stored, storage, itemRef(m.Item), next)
}

// machineUseLabel is the use hint for a machine.
func (s *serverInterface) machineUseLabel(rp *RemotePlayer, m *machine) string {
	kind := s.machineStore().kinds[m.Kind]
	held := rp.heldItem()
	switch {
	case kind != nil && kind.Input != "" && held == kind.Input:
		return "Load " + itemTitle(s, held)
	case isUpgradeItem(held):
		return "Upgrade"
	}
	s.produce(m, nowMs())
	if m.Stored > 0 {
		return fmt.Sprintf("To depot (%d)", m.Stored)
	}
	return "Check"
}

// depositUseLabel is the use hint for a deposit: build (holding a kit that
// works it) or gather.
func (s *serverInterface) depositUseLabel(rp *RemotePlayer, ent *Entity) string {
	def := s.entityDefinitions[ent.Definition]
	if _, kind := s.kindForKit(rp.heldItem()); kind != nil && def != nil && def.Deposit != nil && kind.works(def.Deposit.Item) {
		return "Build " + kind.Title
	}
	if s.breakingDeposit(ent) {
		return "" // mid-swing
	}
	if s.digsUp(rp, ent) {
		return "Dig up"
	}
	if def != nil && def.Deposit != nil && def.Deposit.Breaks {
		switch def.Deposit.Tool {
		case "":
			return "Pick up"
		case "axe":
			return "Fell"
		}
		return "Smash"
	}
	if rp.gatherReady(ent, nowMs()) {
		var dep *entdefs.Deposit
		if def != nil {
			dep = def.Deposit
		}
		switch dep.ToolFor(rp.hasTool) {
		case "axe":
			return "Chop"
		case "shovel":
			return "Dig"
		}
		return "Gather"
	}
	return ""
}
