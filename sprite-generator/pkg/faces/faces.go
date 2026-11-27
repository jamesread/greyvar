// Package faces makes the south faces of raised terrain (hills, walls)
// taller, without redrawing the hand-made tilesets or the maps' terrain.
//
// The source of truth is res/sprites/faces/faces.yml (see Spec).
//
// A "face tile" is a tile whose south edge drops from the terrain to lower
// ground and whose bottom rows show the face (by colour). Each face column
// grows by `extend` pixels: rows Repeat[0]..Repeat[1] of that column repeat,
// then the tile's own bottom rows (the base outline) follow. So every variant
// (over sand, over water, notches, steps) keeps its own colours and shape.
//
// With a texture (variants.go), face columns below Texture.Top are drawn
// from one of several hand-made rock faces instead, chosen per cell.
//
// Overlay tiles generated per face tile and variant, into one tileset:
//
//	cap        drawn over the face tile itself: replaces its lower face and
//	           bottom outline (no collision; the face tile has its own)
//	extension  drawn over the cell below: the rest of the face, with
//	           collision (overlay=true adds it to the cell's own collision)
//
// plus a combined tile for every pair of face tiles, for a face standing
// right under another (its cap and the upper one's extension share a cell). So
// every map needs one locked layer, "faces (generated)", above its tile
// layers. Re-run after editing a map's terrain (`make sprites`);
// `make sprites-check` flags stale maps.
//
// The Tiled extension res/extensions/faces applies the same rules live while
// painting (facesCore.mjs); webclient/js/facesExtension.test.js checks it
// against the layers written here. Change both together.
package faces

import (
	"encoding/json"
	"fmt"
	"image"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"github.com/jamesread/greyvar/sprite-generator/pkg/rig"
	"gopkg.in/yaml.v3"
)

const (
	tileSize = 16
	// FaceLayer holds the hill faces: level 2 in the standard map layers
	// (res/tools/map_layers.py), above every layer of level 2 or below.
	FaceLayer = "2_hill faces (generated)"
	// OldFaceLayer and CapLayer are earlier names; Build removes them.
	OldFaceLayer = "faces (generated)"
	CapLayer     = "face caps (generated)"
)

// Spec is faces.yml.
type Spec struct {
	// Out is the generated tileset, relative to the spec dir, without
	// extension (writes Out.png and Out.tsx).
	Out string `yaml:"out"`
	// Extend: how many pixels taller every face gets (< 16).
	Extend  int      `yaml:"extend"`
	Columns int      `yaml:"columns,omitempty"`
	Sources []Source `yaml:"sources"`
	// Texture, if set, gives the faces their varied rock (variants.go).
	Texture *Texture `yaml:"texture,omitempty"`
	// Maps (.tmj, relative to the spec dir) that get the generated layers.
	Maps []string `yaml:"maps"`
}

// Source is a tileset whose face tiles grow.
type Source struct {
	Tileset string `yaml:"tileset"`
	// Wangset/Terrain pick candidate tiles: terrain on a top corner, lower
	// ground on a bottom corner. Or list Tiles explicitly.
	Wangset string `yaml:"wangset,omitempty"`
	Terrain string `yaml:"terrain,omitempty"`
	Tiles   []int  `yaml:"tiles,omitempty"`
	// FaceColors mark face pixels; OutlineColors the face's side outline.
	FaceColors    []string `yaml:"faceColors"`
	OutlineColors []string `yaml:"outlineColors"`
	// Stairs: other opaque columns in the face are walkable stairs; they
	// grow too, but without collision.
	Stairs bool `yaml:"stairs,omitempty"`
	// Repeat is the [first, last] face row that repeats; the last is also
	// the row whose colours classify each column.
	Repeat [2]int `yaml:"repeat"`
}

// Faces is a loaded spec.
type Faces struct {
	Dir  string
	Spec Spec
}

func Load(dir string) (*Faces, error) {
	data, err := os.ReadFile(filepath.Join(dir, "faces.yml"))
	if err != nil {
		return nil, err
	}
	f := &Faces{Dir: dir}
	if err := yaml.Unmarshal(data, &f.Spec); err != nil {
		return nil, fmt.Errorf("faces.yml: %w", err)
	}
	if f.Spec.Columns == 0 {
		f.Spec.Columns = 8
	}
	return f, nil
}

func (f *Faces) path(rel string) string {
	if filepath.IsAbs(rel) {
		return rel
	}
	return filepath.Clean(filepath.Join(f.Dir, rel))
}

// Validate checks the spec.
func (f *Faces) Validate() []string {
	var errs []string
	s := f.Spec
	if s.Out == "" {
		errs = append(errs, "out is required")
	}
	if s.Extend <= 0 || s.Extend >= tileSize {
		errs = append(errs, fmt.Sprintf("extend must be 1..%d", tileSize-1))
	}
	for i, src := range s.Sources {
		where := fmt.Sprintf("sources[%d]", i)
		if src.Tileset == "" {
			errs = append(errs, where+": tileset is required")
		}
		if len(src.Tiles) == 0 && (src.Wangset == "" || src.Terrain == "") {
			errs = append(errs, where+": give tiles, or wangset and terrain")
		}
		if len(src.FaceColors) == 0 {
			errs = append(errs, where+": faceColors is required")
		}
		for _, c := range append(append([]string{}, src.FaceColors...), src.OutlineColors...) {
			if _, err := rig.ParseHex(c); err != nil {
				errs = append(errs, fmt.Sprintf("%s: colour %q: %v", where, c, err))
			}
		}
		if src.Repeat[0] < 0 || src.Repeat[1] < src.Repeat[0] || src.Repeat[1] >= tileSize-1 {
			errs = append(errs, where+": repeat must be [first, last] within the tile, above its bottom row")
		}
	}
	return append(errs, f.validateTexture()...)
}

// column classes
const (
	colNone = iota
	colFace
	colOutline
	colStair
)

// FaceTile is one source tile that grows, with its generated overlays
// (one cap and one extension per texture variant).
type FaceTile struct {
	Tileset string // cleaned path of the source .tsx
	ID      int
	Caps    []*image.NRGBA
	Exts    []*image.NRGBA
	// ExtCollision is the extension's blocking rects (x, y, w, h).
	ExtCollision [][4]int
}

// Key names the source tile, as the tileset properties do: "grass_terrains#90".
func (ft *FaceTile) Key() string {
	return fmt.Sprintf("%s#%d", strings.TrimSuffix(filepath.Base(ft.Tileset), ".tsx"), ft.ID)
}

type tsxInfo struct {
	columns  int
	count    int
	image    *image.NRGBA
	decor    map[int]bool
	wangsets map[string]wangset
	// faceBelows: wall tiles whose face continues into the cell below
	// ({full, short} lower tile ids; see walls.go).
	faceBelows map[int][2]int
}

type wangset struct {
	colors  []string       // index 0 = wang colour 1
	corners map[int][4]int // tile -> TL, TR, BR, BL
}

var (
	reColumns   = regexp.MustCompile(`<tileset [^>]*columns="(\d+)"`)
	reCount     = regexp.MustCompile(`<tileset [^>]*tilecount="(\d+)"`)
	reImage     = regexp.MustCompile(`<image source="([^"]+)"`)
	reWangset   = regexp.MustCompile(`(?s)<wangset name="([^"]+)"[^>]*>(.*?)</wangset>`)
	reWangColor = regexp.MustCompile(`<wangcolor name="([^"]*)"`)
	reWangTile  = regexp.MustCompile(`<wangtile tileid="(\d+)" wangid="([\d,]+)"/>`)
	reTileBlock = regexp.MustCompile(`(?s)<tile id="(\d+)"(?:[^>/]|/[^>])*>(.*?)</tile>`)
	reDecor     = regexp.MustCompile(`<property name="decor"[^>]*value="true"`)
)

func readTsx(path string) (*tsxInfo, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	tsx := string(raw)
	info := &tsxInfo{decor: map[int]bool{}, wangsets: map[string]wangset{}, faceBelows: faceBelows(tsx)}
	m := reColumns.FindStringSubmatch(tsx)
	c := reCount.FindStringSubmatch(tsx)
	im := reImage.FindStringSubmatch(tsx)
	if m == nil || c == nil || im == nil {
		return nil, fmt.Errorf("%s: missing columns, tilecount or image", path)
	}
	info.columns, _ = strconv.Atoi(m[1])
	info.count, _ = strconv.Atoi(c[1])
	if info.image, err = rig.ReadPNG(filepath.Join(filepath.Dir(path), filepath.FromSlash(im[1]))); err != nil {
		return nil, err
	}
	for _, b := range reTileBlock.FindAllStringSubmatch(tsx, -1) {
		if reDecor.MatchString(b[2]) {
			id, _ := strconv.Atoi(b[1])
			info.decor[id] = true
		}
	}
	for _, ws := range reWangset.FindAllStringSubmatch(tsx, -1) {
		w := wangset{corners: map[int][4]int{}}
		for _, col := range reWangColor.FindAllStringSubmatch(ws[2], -1) {
			w.colors = append(w.colors, col[1])
		}
		for _, wt := range reWangTile.FindAllStringSubmatch(ws[2], -1) {
			id, _ := strconv.Atoi(wt[1])
			parts := strings.Split(wt[2], ",")
			if len(parts) != 8 {
				continue
			}
			v := make([]int, 8)
			for i, p := range parts {
				v[i], _ = strconv.Atoi(p)
			}
			w.corners[id] = [4]int{v[7], v[1], v[3], v[5]}
		}
		info.wangsets[ws[1]] = w
	}
	return info, nil
}

func (t *tsxInfo) tile(id int) *image.NRGBA {
	out := image.NewNRGBA(image.Rect(0, 0, tileSize, tileSize))
	ox, oy := (id%t.columns)*tileSize, (id/t.columns)*tileSize
	for y := 0; y < tileSize; y++ {
		for x := 0; x < tileSize; x++ {
			out.SetNRGBA(x, y, t.image.NRGBAAt(ox+x, oy+y))
		}
	}
	return out
}

func colorSet(hexes []string) map[rig.RGB]bool {
	set := map[rig.RGB]bool{}
	for _, h := range hexes {
		if c, err := rig.ParseHex(h); err == nil {
			set[c] = true
		}
	}
	return set
}

// candidates are the tiles of src that may have a south face.
func (src Source) candidates(info *tsxInfo) ([]int, error) {
	if len(src.Tiles) > 0 {
		return append([]int(nil), src.Tiles...), nil
	}
	ws, ok := info.wangsets[src.Wangset]
	if !ok {
		return nil, fmt.Errorf("%s: no wangset %q", src.Tileset, src.Wangset)
	}
	terrain := 0
	for i, name := range ws.colors {
		if name == src.Terrain {
			terrain = i + 1
		}
	}
	if terrain == 0 {
		return nil, fmt.Errorf("%s: wangset %q has no colour %q", src.Tileset, src.Wangset, src.Terrain)
	}
	var ids []int
	for id, c := range ws.corners {
		top := c[0] == terrain || c[1] == terrain
		dropsBelow := c[2] != terrain || c[3] != terrain
		if top && dropsBelow {
			ids = append(ids, id)
		}
	}
	sort.Ints(ids)
	return ids, nil
}

func rgbAt(img *image.NRGBA, x, y int) (rig.RGB, bool) {
	c := img.NRGBAAt(x, y)
	return rig.RGB{R: c.R, G: c.G, B: c.B}, c.A > 0
}

// classify each column of a tile by its colour on the probe row.
func (src Source) classify(t *image.NRGBA) []int {
	face, outline := colorSet(src.FaceColors), colorSet(src.OutlineColors)
	probe := src.Repeat[1]
	cls := make([]int, tileSize)
	for x := 0; x < tileSize; x++ {
		c, opaque := rgbAt(t, x, probe)
		switch {
		case !opaque:
		case face[c]:
			cls[x] = colFace
		case outline[c]:
			cls[x] = colOutline
		case src.Stairs:
			cls[x] = colStair
		}
	}
	// An outline only counts beside the face (not e.g. a rim's own line).
	grows := func(x int) bool { return x >= 0 && x < tileSize && (cls[x] == colFace || cls[x] == colStair) }
	for x := range cls {
		if cls[x] == colOutline && !grows(x-1) && !grows(x+1) {
			cls[x] = colNone
		}
	}
	return cls
}

// grow builds the caps and extensions (one per texture, or one plain) for
// one tile; nil if it has no face.
func (src Source) grow(t *image.NRGBA, extend, top int, textures [][][]rig.RGB) *FaceTile {
	cls := src.classify(t)
	hasFace := false
	for _, c := range cls {
		hasFace = hasFace || c == colFace || c == colStair
	}
	if !hasFace {
		return nil
	}
	first, last := src.Repeat[0], src.Repeat[1]
	period := last - first + 1
	bottom := tileSize - 1 + extend // the base outline's row
	// Virtual row v of the taller face, from the row after the probe down
	// to the new bottom (15 + extend), maps to a row of the original tile.
	srcRow := func(v int) int {
		if v <= last+extend {
			return first + (v-first)%period
		}
		return v - extend
	}
	ft := &FaceTile{}
	n := max(1, len(textures))
	for k := 0; k < n; k++ {
		capImg := image.NewNRGBA(image.Rect(0, 0, tileSize, tileSize))
		extImg := image.NewNRGBA(image.Rect(0, 0, tileSize, tileSize))
		for x, c := range cls {
			if c == colNone {
				continue
			}
			start := last + 1
			textured := textures != nil && c == colFace
			if textured {
				start = min(start, top)
			}
			for v := start; v <= bottom; v++ {
				px := t.NRGBAAt(x, srcRow(v))
				if textured && v >= top && v < bottom {
					rgb := textures[k][v-top][x]
					px.R, px.G, px.B, px.A = rgb.R, rgb.G, rgb.B, 255
				}
				if v < tileSize {
					capImg.SetNRGBA(x, v, px)
				} else {
					extImg.SetNRGBA(x, v-tileSize, px)
				}
			}
		}
		ft.Caps = append(ft.Caps, capImg)
		ft.Exts = append(ft.Exts, extImg)
	}
	// Blocking rects: runs of face/outline columns (stairs stay walkable).
	for x := 0; x < tileSize; {
		if cls[x] != colFace && cls[x] != colOutline {
			x++
			continue
		}
		start := x
		for x < tileSize && (cls[x] == colFace || cls[x] == colOutline) {
			x++
		}
		ft.ExtCollision = append(ft.ExtCollision, [4]int{start, 0, x - start, extend})
	}
	return ft
}

// combine draws an extension (from the face above) and a cap into one tile.
func combine(ext, capImg *image.NRGBA) *image.NRGBA {
	out := image.NewNRGBA(image.Rect(0, 0, tileSize, tileSize))
	for _, src := range []*image.NRGBA{ext, capImg} {
		for y := 0; y < tileSize; y++ {
			for x := 0; x < tileSize; x++ {
				if c := src.NRGBAAt(x, y); c.A > 0 {
					out.SetNRGBA(x, y, c)
				}
			}
		}
	}
	return out
}

// Result is everything Build computed.
type Result struct {
	Tiles   []*FaceTile
	Outputs []rig.Output
	// Placed counts face tiles per map that got a cap and extension.
	Placed map[string]int
}

// Build generates the overlay tileset and the maps' generated layers.
func (f *Faces) Build() (*Result, error) {
	if errs := f.Validate(); len(errs) > 0 {
		return nil, fmt.Errorf("faces.yml invalid:\n  %s", strings.Join(errs, "\n  "))
	}
	res := &Result{Placed: map[string]int{}}
	index := map[string]int{} // "tsx#id" -> FaceTiles index
	textures := f.textures()
	top := 0
	if f.Spec.Texture != nil {
		top = f.Spec.Texture.Top
	}
	for _, src := range f.Spec.Sources {
		tsxPath := f.path(src.Tileset)
		info, err := readTsx(tsxPath)
		if err != nil {
			return nil, err
		}
		ids, err := src.candidates(info)
		if err != nil {
			return nil, err
		}
		for _, id := range ids {
			if id < 0 || id >= info.count {
				return nil, fmt.Errorf("%s: tile %d out of range", src.Tileset, id)
			}
			ft := src.grow(info.tile(id), f.Spec.Extend, top, textures)
			if ft == nil {
				continue
			}
			ft.Tileset, ft.ID = tsxPath, id
			key := fmt.Sprintf("%s#%d", tsxPath, id)
			if _, dup := index[key]; dup {
				continue
			}
			index[key] = len(res.Tiles)
			res.Tiles = append(res.Tiles, ft)
		}
	}
	if len(res.Tiles) == 0 {
		return nil, fmt.Errorf("faces: no face tiles found")
	}

	outBase := f.path(f.Spec.Out)
	lay := newLayout(res.Tiles)
	cols := f.Spec.Columns
	rows := (lay.count + cols - 1) / cols
	sheet := image.NewNRGBA(image.Rect(0, 0, cols*tileSize, rows*tileSize))
	put := func(id int, img *image.NRGBA) {
		ox, oy := (id%cols)*tileSize, (id/cols)*tileSize
		for y := 0; y < tileSize; y++ {
			for x := 0; x < tileSize; x++ {
				sheet.SetNRGBA(ox+x, oy+y, img.NRGBAAt(x, y))
			}
		}
	}
	for i, ft := range res.Tiles {
		for k := range ft.Caps {
			put(lay.capID(i, k), ft.Caps[k])
			put(lay.extID(i, k), ft.Exts[k])
		}
	}
	for j, c := range lay.combos {
		put(lay.comboBase+j, combine(res.Tiles[c[0]].Exts[0], res.Tiles[c[1]].Caps[0]))
	}
	res.Outputs = append(res.Outputs,
		rig.Output{Path: outBase + ".png", Data: rig.EncodePNG(sheet)},
		rig.Output{Path: outBase + ".tsx", Data: []byte(f.tsx(res.Tiles, lay, outBase, cols, rows))},
	)

	for _, m := range f.Spec.Maps {
		mapPath := f.path(m)
		out, placed, err := f.applyMap(mapPath, outBase+".tsx", lay, index)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", mapPath, err)
		}
		res.Placed[mapPath] = placed
		res.Outputs = append(res.Outputs, rig.Output{Path: mapPath, Data: out})
	}
	return res, nil
}

// layout numbers the generated tiles: per face tile i and variant k a cap
// (even) and its extension (odd), then one combined tile per combo.
type layout struct {
	variants  int
	combos    [][2]int       // (face above, face below) tile indices
	comboID   map[[2]int]int // -> tile id
	comboBase int
	count     int
}

func newLayout(tiles []*FaceTile) *layout {
	l := &layout{variants: len(tiles[0].Caps), comboID: map[[2]int]int{}}
	l.comboBase = 2 * len(tiles) * l.variants
	l.combos = combos(tiles)
	for j, c := range l.combos {
		l.comboID[c] = l.comboBase + j
	}
	l.count = l.comboBase + len(l.combos)
	return l
}

func (l *layout) capID(i, k int) int { return 2 * (i*l.variants + k) }
func (l *layout) extID(i, k int) int { return 2*(i*l.variants+k) + 1 }

func (f *Faces) tsx(tiles []*FaceTile, lay *layout, outBase string, cols, rows int) string {
	var b strings.Builder
	name := filepath.Base(outBase)
	fmt.Fprintf(&b, "<?xml version=\"1.0\" encoding=\"UTF-8\"?>\n")
	fmt.Fprintf(&b, "<!-- Generated by `spritegen tiles faces` from res/sprites/faces/faces.yml; do not edit.\n")
	fmt.Fprintf(&b, "     Per face tile and variant: a cap over the face tile (even id) and the face's\n")
	fmt.Fprintf(&b, "     extension into the cell below (odd id); then combined tiles (a cap under the\n")
	fmt.Fprintf(&b, "     extension of the face above). The face property names the parts. -->\n")
	fmt.Fprintf(&b, "<tileset version=\"1.10\" tiledversion=\"1.12.2\" name=\"%s\" tilewidth=\"%d\" tileheight=\"%d\" tilecount=\"%d\" columns=\"%d\">\n",
		name, tileSize, tileSize, lay.count, cols)
	fmt.Fprintf(&b, " <image source=\"%s.png\" width=\"%d\" height=\"%d\"/>\n", name, cols*tileSize, rows*tileSize)
	tile := func(id int, face string, collision [][4]int) {
		fmt.Fprintf(&b, " <tile id=\"%d\">\n  <properties>\n", id)
		fmt.Fprintf(&b, "   <property name=\"face\" value=\"%s\"/>\n", face)
		fmt.Fprintf(&b, "   <property name=\"overlay\" type=\"bool\" value=\"true\"/>\n  </properties>\n")
		if len(collision) > 0 {
			fmt.Fprintf(&b, "  <objectgroup draworder=\"index\" id=\"2\">\n")
			for j, r := range collision {
				fmt.Fprintf(&b, "   <object id=\"%d\" x=\"%d\" y=\"%d\" width=\"%d\" height=\"%d\"/>\n", j+1, r[0], r[1], r[2], r[3])
			}
			fmt.Fprintf(&b, "  </objectgroup>\n")
		}
		fmt.Fprintf(&b, " </tile>\n")
	}
	for i, ft := range tiles {
		for k := range ft.Caps {
			tile(lay.capID(i, k), fmt.Sprintf("cap %s v%d", ft.Key(), k), nil)
			tile(lay.extID(i, k), fmt.Sprintf("extension %s v%d", ft.Key(), k), ft.ExtCollision)
		}
	}
	for j, c := range lay.combos {
		above, below := tiles[c[0]], tiles[c[1]]
		tile(lay.comboBase+j, fmt.Sprintf("cap %s v0 + extension %s v0", below.Key(), above.Key()), above.ExtCollision)
	}
	fmt.Fprintf(&b, "</tileset>\n")
	return b.String()
}

// ---- maps ----

type tmjTileset struct {
	FirstGID  int    `json:"firstgid"`
	Source    string `json:"source"`
	TileCount int    `json:"tilecount"`
}

type tmjLayer struct {
	ID     int     `json:"id"`
	Name   string  `json:"name"`
	Type   string  `json:"type"`
	Width  int     `json:"width"`
	Height int     `json:"height"`
	Data   []int64 `json:"data"`
}

type tmjMap struct {
	Width    int          `json:"width"`
	Height   int          `json:"height"`
	Tilesets []tmjTileset `json:"tilesets"`
	Layers   []tmjLayer   `json:"layers"`
}

const gidMask = 0x1fffffff

func (f *Faces) applyMap(mapPath, outTsx string, lay *layout, index map[string]int) ([]byte, int, error) {
	count := lay.count
	raw, err := os.ReadFile(mapPath)
	if err != nil {
		return nil, 0, err
	}
	text := string(raw)
	var m tmjMap
	if err := json.Unmarshal(raw, &m); err != nil {
		return nil, 0, err
	}
	dir := filepath.Dir(mapPath)
	// Our tileset may have grown: make room for it in the gid ranges (the
	// way Tiled renumbers later tilesets), then read the map again.
	for _, t := range m.Tilesets {
		if t.Source != "" && filepath.Clean(filepath.Join(dir, filepath.FromSlash(t.Source))) == outTsx {
			if text, err = ensureRoom(text, t.FirstGID, count); err != nil {
				return nil, 0, err
			}
			if err := json.Unmarshal([]byte(text), &m); err != nil {
				return nil, 0, err
			}
		}
	}
	hasGenerated := false
	for _, l := range m.Layers {
		hasGenerated = hasGenerated || l.Name == CapLayer || l.Name == FaceLayer || l.Name == OldFaceLayer
	}
	original := raw

	// Tilesets: resolve each, and find (or allocate) ours.
	type ts struct {
		first int
		path  string
		decor map[int]bool
	}
	var sets []ts
	ourFirst, maxEnd := 0, 1
	for _, t := range m.Tilesets {
		s := ts{first: t.FirstGID}
		n := t.TileCount
		if t.Source != "" {
			s.path = filepath.Clean(filepath.Join(dir, filepath.FromSlash(t.Source)))
			if s.path == outTsx {
				ourFirst = t.FirstGID
				continue
			}
			info, err := readTsx(s.path)
			if err != nil {
				return nil, 0, err
			}
			s.decor, n = info.decor, info.count
		}
		sets = append(sets, s)
		if t.FirstGID+n > maxEnd {
			maxEnd = t.FirstGID + n
		}
	}
	sort.Slice(sets, func(i, j int) bool { return sets[i].first < sets[j].first })
	if ourFirst == 0 {
		ourFirst = maxEnd
		rel, err := filepath.Rel(dir, outTsx)
		if err != nil {
			return nil, 0, err
		}
		entry := fmt.Sprintf(", \n        {\n         \"firstgid\":%d,\n         \"source\":\"%s\"\n        }",
			ourFirst, strings.ReplaceAll(filepath.ToSlash(rel), "/", `\/`))
		elems, arrEnd, err := arrayElements(text, `"tilesets":`)
		if err != nil {
			return nil, 0, err
		}
		at := arrEnd
		if len(elems) > 0 {
			at = elems[len(elems)-1][1]
		} else {
			entry = strings.TrimPrefix(entry, ", ")
		}
		text = text[:at] + entry + text[at:]
	}
	lookup := func(gid int64) (string, int, bool) {
		g := int(gid & gidMask)
		if g == 0 {
			return "", 0, false
		}
		for i := len(sets) - 1; i >= 0; i-- {
			if g >= sets[i].first {
				if sets[i].path == "" {
					return "", 0, false
				}
				local := g - sets[i].first
				return sets[i].path, local, sets[i].decor[local]
			}
		}
		return "", 0, false
	}

	// The visible (topmost non-decor) tile of each cell decides.
	W, H := m.Width, m.Height
	faceAt := make([]int, W*H) // FaceTiles index, or -1
	placed := 0
	for cell := 0; cell < W*H; cell++ {
		faceAt[cell] = -1
		for li := len(m.Layers) - 1; li >= 0; li-- {
			l := m.Layers[li]
			if l.Type != "tilelayer" || isGenerated(l.Name) || cell >= len(l.Data) || l.Data[cell] == 0 {
				continue
			}
			path, local, decor := lookup(l.Data[cell])
			if decor {
				continue
			}
			if i, ok := index[fmt.Sprintf("%s#%d", path, local)]; ok {
				faceAt[cell] = i
				placed++
			}
			break
		}
	}
	isFace := func(x, y int) bool { return faceAt[y*W+x] >= 0 }
	variant := VariantAt(W, H, lay.variants, isFace)
	// One layer: each cell's cap, the extension of the face above, or both.
	faces := make([]int64, W*H)
	for y := 0; y < H; y++ {
		for x := 0; x < W; x++ {
			below := faceAt[y*W+x]
			above := -1
			if y > 0 {
				above = faceAt[(y-1)*W+x]
			}
			id := -1
			switch {
			case above >= 0 && below >= 0:
				id = lay.comboID[[2]int{above, below}]
			case below >= 0:
				id = lay.capID(below, variant(x, y))
			case above >= 0:
				id = lay.extID(above, variant(x, y-1))
			}
			if id >= 0 {
				faces[y*W+x] = int64(ourFirst + id)
			}
		}
	}

	if placed == 0 && !hasGenerated {
		text = string(original) // no cliffs: no hill layer (nor its tileset)
	} else {
		text, err = upsertLayer(text, FaceLayer, faces, W, H)
		if err != nil {
			return nil, 0, err
		}
		for _, old := range []string{CapLayer, OldFaceLayer} {
			if text, err = removeLayer(text, old); err != nil {
				return nil, 0, err
			}
		}
	}
	// Tall wall faces: their lower halves, under the wall's own layer.
	text, walls, err := applyWallFaces(text, dir, outTsx)
	if err != nil {
		return nil, 0, err
	}
	if placed == 0 && !hasGenerated && walls == 0 && text == string(original) {
		return original, 0, nil
	}
	placed += walls
	var check tmjMap
	if err := json.Unmarshal([]byte(text), &check); err != nil {
		return nil, 0, fmt.Errorf("edited map is not valid JSON: %w", err)
	}
	return []byte(text), placed, nil
}

// removeLayer drops the named layer, if the map has it.
func removeLayer(text, name string) (string, error) {
	elems, _, err := arrayElements(text, `"layers":`)
	if err != nil {
		return "", err
	}
	for i, e := range elems {
		var l tmjLayer
		if err := json.Unmarshal([]byte(text[e[0]:e[1]]), &l); err != nil {
			return "", err
		}
		if l.Name != name {
			continue
		}
		if i > 0 {
			return text[:elems[i-1][1]] + text[e[1]:], nil
		}
		if len(elems) > 1 {
			return text[:e[0]] + text[elems[1][0]:], nil
		}
		return text[:e[0]] + text[e[1]:], nil
	}
	return text, nil
}

var reNextLayer = regexp.MustCompile(`"nextlayerid":\s*(\d+)`)

// upsertLayer replaces the named layer's data, or inserts a new locked tile
// layer after the last tile layer of level 2 or below (a standard name
// starting 3_ or higher is a wall; other names count as low), in Tiled's own
// formatting.
func upsertLayer(text, name string, data []int64, w, h int) (string, error) {
	elems, _, err := arrayElements(text, `"layers":`)
	if err != nil {
		return "", err
	}
	lastTile := -1
	for i, e := range elems {
		var l tmjLayer
		if err := json.Unmarshal([]byte(text[e[0]:e[1]]), &l); err != nil {
			return "", err
		}
		if l.Name == name {
			// e[0] is the "{", after the indentation layerText also writes.
			return text[:e[0]] + strings.TrimLeft(layerText(name, l.ID, data, w, h), " ") + text[e[1]:], nil
		}
		if l.Type == "tilelayer" && layerLevel(l.Name) <= 2 {
			lastTile = i
		}
	}
	if lastTile < 0 {
		return "", fmt.Errorf("no tile layers")
	}
	nm := reNextLayer.FindStringSubmatchIndex(text)
	if nm == nil {
		return "", fmt.Errorf("missing nextlayerid")
	}
	id, _ := strconv.Atoi(text[nm[2]:nm[3]])
	text = text[:nm[2]] + strconv.Itoa(id+1) + text[nm[3]:]
	elems, _, _ = arrayElements(text, `"layers":`)
	at := elems[lastTile][1]
	return text[:at] + ", \n" + layerText(name, id, data, w, h) + text[at:], nil
}

// layerLevel is the level a standard layer name starts with ("3_wall",
// "3_wall faces (generated)": 3), or 0 for any other name.
func layerLevel(name string) int {
	if len(name) >= 2 && name[0] >= '0' && name[0] <= '9' && name[1] == '_' {
		return int(name[0] - '0')
	}
	return 0
}

func layerText(name string, id int, data []int64, w, h int) string {
	var rows []string
	for r := 0; r < h; r++ {
		var vals []string
		for c := 0; c < w; c++ {
			vals = append(vals, strconv.FormatInt(data[r*w+c], 10))
		}
		rows = append(rows, strings.Join(vals, ", "))
	}
	return fmt.Sprintf(`        {
         "data":[%s],
         "height":%d,
         "id":%d,
         "locked":true,
         "name":"%s",
         "opacity":1,
         "type":"tilelayer",
         "visible":true,
         "width":%d,
         "x":0,
         "y":0
        }`, strings.Join(rows, ",\n            "), h, id, name, w)
}

// arrayElements finds the top-level JSON array after key and returns each
// element's [start, end) offsets and the offset of the closing bracket.
func arrayElements(text, key string) ([][2]int, int, error) {
	k := strings.Index(text, key)
	if k < 0 {
		return nil, 0, fmt.Errorf("missing %s", key)
	}
	open := strings.Index(text[k:], "[")
	if open < 0 {
		return nil, 0, fmt.Errorf("%s is not an array", key)
	}
	i := k + open + 1
	var elems [][2]int
	depth, start, inStr := 0, -1, false
	for ; i < len(text); i++ {
		ch := text[i]
		if inStr {
			if ch == '\\' {
				i++
			} else if ch == '"' {
				inStr = false
			}
			continue
		}
		switch ch {
		case '"':
			inStr = true
			if depth == 0 && start < 0 {
				start = i
			}
		case '{', '[':
			if depth == 0 {
				start = i
			}
			depth++
		case '}', ']':
			if depth == 0 { // the array's own ]
				return elems, i, nil
			}
			depth--
			if depth == 0 {
				elems = append(elems, [2]int{start, i + 1})
				start = -1
			}
		}
	}
	return nil, 0, fmt.Errorf("%s: unterminated array", key)
}
