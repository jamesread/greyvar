package gridgen

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

// allGrass is a world whose every cell is grass, with the given placements.
func allGrass(t *testing.T, seed int64, entities ...EntityPlacement) *GenerationConfig {
	cfg := testConfig(t)
	cfg.Thresholds = []float64{-5, -4}
	cfg.Seed = seed
	cfg.Entities = entities
	return cfg
}

// placedObjects reads every generated map's objects: type by cell, per map.
func placedObjects(t *testing.T, cfg *GenerationConfig) []map[cellPos]string {
	if _, err := Generate(cfg); err != nil {
		t.Fatal(err)
	}
	files, _ := filepath.Glob(filepath.Join(cfg.OutDir, "*.tmj"))
	var out []map[cellPos]string
	for _, f := range files {
		data, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		var doc tmjDoc
		if err := json.Unmarshal(data, &doc); err != nil {
			t.Fatal(err)
		}
		cells := map[cellPos]string{}
		for _, l := range doc.Layers {
			for _, o := range l.Objects {
				if o.Type != "spawn" {
					cells[cellPos{int(o.Y) / tileSize, int(o.X) / tileSize}] = o.Type
				}
			}
		}
		out = append(out, cells)
	}
	return out
}

func onEdge(cfg *GenerationConfig, p cellPos) bool {
	return p.row == 0 || p.col == 0 || p.row == cfg.MapRows-1 || p.col == cfg.MapCols-1
}

func TestClustersTouchAndMixChoices(t *testing.T) {
	rock := EntityPlacement{
		Choices: []EntityChoice{{"rock_l", 1}, {"rock_m", 2}, {"rock_s", 3}},
		Terrain: "grass", PerMap: 2, Cluster: [2]int{3, 4},
	}
	cfg := allGrass(t, 7, rock)
	kinds := map[string]bool{}
	for _, cells := range placedObjects(t, cfg) {
		if n := len(cells); n < 6 || n > 8 {
			t.Errorf("two clusters of 3-4 should place 6-8 rocks, got %d", n)
		}
		for p, typ := range cells {
			kinds[typ] = true
			if onEdge(cfg, p) {
				t.Errorf("rock on the map edge at %v", p)
			}
			touching := false
			for _, q := range neighbours(p) {
				if cells[q] != "" {
					touching = true
				}
			}
			if !touching {
				t.Errorf("rock at %v is not in a cluster", p)
			}
		}
	}
	if len(kinds) != 3 {
		t.Errorf("clusters should mix the rock sizes: %v", kinds)
	}
}

func TestGroveSpacing(t *testing.T) {
	tree := EntityPlacement{Definition: "tree", Terrain: "grass", PerMap: 5, Spacing: [2]int{3, 4}}
	cfg := allGrass(t, 11, tree)
	for _, cells := range placedObjects(t, cfg) {
		if len(cells) != 5 {
			t.Errorf("want a grove of 5, got %d", len(cells))
		}
		for p := range cells {
			closest := -1
			for q := range cells {
				if q != p && (closest < 0 || gap(p, q) < closest) {
					closest = gap(p, q)
				}
			}
			if closest < 3 || closest > 4 {
				t.Errorf("tree at %v: nearest other tree %d cells away, want 3-4", p, closest)
			}
		}
	}
}

func TestChanceAndNear(t *testing.T) {
	rock := EntityPlacement{Definition: "rock", Terrain: "grass", PerMap: 2, Cluster: [2]int{2, 3}}
	iron := EntityPlacement{Definition: "iron", Terrain: "grass", PerMap: 1, Chance: 0.5, Near: []string{"rock"}}
	cfg := allGrass(t, 3, rock, iron)
	cfg.WorldRows, cfg.WorldCols = 4, 4
	maps, withIron := 0, 0
	for _, cells := range placedObjects(t, cfg) {
		maps++
		for p, typ := range cells {
			if typ != "iron" {
				continue
			}
			withIron++
			by := false
			for _, q := range neighbours(p) {
				if cells[q] == "rock" {
					by = true
				}
			}
			if !by {
				t.Errorf("iron at %v is not next to a rock", p)
			}
		}
	}
	if withIron == 0 || withIron == maps {
		t.Errorf("iron at chance 0.5 should be on some maps, not all: %d of %d", withIron, maps)
	}
}

func TestPlacementValidation(t *testing.T) {
	for _, ep := range []EntityPlacement{
		{Terrain: "grass", PerMap: 1},
		{Definition: "x", Terrain: "grass", Chance: 2},
		{Definition: "x", Terrain: "grass", Cluster: [2]int{3, 2}},
		{Definition: "x", Terrain: "grass", Cluster: [2]int{1, 2}, Spacing: [2]int{3, 4}},
		{Choices: []EntityChoice{{"x", 0}}, Terrain: "grass"},
	} {
		cfg := allGrass(t, 1, ep)
		if err := cfg.Validate(); err == nil {
			t.Errorf("%+v should not validate", ep)
		}
	}
}
