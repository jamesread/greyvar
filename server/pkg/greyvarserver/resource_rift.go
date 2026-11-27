package greyvarserver

// Resource rifts: what a portal opens when its totem holds a rift coin
// (rift_totem.go). A small generated island (one 16x16 map, sea all round)
// with a mix of resources to gather: a grove of trees, clusters of rocks,
// ore beside them, clay on the beach (and its sand, dug with a shovel: sand_holes.go), a spring. No puzzle and no
// exit to reach: you arrive on a teleporter in the middle and step back on
// it to go home. It closes when the last player leaves (not saved, unlike
// an unfinished puzzle rift), and whatever was left is lost.

import (
	"math"
	"math/rand"
	"os"
	"path/filepath"

	common "github.com/jamesread/greyvar/datlib/common"
	"github.com/jamesread/greyvar/datlib/worldfiles"
	"github.com/jamesread/greyvar/server/pkg/worlds"
	"github.com/jamesread/greyvar/world-generator/pkg/gridgen"
)

const resourceIslandSize = 16

// Terrain levels of the island: grass_terrains.tsx colours, bottom first.
const (
	islandWater = iota
	islandSand
	islandGrass
)

// resourceIslandField is a round island with a wobbly shore: sea at the
// map's edge, a sand beach about two tiles wide, grass inside.
func resourceIslandField(seed int64) *gridgen.CornerField {
	rng := rand.New(rand.NewSource(seed))
	n := resourceIslandSize
	f := gridgen.NewCornerField(n, n)
	// The shore's radius by angle: a few smooth bumps.
	const bumps = 5
	var amp, phase [bumps]float64
	for i := range amp {
		amp[i] = rng.Float64() * 0.6 / float64(i+1)
		phase[i] = rng.Float64() * 2 * math.Pi
	}
	radius := func(a float64) float64 {
		r := 6.6
		for i := range amp {
			r += amp[i] * math.Sin(float64(i+2)*a+phase[i])
		}
		return r
	}
	c := float64(n) / 2
	for r := 0; r <= n; r++ {
		for col := 0; col <= n; col++ {
			dy, dx := float64(r)-c, float64(col)-c
			d, R := math.Hypot(dx, dy), radius(math.Atan2(dy, dx))
			level := islandWater
			switch {
			case r == 0 || col == 0 || r == n || col == n:
			case d < R-2:
				level = islandGrass
			case d < R:
				level = islandSand
			}
			f.Set(r, col, level)
		}
	}
	// The middle is grass for the teleporter and the cells around it.
	for r := n/2 - 2; r <= n/2+2; r++ {
		for col := n/2 - 2; col <= n/2+2; col++ {
			f.Set(r, col, islandGrass)
		}
	}
	return f
}

// resourceIslandEntities: what grows and lies on the island.
func resourceIslandEntities() []gridgen.EntityPlacement {
	rocks := []string{"deposit_stone", "deposit_stone_medium", "deposit_stone_small"}
	return []gridgen.EntityPlacement{
		{Definition: "deposit_wood", Terrain: "grass", PerMap: 4, Spacing: [2]int{2, 3}},
		{Choices: []gridgen.EntityChoice{{Definition: "deposit_stone", Weight: 1}, {Definition: "deposit_stone_medium", Weight: 2}, {Definition: "deposit_stone_small", Weight: 2}},
			Terrain: "grass", PerMap: 2, Cluster: [2]int{2, 3}},
		{Definition: "deposit_iron", Terrain: "grass", PerMap: 1, Near: rocks},
		{Definition: "deposit_coal", Terrain: "grass", PerMap: 1, Near: rocks, NearChance: 0.6},
		{Definition: "deposit_copper", Terrain: "grass", PerMap: 1, Chance: 0.6},
		{Definition: "deposit_water", Terrain: "grass", PerMap: 1},
		{Definition: "deposit_clay", Terrain: "sand", PerMap: 1},
	}
}

// generateResourceRift writes a resource island for seed into dir and loads it.
func generateResourceRift(id, dir string, seed int64) (*worlds.World, error) {
	if err := os.RemoveAll(dir); err != nil {
		return nil, err
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}
	tilesets := filepath.Join(common.ResDir(), "img", "textures", "tilesets")
	mid := resourceIslandSize / 2
	var clear [][2]int
	for r := mid - 1; r <= mid+1; r++ {
		for c := mid - 1; c <= mid+1; c++ {
			clear = append(clear, [2]int{r, c})
		}
	}
	cfg := &gridgen.GenerationConfig{
		WorldName:        id,
		Title:            "Resource rift",
		Author:           "greyvar",
		OutDir:           dir,
		TilesetPath:      filepath.Join(tilesets, "grass_terrains.tsx"),
		WangSet:          "terrains",
		EntdefsDir:       filepath.Join(common.DatDir(), "entdefs"),
		Terrains:         []string{"water", "sand", "grass"},
		MapRows:          resourceIslandSize,
		MapCols:          resourceIslandSize,
		WorldRows:        1,
		WorldCols:        1,
		Seed:             seed,
		SpawnTerrain:     "grass",
		DecorTilesetPath: filepath.Join(tilesets, "flora.tsx"),
		DecorTerrain:     "grass",
		DecorDensity:     0.06,
		Field:            resourceIslandField(seed),
		Entities:         resourceIslandEntities(),
		NoAutoSpawn:      true,
		KeepClear:        map[string][][2]int{"0.0.tmj": clear},
		Objects: map[string][]gridgen.Object{"0.0.tmj": {
			{Type: "spawn", Name: "spawn", Row: mid, Col: mid},
			{Type: "teleportPad", Name: "entry", Row: mid, Col: mid, Props: map[string]string{"rift_exit": "leave"}},
		}},
		WorldProperties: map[string]string{"rift_kind": riftKindResource},
	}
	if _, err := gridgen.Generate(cfg); err != nil {
		return nil, err
	}
	world, err := worldfiles.LoadWorldFromDir(id, dir)
	if err != nil {
		return nil, err
	}
	world.ID = id
	return world, nil
}
