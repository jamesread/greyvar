package greyvarserver;

import (
	"net"
	"fmt"
	"os"
	"strings"
	"sync"
	"net/http"
	log "github.com/sirupsen/logrus"
	"time"
	pb "github.com/jamesread/greyvar/server/gen/greyvarprotocol"
	"github.com/jamesread/golure/pkg/dirs"
	"github.com/jamesread/greyvar/datlib/dialogs"
	"github.com/jamesread/greyvar/datlib/entdefs"
	"github.com/jamesread/greyvar/datlib/gridfiles"
	"github.com/jamesread/greyvar/datlib/itemdefs"
	"github.com/jamesread/greyvar/datlib/recipes"
	"github.com/jamesread/greyvar/datlib/rigs"
	"github.com/jamesread/greyvar/datlib/tiled"
	"github.com/jamesread/greyvar/server/pkg/worlds"
	"github.com/fsnotify/fsnotify"
	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"
	"crypto/x509"
	"encoding/pem"
)

type serverInterface struct {
	// mu guards all game state below. The frame loop, websocket connection
	// goroutines and the grid file watcher all touch it.
	mu sync.Mutex

	// remotePlayers is keyed by a per-connection id (see playerKey), not by
	// username, so concurrent or reconnecting clients never overwrite each other.
	remotePlayers map[string]*RemotePlayer;
	entityInstances map[int64]*Entity;
	entityDefinitions map[string]*entdefs.EntityDefinition
	itemDefinitions map[string]*itemdefs.ItemDefinition
	recipeDefinitions map[string]*recipes.RecipeDefinition
	entityVisuals *tiled.EntityVisualCatalog
	// dialogs are loaded NPC conversations (dat/dialogs), by name.
	dialogs map[string]*dialogs.Dialog
	// requestBook: the notice board requests (requests.go), loaded once.
	requestBook *requestBook
	// machinesData: built machines and their rules (machines.go).
	machinesData *machineStore
	// broken: deposits smashed for good, by brokenKey; breaking: rocks
	// mid-swing, which break on its last frame (deposits.go).
	broken   map[string]bool
	breaking []pendingBreak
	// offerings: what rift totems accept; totems: the item on each
	// (rift_totem.go).
	offerings map[string]riftOffering
	totems    map[string]string
	// shops: what each shop sells (shops.go).
	shops map[string]*shopDef
	// depots: each world's shared stockpile (depot.go).
	depots map[string]*depotStock
	// unlocks: areas opened together, and their progress (unlocks.go).
	unlocks     map[string]*unlockDef
	unlockState map[string]*unlockProgress
	// freeBuild (cheat, `impulse 102`): projects need no materials and no
	// rift level. Not saved: a restart turns it off.
	freeBuild bool
	// sources: where supply items come from (supplies.go).
	sources map[string]string
	// mode: the active game mode's Lua scripts (modes.go), nil for none.
	mode *gameMode
	// endless: worlds whose maps are generated as they are explored (endless.go).
	endless map[string]*endlessWorld
	// cameraMode: CAMERA_MODE, map-pan or continuous-pan (camera.go).
	cameraMode string
	// clock: the frame loop's timing (frame_stats.go).
	clock frameClock
	// planted: trees grown from seeds and their stumps (planted.go);
	// terrains: the terrain tiles' corner colours, for where seeds take.
	planted  map[string]map[string]plantedEntity
	terrains map[int32][4]string
	// riftGens: rifts being generated in the background (rift_async.go),
	// by portal key; riftsDone brings them back to the frame loop.
	// riftGenSync generates them at once instead (tests).
	riftGens    map[string]*riftGen
	riftsDone   chan *riftGen
	riftGenSync bool
	// endlessUnloadedAt: when far endless maps were last looked for
	// (endless_unload.go).
	endlessUnloadedAt time.Time
	// gridVersions: changes to each map's tiles ("world/grid"), frame_grid.go.
	gridVersions map[string]uint64
	// events: the core event bus (events.go); lastTickNs: when tick last ran.
	events     *eventBus
	lastTickNs int64
	// areas: the mode's areas (lua_areas.go).
	areas []*modeArea

	// rigs are the layered character rigs by size (adult, child); players and
	// NPCs are drawn with the one their appearance names. nil if missing.
	rigs *rigs.Set
	// crops: planted crop cells per world (see crops.go).
	crops *cropStore
	// sandHoles: dug sand filling back in (sand_holes.go); digging: spade
	// swings waiting to land.
	sandHoles *sandHoleStore
	digging   []pendingDig
	// rifts: generated puzzle worlds (rifts) and progress (see rifts.go).
	rifts *riftState
	// accounts: per-player banked items (Herman), see accounts.go.
	accounts map[string]map[string]int64
	loadedWorlds map[string]*worlds.World;
	defaultWorldId string;

	lastEntityId int64;

	frameTime int64;
	// Slow-frame warnings (frame.go noteSlowFrame).
	slowFrames        int
	slowFrameLoggedAt time.Time
}

func (s *serverInterface) nextEntityId() int64 {
	s.lastEntityId += 1;

	return s.lastEntityId;
}

func (s *serverInterface) loadServerEntdefs() {
	log.Infof("Loading server entdefs")

	s.loadEntdef("player")
}

func (s *serverInterface) loadEntdef(definition string) {
	if _, ok := s.entityDefinitions[definition]; ok {
		return
	}

	entdef, err := entdefs.ReadEntdef(definition)
	if err != nil {
		log.Warnf("entdef %q not found (%v); using %s visual fallback", definition, err, tiled.DefaultEntityVisualType)
		s.entityDefinitions[definition] = defaultEntityDefinition(definition)
		return
	}

	s.entityDefinitions[definition] = entdef
}

// defaultEntityDefinition is used when a map places an entity with no YAML entdef.
// Visuals resolve to construct_entity via the tileset catalog.
func defaultEntityDefinition(definition string) *entdefs.EntityDefinition {
	title := definition
	if title == "" {
		title = tiled.DefaultEntityVisualType
	}
	return &entdefs.EntityDefinition{
		Title:        title,
		InitialState: "default",
		States: map[string]entdefs.EntityState{
			"default": {Name: "default"},
		},
	}
}

func defaultWorldId() string {
	if env := os.Getenv("GREYVAR_WORLD"); env != "" {
		return env
	}

	return "isleOfStarting_dev_tiled"
}

func newServer() *serverInterface {
	s := &serverInterface{};
	s.entityInstances = make(map[int64]*Entity)
	s.entityDefinitions = make(map[string]*entdefs.EntityDefinition)
	s.itemDefinitions = make(map[string]*itemdefs.ItemDefinition)
	s.recipeDefinitions = make(map[string]*recipes.RecipeDefinition)
	s.entityVisuals = loadEntityVisuals()
	s.rigs = loadRigs()
	blockingTileTextures = loadBlockingTileTextures()
	s.loadServerEntdefs()
	s.loadItemCatalog()
	s.loadCrops()
	s.loadSandHoles()
	s.loadRifts()
	s.remotePlayers = make(map[string]*RemotePlayer);

	s.defaultWorldId = defaultWorldId()
	s.loadedWorlds = make(map[string]*worlds.World)

	// The game mode (GREYVAR_GAME_MODE, modes.go) may name the start world.
	s.cameraMode = cameraModeFromEnv()
	log.WithField("cameraMode", s.cameraMode).Info("Camera mode")
	if err := s.loadGameMode(); err != nil {
		log.Errorf("Game mode not loaded: %v", err)
	}
	if s.mode != nil && s.mode.manifest.World != "" {
		s.defaultWorldId = s.mode.manifest.World
	}
	s.endlessMode() // a mode's endless world is the start world (endless.go)

	if _, err := s.ensureWorldLoaded(s.defaultWorldId); err != nil {
		log.Fatalf("Cannot load world %v: %v", s.defaultWorldId, err)
	}
	s.startGameMode()

	return s;
}

func (s *serverInterface) ensureWorldLoaded(worldId string) (*worlds.World, error) {
	if world, ok := s.loadedWorlds[worldId]; ok {
		return world, nil
	}

	world, err := worlds.LoadWorld(worldId)
	if err != nil {
		return nil, err
	}

	s.loadedWorlds[worldId] = world
	log.Infof("Loaded world %v (%v) with %v grids, spawnGrid=%v",
		world.ID, world.Title, len(world.Grids), world.SpawnGrid)

	for gridId, grid := range world.Grids {
		s.instantiateGridEntities(worldId, gridId, grid)
		// Doors start open or closed according to their open_when wiring.
		s.evaluateOpenWhen(worldId, gridId, 0)
	}
	// Bridges repaired by projects already done stay whole (bridges.go).
	s.applyDoneRepairs(worldId)

	return world, nil
}

func (s *serverInterface) worldForPlayer(rp *RemotePlayer) *worlds.World {
	if rp == nil {
		return nil
	}

	return s.loadedWorlds[rp.CurrentWorldId]
}

func (s *serverInterface) instantiateGridEntities(worldId string, gridId string, gf *gridfiles.Grid) {
	log.Infof("Loading grid entities for %v/%v", worldId, gridId)

	for _, gfEnt := range gf.Entities {
		s.loadEntdef(gfEnt.Definition)

		entdef := s.entityDefinitions[gfEnt.Definition]
		if entdef == nil {
			log.Warnf("Skipping entity with empty definition on %v/%v", worldId, gridId)
			continue
		}

		ent := &Entity{
			Definition: gfEnt.Definition,
			State:      entdef.InitialState,
			ServerId:   s.nextEntityId(),
			Properties: copyStringMap(gfEnt.Properties),
			Draw:       gfEnt.Draw,
			X:          int32(gfEnt.Col * 16),
			Y:          int32(gfEnt.Row * 16),
			GridId:     gridId,
			WorldId:    worldId,
			Spawned:    true,
		}
		s.setupNPC(ent, entdef)

		s.entityInstances[ent.ServerId] = ent
	}
	// Rocks smashed for good (deposits.go).
	s.removeBrokenDeposits(worldId, gridId)
	// Trees grown from seeds, and their stumps (planted.go).
	s.restorePlanted(worldId, gridId)
	// Rift totems show the offering placed on them (rift_totem.go).
	s.showTotemOfferings(worldId, gridId)
	// Machines built on this grid's deposits (machines.go).
	s.restoreMachines(worldId, gridId)
	// Finished projects' sites show as built (unlocks.go).
	s.unlockDefs()
	for name, p := range s.unlockState {
		if p.Done {
			s.showUnlockSites(name)
		}
	}
}

func (s *serverInterface) watchGridFile(filename string) {
	watcher, err := fsnotify.NewWatcher()
	if err != nil {
		log.Fatal(err)
	}
	defer watcher.Close()

	done := make(chan bool)
	go func() {
		lastProcessedEvent := time.Now().Unix()

		for {
			select {
			case event, ok := <-watcher.Events:
				if !ok {
					log.Errorf("The grid inotify watcher failed")
					return
				}

				if ((time.Now().Unix() - lastProcessedEvent) < 2) {
					log.Warnf("Debouncing probable duplicate inotify event")
					continue
				}

				lastProcessedEvent = time.Now().Unix()

				log.Printf("event: %v\n", event)
				if event.Op&fsnotify.Write == fsnotify.Write {
					s.migrateGridTiles()
				}
			case err, ok := <-watcher.Errors:
				if !ok {
					return
				}
				log.Println("error:", err)
			}
		}
	}()

	err = watcher.Add(filename)
	if err != nil {
		log.Fatal(err)
	}
	<-done
}

func (s *serverInterface) migrateGridTiles() {
	defer s.lockFor("map watcher")()

	for _, rp := range s.remotePlayers {
		rp.NeedsGridUpdate = true
	}
}

func (s *serverInterface) gridById(worldId string, gridId string) *gridfiles.Grid {
	world := s.loadedWorlds[worldId]
	if world == nil {
		return nil
	}

	return world.Grids[gridId]
}

// frameInterval is one server frame: a steady 15Hz. A held move key walks
// one 6px step every frame (MoveRequest.hold, frame.go), so the walking
// pace is the server's and doesn't depend on how often the client sends.
const frameInterval = time.Second / 15

func (s *serverInterface) mainLoop() {
	ticker := time.NewTicker(frameInterval)
	defer ticker.Stop()
	for due := range ticker.C {
		// Ticks are dropped while a frame runs long; each frame knows how
		// late it started, and how long it waited for the lock.
		waitFrom := time.Now()
		s.mu.Lock()
		s.frameAt(due, time.Since(waitFrom))
		s.mu.Unlock()
	}
}

// playerKey returns the player's remotePlayers key, assigning one from its
// entity id the first time so later entity changes cannot orphan it.
func playerKey(rp *RemotePlayer) string {
	if rp.key == "" {
		rp.key = fmt.Sprintf("entity-%d", rp.Entity.ServerId)
	}
	return rp.key
}

func (s *serverInterface) onConnected(c *websocket.Conn, pid string) (*RemotePlayer) {
	defer s.lockFor("player join")()

	log.Info("Player connected");

	world, err := s.ensureWorldLoaded(s.defaultWorldId)
	if err != nil {
		log.Fatalf("Cannot load default world %v: %v", s.defaultWorldId, err)
	}

	spawnGridId, spawnX, spawnY, ok := worlds.PlayerSpawnLocation(world)
	if !ok {
		log.Fatalf("No spawn location in world %v", s.defaultWorldId)
	}

	spawnGrid := s.gridById(s.defaultWorldId, spawnGridId)
	if spawnGrid == nil {
		log.Fatalf("Spawn grid %v not found in world %v", spawnGridId, s.defaultWorldId)
	}

	entityId := s.nextEntityId()
	username, persistent := s.usernameFor(pid, entityId)

	playerEntity := Entity {
		X: spawnX,
		Y: spawnY,
		Definition: "player",
		State: "idle",
		ServerDebugAlias: "player",
		ServerId: entityId,
		GridId: spawnGridId,
		WorldId: s.defaultWorldId,
	}
	if s.rigs != nil {
		look := s.rigs.DefaultLook(username)
		playerEntity.Appearance = &look
	}

	s.entityInstances[playerEntity.ServerId] = &playerEntity

	rp := &RemotePlayer {
		Connection: c,
		Username: username,
		NeedsGridUpdate: true,
		Spawned: false,
		Entity: &playerEntity,
		CurrentGridId: spawnGridId,
		CurrentWorldId: s.defaultWorldId,
		KnownEntities: make(map[int64]*Entity),
		KnownEntdefs: make(map[string]bool),
		KnownItemdefs: make(map[string]bool),
		KnownRecipes: make(map[string]bool),
		TimeOfLastMoveRequest: s.frameTime,
		persistent: persistent,
	}
	if !persistent || !s.loadProfile(rp) {
		s.giveStarterSeeds(rp)
	}
	// Once per profile, including players from before there were tools.
	s.giveStarterTools(rp)
	s.saveProfile(rp)

	connectionFrame := &pb.ServerUpdate{
		ConnectionResponse: &pb.ConnectionResponse {
			ServerVersion: "waffles2",
			CameraMode:    s.cameraMode,
		},
		Grid: generateGridUpdate(s, rp),
	}

	rp.NeedsGridUpdate = false
	rp.currentFrame = connectionFrame
	frameNewEntdefs(s, rp)
	frameItemDefinitions(s, rp)
	frameRecipeDefinitions(s, rp)
	if len(rp.Inventory) > 0 {
		rp.PendingInventoryUpdate = true
		frameInventoryUpdates(s, rp)
	}

	s.sendServerFrame(rp.currentFrame, rp)

	s.remotePlayers[playerKey(rp)] = rp;
	s.attachPlayerEvents(rp)
	s.publish(&Event{Name: "player_join", Player: rp, World: rp.CurrentWorldId, Grid: rp.CurrentGridId})

	return rp
}

func (s *serverInterface) onDisconnected(rp *RemotePlayer) {
	defer s.lockFor("player leave")()

	s.removePlayer(rp)
}

// removePlayer drops a player and its entity, and tells every client that can
// see the entity to despawn it. Caller must hold s.mu.
func (s *serverInterface) removePlayer(rp *RemotePlayer) {
	key := playerKey(rp)
	if s.remotePlayers[key] != rp {
		log.Warnf("removePlayer: %v (%v) is not connected", rp.Username, key)
		return
	}

	s.publish(&Event{Name: "player_leave", Player: rp, World: rp.CurrentWorldId, Grid: rp.CurrentGridId})
	s.saveProfile(rp)
	if rp.out != nil {
		close(rp.out) // its writer sends what's queued, then stops
		rp.out = nil
	}
	delete(s.remotePlayers, key)
	delete(s.entityInstances, rp.Entity.ServerId)
	s.refreshPlates(rp.CurrentWorldId, rp.CurrentGridId)
	s.playerLeftWorld(rp.CurrentWorldId)

	for _, other := range s.remotePlayers {
		if _, known := other.KnownEntities[rp.Entity.ServerId]; known {
			other.PendingDespawns = append(other.PendingDespawns, rp.Entity.ServerId)
			delete(other.KnownEntities, rp.Entity.ServerId)
		}
	}

	log.WithFields(log.Fields{
		"player":   rp.Username,
		"entityId": rp.Entity.ServerId,
	}).Info("Player disconnected")
}

// wsCompression is the websocket compression (permessage-deflate) offered
// to clients; browsers accept it on their own. Frames are JSON and very
// repetitive (a map's tiles repeat the same texture names): a seam
// crossing's 276KB frame goes out as about 19KB. Context takeover keeps a
// 32KB window per connection, so small position frames compress against
// the ones before them; its cost is about 1.2MB per connection.
// Compression runs in each player's writer goroutine (frame.go), not the
// frame loop. GREYVAR_WS_COMPRESSION=off turns it off (e.g. to read frames
// in a packet capture).
func wsCompression() websocket.CompressionMode {
	if strings.EqualFold(os.Getenv("GREYVAR_WS_COMPRESSION"), "off") {
		return websocket.CompressionDisabled
	}
	return websocket.CompressionContextTakeover
}

func (server *serverInterface) handleConnection(w http.ResponseWriter, r *http.Request) {
	log.Infof("New connection from %s", r.RemoteAddr)

	client, err := websocket.Accept(w, r, &websocket.AcceptOptions{
		OriginPatterns:  []string{"*"},
		CompressionMode: wsCompression(),
	})
	if err != nil {
		log.Warnf("websocket accept failed: %v", err)
		return
	}
	defer client.Close(websocket.StatusInternalError, "internal error")

	ctx := r.Context()

	rp := server.onConnected(client, r.URL.Query().Get("pid"))

	for {
		reqs := &pb.ClientRequests{}
		err = wsjson.Read(ctx, client, reqs)

		if err != nil {
			log.Warnf("handleConnection read failure: %v", err)
			break
		}

		if reqs.MoveRequest != nil {
			log.WithFields(log.Fields{
				"player":   rp.Username,
				"entityId": rp.Entity.ServerId,
				"x":        reqs.MoveRequest.X,
				"y":        reqs.MoveRequest.Y,
			}).Debug("MoveRequest received over websocket")
		}

		unlock := server.lockFor("client request")
		rp.pendingRequests = append(rp.pendingRequests, reqs)
		unlock()
	}

	server.onDisconnected(rp)

	log.Infof("Closing handler")
}

func findResDir() (string, error) {
	return dirs.GetFirstExistingDirectory("res", []string {
		"../res/",
		"/var/www/html/greyvar-res",
	})
}

func findWebclientDir() (string, error) {
	return dirs.GetFirstExistingDirectory("webclient", []string {
		"/var/www/html/webclient/dist",
		"../webclient/dist/",
	})
}

func printCertificateInfo(certPath string) {
	log.Infof("Reading certificate: %v", certPath)

	certPem, err := os.ReadFile(certPath)

	if err != nil {
		log.Fatalf("Cannot read cert file: %v", err)
	}

	block, _ := pem.Decode(certPem)

	if block == nil || block.Type != "CERTIFICATE" {
		log.Fatalf("Failed to decode certificate")
	}

	cert, err := x509.ParseCertificate(block.Bytes)

	if err != nil {
		log.Fatalf("Failed to parse certificate: %v", err)
	}

	if len(cert.DNSNames) == 0 {
		log.Fatalf("No SANs in certificate")
	} else {
		for _, name := range cert.DNSNames {
			log.Infof("  SAN: %v", name)
		}

		for _, ip := range cert.IPAddresses {
			log.Infof("  IP : %v", ip)
		}
	}

	log.Infof("  NotBefore: %v", cert.NotBefore)
	log.Infof("  NotAfter: %v", cert.NotAfter)
}

func Start() {
	log.Info("Server starting");

	server := newServer()

	mux := http.NewServeMux()

	resDir, _ := findResDir()
	webclientDir, _ := findWebclientDir()

	mux.HandleFunc("/api", server.handleConnection)
	mux.HandleFunc("/api/debug/blocking-tiles", server.handleBlockingTiles)
	mux.HandleFunc("/api/join-url", handleJoinURL)
	mux.HandleFunc("/api/join-qr", handleJoinQR)
	mux.Handle("/res/", http.StripPrefix("/res/", http.FileServer(http.Dir(resDir))))
	mux.Handle("/", http.FileServer(http.Dir(webclientDir)))

	go server.mainLoop();

	cert := "greyvar.crt"
	key := "greyvar.key"

	printCertificateInfo(cert);

	srv := &http.Server {
		Addr: listenAddr,
		Handler: mux,
	}

	// tcp4: IPv4 only. Plain "tcp" on 0.0.0.0 would also take IPv6 ([::]).
	ln, err := net.Listen("tcp4", listenAddr)
	if err != nil {
		log.Fatalf("Cannot listen on %v: %v", listenAddr, err)
	}

	log.Infof("Listening on %v (IPv4)", ln.Addr())
	log.Infof("Players join at %v (pause menu: Join QR code)", publicURL())

	log.Fatal(srv.ServeTLS(ln, cert, key))
}
