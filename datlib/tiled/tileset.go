package tiled

import (
	"strconv"
	"encoding/json"
	"encoding/xml"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	log "github.com/sirupsen/logrus"
)

// DefaultTexture is used when a tileset cannot be loaded or a GID has no catalog entry.
const DefaultTexture = "construct.png"

type tilesetRef struct {
	FirstGID uint32 `json:"firstgid"`
	Source   string `json:"source"`
	Name     string `json:"name"`
	TileWidth int   `json:"tilewidth"`
	TileHeight int  `json:"tileheight"`
	Columns  int    `json:"columns"`
	TileCount int   `json:"tilecount"`
	Image    string `json:"image"`
	Tiles    []embeddedTile `json:"tiles"`
}

type embeddedTile struct {
	ID         int               `json:"id"`
	Type       string            `json:"type"`
	Image      string            `json:"image"`
	Properties []propertyEntry   `json:"properties"`
	Animation  []struct {
		TileID   int `json:"tileid"`
		Duration int `json:"duration"`
	} `json:"animation"`
}

type propertyEntry struct {
	Name  string      `json:"name"`
	Type  string      `json:"type"`
	Value interface{} `json:"value"`
}

type tsxTileset struct {
	XMLName    xml.Name `xml:"tileset"`
	Name       string   `xml:"name,attr"`
	TileWidth  int      `xml:"tilewidth,attr"`
	TileHeight int      `xml:"tileheight,attr"`
	TileCount  int      `xml:"tilecount,attr"`
	Columns    int      `xml:"columns,attr"`
	Image      tsxImage `xml:"image"`
	Tiles      []tsxTile `xml:"tile"`
}

type tsxImage struct {
	Source string `xml:"source,attr"`
}

type tsxTile struct {
	ID          int             `xml:"id,attr"`
	Type        string          `xml:"type,attr"`
	Image       tsxImage        `xml:"image"`
	ObjectGroup tsxObjectGroup  `xml:"objectgroup"`
	Properties  tsxProperties   `xml:"properties"`
	Animation   *tsxAnimation   `xml:"animation"`
}

type tsxProperty struct {
	Name  string `xml:"name,attr"`
	Type  string `xml:"type,attr"`
	Value string `xml:"value,attr"`
}

type tsxProperties struct {
	Properties []tsxProperty `xml:"property"`
}

type tsxObjectGroup struct {
	Objects []tsxObject `xml:"object"`
}

type tsxObject struct {
	X      float64 `xml:"x,attr"`
	Y      float64 `xml:"y,attr"`
	Width  float64 `xml:"width,attr"`
	Height float64 `xml:"height,attr"`
}

type tileInfo struct {
	Texture          string
	Type             string
	AtlasKey         string
	FrameIndex       int32
	Collision        []CollisionRect
	CollisionFromTSX bool
	Hidden           bool
	Decor            bool
	// Water marks all-water tiles; NeedsWaterBelow marks see-through shore
	// tiles whose tide animation only plays over water (property names
	// water / needs_water_below, set by `spritegen tiles animate`).
	Water           bool
	NeedsWaterBelow bool
	// Overlay (property overlay=true, e.g. generated cliff faces) draws over
	// the tile beneath and adds its collision to that tile's.
	Overlay bool
	// Above (property above=true, e.g. a tree's canopy) draws over
	// characters; for collision it acts like an overlay.
	Above bool
	// Ladder: climbed (players face away and are centred on it): see
	// isLadder.
	Ladder bool
	// RepairedGID: a broken tile's whole counterpart (property repaired, a
	// tile id in the same tileset, e.g. a broken bridge span), or 0.
	RepairedGID uint32
	// SeeThrough marks the tile's transparent pixels; WaterPixels those drawn
	// in the tileset's water colour. Nil when none (16x16 atlases only).
	SeeThrough  *PixelMask
	WaterPixels *PixelMask
	// Props (tile type "prop", res/ART_RULES.md): PropName and PropKind
	// (stand, floor, wall) from the tile's properties; TileW/TileH its size.
	PropName string
	PropKind string
	// PropCanvas: the prop's canvas "WxH" (its art's bounds, at the tile's
	// bottom-left), from the tile property canvas.
	PropCanvas string
	// PropSeats: how many can sit on it side by side (tile property seats).
	PropSeats int
	// UseMsg: what using it says (tile property use_msg; a placed object's
	// own use_msg overrides it).
	UseMsg string
	TileW     int
	TileH      int
}

// UseMsgProperty is the property (on a tile, or on a placed object or
// entity, which overrides the tile's) holding what using it says: a
// fireplace's "The fire crackles." Shown when using does nothing else.
const UseMsgProperty = "use_msg"

// PropTypeName is the tile type that marks a prop (furniture, decor).
const PropTypeName = "prop"

// IsProp reports whether a tile is a prop.
func (t tileInfo) IsProp() bool { return t.Type == PropTypeName }

// PropInfo is a prop tile's name, kind, size and footprint (its collision
// rects, in the tile's pixels).
type PropInfo struct {
	Name, Kind   string
	AtlasKey     string
	FrameIndex   int32
	TileW, TileH int
	// CanvasW, CanvasH: the art's canvas at the tile's bottom-left (the
	// whole tile when the tile has no canvas property).
	CanvasW, CanvasH int
	Footprint        []CollisionRect
	// Seats: how many can sit on it side by side (0: not a seat).
	Seats int
	// UseMsg: what using it says (tile property use_msg).
	UseMsg string
}

func seatsProperty(v string) int {
	n, err := strconv.Atoi(strings.TrimSpace(v))
	if err != nil || n < 0 {
		return 0
	}
	return n
}

// Prop returns the prop for a gid, if that tile is a prop.
func (c *TilesetCatalog) Prop(gid uint32) (PropInfo, bool) {
	info, ok := c.Lookup(gid)
	if !ok || !info.IsProp() {
		return PropInfo{}, false
	}
	p := PropInfo{Name: info.PropName, Kind: info.PropKind, AtlasKey: info.AtlasKey, FrameIndex: info.FrameIndex,
		TileW: info.TileW, TileH: info.TileH, CanvasW: info.TileW, CanvasH: info.TileH, Footprint: info.Collision, Seats: info.PropSeats, UseMsg: info.UseMsg}
	var w, h int
	if n, _ := fmt.Sscanf(info.PropCanvas, "%dx%d", &w, &h); n == 2 && w > 0 && h > 0 {
		p.CanvasW, p.CanvasH = w, h
	}
	return p, true
}

type TilesetCatalog struct {
	refs    []tilesetRef
	base    map[uint32]tileInfo
	atlases map[string]AtlasTileset
}

func LoadTilesetsFromMap(mapPath string, refs []tilesetRef) (*TilesetCatalog, error) {
	catalog := &TilesetCatalog{
		refs: refs,
		base: make(map[uint32]tileInfo),
	}

	mapDir := filepath.Dir(mapPath)
	for _, ref := range refs {
		if ref.Source != "" {
			if err := catalog.loadExternalTileset(mapDir, ref); err != nil {
				log.Warnf("Cannot load tileset %q (map %q): %v; falling back to %s",
					ref.Source, mapPath, err, DefaultTexture)
				catalog.registerFallbackTileset(ref)
			}
			continue
		}

		catalog.loadEmbeddedTileset(ref)
	}

	return catalog, nil
}

// LoadTilesetFile loads a standalone external Tiled tileset (.tsx) by path.
// It returns soft warnings (e.g. missing optional assets) separately from hard errors.
func LoadTilesetFile(tsxPath string) (*TilesetCatalog, []string, error) {
	tsxPath = filepath.Clean(tsxPath)
	catalog := &TilesetCatalog{
		base: make(map[uint32]tileInfo),
	}
	ref := tilesetRef{
		FirstGID: 1,
		Source:   filepath.Base(tsxPath),
	}
	if err := catalog.loadExternalTileset(filepath.Dir(tsxPath), ref); err != nil {
		return nil, nil, err
	}

	warnings, err := validateTilesetAssets(tsxPath)
	if err != nil {
		return catalog, warnings, err
	}
	return catalog, warnings, nil
}

func validateTilesetAssets(tsxPath string) ([]string, error) {
	data, err := os.ReadFile(tsxPath)
	if err != nil {
		return nil, fmt.Errorf("read tileset %q: %w", tsxPath, err)
	}

	var ts tsxTileset
	if err := xml.Unmarshal(data, &ts); err != nil {
		return nil, fmt.Errorf("parse tileset %q: %w", tsxPath, err)
	}

	var warnings []string
	tilesetDir := filepath.Dir(tsxPath)

	atlasImage := strings.TrimSpace(ts.Image.Source)
	if atlasImage != "" {
		imagePath := atlasImage
		if !filepath.IsAbs(imagePath) {
			imagePath = filepath.Join(tilesetDir, imagePath)
		}
		imagePath = filepath.Clean(imagePath)
		if _, err := os.Stat(imagePath); err != nil {
			return warnings, fmt.Errorf("tileset %q references missing image %q (resolved %q)",
				tsxPath, atlasImage, imagePath)
		}
		if ts.Columns <= 0 {
			warnings = append(warnings, fmt.Sprintf("tileset %q has image %q but columns=%d", tsxPath, atlasImage, ts.Columns))
		}
	}

	if atlasImage == "" && len(ts.Tiles) == 0 {
		warnings = append(warnings, fmt.Sprintf("tileset %q has no atlas image and no tile entries", tsxPath))
	}

	for _, tile := range ts.Tiles {
		src := strings.TrimSpace(tile.Image.Source)
		if src == "" {
			continue
		}
		imagePath := src
		if !filepath.IsAbs(imagePath) {
			imagePath = filepath.Join(tilesetDir, imagePath)
		}
		imagePath = filepath.Clean(imagePath)
		if _, err := os.Stat(imagePath); err != nil {
			return warnings, fmt.Errorf("tileset %q tile %d references missing image %q (resolved %q)",
				tsxPath, tile.ID, src, imagePath)
		}
	}

	return warnings, nil
}

// registerFallbackTileset records GIDs for a missing external tileset so
// lookups resolve to DefaultTexture instead of leaving the catalog empty.
func (c *TilesetCatalog) registerFallbackTileset(ref tilesetRef) {
	if ref.FirstGID == 0 {
		return
	}

	// Enough slots that typical atlas maps still resolve when the TSX is missing.
	const fallbackTileCount = 1024
	for localID := 0; localID < fallbackTileCount; localID++ {
		gid := ref.FirstGID + uint32(localID)
		if _, ok := c.base[gid]; ok {
			continue
		}
		c.base[gid] = tileInfo{
			Texture:          DefaultTexture,
			CollisionFromTSX: true,
			Hidden:           false,
		}
	}
}

func (c *TilesetCatalog) loadExternalTileset(mapDir string, ref tilesetRef) error {
	sourcePath := filepath.Clean(filepath.Join(mapDir, filepath.FromSlash(ref.Source)))
	data, err := os.ReadFile(sourcePath)
	if err != nil {
		return fmt.Errorf("read tileset %q: %w", sourcePath, err)
	}

	var ts tsxTileset
	if err := xml.Unmarshal(data, &ts); err != nil {
		return fmt.Errorf("parse tileset %q: %w", sourcePath, err)
	}

	tilesetDir := filepath.Dir(sourcePath)
	atlasImage := strings.TrimSpace(ts.Image.Source)
	atlasBase := ""
	atlasKey := ""
	if atlasImage != "" {
		if !filepath.IsAbs(atlasImage) {
			atlasImage = filepath.Join(tilesetDir, atlasImage)
		}
		atlasBase = filepath.Base(atlasImage)
		atlasKey = strings.TrimSpace(ts.Name)
		if atlasKey == "" {
			atlasKey = strings.TrimSuffix(filepath.Base(sourcePath), filepath.Ext(sourcePath))
		}
		webPath := ResWebPath(atlasImage)
		if webPath != "" && ts.Columns > 0 {
			anims := map[int][]AnimFrame{}
			synced := map[int]bool{}
			for _, tile := range ts.Tiles {
				if tile.Animation == nil {
					continue
				}
				for _, p := range tile.Properties.Properties {
					if strings.EqualFold(p.Name, "synced") && strings.EqualFold(p.Value, "true") {
						synced[tile.ID] = true
					}
				}
				frames := make([]AnimFrame, 0, len(tile.Animation.Frames))
				for _, f := range tile.Animation.Frames {
					frames = append(frames, AnimFrame{TileID: f.TileID, DurationMs: f.Duration})
				}
				anims[tile.ID] = frames
			}
			c.registerAtlas(AtlasTileset{
				Key:        atlasKey,
				ImagePath:  webPath,
				TileWidth:  ts.TileWidth,
				TileHeight: ts.TileHeight,
				Columns:    ts.Columns,
				Animations: SanitizeAnimations(anims, countAtlasTiles(ts)),
				Synced:     synced,
			})
		}
	}

	var masks map[int]tileMasks
	if atlasImage != "" && ts.TileWidth == 16 && ts.TileHeight == 16 {
		var waterTiles []int
		for _, tile := range ts.Tiles {
			if boolProperty(tsxPropsToEntries(tile.Properties.Properties), "water") {
				waterTiles = append(waterTiles, tile.ID)
			}
		}
		masks = computeTileMasks(atlasImage, ts.Columns, waterTiles)
	}

	for _, tile := range ts.Tiles {
		gid := ref.FirstGID + uint32(tile.ID)
		info := tileInfo{
			Type:             strings.TrimSpace(tile.Type),
			Collision:        collisionRectsFromTSXTile(tile),
			CollisionFromTSX: true,
			Hidden:           !drawFromProperties(tsxPropsToEntries(tile.Properties.Properties)),
			Decor:            decorFromProperties(tsxPropsToEntries(tile.Properties.Properties)),
			Water:            boolProperty(tsxPropsToEntries(tile.Properties.Properties), "water"),
			NeedsWaterBelow:  boolProperty(tsxPropsToEntries(tile.Properties.Properties), "needs_water_below"),
			Overlay:          boolProperty(tsxPropsToEntries(tile.Properties.Properties), "overlay"),
			Above:            boolProperty(tsxPropsToEntries(tile.Properties.Properties), "above"),
			Ladder:           isLadder(tile.Type, tsxPropsToEntries(tile.Properties.Properties)),
			SeeThrough:       masks[tile.ID].seeThrough,
			WaterPixels:      masks[tile.ID].water,
			PropName:         stringProperty(tsxPropsToEntries(tile.Properties.Properties), "name"),
			PropKind:         stringProperty(tsxPropsToEntries(tile.Properties.Properties), "kind"),
			PropCanvas:       stringProperty(tsxPropsToEntries(tile.Properties.Properties), "canvas"),
			PropSeats:        seatsProperty(stringProperty(tsxPropsToEntries(tile.Properties.Properties), "seats")),
			UseMsg:           stringProperty(tsxPropsToEntries(tile.Properties.Properties), UseMsgProperty),
			TileW:            ts.TileWidth,
			TileH:            ts.TileHeight,
			RepairedGID:      repairedGID(ref.FirstGID, tsxPropsToEntries(tile.Properties.Properties)),
		}

		if tile.Image.Source != "" {
			info.Texture = textureFromImagePath(tile.Image.Source)
		} else if atlasBase != "" {
			info.Texture = fmt.Sprintf("%s#%d", atlasBase, tile.ID)
			info.AtlasKey = atlasKey
			info.FrameIndex = int32(tile.ID)
		}

		c.base[gid] = info
	}

	if atlasBase != "" && ts.Columns > 0 {
		// Fill atlas slots that do not have explicit tile entries.
		for localID := 0; localID < countAtlasTiles(ts); localID++ {
			gid := ref.FirstGID + uint32(localID)
			if _, ok := c.base[gid]; ok {
				continue
			}
			c.base[gid] = tileInfo{
				Texture:          fmt.Sprintf("%s#%d", atlasBase, localID),
				AtlasKey:         atlasKey,
				FrameIndex:       int32(localID),
				CollisionFromTSX: true,
				Hidden:           false,
				SeeThrough:       masks[localID].seeThrough,
				WaterPixels:      masks[localID].water,
			}
		}
	}

	return nil
}

func (c *TilesetCatalog) loadEmbeddedTileset(ref tilesetRef) {
	atlasBase := filepath.Base(ref.Image)
	atlasKey := strings.TrimSpace(ref.Name)
	if atlasKey == "" {
		atlasKey = strings.TrimSuffix(atlasBase, filepath.Ext(atlasBase))
	}
	webPath := ResWebPath(ref.Image)
	if webPath != "" && ref.Columns > 0 {
		tileWidth := ref.TileWidth
		if tileWidth <= 0 {
			tileWidth = 16
		}
		tileHeight := ref.TileHeight
		if tileHeight <= 0 {
			tileHeight = 16
		}
		anims := map[int][]AnimFrame{}
		for _, tile := range ref.Tiles {
			if len(tile.Animation) == 0 {
				continue
			}
			frames := make([]AnimFrame, 0, len(tile.Animation))
			for _, f := range tile.Animation {
				frames = append(frames, AnimFrame{TileID: f.TileID, DurationMs: f.Duration})
			}
			anims[tile.ID] = frames
		}
		c.registerAtlas(AtlasTileset{
			Key:        atlasKey,
			ImagePath:  webPath,
			TileWidth:  tileWidth,
			TileHeight: tileHeight,
			Columns:    ref.Columns,
			// tilecount 0 (older exports) skips the frame range check.
			Animations: SanitizeAnimations(anims, ref.TileCount),
		})
	}

	for _, tile := range ref.Tiles {
		gid := ref.FirstGID + uint32(tile.ID)
		info := tileInfo{
			Type:             strings.TrimSpace(tile.Type),
			CollisionFromTSX: true,
			Hidden:           !drawFromProperties(tile.Properties),
			Decor:            decorFromProperties(tile.Properties),
			Water:            boolProperty(tile.Properties, "water"),
			NeedsWaterBelow:  boolProperty(tile.Properties, "needs_water_below"),
			Overlay:          boolProperty(tile.Properties, "overlay"),
			Above:            boolProperty(tile.Properties, "above"),
			Ladder:           isLadder(tile.Type, tile.Properties),
			PropName:         stringProperty(tile.Properties, "name"),
			PropKind:         stringProperty(tile.Properties, "kind"),
			PropCanvas:       stringProperty(tile.Properties, "canvas"),
			PropSeats:        seatsProperty(stringProperty(tile.Properties, "seats")),
			UseMsg:           stringProperty(tile.Properties, UseMsgProperty),
			TileW:            ref.TileWidth,
			TileH:            ref.TileHeight,
			RepairedGID:      repairedGID(ref.FirstGID, tile.Properties),
		}

		if tile.Image != "" {
			info.Texture = textureFromImagePath(tile.Image)
		} else if atlasBase != "" {
			info.Texture = fmt.Sprintf("%s#%d", atlasBase, tile.ID)
			info.AtlasKey = atlasKey
			info.FrameIndex = int32(tile.ID)
		}

		c.base[gid] = info
	}

	if atlasBase != "" && ref.Columns > 0 {
		tileCount := len(ref.Tiles)
		if tileCount == 0 {
			tileCount = ref.Columns
		}
		for localID := 0; localID < tileCount; localID++ {
			gid := ref.FirstGID + uint32(localID)
			if _, ok := c.base[gid]; ok {
				continue
			}
			c.base[gid] = tileInfo{
				Texture:          fmt.Sprintf("%s#%d", atlasBase, localID),
				AtlasKey:         atlasKey,
				FrameIndex:       int32(localID),
				CollisionFromTSX: true,
				Hidden:           false,
			}
		}
	}
}

func countAtlasTiles(ts tsxTileset) int {
	if ts.Columns <= 0 || ts.Image.Source == "" {
		return 0
	}

	if ts.TileCount > 0 {
		return ts.TileCount
	}

	maxID := 0
	for _, tile := range ts.Tiles {
		if tile.ID > maxID {
			maxID = tile.ID
		}
	}

	if maxID > 0 {
		return maxID + 1
	}

	return ts.Columns
}

func (c *TilesetCatalog) Lookup(gid uint32) (tileInfo, bool) {
	info, ok := c.base[gid]
	return info, ok
}

func (c *TilesetCatalog) EntityName(gid uint32) string {
	info, ok := c.Lookup(gid)
	if !ok {
		return ""
	}

	if info.Type != "" {
		// Includes "spawn"; callers decide whether to skip marker types.
		return info.Type
	}

	// Atlas slots (texture like "gameplay.png#2") without an explicit type
	// cannot be mapped to an entdef name reliably.
	if info.Texture == "" || strings.Contains(info.Texture, "#") {
		return ""
	}

	stem := strings.TrimSuffix(filepath.Base(info.Texture), filepath.Ext(info.Texture))

	switch stem {
	case "playerBob", "playerBobLeft", "playerBobRight", "playerBobUp":
		return "player"
	case "pressureButtonPressed":
		return "pressureButton"
	case "stonePotBottom":
		return "pot"
	default:
		return stem
	}
}

func textureFromImagePath(source string) string {
	base := filepath.Base(source)
	if base == "" || base == "." {
		return ""
	}
	return base
}

func ParseTilesetRefs(raw json.RawMessage) ([]tilesetRef, error) {
	if len(raw) == 0 {
		return nil, nil
	}

	var refs []tilesetRef
	if err := json.Unmarshal(raw, &refs); err != nil {
		return nil, err
	}

	return refs, nil
}

