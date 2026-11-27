package greyvarserver

// Planted trees: a sapling (a crop with growsInto, cropdefs oak.yml and
// pine.yml) grows into a tree entity where it was planted. Trees grown
// this way, and the stumps they leave when felled, are kept in
// $GREYVAR_STATE_DIR/planted.json (the maps' own trees and stumps are in
// the map files, and broken.json when felled or dug out), and put back
// whenever their grid loads. Saplings take only on their crop's ground
// (grass, a hill's grass top): the cell's top terrain, all four corners.

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/jamesread/greyvar/datlib/common"
	"github.com/jamesread/greyvar/datlib/cropdefs"
	"github.com/jamesread/greyvar/datlib/gridfiles"
	"github.com/jamesread/greyvar/datlib/tiled"
	log "github.com/sirupsen/logrus"
)

// propPlanted marks an entity grown from a seed (or the stump one left).
const propPlanted = "planted"

type plantedEntity struct {
	Grid string `json:"grid"`
	X    int32  `json:"x"`
	Y    int32  `json:"y"`
	Def  string `json:"def"`
}

func plantedPath() string { return filepath.Join(stateDir(), "planted.json") }

// plantedStore is world -> brokenKey -> what grows there; loaded once.
func (s *serverInterface) plantedStore() map[string]map[string]plantedEntity {
	if s.planted != nil {
		return s.planted
	}
	s.planted = map[string]map[string]plantedEntity{}
	if data, err := os.ReadFile(plantedPath()); err == nil {
		if err := json.Unmarshal(data, &s.planted); err != nil {
			log.Warnf("Cannot read %s: %v", plantedPath(), err)
		}
	}
	return s.planted
}

func (s *serverInterface) savePlanted() {
	data, err := json.MarshalIndent(s.plantedStore(), "", "  ")
	if err == nil {
		err = os.MkdirAll(stateDir(), 0o755)
	}
	if err == nil {
		tmp := plantedPath() + ".tmp"
		if err = os.WriteFile(tmp, data, 0o644); err == nil {
			err = os.Rename(tmp, plantedPath())
		}
	}
	if err != nil {
		log.Warnf("Cannot save planted trees: %v", err)
	}
}

// setPlanted records (or with def "" forgets) what stands at a place.
func (s *serverInterface) setPlanted(worldId, gridId string, x, y int32, def string) {
	st := s.plantedStore()
	key := brokenKey(worldId, gridId, x, y)
	if def == "" {
		delete(st[worldId], key)
	} else {
		if st[worldId] == nil {
			st[worldId] = map[string]plantedEntity{}
		}
		st[worldId][key] = plantedEntity{Grid: gridId, X: x, Y: y, Def: def}
	}
	s.savePlanted()
}

// spawnPlanted puts an entity grown from a seed into the world.
func (s *serverInterface) spawnPlanted(worldId, gridId string, x, y int32, defName string) *Entity {
	s.loadEntdef(defName)
	def := s.entityDefinitions[defName]
	if def == nil {
		log.Warnf("Planted %q on %s/%s: no such entdef", defName, worldId, gridId)
		return nil
	}
	ent := &Entity{Definition: defName, State: def.InitialState, ServerId: s.nextEntityId(), X: x, Y: y,
		WorldId: worldId, GridId: gridId, Spawned: true, Properties: map[string]string{propPlanted: "1"}}
	s.entityInstances[ent.ServerId] = ent
	return ent
}

// restorePlanted puts a grid's grown trees and their stumps back as it loads.
func (s *serverInterface) restorePlanted(worldId, gridId string) {
	keys := make([]string, 0)
	for k, p := range s.plantedStore()[worldId] {
		if p.Grid == gridId {
			keys = append(keys, k)
		}
	}
	sort.Strings(keys)
	for _, k := range keys {
		p := s.plantedStore()[worldId][k]
		s.spawnPlanted(worldId, gridId, p.X, p.Y, p.Def)
	}
}

func isPlanted(ent *Entity) bool { return ent != nil && ent.Properties[propPlanted] == "1" }

// --- ground ---------------------------------------------------------------

// terrainCorners is the terrains wangset's corner colours of each tile of
// the terrain tileset (grass_terrains.tsx), by frame; loaded once.
func (s *serverInterface) terrainCorners() map[int32][4]string {
	if s.terrains != nil {
		return s.terrains
	}
	s.terrains = map[int32][4]string{}
	path := filepath.Join(common.ResDir(), "img", "textures", "tilesets", "grass_terrains.tsx")
	ws, err := tiled.LoadWangSet(path, "terrains")
	if err != nil || ws == nil {
		log.Warnf("Cannot read the terrains wangset from %s: %v", path, err)
		return s.terrains
	}
	for _, t := range ws.Tiles {
		var names [4]string
		for i, c := range t.Corners() {
			if c > 0 && c <= len(ws.Colors) {
				names[i] = ws.Colors[c-1].Name
			}
		}
		s.terrains[int32(t.TileID)] = names
	}
	return s.terrains
}

// isTerrainAtlas: the terrain tileset (its Tiled name has a typo).
func isTerrainAtlas(key string) bool {
	return key == "grass_terains" || key == "grass_terrains"
}

// groundAt is a cell's top terrain (grass, high, sand...) when the whole
// cell is that one; "" for an edge between two, or none.
func (s *serverInterface) groundAt(grid *gridfiles.Grid, row, col uint32) string {
	corners := s.terrainCorners()
	for i := len(grid.Layers) - 1; i >= 0; i-- {
		l := &grid.Layers[i]
		if l.Kind != gridfiles.LayerKindTerrain {
			continue
		}
		t := l.TileAt(row, col)
		if t == nil || t.NoDraw || !isTerrainAtlas(t.AtlasKey) {
			continue
		}
		c, ok := corners[t.FrameIndex]
		if !ok {
			continue // decor and the like
		}
		if c[0] != "" && c[0] == c[1] && c[1] == c[2] && c[2] == c[3] {
			return c[0]
		}
		if c[0] == "" || c[1] == "" || c[2] == "" || c[3] == "" {
			continue // a partial tile: what is under it shows too
		}
		return ""
	}
	return ""
}

// cropPlantable: def can be planted in that cell: walkable and free
// (cellPlantable), on its ground; a tree's sapling not right by a trunk.
func (s *serverInterface) cropPlantable(rp *RemotePlayer, row, col uint32, def *cropdefs.CropDefinition) bool {
	if def == nil || !s.cellPlantable(rp, row, col) {
		return false
	}
	if len(def.Ground) > 0 {
		grid := s.gridForPlayer(rp)
		ground := s.groundAt(grid, row, col)
		found := false
		for _, g := range def.Ground {
			found = found || g == ground
		}
		if !found {
			return false
		}
	}
	if def.GrowsInto != "" && s.solidNear(rp.CurrentWorldId, rp.CurrentGridId, row, col) {
		return false
	}
	return true
}

// solidNear: a solid entity (a trunk, a stump, a rock) on a cell next to it.
func (s *serverInterface) solidNear(worldId, gridId string, row, col uint32) bool {
	for _, e := range s.entitiesOnGrid(worldId, gridId) {
		def := s.entityDefinitions[e.Definition]
		if def == nil || !def.Solid {
			continue
		}
		er, ec := int64(e.Y/tileSizePx), int64(e.X/tileSizePx)
		if absInt64(er-int64(row)) <= 1 && absInt64(ec-int64(col)) <= 1 {
			return true
		}
	}
	return false
}

func absInt64(v int64) int64 {
	if v < 0 {
		return -v
	}
	return v
}

// groundWords: "grass or a hill's grass" for a crop's ground, to tell a
// player where it grows.
func groundWords(ground []string) string {
	words := map[string]string{"grass": "grass", "high": "a hill's grass", "sand": "sand", "mud": "mud"}
	var out []string
	for _, g := range ground {
		if w, ok := words[g]; ok {
			out = append(out, w)
		} else {
			out = append(out, g)
		}
	}
	return strings.Join(out, " or ")
}

// --- growing into a tree -----------------------------------------------------

// cellTaken: something stands on the cell (a player, any entity's cell).
func (s *serverInterface) cellTaken(worldId, gridId string, row, col uint32) bool {
	for _, e := range s.entitiesOnGrid(worldId, gridId) {
		er, ec := tileCoordsFromPixels(e.X+entitySizePx/2, e.Y+entitySizePx/2)
		if er == row && ec == col {
			return true
		}
	}
	return false
}

// growUp turns a grown sapling into its tree, unless someone stands on it
// (it waits). Returns whether it did.
func (s *serverInterface) growUp(worldId string, k cropKey, def *cropdefs.CropDefinition) bool {
	if s.cellTaken(worldId, k.Grid, k.Row, k.Col) {
		return false
	}
	x, y := int32(k.Col)*tileSizePx, int32(k.Row)*tileSizePx
	delete(s.crops.world(worldId), k)
	s.broadcastCrop(worldId, k, nil)
	s.setPlanted(worldId, k.Grid, x, y, def.GrowsInto)
	// On a world that is loaded, now; otherwise when its grid loads.
	if s.loadedWorlds[worldId] != nil {
		s.spawnPlanted(worldId, k.Grid, x, y, def.GrowsInto)
	}
	log.WithFields(log.Fields{"world": worldId, "grid": k.Grid, "at": fmt.Sprintf("%d,%d", k.Col, k.Row)}).
		Infof("A %s grew into a %s", def.ID, def.GrowsInto)
	return true
}
