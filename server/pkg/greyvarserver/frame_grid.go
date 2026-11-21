package greyvarserver

import (
	"sort"

	"github.com/jamesread/greyvar/datlib/tiled"
	pb "github.com/jamesread/greyvar/server/gen/greyvarprotocol"
	"github.com/jamesread/greyvar/datlib/gridfiles"
)

func frameGridUpdates(s *serverInterface, p *RemotePlayer) {
	if p.NeedsGridUpdate {
		p.currentFrame.Grid = generateGridUpdate(s, p)
		p.KnownEntities = make(map[int64]*Entity)
		// Keep KnownEntdefs across grids — definitions are world-global. Clearing
		// them forced a full resend and could race client sprite setup on return.
		p.NeedsGridUpdate = false
	}
}

func generateGridUpdate(s *serverInterface, p *RemotePlayer) (*pb.Grid) {
	worldId := p.CurrentWorldId
	gridId := p.CurrentGridId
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

	if p.PendingGridTransition != nil {
		gridToSend.Transition = &pb.GridTransition{
			FromGridId:   p.PendingGridTransition.FromGridId,
			ScrollDeltaX: p.PendingGridTransition.ScrollDeltaX,
			ScrollDeltaY: p.PendingGridTransition.ScrollDeltaY,
		}
		p.PendingGridTransition = nil
	}

	defer s.addCropsToGridUpdate(gridToSend, worldId, gridId)

	for li, layer := range memGrid.Layers {
		netLayer := &pb.GridLayer{
			Name: layer.Name,
			Kind: string(layer.Kind),
		}
		for row, cols := range layer.Tiles {
			for col, tile := range cols {
				if !tileVisibleToClient(tile) {
					continue
				}
				netTile := netTileFromMem(tile)
				// The same see-through sand edge borders water and grass:
				// its tide only plays where water lies underneath.
				if tile.NeedsWaterBelow && !memGrid.WaterBelow(li, row, col) {
					netTile.Still = true
				}
				netLayer.Tiles = append(netLayer.Tiles, netTile)
			}
		}
		gridToSend.Layers = append(gridToSend.Layers, netLayer)
	}

	for _, p := range memGrid.Props {
		gridToSend.Props = append(gridToSend.Props, &pb.Prop{
			X: p.X, Y: p.Y, W: p.W, H: p.H, Cw: p.CW, Ch: p.CH,
			AtlasKey: p.AtlasKey, FrameIndex: p.FrameIndex, Kind: p.Kind, Name: p.Name,
		})
	}

	// A rift's dark rooms (puzzlegen Spec.DarkRooms), in map pixels.
	if inst := s.riftFor(p.CurrentWorldId); inst != nil && inst.result != nil && inst.result.Puzzle != nil {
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

	for _, pos := range memGrid.CellIterator() {
		memTile := memGrid.TopTileAt(pos.Row, pos.Col)
		if memTile == nil || !tileVisibleToClient(memTile) {
			continue
		}
		gridToSend.Tiles = append(gridToSend.Tiles, netTileFromMem(memTile))
	}

	return gridToSend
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
