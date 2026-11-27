package greyvarserver

// Sand is dug, not gathered from deposits. With a shovel in the bag, the use
// key on a regular sand tile (a grass_terrains terrain tile whose four
// corners are all sand) swings the spade (the dig<Facing> clip); on its last
// frame the player gets sandDigAmount sand and the tile is left a sand hole.
// The hole fills in over sandHoleRestoreMs, through the stages of the
// sand_holes tileset (res/sprites/sandholes), and is then sand again and can
// be dug once more. Holes are server-owned cells like crops (crops.go): a
// "sand_holes" grid layer, timestamps (so they keep filling while the
// server is off) and a save per world under the state dir.
//
// A sifter kit (machines.yml: a machine that works sand) is built on a
// regular sand tile the same way.

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"

	"github.com/jamesread/greyvar/datlib/common"
	"github.com/jamesread/greyvar/datlib/tiled"
	pb "github.com/jamesread/greyvar/server/gen/greyvarprotocol"
	log "github.com/sirupsen/logrus"
)

const (
	sandHolesLayer    = "sand_holes"
	sandHoleRestoreMs = 5 * 60 * 1000
	sandDigAmount     = 1
	sandDigTool       = "shovel"
	sandItem          = "sand"
)

type sandHole struct {
	DugAt int64 `json:"dugAt"` // unix ms
	// shown: the stage players were last sent (see tickSandHoles).
	shown int
}

type sandHoleStore struct {
	atlas  *tiled.AtlasTileset
	stages int
	// sandTextures: the regular sand tiles' textures ("grass_terrains.png#64").
	sandTextures map[string]bool

	worlds   map[string]map[cropKey]*sandHole
	dirty    map[string]bool
	lastSave int64
}

// pendingDig: a spade swung at a sand cell, landing at `at` (ms).
type pendingDig struct {
	rp            *RemotePlayer
	world, grid   string
	row, col      uint32
	at            int64
}

// loadSandHoles reads the sand holes tileset and which terrain tiles are
// regular sand. Digging is off (with a warning) if either is missing.
func (s *serverInterface) loadSandHoles() {
	s.sandHoles = &sandHoleStore{worlds: map[string]map[cropKey]*sandHole{}, dirty: map[string]bool{}, sandTextures: map[string]bool{}}
	res := common.ResDir()
	if res == "" {
		return
	}
	tilesets := filepath.Join(res, "img", "textures", "tilesets")
	cat, _, err := tiled.LoadTilesetFile(filepath.Join(tilesets, "sand_holes.tsx"))
	if err != nil {
		log.Warnf("Cannot load the sand holes tileset: %v", err)
		return
	}
	atlases := cat.AtlasTilesets()
	if len(atlases) != 1 {
		log.Warnf("sand_holes.tsx: want one atlas, got %d", len(atlases))
		return
	}
	ws, err := tiled.LoadWangSet(filepath.Join(tilesets, "grass_terrains.tsx"), "terrains")
	if err != nil {
		log.Warnf("Cannot read the sand terrain: %v", err)
		return
	}
	sand, ok := ws.ColorIndex("sand")
	if !ok {
		log.Warn("grass_terrains.tsx has no sand terrain")
		return
	}
	for _, t := range ws.Tiles {
		if t.Corners() == (tiled.Corners{sand, sand, sand, sand}) {
			s.sandHoles.sandTextures[fmt.Sprintf("grass_terrains.png#%d", t.TileID)] = true
		}
	}
	s.sandHoles.atlas = &atlases[0]
	s.sandHoles.stages = atlases[0].Columns
	if s.sandHoles.stages < 1 {
		s.sandHoles.stages = 1
	}
}

func (h *sandHoleStore) enabled() bool {
	return h != nil && h.atlas != nil && len(h.sandTextures) > 0
}

func sandHolesPath(worldId string) string {
	return filepath.Join(stateDir(), "sand_holes", worldId+".json")
}

type sandHoleFileCell struct {
	Grid string `json:"grid"`
	Row  uint32 `json:"row"`
	Col  uint32 `json:"col"`
	sandHole
}

// world returns a world's holes, loading the saved ones the first time.
func (h *sandHoleStore) world(worldId string) map[cropKey]*sandHole {
	if cells, ok := h.worlds[worldId]; ok {
		return cells
	}
	cells := map[cropKey]*sandHole{}
	h.worlds[worldId] = cells
	data, err := os.ReadFile(sandHolesPath(worldId))
	if err != nil {
		if !os.IsNotExist(err) {
			log.Warnf("Cannot read sand holes for %s: %v", worldId, err)
		}
		return cells
	}
	var saved struct {
		Cells []sandHoleFileCell `json:"cells"`
	}
	if err := json.Unmarshal(data, &saved); err != nil {
		log.Warnf("Ignoring corrupt sand hole state %s: %v", sandHolesPath(worldId), err)
		return cells
	}
	now := nowMs()
	for _, sc := range saved.Cells {
		hole := sc.sandHole
		hole.shown = h.stage(&hole, now) // grid updates send the current stage
		cells[cropKey{sc.Grid, sc.Row, sc.Col}] = &hole
	}
	return cells
}

func (h *sandHoleStore) save(worldId string) error {
	out := struct {
		Cells []sandHoleFileCell `json:"cells"`
	}{Cells: []sandHoleFileCell{}}
	for k, hole := range h.worlds[worldId] {
		out.Cells = append(out.Cells, sandHoleFileCell{Grid: k.Grid, Row: k.Row, Col: k.Col, sandHole: *hole})
	}
	sort.Slice(out.Cells, func(i, j int) bool {
		a, b := out.Cells[i], out.Cells[j]
		if a.Grid != b.Grid {
			return a.Grid < b.Grid
		}
		if a.Row != b.Row {
			return a.Row < b.Row
		}
		return a.Col < b.Col
	})
	data, err := json.MarshalIndent(out, "", "  ")
	if err != nil {
		return err
	}
	path := sandHolesPath(worldId)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

// stage is how far a hole has filled in (0 fresh .. stages-1), or -1 once
// it is sand again.
func (h *sandHoleStore) stage(hole *sandHole, now int64) int {
	age := now - hole.DugAt
	if age >= sandHoleRestoreMs {
		return -1
	}
	if age < 0 {
		age = 0
	}
	return int(age * int64(h.stages) / sandHoleRestoreMs)
}

func (h *sandHoleStore) netTile(k cropKey, stage int) *pb.Tile {
	return &pb.Tile{
		Row:              k.Row,
		Col:              k.Col,
		Tex:              fmt.Sprintf("%s#%d", filepath.Base(h.atlas.ImagePath), stage),
		AtlasKey:         h.atlas.Key,
		FrameIndex:       int32(stage),
		CollisionFromTsx: true,
	}
}

// addSandHolesToGridUpdate adds the sand holes tileset and a layer of this
// grid's holes (under the crops layer).
func (s *serverInterface) addSandHolesToGridUpdate(g *pb.Grid, worldId, gridId string) {
	h := s.sandHoles
	if !h.enabled() {
		return
	}
	g.Tilesets = append(g.Tilesets, &pb.Tileset{
		Key:        h.atlas.Key,
		Image:      h.atlas.ImagePath,
		TileWidth:  uint32(h.atlas.TileWidth),
		TileHeight: uint32(h.atlas.TileHeight),
		Columns:    uint32(h.atlas.Columns),
	})
	layer := &pb.GridLayer{Name: sandHolesLayer, Kind: "crops"}
	now := nowMs()
	keys := make([]cropKey, 0)
	for k, hole := range h.world(worldId) {
		if k.Grid == gridId && h.stage(hole, now) >= 0 {
			keys = append(keys, k)
		}
	}
	sort.Slice(keys, func(i, j int) bool {
		if keys[i].Row != keys[j].Row {
			return keys[i].Row < keys[j].Row
		}
		return keys[i].Col < keys[j].Col
	})
	for _, k := range keys {
		layer.Tiles = append(layer.Tiles, h.netTile(k, h.stage(h.world(worldId)[k], now)))
	}
	g.Layers = append(g.Layers, layer)
}

// broadcastSandHole tells players on the grid about a hole's stage (-1:
// filled in).
func (s *serverInterface) broadcastSandHole(worldId string, k cropKey, stage int) {
	change := &pb.TileChange{Layer: sandHolesLayer, Row: k.Row, Col: k.Col}
	if stage >= 0 {
		change.Tile = s.sandHoles.netTile(k, stage)
	}
	for _, p := range s.remotePlayers {
		if p.CurrentWorldId == worldId && p.CurrentGridId == k.Grid {
			p.PendingTileChanges = append(p.PendingTileChanges, change)
		}
	}
	s.sandHoles.dirty[worldId] = true
	s.touchGrid(worldId, k.Grid)
}

// tickSandHoles lands spade swings, fills holes in as time passes (sending
// each new stage) and saves changed worlds.
func (s *serverInterface) tickSandHoles(now int64) {
	h := s.sandHoles
	if !h.enabled() {
		return
	}
	keep := s.digging[:0]
	for _, d := range s.digging {
		if now < d.at {
			keep = append(keep, d)
			continue
		}
		s.finishDig(d, now)
	}
	s.digging = keep
	for worldId, cells := range h.worlds {
		for k, hole := range cells {
			st := h.stage(hole, now)
			if st == hole.shown {
				continue
			}
			hole.shown = st
			if st < 0 {
				delete(cells, k)
			}
			s.broadcastSandHole(worldId, k, st)
		}
	}
	if now-h.lastSave < cropSaveEveryMs {
		return
	}
	for worldId := range h.dirty {
		if err := h.save(worldId); err != nil {
			log.Warnf("Cannot save sand holes for %s: %v", worldId, err)
			continue
		}
		delete(h.dirty, worldId)
	}
	h.lastSave = now
}

// regularSand: the cell's ground is an all-sand terrain tile.
func (s *serverInterface) regularSand(rp *RemotePlayer, row, col uint32) bool {
	grid := s.gridForPlayer(rp)
	if grid == nil || !s.sandHoles.enabled() {
		return false
	}
	t := grid.CollisionTileAt(row, col)
	return t != nil && s.sandHoles.sandTextures[t.Texture]
}

// sandCellFree: no hole, crop or entity (other players included) in the way.
func (s *serverInterface) sandCellFree(rp *RemotePlayer, row, col uint32) bool {
	k := cropKey{rp.CurrentGridId, row, col}
	if _, ok := s.sandHoles.world(rp.CurrentWorldId)[k]; ok {
		return false
	}
	if s.crops.enabled() {
		if _, ok := s.crops.world(rp.CurrentWorldId)[k]; ok {
			return false
		}
	}
	for _, ent := range s.entitiesOnGrid(rp.CurrentWorldId, rp.CurrentGridId) {
		if ent == rp.Entity {
			continue
		}
		er, ec := tileCoordsFromPixels(ent.X+entitySizePx/2, ent.Y+entitySizePx/2)
		if er == row && ec == col {
			return false
		}
	}
	return true
}

// sandKitHeld is the held machine kit that works sand (a sifter), if any.
func (s *serverInterface) sandKitHeld(rp *RemotePlayer) (string, *machineKind) {
	if name, kind := s.kindForKit(rp.heldItem()); kind != nil && kind.works(sandItem) {
		return name, kind
	}
	return "", nil
}

// isDigging: rp's spade is mid-swing.
func (s *serverInterface) isDigging(rp *RemotePlayer) bool {
	for _, d := range s.digging {
		if d.rp == rp {
			return true
		}
	}
	return false
}

// sandUseLabel is the use hint on a faced sand cell: dig, build a sifter,
// or nothing.
func (s *serverInterface) sandUseLabel(rp *RemotePlayer, row, col uint32) string {
	if !cellInReach(rp.Entity, row, col) || !s.regularSand(rp, row, col) || s.isDigging(rp) {
		return ""
	}
	if !s.sandCellFree(rp, row, col) {
		return ""
	}
	if _, kind := s.sandKitHeld(rp); kind != nil {
		return "Build " + kind.Title
	}
	if _, isSeed := s.crops.seedToCrop[rp.heldItem()]; isSeed && s.crops.enabled() {
		return "" // planting goes first
	}
	if rp.inventoryCount(sandDigTool) > 0 {
		return "Dig"
	}
	return ""
}

// trySandCell: the use key on a faced sand cell. Digs (with a shovel in the
// bag), builds a sifter (holding its kit), or says the hole is still
// filling in. Returns whether it did anything.
func (s *serverInterface) trySandCell(rp *RemotePlayer, row, col uint32) bool {
	if rp.Entity == nil || !cellInReach(rp.Entity, row, col) || !s.regularSand(rp, row, col) {
		return false
	}
	if s.isDigging(rp) {
		return true // mid-swing
	}
	k := cropKey{rp.CurrentGridId, row, col}
	if hole, ok := s.sandHoles.world(rp.CurrentWorldId)[k]; ok && rp.inventoryCount(sandDigTool) > 0 {
		left := (sandHoleRestoreMs - (nowMs() - hole.DugAt) + 59999) / 60000
		s.sayToPlayer(rp, fmt.Sprintf("That hole is still filling in (about %d min).", max(left, 1)))
		return true
	}
	if !s.sandCellFree(rp, row, col) {
		return false
	}
	if name, kind := s.sandKitHeld(rp); kind != nil {
		return s.buildMachineOnSand(rp, row, col, name)
	}
	if _, isSeed := s.crops.seedToCrop[rp.heldItem()]; isSeed && s.crops.enabled() {
		return false // planting goes first
	}
	if rp.inventoryCount(sandDigTool) == 0 {
		return false
	}
	spot := &Entity{X: int32(col) * tileSizePx, Y: int32(row) * tileSizePx}
	s.broadcastSwing(rp, spot, sandDigTool)
	d := pendingDig{rp: rp, world: rp.CurrentWorldId, grid: rp.CurrentGridId, row: row, col: col, at: nowMs()}
	if ms := s.swingLastFrameMs(rp, spot, sandDigTool); ms > 0 {
		d.at += ms
		s.digging = append(s.digging, d)
		return true
	}
	s.finishDig(d, nowMs())
	return true
}

// finishDig: the spade lands. The digger gets the sand and the cell becomes
// a fresh hole (unless something took the cell meanwhile).
func (s *serverInterface) finishDig(d pendingDig, now int64) {
	rp := d.rp
	if rp.Entity == nil || rp.CurrentWorldId != d.world || rp.CurrentGridId != d.grid {
		return
	}
	k := cropKey{d.grid, d.row, d.col}
	cells := s.sandHoles.world(d.world)
	if _, ok := cells[k]; ok {
		return
	}
	cells[k] = &sandHole{DugAt: now, shown: 0}
	s.broadcastSandHole(d.world, k, 0)
	rp.addInventoryItem(sandItem, sandDigAmount)
	rp.PendingInventoryUpdate = true
	s.sayToPlayer(rp, "+"+itemAmount(sandItem, sandDigAmount))
}

// buildMachineOnSand builds the held kit's machine (a sifter) on a sand cell.
func (s *serverInterface) buildMachineOnSand(rp *RemotePlayer, row, col uint32, name string) bool {
	kind := s.machineStore().kinds[name]
	if kind == nil || !rp.removeInventoryItem(kind.Kit, 1) {
		return false
	}
	rp.PendingInventoryUpdate = true
	m := &machine{World: rp.CurrentWorldId, Grid: rp.CurrentGridId, X: int32(col) * tileSizePx, Y: int32(row) * tileSizePx,
		Kind: name, Item: sandItem, LastAt: nowMs()}
	s.machineStore().machines[machineKey(m.World, m.Grid, m.X, m.Y)] = m
	ent := s.spawnMachineEntity(m)
	s.saveMachines()
	sayAt(rp, ent, fmt.Sprintf("Built a %s. It makes %s on its own.", kind.Title, itemTitle(s, m.Item)))
	return true
}
