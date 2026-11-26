package gridfiles

import (
	"os"
	"path/filepath"
	"testing"
)

// Two tile objects that snap to the same cell (overlapping trees) both keep
// their tile: the farther one (higher bottom edge) on the object layer, the
// nearer one on an overlap layer above it, as Tiled's topdown order draws
// them, whatever order they are listed in.
func TestOverlappingTileObjectsStackInDrawOrder(t *testing.T) {
	tsx, err := filepath.Abs("../worldfiles/testdata/res/img/textures/tilesets/grass.tsx")
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	rel, err := filepath.Rel(dir, tsx)
	if err != nil {
		t.Fatal(err)
	}
	// gid 7 (frame 6) is listed first but its bottom edge is lower (nearer);
	// both snap to row 1, col 1.
	doc := `{"width":4,"height":4,"tilewidth":16,"tileheight":16,
 "tilesets":[{"firstgid":1,"source":"` + filepath.ToSlash(rel) + `"}],
 "layers":[
  {"type":"tilelayer","name":"ground","width":4,"height":4,"visible":true,"data":[1,1,1,1,1,1,1,1,1,1,1,1,1,1,1,1]},
  {"type":"objectgroup","name":"trees","visible":true,"draworder":"topdown","objects":[
   {"id":1,"gid":7,"x":18,"y":36.25,"width":16,"height":16},
   {"id":2,"gid":6,"x":16,"y":32,"width":16,"height":16}]}]}`
	path := filepath.Join(dir, "overlap.tmj")
	if err := os.WriteFile(path, []byte(doc), 0o644); err != nil {
		t.Fatal(err)
	}
	g, err := ReadGridTMJ(path)
	if err != nil {
		t.Fatalf("ReadGridTMJ: %v", err)
	}

	var stack []int32
	for _, l := range g.Layers {
		if l.Kind != LayerKindObject {
			continue
		}
		if tile := l.TileAt(1, 1); tile != nil {
			stack = append(stack, tile.FrameIndex)
		}
	}
	if len(stack) != 2 || stack[0] != 5 || stack[1] != 6 {
		t.Fatalf("cell (1,1) frames bottom to top %v, want [5 6]", stack)
	}
}
