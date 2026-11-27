package greyvarserver

// Player profiles: what a player keeps between visits.
//
// The browser picks a random player id once (localStorage) and sends it as
// ?pid= on the websocket URL. That id becomes the player's username
// ("p-<id>"), which is also the key of everything else that persists per
// player (Herman's accounts.json, rifts.json progress), so all of it
// survives reconnects and server restarts. A connection without a usable id,
// or whose id is already playing, gets a throwaway guest name.
//
// $GREYVAR_STATE_DIR/players/<username>.json holds the profile: the
// inventory (saved whenever it changes and on disconnect) and the state of
// the player's notice-board requests.

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"

	log "github.com/sirupsen/logrus"
)

var playerIdPattern = regexp.MustCompile(`^[A-Za-z0-9-]{8,64}$`)

type playerProfile struct {
	Inventory []InventoryItem `json:"inventory"`
	Requests  *requestState   `json:"requests,omitempty"`
	Studied   map[string]int  `json:"studied,omitempty"`
	// StarterTools: the starter pickaxe and axe were handed out.
	StarterTools bool `json:"starterTools,omitempty"`
}

func playersDir() string { return filepath.Join(stateDir(), "players") }

func profilePath(username string) string {
	return filepath.Join(playersDir(), username+".json")
}

// usernameFor is the username for a connection that sent player id pid.
func (s *serverInterface) usernameFor(pid string, entityId int64) (string, bool) {
	if playerIdPattern.MatchString(pid) {
		name := "p-" + pid
		inUse := false
		for _, other := range s.remotePlayers {
			if other.Username == name {
				inUse = true
			}
		}
		if !inUse {
			return name, true
		}
		log.Warnf("Player id %s is already connected; this one plays as a guest", pid)
	}
	return fmt.Sprintf("player%d", entityId), false
}

// loadProfile restores a saved player; false if they have never played.
func (s *serverInterface) loadProfile(rp *RemotePlayer) bool {
	data, err := os.ReadFile(profilePath(rp.Username))
	if err != nil {
		return false
	}
	var p playerProfile
	if err := json.Unmarshal(data, &p); err != nil {
		log.Warnf("Cannot read %s: %v", profilePath(rp.Username), err)
		return false
	}
	rp.Inventory = nil
	for _, it := range p.Inventory {
		if it.Count > 0 {
			rp.Inventory = append(rp.Inventory, it)
		}
	}
	rp.requests = p.Requests
	rp.studied = p.Studied
	rp.hadStarterTools = p.StarterTools
	rp.PendingInventoryUpdate = true
	return true
}

// saveProfile writes the player's profile, if they have one.
func (s *serverInterface) saveProfile(rp *RemotePlayer) {
	if !rp.persistent {
		return
	}
	data, err := json.MarshalIndent(playerProfile{Inventory: rp.Inventory, Requests: rp.requests, Studied: rp.studied, StarterTools: rp.hadStarterTools}, "", "  ")
	if err == nil {
		err = os.MkdirAll(playersDir(), 0o755)
	}
	if err == nil {
		tmp := profilePath(rp.Username) + ".tmp"
		if err = os.WriteFile(tmp, data, 0o644); err == nil {
			err = os.Rename(tmp, profilePath(rp.Username))
		}
	}
	if err != nil {
		log.Warnf("Cannot save player %s: %v", rp.Username, err)
	}
}
