package greyvarserver

import (
	"github.com/jamesread/greyvar/datlib/gridfiles"
	"path/filepath"
	"strings"
	"testing"

	pb "github.com/jamesread/greyvar/server/gen/greyvarprotocol"
)

// isleOfStarting 1.0: the hill's cliffs block, and the steps are the way up.
func TestHillStepsAreTheWayUp(t *testing.T) {
	dat, _ := filepath.Abs(filepath.Join("..", "..", "dat"))
	res, _ := filepath.Abs(filepath.Join("..", "..", "..", "res"))
	t.Setenv("GREYVAR_DAT_DIR", dat)
	t.Setenv("GREYVAR_RES_DIR", res)
	t.Setenv("GREYVAR_STATE_DIR", t.TempDir())
	t.Setenv("GREYVAR_WORLD", "isleOfStarting_dev_tiled")
	saved := playerHitbox
	defer func() { playerHitbox = saved }()

	s := newTestServer(t)
	const world, grid = "isleOfStarting_dev_tiled", "1.0.tmj"
	player := &Entity{ServerId: s.nextEntityId(), Definition: "player", WorldId: world, GridId: grid}
	s.entityInstances[player.ServerId] = player
	rp := &RemotePlayer{Username: "climber", Entity: player, CurrentWorldId: world, CurrentGridId: grid,
		KnownEntities: map[int64]*Entity{}, currentFrame: &pb.ServerUpdate{}}
	s.remotePlayers = map[string]*RemotePlayer{"climber": rp}
	g := s.gridById(world, grid)

	// blocked lets the search treat chosen cells as solid (to prove the
	// steps are the only way up).
	blocked := map[[2]int32]bool{}
	reachable := func(fromRow, fromCol, toRow, toCol int32) bool {
		type pos struct{ x, y int32 }
		start, goal := pos{fromCol * 16, fromRow * 16}, pos{toCol * 16, toRow * 16}
		seen := map[pos]bool{start: true}
		queue := []pos{start}
		for len(queue) > 0 {
			cur := queue[0]
			queue = queue[1:]
			if cur == goal {
				return true
			}
			for _, d := range []pos{{2, 0}, {-2, 0}, {0, 2}, {0, -2}} {
				n := pos{cur.x + d.x, cur.y + d.y}
				if seen[n] || !s.isTraversableAt(rp, n.x, n.y) {
					continue
				}
				hb := playerHitbox
				r0, r1 := (n.y+hb.Y)/16, (n.y+hb.Y+hb.H-1)/16
				c0, c1 := (n.x+hb.X)/16, (n.x+hb.X+hb.W-1)/16
				solid := false
				for r := r0; r <= r1; r++ {
					for c := c0; c <= c1; c++ {
						solid = solid || blocked[[2]int32{r, c}]
					}
				}
				if solid {
					continue
				}
				seen[n] = true
				queue = append(queue, n)
			}
		}
		return false
	}

	// Every set of steps is walkable and leads from the beach below its
	// cliff face onto the plateau above.
	var steps [][2]int32
	for r := uint32(1); r+2 < g.RowCount; r++ {
		for c := uint32(0); c < g.ColCount; c++ {
			if tile := g.CollisionTileAt(r, c); tile.AtlasKey == "steps" {
				if len(tile.Collision) != 0 {
					t.Errorf("steps at (%d,%d) should be walkable, got %+v", r, c, tile.Collision)
				}
				steps = append(steps, [2]int32{int32(r), int32(c)})
			}
		}
	}
	if len(steps) < 2 {
		t.Fatalf("1.0 should have steps up its hill, found %v", steps)
	}
	for _, st := range steps {
		if !reachable(st[0]+2, st[1], st[0]-1, st[1]) {
			t.Errorf("the steps at %v should lead up onto the hill", st)
		}
	}

	// The taller face (res/sprites/faces) hangs 12px into the cell below the
	// cliff: blocked at its top, walkable beneath it.
	checked := false
	for r := uint32(1); r+2 < g.RowCount && !checked; r++ {
		for c := uint32(1); c+1 < g.ColCount && !checked; c++ {
			face := g.CollisionTileAt(r, c)
			if !strings.HasPrefix(face.Texture, "grass_terrains") || len(face.Collision) == 0 || g.LadderAt(r+1, c) ||
				!s.isTraversableAt(rp, int32(c)*16, int32(r+2)*16) || !g.LadderAt(r, c) && !hasExtension(g, r+1, c) {
				continue
			}
			checked = true
			if s.isTraversableAt(rp, int32(c)*16, int32(r+1)*16) {
				t.Errorf("the face extension under the cliff at (%d,%d) should block the top of the cell below", r, c)
			}
		}
	}
	if !checked {
		t.Error("found no cliff face with open ground below it to check")
	}

	// Without the steps there is no way up: the cliffs (and corners) hold.
	for _, st := range steps {
		blocked[[2]int32{st[0], st[1]}] = true
		blocked[[2]int32{st[0] + 1, st[1]}] = true
	}
	for _, st := range steps {
		if reachable(st[0]+2, st[1], st[0]-1, st[1]) {
			t.Errorf("with the steps closed, the hill must not be reachable from below the steps at %v", st)
		}
	}
	// Between the taller cliff face and the water the beach stays wide enough
	// to walk along: the beach below the steps connects them.
	for i := 1; i < len(steps); i++ {
		a, b := steps[0], steps[i]
		if !reachable(a[0]+2, a[1], b[0]+2, b[1]) {
			t.Errorf("the beach below the steps at %v should reach the steps at %v", a, b)
		}
	}
}

// hasExtension reports whether a generated cliff face hangs into (row, col).
func hasExtension(g *gridfiles.Grid, row, col uint32) bool {
	for _, l := range g.Layers {
		if t := l.TileAt(row, col); t != nil && t.Overlay && strings.Contains(t.Texture, "cliff_faces") {
			return true
		}
	}
	return false
}
