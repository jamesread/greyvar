package gridgen

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/jamesread/greyvar/datlib/gridfiles"
)

func endlessConfig(t *testing.T) *GenerationConfig {
	cfg := testConfig(t)
	cfg.Thresholds = []float64{-0.3, -0.2}
	cfg.NoiseScale = 12
	cfg.DecorTilesetPath = "../../../res/img/textures/tilesets/flora.tsx"
	cfg.DecorDensity = 0.1
	return cfg
}

// Maps made one at a time share their edge corners with each neighbour.
func TestEndlessSeamsMatch(t *testing.T) {
	e, err := NewEndless(endlessConfig(t))
	if err != nil {
		t.Fatal(err)
	}
	n := 16
	for r := -4; r <= 4; r++ {
		for c := -4; c <= 4; c++ {
			here := e.field(r, c)
			south, east := e.field(r+1, c), e.field(r, c+1)
			for i := 0; i <= n; i++ {
				if a, b := here.at(endlessPad+n, endlessPad+i), south.at(endlessPad, endlessPad+i); a != b {
					t.Fatalf("map %d.%d south edge corner %d is %d, map %d.%d has %d", r, c, i, a, r+1, c, b)
				}
				if a, b := here.at(endlessPad+i, endlessPad+n), east.at(endlessPad+i, endlessPad); a != b {
					t.Fatalf("map %d.%d east edge corner %d is %d, map %d.%d has %d", r, c, i, a, r, c+1, b)
				}
			}
		}
	}
}

func TestEndlessMapIsStableAndLoads(t *testing.T) {
	cfg := endlessConfig(t)
	e, err := NewEndless(cfg)
	if err != nil {
		t.Fatal(err)
	}
	a, b := t.TempDir(), t.TempDir()
	for _, dir := range []string{a, b} {
		if _, err := e.Map(dir, -2, 3, false); err != nil {
			t.Fatal(err)
		}
	}
	name := MapName(-2, 3)
	if name != "-2.3.tmj" {
		t.Fatalf("map name %q", name)
	}
	da, _ := os.ReadFile(filepath.Join(a, name))
	db, _ := os.ReadFile(filepath.Join(b, name))
	if !bytes.Equal(da, db) {
		t.Fatal("the same map came out differently twice")
	}
	g, err := gridfiles.ReadGridTMJ(filepath.Join(a, name))
	if err != nil {
		t.Fatalf("map does not load: %v", err)
	}
	if g.RowCount != 16 || g.ColCount != 16 {
		t.Fatalf("map is %dx%d", g.RowCount, g.ColCount)
	}
}

func TestEndlessSpawnMarker(t *testing.T) {
	e, err := NewEndless(endlessConfig(t))
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	if _, err := e.Map(dir, 0, 0, true); err != nil {
		t.Fatal(err)
	}
	g, err := gridfiles.ReadGridTMJ(filepath.Join(dir, "0.0.tmj"))
	if err != nil {
		t.Fatal(err)
	}
	if len(g.SpawnPoints) == 0 {
		t.Fatal("no spawn marker on the origin map")
	}
}
