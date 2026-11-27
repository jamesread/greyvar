package gridfiles

import (
	"os"
	"path/filepath"
	"strconv"
	"testing"
)

// Fixtures live in worldfiles/testdata so the tests don't depend on live
// world content under server/dat, which designers edit freely.
const fixtureWorldDir = "../worldfiles/testdata/dat/worlds/tiledWorld_dev"

func TestReadGridTMJ(t *testing.T) {
	path := filepath.Join(fixtureWorldDir, "0.0.tmj")
	grid, err := ReadGridTMJ(path)
	if err != nil {
		t.Fatalf("ReadGridTMJ: %v", err)
	}

	if grid.ColCount != 16 || grid.RowCount != 16 {
		t.Fatalf("expected 16x16 grid, got %dx%d", grid.ColCount, grid.RowCount)
	}

	if grid.Tiles[0][0] == nil || grid.Tiles[0][0].Texture == "" {
		t.Fatalf("expected populated tile at 0,0")
	}

	if len(grid.Entities) == 0 {
		t.Fatalf("expected at least one entity from object layer")
	}

	if len(grid.Tilesets) == 0 {
		t.Fatalf("expected atlas tilesets from grass.tsx")
	}

	foundGrass := false
	for _, tileset := range grid.Tilesets {
		if tileset.Key == "grass" {
			foundGrass = true
			if tileset.ImagePath != "img/textures/tilesets/grass.png" {
				t.Fatalf("expected grass tileset image path, got %q", tileset.ImagePath)
			}
			if tileset.Columns != 20 {
				t.Fatalf("expected grass tileset columns 20, got %d", tileset.Columns)
			}
		}
	}
	if !foundGrass {
		t.Fatalf("expected grass tileset in grid.Tilesets")
	}

	atlasTiles := 0
	highAtlasTiles := 0
	for _, pos := range grid.CellIterator() {
		tile := grid.Tiles[pos.Row][pos.Col]
		if tile.AtlasKey == "grass" {
			atlasTiles++
			if tile.FrameIndex >= 300 {
				highAtlasTiles++
			}
		}
	}
	if atlasTiles == 0 {
		t.Fatalf("expected atlas-backed tiles in grid")
	}
	if highAtlasTiles == 0 {
		t.Fatalf("expected high-index atlas tiles (tilecount fix)")
	}

	foundTV := false
	for _, ent := range grid.Entities {
		if ent.Definition == "tv" {
			foundTV = true
			// A tile object at y=96 is drawn by Tiled from y=80 (its
			// bottom-left is the anchor): row 5.
			if ent.Row != 5 || ent.Col != 6 {
				t.Fatalf("expected tv at row 5 col 6, got row %d col %d", ent.Row, ent.Col)
			}
		}
	}

	if !foundTV {
		t.Fatalf("expected tv entity from tile object gid")
	}
}

func TestReadGridTMJSpawnPoints(t *testing.T) {
	path := filepath.Join(fixtureWorldDir, "0.1.tmj")
	grid, err := ReadGridTMJ(path)
	if err != nil {
		t.Fatalf("ReadGridTMJ: %v", err)
	}

	if len(grid.SpawnPoints) != 1 {
		t.Fatalf("expected 1 spawn point, got %d", len(grid.SpawnPoints))
	}

	var hiddenSpawn *Tile
	for _, layer := range grid.Layers {
		for _, cols := range layer.Tiles {
			for _, tile := range cols {
				if tile != nil && tile.AtlasKey == "gameplay" && tile.FrameIndex == 0 {
					hiddenSpawn = tile
				}
			}
		}
	}
	if hiddenSpawn == nil {
		for _, pos := range grid.CellIterator() {
			tile := grid.TopTileAt(pos.Row, pos.Col)
			if tile != nil && tile.AtlasKey == "gameplay" && tile.FrameIndex == 0 {
				hiddenSpawn = tile
			}
		}
	}
	if hiddenSpawn == nil {
		t.Fatalf("expected gameplay spawn tile on the markers layer")
	}
	if !hiddenSpawn.Hidden {
		t.Fatalf("expected gameplay spawn tile to be hidden when placed on a layer")
	}

	sp := grid.SpawnPoints[0]
	// The spawn tile object at y=128 shows in Tiled at y 112..128: row 7.
	if sp.X != 112 || sp.Y != 112 || sp.Col != 7 || sp.Row != 7 {
		t.Fatalf("spawn point = (%d,%d) row/col (%d,%d), want (112,112) (7,7)", sp.X, sp.Y, sp.Row, sp.Col)
	}

	foundChest := false
	for _, ent := range grid.Entities {
		if ent.Definition == "chest" {
			foundChest = true
			break
		}
	}
	if !foundChest {
		t.Fatalf("expected chest entity from chest.tx template instance (visible omitted)")
	}
}

func TestObjectVisibleDefaultsTrue(t *testing.T) {
	if !objectVisible(tmjMapObject{}) {
		t.Fatal("omitted visible should default to true")
	}
	f := false
	if objectVisible(tmjMapObject{Visible: &f}) {
		t.Fatal("explicit visible:false should be hidden")
	}
	tr := true
	if !objectVisible(tmjMapObject{Visible: &tr}) {
		t.Fatal("explicit visible:true should be shown")
	}
}

func TestReadGridDispatch(t *testing.T) {
	tmjPath := filepath.Join(fixtureWorldDir, "0.0.tmj")
	if _, err := ReadGrid(tmjPath); err != nil {
		t.Fatalf("ReadGrid tmj dispatch: %v", err)
	}

	yamlPath := "../worldfiles/testdata/dat/worlds/yamlWorld_dev/grids/0.0.grid"
	if _, err := ReadGrid(yamlPath); err != nil {
		t.Fatalf("ReadGrid yaml dispatch: %v", err)
	}
}

// Objects land in the cell Tiled shows them in: tile objects are anchored
// bottom-left, others top-left, and off-grid positions go to the nearest
// cell (never a negative one).
func TestObjectCellMatchesTiled(t *testing.T) {
	cases := []struct {
		x, y, w, h float64
		tile       bool
		col, row   uint32
	}{
		{32, 64, 16, 16, true, 2, 3},     // tile object: drawn y 48..64
		{33.25, 66, 16, 16, true, 2, 3},  // dragged a little off the grid
		{11, 86.25, 16, 16, true, 1, 4},  // nearer col 1 than col 0
		{137.5, 111.25, 15, 15, true, 9, 6},
		{15.5, -0.25, 16, 32, false, 1, 0}, // rectangle just above the map's top edge
		{48, 0, 16, 32, false, 3, 0},
		{-3, -3, 16, 16, false, 0, 0},
	}
	for _, c := range cases {
		col, row := objectCell(tmjMapObject{X: c.x, Y: c.y, Width: c.w, Height: c.h}, c.tile, 16, 16)
		if col != c.col || row != c.row {
			t.Errorf("object at (%v,%v) tile=%v: cell (%d,%d), want (%d,%d)", c.x, c.y, c.tile, col, row, c.col, c.row)
		}
	}
}

// A broken bridge span knows its whole tile (tile property repaired) and
// blocks; the whole one doesn't (the deck is walkable, its sides are water).
func TestBrokenTilesKnowTheirRepair(t *testing.T) {
	dir := t.TempDir()
	abs, _ := filepath.Abs("../../res/img/textures/tilesets/bridges.tsx")
	tsx, _ := filepath.Rel(dir, abs)
	m := `{"width":1,"height":1,"tilewidth":16,"tileheight":16,"orientation":"orthogonal","type":"map",
"tilesets":[{"firstgid":1,"source":` + strconv.Quote(tsx) + `}],
"layers":[{"type":"tilelayer","name":"1_ground","width":1,"height":1,"data":[7]}]}`
	path := filepath.Join(dir, "m.tmj")
	if err := os.WriteFile(path, []byte(m), 0o644); err != nil {
		t.Fatal(err)
	}
	g, err := ReadGridTMJ(path)
	if err != nil {
		t.Fatal(err)
	}
	broken := g.Layers[0].TileAt(0, 0)
	if broken == nil || broken.Repaired == nil {
		t.Fatalf("broken span should know its repair: %+v", broken)
	}
	if len(broken.Collision) == 0 {
		t.Error("a broken span blocks")
	}
	if broken.Repaired.FrameIndex != 0 || broken.Repaired.Repaired != nil {
		t.Errorf("repaired to the whole span (tile 0), got %+v", broken.Repaired)
	}
}

// Repairing a broken span over water: its full collision goes, the deck
// walks.
func TestRepairAtKeepsTheWaterCollision(t *testing.T) {
	dir := t.TempDir()
	rel := func(p string) string {
		abs, _ := filepath.Abs(p)
		r, _ := filepath.Rel(dir, abs)
		return strconv.Quote(r)
	}
	m := `{"width":1,"height":1,"tilewidth":16,"tileheight":16,"orientation":"orthogonal","type":"map",
"tilesets":[{"firstgid":1,"source":` + rel("../../res/img/textures/tilesets/water.tsx") + `},
{"firstgid":10,"source":` + rel("../../res/img/textures/tilesets/bridges.tsx") + `}],
"layers":[{"type":"tilelayer","name":"0_base","width":1,"height":1,"data":[1]},
{"type":"tilelayer","name":"1_ground","width":1,"height":1,"data":[16]}]}`
	path := filepath.Join(dir, "m.tmj")
	if err := os.WriteFile(path, []byte(m), 0o644); err != nil {
		t.Fatal(err)
	}
	g, err := ReadGridTMJ(path)
	if err != nil {
		t.Fatal(err)
	}
	whole := g.RepairAt(1, 0, 0)
	if whole == nil || whole.Repaired != nil || g.Layers[1].TileAt(0, 0) != whole {
		t.Fatalf("RepairAt should put the whole span in place: %+v", whole)
	}
	got := g.CollisionTileAt(0, 0)
	blocks := func(x, y float64) bool {
		for _, r := range got.Collision {
			if x >= r.X && x < r.X+r.W && y >= r.Y && y < r.Y+r.H {
				return true
			}
		}
		return false
	}
	// The deck fills the tile but for a 1px margin, under half a 4px water
	// block: the whole width walks (the water beside the strip is its
	// neighbours' cells).
	for _, x := range []float64{1, 8, 14} {
		if blocks(x, 8) {
			t.Errorf("the repaired deck should be walkable at x %v: %+v", x, got.Collision)
		}
	}
	if g.RepairAt(1, 0, 0) != nil {
		t.Error("a whole tile has nothing to repair")
	}
}

// A tile object larger than a cell (a 48x32 tree) is in the cell under the
// middle of its bottom edge (the client draws it bottom-centred there); a
// cell-sized one is where it always was.
func TestObjectCellOfLargeTileObjects(t *testing.T) {
	if col, row := objectCell(tmjMapObject{X: 16, Y: 80, Width: 48, Height: 32}, true, 16, 16); col != 2 || row != 4 {
		t.Fatalf("a 48x32 tree placed at x 16, bottom 80: cell (%d,%d), want (2,4)", col, row)
	}
	if col, row := objectCell(tmjMapObject{X: 32, Y: 48, Width: 16, Height: 16}, true, 16, 16); col != 2 || row != 2 {
		t.Fatalf("a 16x16 tile object: cell (%d,%d), want (2,2)", col, row)
	}
	if col, row := objectCell(tmjMapObject{X: 32, Y: 48, Width: 16, Height: 16}, false, 16, 16); col != 2 || row != 3 {
		t.Fatalf("a plain object, top-left anchored: cell (%d,%d), want (2,3)", col, row)
	}
}
