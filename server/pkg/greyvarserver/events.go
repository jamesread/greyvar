package greyvarserver

// The core event bus: the server raises events at its primitives, and
// listeners (Go code, and the game mode's Lua handlers via modes.go) hear
// them. Events never change what the core does, except interact, which a
// listener can take over by returning true.
//
//	mode_start         the mode's main.lua has run
//	tick               about four times a second (Dt: seconds since the last)
//	player_join        a player connected
//	player_leave       a player disconnected
//	player_enter_grid  a player arrived on a grid (World, Grid; From* where from)
//	item_gained        a player's inventory gained Count of Item (any cause)
//	item_lost          ... lost Count of Item (any cause)
//	pickup             a player picked up Item (Count) from the world (Entity)
//	interact           a player used Entity (return true: handled)
//	entity_state       Entity changed state (State; Old)
//	dialog_choice      a player picked Choice in a dialog (Speaker, Node)
//	rift_entered       a player went into a rift (World, Level)
//	rift_cleared       a player cleared a rift (World, Level)
//	rift_left          a player left a rift without clearing it (World, Level)
//	area_enter         a player stepped into a mode's area (Area, World, Grid)
//	area_leave         ... stepped out of it

import log "github.com/sirupsen/logrus"

// Event is one happening; unused fields are zero.
type Event struct {
	Name                string
	Player              *RemotePlayer
	Entity              *Entity
	Item                string
	Count               int
	World               string
	Grid                string
	FromWorld, FromGrid string
	State               string
	Old                 string
	Choice              string
	Speaker             string
	Node                string
	Level               int
	Dt                  float64
	Area                string // area_enter/area_leave: the area's name
}

type eventListener func(ev *Event) bool

type eventBus struct {
	listeners map[string][]eventListener
	depth     int
}

// on subscribes a Go listener to an event.
func (s *serverInterface) on(name string, fn eventListener) {
	if s.events == nil {
		s.events = &eventBus{listeners: map[string][]eventListener{}}
	}
	s.events.listeners[name] = append(s.events.listeners[name], fn)
}

// publish raises ev for Go listeners, then the game mode's handlers. True
// if any of them handled it.
func (s *serverInterface) publish(ev *Event) bool {
	if s.events == nil {
		s.events = &eventBus{listeners: map[string][]eventListener{}}
	}
	// A handler's action can raise more events (a script gives an item:
	// item_gained); the bound stops a script that loops on its own events.
	if s.events.depth > 8 {
		log.WithField("event", ev.Name).Warn("Event nesting too deep: dropped")
		return false
	}
	s.events.depth++
	defer func() { s.events.depth-- }()
	handled := false
	for _, fn := range s.events.listeners[ev.Name] {
		if fn(ev) {
			handled = true
		}
	}
	if s.emitLua(ev) {
		handled = true
	}
	return handled
}

// playerItemEvent is attached to players so inventory changes raise
// item_gained / item_lost.
func (s *serverInterface) attachPlayerEvents(rp *RemotePlayer) {
	rp.itemEvent = func(item string, delta int32) {
		name := "item_gained"
		if delta < 0 {
			name, delta = "item_lost", -delta
		}
		s.publish(&Event{Name: name, Player: rp, Item: item, Count: int(delta), World: rp.CurrentWorldId, Grid: rp.CurrentGridId})
	}
}

// tickEvents raises tick about four times a second and player_enter_grid
// when a player's grid changed (whatever moved them: walking off an edge, a
// door, a teleporter, a rift).
func (s *serverInterface) tickEvents(nowNs int64) {
	for _, p := range s.remotePlayers {
		if p.Entity == nil {
			continue
		}
		if p.eventWorld != p.CurrentWorldId || p.eventGrid != p.CurrentGridId {
			from, fromGrid := p.eventWorld, p.eventGrid
			p.eventWorld, p.eventGrid = p.CurrentWorldId, p.CurrentGridId
			s.publish(&Event{Name: "player_enter_grid", Player: p, World: p.CurrentWorldId, Grid: p.CurrentGridId, FromWorld: from, FromGrid: fromGrid})
		}
	}
	const tickNs = int64(250_000_000)
	if s.lastTickNs == 0 {
		s.lastTickNs = nowNs
		return
	}
	if nowNs-s.lastTickNs >= tickNs {
		dt := float64(nowNs-s.lastTickNs) / 1e9
		s.lastTickNs = nowNs
		s.publish(&Event{Name: "tick", Dt: dt})
	}
}
