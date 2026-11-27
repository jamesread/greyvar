package gridfiles

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/jamesread/greyvar/datlib/tiled"
	log "github.com/sirupsen/logrus"
)

type tmjMap struct {
	Width      uint32          `json:"width"`
	Height     uint32          `json:"height"`
	TileWidth  int             `json:"tilewidth"`
	TileHeight int             `json:"tileheight"`
	Layers     []tmjLayer      `json:"layers"`
	Tilesets   json.RawMessage `json:"tilesets"`
	NextObjectID int           `json:"nextobjectid"`
}

type tmjLayer struct {
	Type      string         `json:"type"`
	Name      string         `json:"name"`
	Width     uint32         `json:"width"`
	Height    uint32         `json:"height"`
	Data      []uint32       `json:"data"`
	Visible   bool           `json:"visible"`
	Opacity   float64        `json:"opacity,omitempty"`
	DrawOrder string         `json:"draworder,omitempty"`
	Objects   []tmjMapObject `json:"objects"`
}

type tmjMapObject struct {
	ID         int           `json:"id"`
	GID        uint32        `json:"gid"`
	X          float64       `json:"x"`
	Y          float64       `json:"y"`
	Width      float64       `json:"width"`
	Height     float64       `json:"height"`
	Rotation   float64       `json:"rotation"`
	// Visible is a pointer so omitted Tiled fields (common on template
	// instances) default to visible=true, matching Tiled's behaviour.
	Visible    *bool         `json:"visible"`
	Type       string        `json:"type"`
	Name       string        `json:"name"`
	Template   string        `json:"template"`
	Properties []tmjProperty `json:"properties"`
}

type tmjProperty struct {
	Name  string      `json:"name"`
	Type  string      `json:"type"`
	Value interface{} `json:"value"`
}

func ReadGridTMJ(filename string) (*Grid, error) {
	log.Infof("Loading TMJ grid: %v", filename)

	data, err := os.ReadFile(filename)
	if err != nil {
		return nil, err
	}

	var doc tmjMap
	if err := json.Unmarshal(data, &doc); err != nil {
		return nil, fmt.Errorf("parse tmj %q: %w", filename, err)
	}

	if doc.TileWidth <= 0 {
		doc.TileWidth = 16
	}
	if doc.TileHeight <= 0 {
		doc.TileHeight = 16
	}

	refs, err := tiled.ParseTilesetRefs(doc.Tilesets)
	if err != nil {
		return nil, err
	}

	catalog, err := tiled.LoadTilesetsFromMap(filename, refs)
	if err != nil {
		return nil, err
	}

	g := &Grid{
		Filename: filepath.Base(filename),
		ColCount: doc.Width,
		RowCount: doc.Height,
	}
	g.BuildEmpty()

	for _, atlas := range catalog.AtlasTilesets() {
		g.Tilesets = append(g.Tilesets, GridTileset{
			Key:        atlas.Key,
			ImagePath:  atlas.ImagePath,
			TileWidth:  atlas.TileWidth,
			TileHeight: atlas.TileHeight,
			Columns:    atlas.Columns,
			Animations: atlas.Animations,
			Synced:     atlas.Synced,
		})
	}

	mapDir := filepath.Dir(filename)
	var entityLayer []int // per g.Entities: its object layer's index in g.Layers
	objectOrdinal := 0
	spawnLayer, lastWithThings := -1, -1
	for _, layer := range doc.Layers {
		if !layerVisible(layer) {
			continue
		}

		switch layer.Type {
		case "tilelayer":
			tileLayer := NewTileLayer(layer.Name, LayerKindTerrain)
			if err := applyTileLayer(&tileLayer, catalog, layer, g); err != nil {
				return nil, err
			}
			g.Layers = append(g.Layers, tileLayer)
		case "objectgroup":
			objectLayer := NewTileLayer(layer.Name, LayerKindObject)
			before, propsBefore, spawnsBefore := len(g.Entities), len(g.Props), len(g.SpawnPoints)
			overlaps := applyObjectLayer(g, catalog, doc, layer, mapDir, &objectLayer, objectOrdinal)
			if len(g.SpawnPoints) > spawnsBefore && spawnLayer < 0 {
				spawnLayer = objectOrdinal
			}
			if len(g.Entities) > before || len(g.Props) > propsBefore {
				lastWithThings = objectOrdinal
			}
			objectOrdinal++
			for range g.Entities[before:] {
				entityLayer = append(entityLayer, len(g.Layers))
			}
			g.Layers = append(g.Layers, objectLayer)
			g.Layers = append(g.Layers, overlaps...)
		}
	}

	// Characters sort in the spawn's layer, else the last with objects.
	g.CharacterLayer = spawnLayer
	if g.CharacterLayer < 0 && lastWithThings >= 0 {
		g.CharacterLayer = lastWithThings
	}
	if g.CharacterLayer < 0 {
		g.CharacterLayer = 0
	}
	setDrawBands(g)

	dropCovered(g, entityLayer)
	applyWaterCollision(g)
	if layer, ok := propsCollisionLayer(g, doc.TileWidth, doc.TileHeight); ok {
		g.Layers = append(g.Layers, layer)
	}
	g.SyncTopTiles()

	if doc.NextObjectID > 1 {
		g.LastEntityId = fmt.Sprintf("%d", doc.NextObjectID-1)
	}

	return g, nil
}

func layerVisible(layer tmjLayer) bool {
	return layer.Visible || layer.Type == "tilelayer" || layer.Type == "objectgroup"
}

func applyTileLayer(layer *TileLayer, catalog *tiled.TilesetCatalog, tmjLayer tmjLayer, g *Grid) error {
	width := tmjLayer.Width
	if width == 0 {
		width = g.ColCount
	}

	for index, rawGID := range tmjLayer.Data {
		if rawGID == 0 {
			continue
		}

		decoded := tiled.DecodeGID(rawGID)
		if decoded.ID == 0 {
			continue
		}

		row := uint32(index) / width
		col := uint32(index) % width
		if row >= g.RowCount || col >= g.ColCount {
			continue
		}

		tile := tileFromCatalog(decoded, catalog, row, col)
		layer.SetTile(row, col, tile)
	}

	return nil
}

func tileFromCatalog(decoded tiled.GID, catalog *tiled.TilesetCatalog, row, col uint32) *Tile {
	info, ok := catalog.Lookup(decoded.ID)
	texture := tiled.DefaultTexture
	tile := &Tile{
		Row:         row,
		Col:         col,
		Rot:         decoded.Rot,
		FlipH:       decoded.FlipH,
		FlipV:       decoded.FlipV,
		Traversable: true,
	}
	if ok {
		if info.Texture != "" {
			texture = info.Texture
		}
		tile.AtlasKey = info.AtlasKey
		tile.FrameIndex = info.FrameIndex
		tile.CollisionFromTSX = info.CollisionFromTSX
		tile.Hidden = info.Hidden
		tile.Decor = info.Decor
		tile.Water = info.Water
		tile.NeedsWaterBelow = info.NeedsWaterBelow
		tile.Overlay = info.Overlay
		tile.Above = info.Above
		tile.Ladder = info.Ladder
		tile.SeeThrough = info.SeeThrough
		tile.WaterPixels = info.WaterPixels
		if len(info.Collision) > 0 {
			tile.Collision = append([]CollisionRect(nil), info.Collision...)
		}
		if info.RepairedGID != 0 && info.RepairedGID != decoded.ID {
			whole := decoded
			whole.ID = info.RepairedGID
			tile.Repaired = tileFromCatalog(whole, catalog, row, col)
		}
	}
	tile.Texture = texture
	return tile
}

// applyObjectLayer turns an object group into entities (and spawn points)
// plus tile objects drawn on objectLayer. Tile objects can overlap (two
// trees side by side share a cell); each cell holds one tile per layer, so
// a tile object whose cell is taken goes on a further layer above, returned
// as overlaps. Objects are stacked in Tiled's draw order (topdown: by the
// bottom edge, so the nearer object is drawn over the farther one; index:
// as listed).
func applyObjectLayer(g *Grid, catalog *tiled.TilesetCatalog, doc tmjMap, layer tmjLayer, mapDir string, objectLayer *TileLayer, ordinal int) (overlaps []TileLayer) {
	draw := func(seq int) DrawOrder {
		return DrawOrder{Layer: ordinal, Seq: int32(seq), Index: layer.DrawOrder == "index"}
	}
	templates := map[string]*tiled.Template{}
	type placed struct {
		row, col uint32
		bottom   float64
		order    int
		tile     *Tile
	}
	var tiles []placed

	for seq, obj := range layer.Objects {
		if !objectVisible(obj) {
			continue
		}

		entityName := strings.TrimSpace(obj.Type)
		if entityName == "" {
			entityName = strings.TrimSpace(obj.Name)
		}

		var tpl *tiled.Template
		if obj.Template != "" {
			var err error
			tpl, err = resolveTemplate(templates, mapDir, obj.Template)
			if err != nil {
				log.Warnf("Cannot load object template %q: %v", obj.Template, err)
				continue
			}
			if entityName == "" {
				entityName = tpl.EntityName
			}
		}

		// Props (furniture, decor): free-placed images, not entities.
		if obj.GID != 0 && strings.TrimSpace(obj.Type) == "" {
			if info, ok := catalog.Prop(tiled.DecodeGID(obj.GID).ID); ok {
				prop := propFromObject(obj, info)
				prop.Draw = draw(seq)
				g.Props = append(g.Props, prop)
				if obj.ID > 0 {
					g.LastEntityId = fmt.Sprintf("%d", obj.ID)
				}
				continue
			}
		}

		if obj.GID != 0 && entityName == "" {
			decoded := tiled.DecodeGID(obj.GID)
			entityName = catalog.EntityName(decoded.ID)
		}

		isTile := obj.GID != 0 || (tpl != nil && tpl.GID.ID != 0)
		col, row := objectCell(obj, isTile, doc.TileWidth, doc.TileHeight)

		if isSpawnMarker(entityName, obj) {
			if sp, ok := spawnPointFromObject(col, row, doc, g); ok {
				g.SpawnPoints = append(g.SpawnPoints, sp)
			}
			continue
		}

		if entityName != "" {
			ent := GridFileEntityInstance{
				Row:        row,
				Col:        col,
				Definition: entityName,
				Properties: tmjPropertiesMap(obj.Properties),
				Draw:       draw(seq),
			}
			g.Entities = append(g.Entities, ent)

			if obj.ID > 0 {
				g.LastEntityId = fmt.Sprintf("%d", obj.ID)
			}
			continue
		}

		var decoded tiled.GID
		switch {
		case obj.GID != 0:
			decoded = tiled.DecodeGID(obj.GID)
		case tpl != nil && tpl.GID.ID != 0:
			decoded = tpl.GID
		default:
			continue
		}

		if decoded.ID == 0 {
			continue
		}

		bottom := obj.Y
		if !isTile {
			bottom += obj.Height
		}
		tiles = append(tiles, placed{row: row, col: col, bottom: bottom, order: len(tiles), tile: tileFromCatalog(decoded, catalog, row, col)})

		if obj.ID > 0 {
			g.LastEntityId = fmt.Sprintf("%d", obj.ID)
		}
	}

	if layer.DrawOrder != "index" {
		sort.SliceStable(tiles, func(i, j int) bool { return tiles[i].bottom < tiles[j].bottom })
	}
	for _, p := range tiles {
		target := objectLayer
		for level := 0; target.TileAt(p.row, p.col) != nil; level++ {
			if level == len(overlaps) {
				overlaps = append(overlaps, NewTileLayer(fmt.Sprintf("%s (overlap %d)", layer.Name, level+1), LayerKindObject))
			}
			target = &overlaps[level]
		}
		target.SetTile(p.row, p.col, p.tile)
	}
	return overlaps
}

func resolveTemplate(cache map[string]*tiled.Template, mapDir string, ref string) (*tiled.Template, error) {
	if tpl, ok := cache[ref]; ok {
		return tpl, nil
	}

	path := filepath.Clean(filepath.Join(mapDir, filepath.FromSlash(ref)))

	candidates := []string{path}
	if filepath.Ext(path) == "" {
		candidates = append(candidates, path+".tx")
	}

	var lastErr error
	for _, candidate := range candidates {
		tpl, err := tiled.LoadTemplate(candidate)
		if err == nil {
			cache[ref] = tpl
			return tpl, nil
		}
		lastErr = err
	}

	return nil, lastErr
}

func objectVisible(obj tmjMapObject) bool {
	return obj.Visible == nil || *obj.Visible
}

func isSpawnMarker(entityName string, obj tmjMapObject) bool {
	if strings.EqualFold(strings.TrimSpace(entityName), "spawn") {
		return true
	}
	return strings.EqualFold(strings.TrimSpace(obj.Type), "spawn")
}

// objectCell is the tile cell a map object is in, as Tiled shows it: a tile
// object (one with a gid, or from a tile template) is anchored at its
// bottom-left corner, any other object at its top-left; the object goes to
// the nearest cell (objects dragged in Tiled sit a few pixels off the grid,
// sometimes just above or left of the map's edge). A tile object larger
// than a cell (a 48x32 tree) is in the cell under the middle of its
// bottom edge, where the client draws it standing (bottom-centred).
func objectCell(obj tmjMapObject, isTile bool, tileW, tileH int) (col, row uint32) {
	left, top := obj.X, obj.Y
	if isTile {
		w := obj.Width
		if w <= 0 {
			w = float64(tileW)
		}
		left += w/2 - float64(tileW)/2
		top -= float64(tileH)
	}
	snap := func(v float64, size int) uint32 {
		if size <= 0 {
			size = 16
		}
		n := math.Round(v / float64(size))
		if n < 0 {
			return 0
		}
		return uint32(n)
	}
	return snap(left, tileW), snap(top, tileH)
}

func spawnPointFromObject(col, row uint32, doc tmjMap, g *Grid) (SpawnPoint, bool) {
	x := int32(col) * int32(doc.TileWidth)
	y := int32(row) * int32(doc.TileHeight)
	maxX := int32(g.ColCount)*int32(doc.TileWidth) - int32(doc.TileWidth)
	maxY := int32(g.RowCount)*int32(doc.TileHeight) - int32(doc.TileHeight)

	if x < 0 || y < 0 || x > maxX || y > maxY {
		log.Warnf("Ignoring out-of-bounds spawn point at (%d,%d) on %s", x, y, g.Filename)
		return SpawnPoint{}, false
	}

	return SpawnPoint{
		Row: row,
		Col: col,
		X:   x,
		Y:   y,
	}, true
}

func tmjPropertiesMap(props []tmjProperty) map[string]string {
	if len(props) == 0 {
		return nil
	}
	out := make(map[string]string, len(props))
	for _, p := range props {
		name := strings.TrimSpace(p.Name)
		if name == "" {
			continue
		}
		out[name] = tmjPropertyString(p.Value)
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

func tmjPropertyString(v interface{}) string {
	switch t := v.(type) {
	case nil:
		return ""
	case string:
		return t
	case bool:
		if t {
			return "true"
		}
		return "false"
	case float64:
		if t == float64(int64(t)) {
			return fmt.Sprintf("%d", int64(t))
		}
		return fmt.Sprintf("%v", t)
	default:
		return fmt.Sprintf("%v", t)
	}
}
