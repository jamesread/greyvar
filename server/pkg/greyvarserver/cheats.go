package greyvarserver

import (
	"fmt"
	"sort"

	pb "github.com/jamesread/greyvar/server/gen/greyvarprotocol"
	log "github.com/sirupsen/logrus"
)

// impulseAllResources fills the inventory with every resource (console
// `impulse 101`, after the Quake give-everything cheat).
const impulseAllResources = 101

// impulseFreeBuild toggles free build: unlock projects (e.g. the Southern
// Reach's broken bridge) need no materials and no rift level. Server-wide, not saved.
const impulseFreeBuild = 102

// resourceCategory is the itemdef category of raw resources (GDD section 4).
const resourceCategory = "material"

func processCheatRequest(s *serverInterface, rp *RemotePlayer, req *pb.CheatRequest) {
	switch req.GetImpulse() {
	case impulseAllResources:
		n := s.giveAllResources(rp)
		rp.PendingConsoleMessages = append(rp.PendingConsoleMessages,
			fmt.Sprintf("impulse 101: %d resource(s) filled to their stack max", n))
		log.WithFields(log.Fields{"player": rp.Username, "resources": n}).Info("impulse 101")
	case impulseFreeBuild:
		s.freeBuild = !s.freeBuild
		msg := "impulse 102: free build OFF (projects need their materials again)"
		if s.freeBuild {
			msg = "impulse 102: free build ON (projects need nothing: use a build site, e.g. the broken bridge, and Repair it)"
		}
		rp.PendingConsoleMessages = append(rp.PendingConsoleMessages, msg)
		log.WithFields(log.Fields{"player": rp.Username, "freeBuild": s.freeBuild}).Info("impulse 102")
	default:
		rp.PendingConsoleMessages = append(rp.PendingConsoleMessages,
			fmt.Sprintf("unknown impulse %d (try 101: all resources, 102: free build)", req.GetImpulse()))
	}
}

// giveAllResources tops up every resource item to its stack max and returns
// how many kinds it filled. Items gained raise item_gained like any other.
func (s *serverInterface) giveAllResources(rp *RemotePlayer) int {
	ids := make([]string, 0)
	for id, def := range s.itemDefinitions {
		if def != nil && def.Category == resourceCategory {
			ids = append(ids, id)
		}
	}
	sort.Strings(ids)
	for _, id := range ids {
		max := s.itemDefinitions[id].StackMax
		if max <= 0 {
			max = defaultStackMax
		}
		if have := rp.inventoryCount(id); have < max {
			rp.addInventoryItem(id, max-have)
		}
	}
	rp.PendingInventoryUpdate = true
	return len(ids)
}
