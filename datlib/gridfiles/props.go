package gridfiles

import (
	"github.com/jamesread/greyvar/datlib/tiled"
	"math"
)

// Props are furniture and decor placed freely on the 8 px fine grid
// (res/ART_RULES.md "Props"): tile objects whose tile has type "prop". They
// are not entities: no state, no interaction. Kinds:
//
//	stand  drawn depth-sorted with characters; its footprint collides
//	floor  under everything (rugs); no collision
//	wall   on the back wall (paintings, windows); no collision
type Prop struct {
	Name, Kind string
	// X, Y: the image's top-left in map pixels; W, H its size (the tile).
	X, Y, W, H int32
	// CW, CH: the art's canvas, at the image's bottom-left.
	CW, CH     int32
	AtlasKey   string
	FrameIndex int32
	// Footprint: the solid part, in map pixels (stand props only).
	Footprint []CollisionRect
	// Seats: how many can sit on it side by side (benches 2, chairs 1).
	Seats int32
	// UseMsg: what using it says (tiled.UseMsgProperty: the placed
	// object's, else its tile's).
	UseMsg string
	// Draw order, as Tiled draws it (drawOrder.go).
	Draw DrawOrder
}

// Prop kinds.
const (
	PropStand = "stand"
	PropFloor = "floor"
	PropWall  = "wall"
)

// PropsCollisionLayer names the generated layer that carries the props'
// footprints as invisible overlay tiles.
const PropsCollisionLayer = "props (collision)"

// propFromObject makes a prop from a tile object (Tiled anchors tile
// objects at their bottom-left).
func propFromObject(obj tmjMapObject, info tiled.PropInfo) Prop {
	w, h := obj.Width, obj.Height
	if w <= 0 {
		w = float64(info.TileW)
	}
	if h <= 0 {
		h = float64(info.TileH)
	}
	p := Prop{
		Name: info.Name, Kind: info.Kind,
		// Round, not truncate: a tall tile near the map top starts above it.
		X: int32(math.Round(obj.X)), Y: int32(math.Round(obj.Y - h)), W: int32(w), H: int32(h),
		CW: int32(info.CanvasW), CH: int32(info.CanvasH), Seats: int32(info.Seats),
		AtlasKey: info.AtlasKey, FrameIndex: info.FrameIndex, UseMsg: info.UseMsg,
	}
	if msg := tmjPropertiesMap(obj.Properties)[tiled.UseMsgProperty]; msg != "" {
		p.UseMsg = msg
	}
	if p.Kind == "" {
		p.Kind = PropStand
	}
	if p.Kind == PropStand {
		for _, r := range info.Footprint {
			p.Footprint = append(p.Footprint, CollisionRect{X: float64(p.X) + r.X, Y: float64(p.Y) + r.Y, W: r.W, H: r.H})
		}
	}
	return p
}

// propsCollisionLayer turns the props' footprints into a layer of invisible
// overlay tiles, one per cell a footprint touches, each holding the
// footprint parts inside that cell (cell-relative). CollisionTileAt (and the
// client's collisionTileAt) already add overlay rects to a cell's collision.
func propsCollisionLayer(g *Grid, tileW, tileH int) (TileLayer, bool) {
	layer := NewTileLayer(PropsCollisionLayer, LayerKindObject)
	any := false
	for _, p := range g.Props {
		for _, r := range p.Footprint {
			c0, c1 := int(r.X)/tileW, int(r.X+r.W-1)/tileW
			r0, r1 := int(r.Y)/tileH, int(r.Y+r.H-1)/tileH
			for row := r0; row <= r1; row++ {
				for col := c0; col <= c1; col++ {
					if row < 0 || col < 0 || uint32(row) >= g.RowCount || uint32(col) >= g.ColCount {
						continue
					}
					cx, cy := float64(col*tileW), float64(row*tileH)
					x0, y0 := maxf(r.X, cx), maxf(r.Y, cy)
					x1, y1 := minf(r.X+r.W, cx+float64(tileW)), minf(r.Y+r.H, cy+float64(tileH))
					if x1 <= x0 || y1 <= y0 {
						continue
					}
					t := layer.TileAt(uint32(row), uint32(col))
					if t == nil {
						t = &Tile{Row: uint32(row), Col: uint32(col), Traversable: true, Overlay: true,
							NoDraw: true, CollisionFromTSX: true}
						layer.SetTile(uint32(row), uint32(col), t)
					}
					t.Collision = append(t.Collision, CollisionRect{X: x0 - cx, Y: y0 - cy, W: x1 - x0, H: y1 - y0})
					any = true
				}
			}
		}
	}
	return layer, any
}

func maxf(a, b float64) float64 {
	if a > b {
		return a
	}
	return b
}

func minf(a, b float64) float64 {
	if a < b {
		return a
	}
	return b
}
