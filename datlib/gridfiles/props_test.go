package gridfiles

import (
	"image"
	"image/png"
	"os"
	"path/filepath"
	"testing"

	"github.com/jamesread/greyvar/datlib/tiled"
)

// A map with props: a 48x48 "props" atlas whose tile 0 is a wardrobe (stand,
// footprint 32x8 at the base) and tile 1 a rug (floor). Props keep pixel
// positions; the wardrobe's footprint becomes cell-clipped collision.
func TestReadGridTMJProps(t *testing.T) {
	dir := t.TempDir()
	img := image.NewNRGBA(image.Rect(0, 0, 96, 48))
	f, err := os.Create(filepath.Join(dir, "props.png"))
	if err != nil {
		t.Fatal(err)
	}
	if err := png.Encode(f, img); err != nil {
		t.Fatal(err)
	}
	f.Close()
	tsx := `<?xml version="1.0" encoding="UTF-8"?>
<tileset version="1.10" name="props" tilewidth="48" tileheight="48" tilecount="2" columns="2">
 <image source="props.png" width="96" height="48"/>
 <tile id="0" type="prop">
  <properties><property name="name" value="wardrobe"/><property name="kind" value="stand"/></properties>
  <objectgroup><object id="1" x="8" y="40" width="32" height="8"/></objectgroup>
 </tile>
 <tile id="1" type="prop">
  <properties><property name="name" value="rug"/><property name="kind" value="floor"/></properties>
 </tile>
</tileset>`
	if err := os.WriteFile(filepath.Join(dir, "props.tsx"), []byte(tsx), 0o644); err != nil {
		t.Fatal(err)
	}
	// Tiled anchors tile objects at their bottom-left: y is the bottom.
	tmj := `{"width":6,"height":6,"tilewidth":16,"tileheight":16,"nextobjectid":3,
 "tilesets":[{"firstgid":1,"source":"props.tsx"}],
 "layers":[{"type":"objectgroup","name":"props","visible":true,"objects":[
  {"id":1,"gid":1,"x":12,"y":60,"width":48,"height":48,"visible":true},
  {"id":2,"gid":2,"x":0,"y":96,"width":48,"height":48,"visible":true}]}]}`
	path := filepath.Join(dir, "0.tmj")
	if err := os.WriteFile(path, []byte(tmj), 0o644); err != nil {
		t.Fatal(err)
	}
	g, err := ReadGridTMJ(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(g.Entities) != 0 {
		t.Fatalf("props are not entities: %+v", g.Entities)
	}
	if len(g.Props) != 2 {
		t.Fatalf("want 2 props, got %+v", g.Props)
	}
	w := g.Props[0]
	if w.Name != "wardrobe" || w.Kind != PropStand || w.X != 12 || w.Y != 12 || w.W != 48 || w.H != 48 {
		t.Fatalf("wardrobe: %+v", w)
	}
	// footprint in map pixels: x 20..52, y 52..60
	if len(w.Footprint) != 1 || w.Footprint[0] != (CollisionRect{X: 20, Y: 52, W: 32, H: 8}) {
		t.Fatalf("footprint: %+v", w.Footprint)
	}
	if r := g.Props[1]; r.Kind != PropFloor || len(r.Footprint) != 0 {
		t.Fatalf("a rug has no footprint: %+v", r)
	}
	// The footprint spans cells (3,1)..(3,3); cell (3,1) holds x 20..32.
	tile := g.CollisionTileAt(3, 1)
	if tile == nil || len(tile.Collision) != 1 || tile.Collision[0] != (CollisionRect{X: 4, Y: 4, W: 12, H: 8}) {
		t.Fatalf("cell (3,1) collision: %+v", tile)
	}
	if tile := g.CollisionTileAt(3, 3); tile == nil || len(tile.Collision) != 1 || tile.Collision[0] != (CollisionRect{X: 0, Y: 4, W: 4, H: 8}) {
		t.Fatalf("cell (3,3) collision: %+v", tile)
	}
	if tile := g.CollisionTileAt(2, 1); tile != nil && len(tile.Collision) != 0 {
		t.Fatalf("above the footprint is free to walk behind: %+v", tile)
	}
	if top := g.TopTileAt(3, 1); top != nil && top.NoDraw {
		t.Fatal("footprint tiles are not the top tile")
	}
}

// A tall prop tile near the top of the map has its tile's top above the
// map: its position must still round to the nearest pixel, not towards 0.
func TestPropAboveTheMapTopRounds(t *testing.T) {
	p := propFromObject(tmjMapObject{X: 128, Y: 80, Width: 144, Height: 112}, tiled.PropInfo{Kind: PropStand, TileW: 144, TileH: 112})
	if p.X != 128 || p.Y != -32 {
		t.Fatalf("prop at (%d,%d), want (128,-32)", p.X, p.Y)
	}
}

// use_msg: the tile's (every one of that prop), unless the placed object
// has its own.
func TestPropUseMsg(t *testing.T) {
	info := tiled.PropInfo{Kind: PropStand, TileW: 32, TileH: 32, UseMsg: "A fire crackles."}
	if p := propFromObject(tmjMapObject{X: 0, Y: 32}, info); p.UseMsg != "A fire crackles." {
		t.Fatalf("the tile's message: %q", p.UseMsg)
	}
	own := tmjMapObject{X: 0, Y: 32, Properties: []tmjProperty{{Name: tiled.UseMsgProperty, Type: "string", Value: "The smith's hearth."}}}
	if p := propFromObject(own, info); p.UseMsg != "The smith's hearth." {
		t.Fatalf("the placed object's own message wins: %q", p.UseMsg)
	}
}
