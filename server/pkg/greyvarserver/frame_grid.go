package greyvarserver

import (
	"sort"

	"github.com/jamesread/greyvar/datlib/gridfiles"
	"github.com/jamesread/greyvar/datlib/tiled"
	pb "github.com/jamesread/greyvar/server/gen/greyvarprotocol"
	"google.golang.org/protobuf/proto"
)

func frameGridUpdates(s *serverInterface, p *RemotePlayer) {
	if p.NeedsGridUpdate {
		p.currentFrame.Grid = generateGridUpdate(s, p)
		// A seam crossing (continuous-pan) keeps what the player sees.
		if p.keepKnownEntities {
			p.keepKnownEntities = false
		} else {
			p.KnownEntities = make(map[int64]*Entity)
		}
		// Keep KnownEntdefs across grids — definitions are world-global. Clearing
		// them forced a full resend and could race client sprite setup on return.
		p.NeedsGridUpdate = false
	}
}

func generateGridUpdate(s *serverInterface, p *RemotePlayer) *pb.Grid {
	// Endless worlds: the maps around this one exist before it is sent
	// (every path that sends a map, joining included, comes through here).
	s.growEndless(p.CurrentWorldId, p.CurrentGridId)
	g := gridMessage(s, p, p.CurrentWorldId, p.CurrentGridId)
	if g == nil {
		return nil
	}
	if !s.continuousPan() {
		return g
	}
	// continuous-pan: where this map sits in the world, and the maps around
	// it; tiles only for maps this client hasn't been sent (camera.go).
	g.OriginX, g.OriginY = s.worldOrigin(p.CurrentWorldId, p.CurrentGridId)
	if p.sentGrids == nil || p.sentGridsWorld != p.CurrentWorldId {
		p.sentGrids = map[string]uint64{}
		p.sentGridsWorld = p.CurrentWorldId
	}
	p.sentGrids[p.CurrentGridId] = s.gridVersion(p.CurrentWorldId, p.CurrentGridId)
	for _, v := range s.visibleGrids(p)[1:] {
		// Cached unless it changed since (a crop planted, a bridge
		// repaired): tile changes only reach players on that map.
		if sent, ok := p.sentGrids[v.gridId]; ok && sent == s.gridVersion(p.CurrentWorldId, v.gridId) {
			g.Neighbours = append(g.Neighbours, &pb.NeighbourGrid{
				Grid: &pb.Grid{GridId: v.gridId, WorldId: p.CurrentWorldId}, OffsetX: v.dx, OffsetY: v.dy, Cached: true})
			continue
		}
		if n := gridMessage(s, p, p.CurrentWorldId, v.gridId); n != nil {
			n.Transition = nil
			p.sentGrids[v.gridId] = s.gridVersion(p.CurrentWorldId, v.gridId)
			g.Neighbours = append(g.Neighbours, &pb.NeighbourGrid{Grid: n, OffsetX: v.dx, OffsetY: v.dy})
		}
	}
	return g
}

// gridVersion counts the changes to a map's tiles since the server started
// (touchGrid), so a client's copy of it can be told stale.
func (s *serverInterface) gridVersion(worldId, gridId string) uint64 {
	return s.gridVersions[worldId+"/"+gridId]
}

// touchGrid: a map's tiles changed (every TileChange comes with one).
func (s *serverInterface) touchGrid(worldId, gridId string) {
	if s.gridVersions == nil {
		s.gridVersions = map[string]uint64{}
	}
	s.gridVersions[worldId+"/"+gridId]++
}

// gridMessage is one map's tiles, layers, props and tilesets for p.
func gridMessage(s *serverInterface, p *RemotePlayer, worldId, gridId string) *pb.Grid {
	memGrid := s.gridById(worldId, gridId)
	if memGrid == nil {
		return nil
	}

	gridToSend := &pb.Grid{
		Title:    memGrid.Filename,
		GridId:   gridId,
		WorldId:  worldId,
		RowCount: memGrid.RowCount,
		ColCount: memGrid.ColCount,
	}

	for _, tileset := range memGrid.Tilesets {
		gridToSend.Tilesets = append(gridToSend.Tilesets, &pb.Tileset{
			Key:        tileset.Key,
			Image:      tileset.ImagePath,
			TileWidth:  uint32(tileset.TileWidth),
			TileHeight: uint32(tileset.TileHeight),
			Columns:    uint32(tileset.Columns),
			Animations: tileAnimationsToPB(tileset.Animations, tileset.Synced),
		})
	}

	if p.PendingGridTransition != nil && gridId == p.CurrentGridId {
		gridToSend.Transition = &pb.GridTransition{
			FromGridId:   p.PendingGridTransition.FromGridId,
			ScrollDeltaX: p.PendingGridTransition.ScrollDeltaX,
			ScrollDeltaY: p.PendingGridTransition.ScrollDeltaY,
		}
		p.PendingGridTransition = nil
	}

	defer s.addCropsToGridUpdate(gridToSend, worldId, gridId)
	// (deferred calls run last first: the holes' layer goes under the crops)
	defer s.addSandHolesToGridUpdate(gridToSend, worldId, gridId)

	// Layers go as cells into a palette of the map's distinct tiles.
	palette := newTilePalette()
	cols := memGrid.ColCount
	for li, layer := range memGrid.Layers {
		netLayer := &pb.GridLayer{
			Name:  layer.Name,
			Kind:  string(layer.Kind),
			Cells: make([]uint32, memGrid.RowCount*cols),
		}
		for row, rowTiles := range layer.Tiles {
			for col, tile := range rowTiles {
				if !tileVisibleToClient(tile) || row >= memGrid.RowCount || col >= cols {
					continue
				}
				netTile := netTileFromMem(tile)
				// The same see-through sand edge borders water and grass:
				// its tide only plays where water lies underneath.
				if tile.NeedsWaterBelow && !memGrid.WaterBelow(li, row, col) {
					netTile.Still = true
				}
				netLayer.Cells[row*cols+col] = palette.index(netTile)
			}
		}
		gridToSend.Layers = append(gridToSend.Layers, netLayer)
	}
	gridToSend.Palette = palette.tiles

	for _, p := range memGrid.Props {
		gridToSend.Props = append(gridToSend.Props, &pb.Prop{
			X: p.X, Y: p.Y, W: p.W, H: p.H, Cw: p.CW, Ch: p.CH,
			AtlasKey: p.AtlasKey, FrameIndex: p.FrameIndex, Kind: p.Kind, Name: p.Name,
			DrawBand: p.Draw.Band, DrawSeq: p.Draw.Seq, DrawIndex: p.Draw.Index,
		})
	}

	// A rift's dark rooms (puzzlegen Spec.DarkRooms), in map pixels.
	if inst := s.riftFor(worldId); inst != nil && inst.result != nil && inst.result.Puzzle != nil && gridId == p.CurrentGridId {
		rooms := inst.result.Puzzle.Rooms
		for _, ri := range inst.spec.DarkRooms {
			if ri < 0 || ri >= len(rooms) {
				continue
			}
			r := rooms[ri]
			gridToSend.DarkAreas = append(gridToSend.DarkAreas, &pb.DarkArea{
				X: int32(r.C0 * 16), Y: int32(r.R0 * 16), W: int32((r.C1 - r.C0) * 16), H: int32((r.R1 - r.R0) * 16),
			})
		}
	}

	// Maps without layers (old .grid maps) list their top tiles instead.
	if len(memGrid.Layers) == 0 {
		for _, pos := range memGrid.CellIterator() {
			memTile := memGrid.TopTileAt(pos.Row, pos.Col)
			if memTile == nil || !tileVisibleToClient(memTile) {
				continue
			}
			gridToSend.Tiles = append(gridToSend.Tiles, netTileFromMem(memTile))
		}
	}

	return gridToSend
}

// tilePalette numbers a map's distinct tiles for GridLayer.cells.
type tilePalette struct {
	tiles []*pb.Tile
	byKey map[string]uint32
}

func newTilePalette() *tilePalette { return &tilePalette{byKey: map[string]uint32{}} }

// index is t's cell value (1-based) in the palette, adding it if new. The
// cell's row and col are not part of the tile's look.
func (p *tilePalette) index(t *pb.Tile) uint32 {
	t.Row, t.Col = 0, 0
	data, _ := proto.MarshalOptions{Deterministic: true}.Marshal(t)
	key := string(data)
	if n, ok := p.byKey[key]; ok {
		return n
	}
	p.tiles = append(p.tiles, t)
	n := uint32(len(p.tiles))
	p.byKey[key] = n
	return n
}

func netTileFromMem(memTile *gridfiles.Tile) *pb.Tile {
	netTile := &pb.Tile{
		Row:              memTile.Row,
		Col:              memTile.Col,
		Tex:              memTile.Texture,
		Rot:              memTile.Rot,
		FlipH:            memTile.FlipH,
		FlipV:            memTile.FlipV,
		AtlasKey:         memTile.AtlasKey,
		FrameIndex:       memTile.FrameIndex,
		CollisionFromTsx: memTile.CollisionFromTSX,
		Decor:            memTile.Decor,
		Overlay:          memTile.Overlay,
		Above:            memTile.Above,
		NoDraw:           memTile.NoDraw,
	}

	for _, rect := range memTile.Collision {
		netTile.Collision = append(netTile.Collision, &pb.CollisionRect{
			X: float32(rect.X),
			Y: float32(rect.Y),
			W: float32(rect.W),
			H: float32(rect.H),
		})
	}

	return netTile
}

func tileVisibleToClient(memTile *gridfiles.Tile) bool {
	return memTile != nil && !memTile.Hidden
}

// tileAnimationsToPB sorts by tile id so grid messages are deterministic.
func tileAnimationsToPB(anims map[int][]tiled.AnimFrame, synced map[int]bool) []*pb.TileAnimation {
	ids := make([]int, 0, len(anims))
	for id := range anims {
		ids = append(ids, id)
	}
	sort.Ints(ids)
	out := make([]*pb.TileAnimation, 0, len(ids))
	for _, id := range ids {
		a := &pb.TileAnimation{TileId: int32(id), Synced: synced[id]}
		for _, f := range anims[id] {
			a.Frames = append(a.Frames, int32(f.TileID))
			a.DurationsMs = append(a.DurationsMs, int32(f.DurationMs))
		}
		out = append(out, a)
	}
	return out
}
