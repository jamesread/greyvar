package greyvarserver

// Machine upgrades (GDD section 5): items bought from the machinist
// (machinist.go) and applied to one machine by using the machine while
// holding the upgrade. Each machine has machineUpgradeSlots, so upgrading
// is a choice (more speed, or more storage?). Applied upgrades stay with
// the machine.
//
//	upgrade_speed       cycles take 25% less time
//	upgrade_yield       one more item per cycle
//	upgrade_storage     holds 10 more
//	upgrade_efficiency  uses half the input (machines that take one)

import "fmt"

const machineUpgradeSlots = 3

var upgradeTitles = map[string]string{
	"upgrade_speed":      "Speed",
	"upgrade_yield":      "Yield",
	"upgrade_storage":    "Storage",
	"upgrade_efficiency": "Efficiency",
}

func isUpgradeItem(item string) bool { _, ok := upgradeTitles[item]; return ok }

// applyUpgrades turns base stats into upgraded ones. Input is counted in
// half units per cycle (2 = one per cycle, 1 = one every other cycle).
func applyUpgrades(ups []string, cycleMs int64, yield, storage, inputHalf int) (int64, int, int, int) {
	inputHalf *= 2
	for _, u := range ups {
		switch u {
		case "upgrade_speed":
			cycleMs = cycleMs * 3 / 4
		case "upgrade_yield":
			yield++
		case "upgrade_storage":
			storage += 10
		case "upgrade_efficiency":
			if inputHalf > 1 {
				inputHalf /= 2
			}
		}
	}
	if cycleMs < 1000 {
		cycleMs = 1000
	}
	return cycleMs, yield, storage, inputHalf
}

// applyUpgradeItem fits the held upgrade to a machine.
func (s *serverInterface) applyUpgradeItem(rp *RemotePlayer, ent *Entity, m *machine, item string) bool {
	kind := s.machineStore().kinds[m.Kind]
	if len(m.Upgrades) >= machineUpgradeSlots {
		sayAt(rp, ent, fmt.Sprintf("No free upgrade slots (%d/%d).", len(m.Upgrades), machineUpgradeSlots))
		return true
	}
	if item == "upgrade_efficiency" && (kind == nil || kind.Input == "") {
		sayAt(rp, ent, "This machine uses no fuel: efficiency won't help it.")
		return true
	}
	if !rp.removeInventoryItem(item, 1) {
		return false
	}
	rp.PendingInventoryUpdate = true
	s.produce(m, nowMs()) // count up to now at the old rate
	m.Upgrades = append(m.Upgrades, item)
	s.saveMachines()
	sayAt(rp, ent, fmt.Sprintf("Fitted %s (%d/%d slots).", upgradeTitles[item], len(m.Upgrades), machineUpgradeSlots))
	return true
}
