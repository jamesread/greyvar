package gridgen

import (
	"fmt"
	"strconv"
	"strings"
)

// GenerationConfig describes a generated Tiled world. All tile choices come
// from the wangset in TilesetPath; nothing about textures is hard-coded.
type GenerationConfig struct {
	WorldName string // world directory and .world file stem
	Title     string
	Author    string
	OutDir    string // directory the .world and .tmj files are written to

	TilesetPath string // .tsx with a corner wangset
	WangSet     string
	EntdefsDir  string // used to warn about unknown entity definitions

	// Terrains are wangset color names ordered bottom to top. The first is the
	// base fill; each later one is drawn on its own layer over the ones below,
	// using the set's transparent ("no terrain") transition tiles.
	Terrains []string
	// Thresholds split noise values between terrains: len(Terrains)-1 values,
	// ascending. Noise is roughly in [-1, 1], mostly within [-0.5, 0.5].
	Thresholds []float64

	MapRows   int // tiles per map
	MapCols   int
	WorldRows int // maps in the world
	WorldCols int

	Seed       int64
	NoiseScale float64 // tiles per noise unit; larger = broader features

	SpawnTerrain string // terrain the player spawn marker is placed on
	Entities     []EntityPlacement

	// Decor scatters tiles marked decor=true (flowers) from DecorTilesetPath
	// on a "decor" layer over all-DecorTerrain cells, each cell with
	// probability DecorDensity. Empty path disables it.
	DecorTilesetPath string
	DecorTerrain     string
	DecorDensity     float64

	// Field, when set, is the terrain to draw instead of noise (corner
	// levels, indexes into Terrains), sized WorldRows*MapRows x
	// WorldCols*MapCols tiles. Thresholds and NoiseScale are then unused.
	Field *CornerField
	// Objects are placed as given, keyed by map file name ("0.0.tmj").
	Objects map[string][]Object
	// NoAutoSpawn skips the automatic spawn marker (supply one in Objects).
	NoAutoSpawn bool
	// KeepClear are cells (row, col) that Entities must not be placed on,
	// keyed by map file name, e.g. around an arrival point.
	KeepClear map[string][][2]int
	// WorldProperties are extra string properties on the .world file.
	WorldProperties map[string]string
}

// Object is a typed map object (an entity) at a tile, with custom
// properties such as id, open_when, requires, loot or msg.
type Object struct {
	Type, Name string
	Row, Col   int
	Props      map[string]string
}

// EntityPlacement places entities on whole cells of one terrain, per map.
// By default PerMap items are scattered at random. Optional:
//
//   - Choices: each item picks one of these definitions by weight (instead
//     of Definition), e.g. rocks of mixed sizes.
//   - Chance: only this share of maps (0..1) get the entry at all; 0 means
//     every map.
//   - Cluster [min, max]: PerMap is a number of clusters, each of min..max
//     items in touching cells (rocks in little heaps).
//   - Spacing [min, max]: the PerMap items form one group (a grove), each
//     min..max empty cells from another and at least min from all of them.
//   - Near and NearChance: each item is put next to (touching) an entity of
//     one of the Near types already placed, NearChance of the time (0 means
//     always when there is room), else anywhere.
//
// Clusters, groves and near placements keep off the map's edge cells, so
// they don't block the way between maps.
type EntityPlacement struct {
	Definition string
	Choices    []EntityChoice
	Terrain    string
	PerMap     int
	Chance     float64
	Cluster    [2]int
	Spacing    [2]int
	Near       []string
	NearChance float64
}

// EntityChoice is one weighted definition of an EntityPlacement.
type EntityChoice struct {
	Definition string
	Weight     float64
}

// Name is the placement's definition, or its choices joined, for messages.
func (e EntityPlacement) Name() string {
	if len(e.Choices) == 0 {
		return e.Definition
	}
	names := make([]string, len(e.Choices))
	for i, c := range e.Choices {
		names[i] = c.Definition
	}
	return strings.Join(names, "|")
}

// Definitions are every definition the placement can place.
func (e EntityPlacement) Definitions() []string {
	if len(e.Choices) == 0 {
		return []string{e.Definition}
	}
	out := make([]string, len(e.Choices))
	for i, c := range e.Choices {
		out[i] = c.Definition
	}
	return out
}

func (e EntityPlacement) validate() error {
	if e.Definition == "" && len(e.Choices) == 0 {
		return fmt.Errorf("entity on %q: no definition", e.Terrain)
	}
	for _, c := range e.Choices {
		if c.Definition == "" || c.Weight <= 0 {
			return fmt.Errorf("entity %s: choices need a definition and a positive weight", e.Name())
		}
	}
	if e.Chance < 0 || e.Chance > 1 || e.NearChance < 0 || e.NearChance > 1 {
		return fmt.Errorf("entity %s: chances must be between 0 and 1", e.Name())
	}
	for _, r := range [][2]int{e.Cluster, e.Spacing} {
		if r != [2]int{} && (r[0] < 0 || r[1] < r[0] || r[1] < 1) {
			return fmt.Errorf("entity %s: ranges are [min, max] with 0 <= min <= max, max >= 1: %v", e.Name(), r)
		}
	}
	if e.Cluster != [2]int{} && e.Spacing != [2]int{} {
		return fmt.Errorf("entity %s: use cluster or spacing, not both", e.Name())
	}
	return nil
}

func (c *GenerationConfig) Validate() error {
	if c.WorldName == "" {
		return fmt.Errorf("world name is required")
	}
	if len(c.Terrains) < 1 {
		return fmt.Errorf("at least one terrain is required")
	}
	if c.Field == nil && len(c.Thresholds) != len(c.Terrains)-1 {
		return fmt.Errorf("need %d thresholds for %d terrains, got %d", len(c.Terrains)-1, len(c.Terrains), len(c.Thresholds))
	}
	for i := 1; i < len(c.Thresholds); i++ {
		if c.Thresholds[i] <= c.Thresholds[i-1] {
			return fmt.Errorf("thresholds must be ascending: %v", c.Thresholds)
		}
	}
	if c.MapRows < 2 || c.MapCols < 2 || c.WorldRows < 1 || c.WorldCols < 1 {
		return fmt.Errorf("invalid size: maps %dx%d tiles, world %dx%d maps", c.MapRows, c.MapCols, c.WorldRows, c.WorldCols)
	}
	if c.Field == nil && c.NoiseScale <= 0 {
		return fmt.Errorf("noise scale must be positive")
	}
	if c.Field != nil && (c.Field.rows != c.WorldRows*c.MapRows+1 || c.Field.cols != c.WorldCols*c.MapCols+1) {
		return fmt.Errorf("field is %dx%d corners, want %dx%d", c.Field.rows, c.Field.cols, c.WorldRows*c.MapRows+1, c.WorldCols*c.MapCols+1)
	}
	for _, e := range c.Entities {
		if err := e.validate(); err != nil {
			return err
		}
	}
	if c.DecorDensity < 0 || c.DecorDensity > 1 {
		return fmt.Errorf("decor density must be between 0 and 1, got %v", c.DecorDensity)
	}
	return nil
}

// ParseThresholds parses "a,b,c" into floats.
func ParseThresholds(raw string) ([]float64, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil, nil
	}
	parts := strings.Split(raw, ",")
	out := make([]float64, 0, len(parts))
	for _, p := range parts {
		v, err := strconv.ParseFloat(strings.TrimSpace(p), 64)
		if err != nil {
			return nil, fmt.Errorf("threshold %q: %w", p, err)
		}
		out = append(out, v)
	}
	return out, nil
}

// ParseEntityPlacement parses "definition:terrain:perMap".
func ParseEntityPlacement(raw string) (EntityPlacement, error) {
	parts := strings.Split(raw, ":")
	if len(parts) != 3 {
		return EntityPlacement{}, fmt.Errorf("entity %q: want definition:terrain:perMap", raw)
	}
	n, err := strconv.Atoi(parts[2])
	if err != nil || n < 0 {
		return EntityPlacement{}, fmt.Errorf("entity %q: perMap must be a non-negative integer", raw)
	}
	return EntityPlacement{Definition: parts[0], Terrain: parts[1], PerMap: n}, nil
}
