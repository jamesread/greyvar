package greyvarserver

// Endless worlds: worlds without an edge. Maps are generated from a biome
// (server/dat/biomes/<name>.yml) the first time a player comes near them:
// arriving on a map makes sure all eight maps around it exist, so walking
// off any edge (or, in continuous-pan, seeing past it) always finds land.
//
// A game mode asks for one in mode.yml (modes.go):
//
//	endless:
//	  biome: meadow
//	  seed: 0        # 0: pick one the first time, then keep it
//
// Maps are row.col.tmj at any coordinates, negative ones included, with the
// origin map 0.0 holding the spawn marker. They are written to
// $GREYVAR_STATE_DIR/endless/<world>/ with endless.json (biome and seed),
// so the land stays the same across restarts and a map is only generated
// once. Each map joining the live world raises map_generated (Lua: world,
// grid, and state "new" the first time, "saved" when read back from disk),
// so a mode can furnish it.

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	common "github.com/jamesread/greyvar/datlib/common"
	"github.com/jamesread/greyvar/datlib/gridfiles"
	"github.com/jamesread/greyvar/datlib/worldfiles"
	"github.com/jamesread/greyvar/server/pkg/worlds"
	"github.com/jamesread/greyvar/world-generator/pkg/gridgen"
	log "github.com/sirupsen/logrus"
	"gopkg.in/yaml.v3"
)

const endlessOrigin = "0.0.tmj"

var errEndlessReload = errors.New("an endless world is generated as it is explored and cannot be reloaded")

// biomeDef is server/dat/biomes/<name>.yml: the terrain an endless world is
// made of. Tilesets are file names in res/img/textures/tilesets.
type biomeDef struct {
	Title    string   `yaml:"title"`
	Tileset  string   `yaml:"tileset"`
	WangSet  string   `yaml:"wangset"`
	Terrains []string `yaml:"terrains"`
	// Thresholds split the noise (about -0.5..0.5) between terrains.
	Thresholds   []float64 `yaml:"thresholds"`
	Scale        float64   `yaml:"scale"`
	MapSize      int       `yaml:"map_size"`
	SpawnTerrain string    `yaml:"spawn_terrain"`
	Decor        struct {
		Tileset string  `yaml:"tileset"`
		Terrain string  `yaml:"terrain"`
		Density float64 `yaml:"density"`
	} `yaml:"decor"`
	Entities []biomeEntity `yaml:"entities"`
}

// biomeEntity is one entities: entry of a biome (gridgen.EntityPlacement):
// type, or types with weights; per_map; and optionally chance, cluster
// [min, max], spacing [min, max], near and near_chance.
type biomeEntity struct {
	Type  string `yaml:"type"`
	Types []struct {
		Type   string  `yaml:"type"`
		Weight float64 `yaml:"weight"`
	} `yaml:"types"`
	Terrain    string   `yaml:"terrain"`
	PerMap     int      `yaml:"per_map"`
	Chance     float64  `yaml:"chance"`
	Cluster    []int    `yaml:"cluster"`
	Spacing    []int    `yaml:"spacing"`
	Near       []string `yaml:"near"`
	NearChance float64  `yaml:"near_chance"`
}

func (e biomeEntity) placement() (gridgen.EntityPlacement, error) {
	ep := gridgen.EntityPlacement{Definition: e.Type, Terrain: e.Terrain, PerMap: e.PerMap,
		Chance: e.Chance, Near: e.Near, NearChance: e.NearChance}
	for _, t := range e.Types {
		ep.Choices = append(ep.Choices, gridgen.EntityChoice{Definition: t.Type, Weight: t.Weight})
	}
	for _, r := range []struct {
		raw []int
		out *[2]int
	}{{e.Cluster, &ep.Cluster}, {e.Spacing, &ep.Spacing}} {
		switch len(r.raw) {
		case 0:
		case 2:
			*r.out = [2]int{r.raw[0], r.raw[1]}
		default:
			return ep, fmt.Errorf("entity %s: cluster and spacing are [min, max], got %v", ep.Name(), r.raw)
		}
	}
	return ep, nil
}

func biomesDir() string { return filepath.Join(common.DatDir(), "biomes") }

func loadBiome(name string) (*biomeDef, error) {
	if !luaModuleName.MatchString(name) {
		return nil, fmt.Errorf("biome %q: use letters, digits and _", name)
	}
	data, err := os.ReadFile(filepath.Join(biomesDir(), name+".yml"))
	if err != nil {
		return nil, fmt.Errorf("biome %q: %w", name, err)
	}
	b := &biomeDef{}
	if err := yaml.Unmarshal(data, b); err != nil {
		return nil, fmt.Errorf("biome %q: %w", name, err)
	}
	for _, e := range b.Entities {
		if _, err := e.placement(); err != nil {
			return nil, fmt.Errorf("biome %q: %w", name, err)
		}
	}
	return b, nil
}

// generationConfig is the biome as a gridgen config for one world seed.
func (b *biomeDef) generationConfig(name string, seed int64) *gridgen.GenerationConfig {
	tilesets := filepath.Join(common.ResDir(), "img", "textures", "tilesets")
	size := b.MapSize
	if size == 0 {
		size = 16
	}
	cfg := &gridgen.GenerationConfig{
		WorldName:    name,
		Title:        b.Title,
		TilesetPath:  filepath.Join(tilesets, b.Tileset),
		WangSet:      b.WangSet,
		EntdefsDir:   filepath.Join(common.DatDir(), "entdefs"),
		Terrains:     b.Terrains,
		Thresholds:   b.Thresholds,
		MapRows:      size,
		MapCols:      size,
		Seed:         seed,
		NoiseScale:   b.Scale,
		SpawnTerrain: b.SpawnTerrain,
		DecorTerrain: b.Decor.Terrain,
		DecorDensity: b.Decor.Density,
	}
	if cfg.WangSet == "" {
		cfg.WangSet = "terrains"
	}
	if cfg.SpawnTerrain == "" && len(b.Terrains) > 0 {
		cfg.SpawnTerrain = b.Terrains[len(b.Terrains)-1]
	}
	if b.Decor.Tileset != "" {
		cfg.DecorTilesetPath = filepath.Join(tilesets, b.Decor.Tileset)
	}
	for _, e := range b.Entities {
		ep, _ := e.placement() // checked by loadBiome
		cfg.Entities = append(cfg.Entities, ep)
	}
	return cfg
}

type endlessWorld struct {
	id    string
	dir   string
	biome string
	seed  int64
	gen   *gridgen.Endless

	// Maps are prepared (generated, read back) off the frame loop by one
	// worker: jobs in, ready out; pending is what's queued or in hand, by
	// map name. Only the frame loop touches pending and mounts.
	jobs    chan [2]int
	ready   chan preparedMap
	pending map[string]bool
	quit    chan struct{}
	done    chan struct{}
	// syncMade counts maps the frame loop had to make itself (not prefetched).
	syncMade int
}

// preparedMap is a map the worker has loaded, waiting to be mounted.
type preparedMap struct {
	row, col int
	name     string
	grid     *gridfiles.Grid
	state    string // "new" or "saved"
	err      error
}

// endlessPrefetch: maps further than this from a player's map are
// prepared in the background (ring 1 must exist on arrival; ring 2 is the
// next crossing's).
const endlessPrefetch = 2

// prepareEndlessMap generates map (row, col) if it isn't on disk yet and
// reads it. It touches no server state, so it runs off the frame loop.
func (ew *endlessWorld) prepareEndlessMap(row, col int) preparedMap {
	name := gridgen.MapName(row, col)
	pm := preparedMap{row: row, col: col, name: name, state: "saved"}
	path := filepath.Join(ew.dir, name)
	if _, err := os.Stat(path); err != nil {
		if _, err := ew.gen.Map(ew.dir, row, col, name == endlessOrigin); err != nil {
			pm.err = fmt.Errorf("generate %s: %w", name, err)
			return pm
		}
		pm.state = "new"
	}
	grid, err := gridfiles.ReadGrid(path)
	if err != nil {
		pm.err = fmt.Errorf("load %s: %w", name, err)
		return pm
	}
	grid.Filename = name
	pm.grid = grid
	return pm
}

// startWorker prepares queued maps one at a time, in the background.
func (ew *endlessWorld) startWorker() {
	ew.jobs = make(chan [2]int, 64)
	ew.ready = make(chan preparedMap, 64)
	ew.pending = map[string]bool{}
	ew.quit = make(chan struct{})
	ew.done = make(chan struct{})
	go func() {
		defer close(ew.done)
		for {
			select {
			case <-ew.quit:
				return
			case j := <-ew.jobs:
				pm := ew.prepareEndlessMap(j[0], j[1])
				select {
				case ew.ready <- pm:
				case <-ew.quit:
					return
				}
			}
		}
	}()
}

// stopEndlessWorkers stops every endless world's worker and waits for it
// (after the map in hand, if any). Maps still pending stay unmounted.
func (s *serverInterface) stopEndlessWorkers() {
	for _, ew := range s.endless {
		select {
		case <-ew.quit:
		default:
			close(ew.quit)
		}
		<-ew.done
	}
}

// endlessMeta is endless.json, beside the world's maps.
type endlessMeta struct {
	Biome string `json:"biome"`
	Seed  int64  `json:"seed"`
}

func endlessDir(id string) string { return filepath.Join(stateDir(), "endless", id) }

// openEndlessWorld mounts endless world id (its origin map ready). A world
// that exists on disk keeps its saved biome and seed; otherwise seed 0
// picks a random one.
func (s *serverInterface) openEndlessWorld(id, biome string, seed int64) (*worlds.World, error) {
	if w := s.loadedWorlds[id]; w != nil && s.endless[id] != nil {
		return w, nil
	}
	dir := endlessDir(id)
	metaPath := filepath.Join(dir, "endless.json")
	var meta endlessMeta
	if data, err := os.ReadFile(metaPath); err == nil {
		if err := json.Unmarshal(data, &meta); err != nil {
			return nil, fmt.Errorf("%s: %w", metaPath, err)
		}
		if meta.Biome != biome {
			log.WithFields(log.Fields{"world": id, "saved": meta.Biome, "asked": biome}).
				Warn("Endless world keeps the biome it was made with (delete its state directory to start afresh)")
		}
	} else {
		if seed == 0 {
			seed = s.riftState().rng.Int63n(1<<31) + 1
		}
		meta = endlessMeta{Biome: biome, Seed: seed}
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return nil, err
		}
		data, _ := json.MarshalIndent(meta, "", "  ")
		if err := os.WriteFile(metaPath, data, 0o644); err != nil {
			return nil, err
		}
	}

	b, err := loadBiome(meta.Biome)
	if err != nil {
		return nil, err
	}
	gen, err := gridgen.NewEndless(b.generationConfig(id, meta.Seed))
	if err != nil {
		return nil, fmt.Errorf("biome %q: %w", meta.Biome, err)
	}

	title := b.Title
	if title == "" {
		title = id
	}
	world := &worlds.World{
		ID:         id,
		Title:      title,
		Author:     "world-generator",
		SpawnGrid:  endlessOrigin,
		Definition: &worldfiles.Definition{Title: title, SpawnGrid: endlessOrigin, Properties: map[string]string{}},
		Grids:      map[string]*gridfiles.Grid{},
	}
	ew := &endlessWorld{id: id, dir: dir, biome: meta.Biome, seed: meta.Seed, gen: gen}
	ew.startWorker()
	if s.endless == nil {
		s.endless = map[string]*endlessWorld{}
	}
	s.endless[id] = ew
	s.loadedWorlds[id] = world
	if err := s.ensureEndlessMap(ew, world, 0, 0); err != nil {
		delete(s.endless, id)
		delete(s.loadedWorlds, id)
		return nil, err
	}
	log.WithFields(log.Fields{"world": id, "biome": meta.Biome, "seed": meta.Seed, "dir": dir}).Info("Opened endless world")
	return world, nil
}

// ensureEndlessMap makes map (row, col) live now: mounted from the
// background worker if it has it (waiting for it if it is preparing it, so
// two writers never race on one file), else prepared here.
func (s *serverInterface) ensureEndlessMap(ew *endlessWorld, world *worlds.World, row, col int) error {
	name := gridgen.MapName(row, col)
	s.mountPreparedEndless(ew, world, false)
	for world.Grids[name] == nil && ew.pending[name] {
		s.mountPreparedEndless(ew, world, true)
	}
	if world.Grids[name] != nil {
		return nil
	}
	ew.syncMade++
	return s.mountEndlessMap(ew, world, ew.prepareEndlessMap(row, col))
}

// mountPreparedEndless mounts the maps the worker has finished; with wait,
// blocks for at least one.
func (s *serverInterface) mountPreparedEndless(ew *endlessWorld, world *worlds.World, wait bool) {
	if wait {
		pm := <-ew.ready
		_ = s.mountEndlessMap(ew, world, pm)
	}
	for {
		select {
		case pm := <-ew.ready:
			_ = s.mountEndlessMap(ew, world, pm)
		default:
			return
		}
	}
}

// mountEndlessMaps mounts every endless world's finished maps (each frame).
func (s *serverInterface) mountEndlessMaps() {
	for id, ew := range s.endless {
		if world := s.loadedWorlds[id]; world != nil {
			s.mountPreparedEndless(ew, world, false)
		}
	}
}

// mountEndlessMap makes a prepared map live (on the frame loop).
func (s *serverInterface) mountEndlessMap(ew *endlessWorld, world *worlds.World, pm preparedMap) error {
	delete(ew.pending, pm.name)
	if pm.err != nil {
		log.WithFields(log.Fields{"world": world.ID}).Errorf("Endless world: %v", pm.err)
		return pm.err
	}
	if world.Grids[pm.name] != nil {
		return nil
	}
	grid := pm.grid
	world.Grids[pm.name] = grid
	w, h := int(grid.ColCount)*16, int(grid.RowCount)*16
	world.Definition.Maps = append(world.Definition.Maps, worlds.MapPlacement{FileName: pm.name, Width: w, Height: h, X: pm.col * w, Y: pm.row * h})
	s.instantiateGridEntities(world.ID, pm.name, grid)
	s.evaluateOpenWhen(world.ID, pm.name, 0)
	s.publishEndlessMap(world.ID, pm.name, pm.state)
	return nil
}

// growEndless makes sure the eight maps around gridId exist, when worldId
// is an endless world, and queues the ring beyond them in the background
// so the next crossing finds its maps ready. Called whenever a player is
// sent a map.
func (s *serverInterface) growEndless(worldId, gridId string) {
	ew := s.endless[worldId]
	world := s.loadedWorlds[worldId]
	if ew == nil || world == nil || !outdoorGrid(gridId) {
		return
	}
	row, col, ok := worlds.ParseGridCoords(gridId)
	if !ok {
		return
	}
	for dr := -1; dr <= 1; dr++ {
		for dc := -1; dc <= 1; dc++ {
			if err := s.ensureEndlessMap(ew, world, row+dr, col+dc); err != nil {
				log.WithFields(log.Fields{"world": worldId}).Errorf("Endless world: %v", err)
			}
		}
	}
	for dr := -endlessPrefetch; dr <= endlessPrefetch; dr++ {
		for dc := -endlessPrefetch; dc <= endlessPrefetch; dc++ {
			name := gridgen.MapName(row+dr, col+dc)
			if world.Grids[name] != nil || ew.pending[name] {
				continue
			}
			select {
			case ew.jobs <- [2]int{row + dr, col + dc}:
				ew.pending[name] = true
			default: // queue full: queued again on a later arrival
			}
		}
	}
}

// publishEndlessMap raises map_generated, once the mode has started; maps
// made before that (the origin, at startup) are raised by startGameMode.
func (s *serverInterface) publishEndlessMap(worldId, gridId, state string) {
	if s.mode == nil || !s.mode.started {
		return
	}
	s.publish(&Event{Name: "map_generated", World: worldId, Grid: gridId, State: state})
}

// endlessMode opens the endless world a mode's manifest asks for and makes
// it the start world.
func (s *serverInterface) endlessMode() {
	if s.mode == nil || s.mode.manifest.Endless == nil {
		return
	}
	spec := s.mode.manifest.Endless
	id := "endless_" + s.mode.name
	if _, err := s.openEndlessWorld(id, spec.Biome, spec.Seed); err != nil {
		log.Errorf("Game mode %q: endless world not opened: %v", s.mode.name, err)
		return
	}
	s.defaultWorldId = id
}
