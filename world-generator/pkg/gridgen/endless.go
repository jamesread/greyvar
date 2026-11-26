package gridgen

// Endless worlds: maps generated one at a time, at any map coordinate, as
// players reach them. Noise is sampled at absolute positions, so a map made
// today joins seamlessly onto its neighbour made next week.
//
// Seams: fixUnsupported raises corners a tileset has no tile for, and a
// raise can spread to neighbouring corners. Each map is therefore built
// from a field padded by endlessPad tiles on every side and cropped; both
// maps either side of a seam see the same padded neighbourhood around it,
// so they agree unless a raise chain runs further than the padding (the
// tests check that it doesn't for the shipped tileset).

import (
	"fmt"
	"hash/fnv"
	"math/rand"
)

// endlessPad is how many tiles of extra terrain each map is fixed up with.
const endlessPad = 8

// Endless makes maps of one configuration on demand. WorldRows, WorldCols,
// Field and Objects in the config are ignored.
type Endless struct {
	p *prepared
}

// NewEndless loads the tileset and checks cfg once, for many maps.
func NewEndless(cfg *GenerationConfig) (*Endless, error) {
	c := *cfg
	c.WorldRows, c.WorldCols = 1, 1
	c.Field, c.Objects = nil, nil
	if c.WorldName == "" {
		c.WorldName = "endless"
	}
	p, err := prepare(&c)
	if err != nil {
		return nil, err
	}
	p.quiet = true
	return &Endless{p: p}, nil
}

// MapName is the map file for map coordinates (row, col), e.g. "-1.2.tmj".
func MapName(row, col int) string { return mapFilename(row, col) }

// Map writes map (row, col) to outDir/<row>.<col>.tmj and returns its file
// name. The same config, row and col always give the same map. spawn adds a
// player spawn marker (on SpawnTerrain, nearest the centre).
func (e *Endless) Map(outDir string, row, col int, spawn bool) (string, error) {
	cfg := e.p.cfg
	m := &mapBuilder{
		field: e.field(row, col),
		rng:   rand.New(rand.NewSource(mapSeed(cfg.Seed, row, col))),
		row0:  endlessPad,
		col0:  endlessPad,
	}
	name := mapFilename(row, col)
	cells := make([]int, e.p.palette.Levels())
	if err := e.p.writeMap(m, outDir, name, nil, spawn, cells); err != nil {
		return "", err
	}
	return name, nil
}

// field is map (row, col)'s terrain with endlessPad tiles round it, fixed up.
func (e *Endless) field(row, col int) *cornerField {
	cfg := e.p.cfg
	f := newCornerField(cfg.MapRows+2*endlessPad, cfg.MapCols+2*endlessPad)
	fillFromNoise(f, cfg, row*cfg.MapRows-endlessPad, col*cfg.MapCols-endlessPad)
	fixUnsupported(f, e.p.palette)
	return f
}

// mapSeed gives each map its own stable stream for tile variants, decor and
// scattered entities.
func mapSeed(seed int64, row, col int) int64 {
	h := fnv.New64a()
	fmt.Fprintf(h, "%d:%d:%d", seed, row, col)
	return int64(h.Sum64() >> 1)
}
