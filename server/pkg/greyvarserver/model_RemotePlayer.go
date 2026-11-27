package greyvarserver

import (
	"github.com/coder/websocket"
	pb "github.com/jamesread/greyvar/server/gen/greyvarprotocol"
)

type InventoryItem struct {
	Definition string
	Count      int32
}

type RemotePlayer struct {
	// sentPositions: entity positions this player was last sent (frameEntityPositions).
	sentPositions     map[int64][2]int32
	sentPositionsGrid string

	// dialog is the NPC conversation this player is in (dialog.go); nil if none.
	dialog *activeDialog

	Connection      *websocket.Conn
	// out queues encoded frames for this player's writer (frame.go
	// sendServerFrame); writeFailed: it fell behind or a write failed.
	out         chan []byte
	writeFailed bool
	Username        string
	// key identifies this connection in serverInterface.remotePlayers.
	key string
	NeedsGridUpdate bool
	Spawned         bool

	Entity *Entity

	CurrentGridId  string
	CurrentWorldId string

	PendingGridTransition *GridTransitionInfo

	KnownEntities          map[int64]*Entity
	KnownEntdefs           map[string]bool
	KnownItemdefs          map[string]bool
	KnownRecipes           map[string]bool
	PendingDespawns        []int64
	PendingConsoleMessages []string
	PendingAppearanceChanges []*pb.EntityAppearanceChange
	PendingTileChanges       []*pb.TileChange

	Inventory              []InventoryItem
	PendingInventoryUpdate bool
	// persistent: the player has a saved profile (players.go).
	persistent bool
	// requests: their notice-board requests (requests.go).
	requests *requestState
	// studied: items an NPC has studied for them, by item (dialog study).
	studied map[string]int
	// eject: being pushed out of a rift portal (eject.go).
	eject *ejection
	// gravityImmune: just thrown out of a portal; no pull until clear of it.
	gravityImmune bool
	// seat: where they are sitting (sit.go), nil when standing.
	seat *seat
	// walk: a click/tap-to-walk in progress (walkto.go).
	walk *autoWalk
	// faceX, faceY: the way they last moved (-1..1 each; 0,0 = down).
	faceX, faceY int32
	// heldMove: the direction a held move key walks them every frame
	// (MoveRequest.hold; nil when released). heldStepOwed: a press gets at
	// least one step even if released within the same frame (a tap).
	heldMove     *pb.MoveRequest
	heldStepOwed *pb.MoveRequest
	// useHint: the last use hint sent (use_hint.go).
	useHint *pb.UseHint
	// gatheredAt: when they last gathered from each deposit, by entity id (ms).
	gatheredAt map[int64]int64
	// hadStarterTools: the starter pickaxe and axe were handed out (deposits.go).
	hadStarterTools bool
	// shopNote: the last purchase result, shown atop the shop (shops.go).
	shopNote string
	// itemEvent raises item_gained/item_lost (events.go); nil in bare tests.
	itemEvent func(item string, delta int32)
	// eventWorld/eventGrid: where player_enter_grid last saw them.
	eventWorld, eventGrid string
	// inAreas: the mode's areas they stand in (lua_areas.go).
	inAreas map[int]bool
	// luaDialog: the game mode dialog they are looking at (lua_dialogs.go).
	luaDialog *luaDialog
	// pendingQuestLog: their quest log, to send next frame (lua_quests.go).
	pendingQuestLog *pb.QuestLog
	// continuous-pan (camera.go): keep KnownEntities over a seam crossing;
	// sentGrids: maps whose tiles this client already has (in sentGridsWorld).
	keepKnownEntities bool
	// Each with the map's version then (gridVersion): a map that changed
	// since is sent again.
	sentGrids         map[string]uint64
	sentGridsWorld    string

	// Touch HUD / contact tracking.
	ActiveSignEntityId int64
	ActiveSignMsg      string
	PendingHudMessage  *string
	PendingHudEntityId int64
	// pendingHudSticky is the sign message that stays until replaced or
	// cleared; any other PendingHudMessage (set after it) fades on the client.
	pendingHudSticky *string
	ActiveEntityIds    map[int64]bool

	// Pushing a block: consecutive blocked moves into the same pushable
	// entity in the same direction (see tryPush).
	pushTarget int64
	pushDirX   int32
	pushDirY   int32
	pushCount  int

	TimeOfLastMoveRequest int64

	currentFrame *pb.ServerUpdate

	pendingRequests []*pb.ClientRequests
}

func (rp *RemotePlayer) addInventoryItem(definition string, count int32) {
	if rp == nil || definition == "" || count == 0 {
		return
	}
	if rp.itemEvent != nil {
		defer rp.itemEvent(definition, count)
	}
	for i := range rp.Inventory {
		if rp.Inventory[i].Definition == definition {
			rp.Inventory[i].Count += count
			return
		}
	}
	rp.Inventory = append(rp.Inventory, InventoryItem{Definition: definition, Count: count})
}
