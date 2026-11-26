package greyvarserver

import (
	"testing"

	"github.com/jamesread/greyvar/datlib/gridfiles"
	pb "github.com/jamesread/greyvar/server/gen/greyvarprotocol"
	"github.com/jamesread/greyvar/server/pkg/worlds"
	"google.golang.org/protobuf/proto"
)

func TestTileVisibleToClient(t *testing.T) {
	if tileVisibleToClient(nil) {
		t.Fatalf("nil tile should not be visible")
	}
	if !tileVisibleToClient(&gridfiles.Tile{}) {
		t.Fatalf("default tile should be visible")
	}
	if tileVisibleToClient(&gridfiles.Tile{Hidden: true}) {
		t.Fatalf("hidden tile should not be visible to client")
	}
}

func TestGenerateGridUpdateSkipsHiddenTiles(t *testing.T) {
	s := &serverInterface{
		loadedWorlds: map[string]*worlds.World{
			"test": {
				Grids: map[string]*gridfiles.Grid{
					"0.0.tmj": {
						Filename: "0.0.tmj",
						RowCount: 2,
						ColCount: 2,
						Layers: []gridfiles.TileLayer{
							gridfiles.NewTileLayer("terrain", gridfiles.LayerKindTerrain),
						},
					},
				},
			},
		},
	}

	grid := s.loadedWorlds["test"].Grids["0.0.tmj"]
	grid.Layers[0].SetTile(0, 0, &gridfiles.Tile{Row: 0, Col: 0, Texture: "grass.png"})
	grid.Layers[0].SetTile(0, 1, &gridfiles.Tile{Row: 0, Col: 1, Texture: "spawn.png", Hidden: true})

	p := &RemotePlayer{
		CurrentWorldId:  "test",
		CurrentGridId:   "0.0.tmj",
		NeedsGridUpdate: true,
	}

	update := generateGridUpdate(s, p)
	if update == nil {
		t.Fatalf("expected grid update")
	}
	if len(update.Layers) != 1 {
		t.Fatalf("expected one layer, got %d", len(update.Layers))
	}
	tiles := messageLayerTiles(update, update.Layers[0])
	if len(tiles) != 1 {
		t.Fatalf("expected one visible tile, got %d", len(tiles))
	}
	if tiles[0].Tex != "grass.png" {
		t.Fatalf("unexpected visible tile %q", tiles[0].Tex)
	}
}

// messageLayerTiles is a sent layer's tiles with their cells, as the client
// rebuilds them: its cells through the map's palette, then any listed tiles.
func messageLayerTiles(g *pb.Grid, l *pb.GridLayer) []*pb.Tile {
	var out []*pb.Tile
	for i, n := range l.Cells {
		if n == 0 {
			continue
		}
		t := proto.Clone(g.Palette[n-1]).(*pb.Tile)
		t.Row, t.Col = uint32(i)/g.ColCount, uint32(i)%g.ColCount
		out = append(out, t)
	}
	return append(out, l.Tiles...)
}

// A map's layers go as cells into a palette of its distinct tiles: each
// look is sent once, and every cell comes back as it was.
func TestGridLayersUseAPalette(t *testing.T) {
	s := tailorServer(t)
	const world, grid = "isleOfStarting_dev_tiled", "1.1.tmj"
	rp := &RemotePlayer{CurrentWorldId: world, CurrentGridId: grid, KnownEntities: map[int64]*Entity{}, currentFrame: &pb.ServerUpdate{}}
	g := generateGridUpdate(s, rp)
	mem := s.gridById(world, grid)
	cells := 0
	for li, l := range g.Layers {
		if l.Kind == "crops" {
			continue
		}
		if len(l.Cells) != int(g.RowCount*g.ColCount) {
			t.Fatalf("layer %s: %d cells for a %dx%d map", l.Name, len(l.Cells), g.RowCount, g.ColCount)
		}
		for _, tl := range messageLayerTiles(g, l) {
			mt := mem.Layers[li].TileAt(tl.Row, tl.Col)
			if mt == nil || mt.Texture != tl.Tex || mt.FrameIndex != tl.FrameIndex || mt.AtlasKey != tl.AtlasKey {
				t.Fatalf("layer %s (%d,%d): sent %s/%d, map has %+v", l.Name, tl.Row, tl.Col, tl.AtlasKey, tl.FrameIndex, mt)
			}
			cells++
		}
	}
	if cells == 0 || len(g.Palette) == 0 || len(g.Palette) >= cells/2 {
		t.Fatalf("%d cells share %d palette tiles", cells, len(g.Palette))
	}
	if len(g.Tiles) != 0 {
		t.Fatal("a map with layers doesn't also list its top tiles")
	}
}
