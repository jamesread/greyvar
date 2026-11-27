package greyvarserver

import (
	"testing"
)

// The house interiors' furniture (props) leaves room to play: every NPC
// stands clear of it and can stroll its whole lane, and the way from the
// door to within talking range of each NPC is open.
func TestInteriorPropsLeaveRoomForNPCs(t *testing.T) {
	s := tailorServer(t)
	const world = "isleOfStarting_dev_tiled"
	houses := []string{"1.2.redHouse.tmj", "0.0.tailorShop.tmj", "0.0.professorHouse.tmj", "1.2.salon.tmj", "0.1.hermanHouse.tmj",
		"2.2.carpentry.tmj", "2.2.pottery.tmj", "2.2.smithy.tmj"}
	for _, grid := range houses {
		g := s.gridById(world, grid)
		if g == nil || len(g.Props) == 0 {
			t.Errorf("%s: no props loaded", grid)
			continue
		}
		var exit *Entity
		for _, e := range s.entitiesOnGrid(world, grid) {
			if e.Definition == "houseExit" {
				exit = e
			}
		}
		if exit == nil {
			t.Errorf("%s: no way out", grid)
			continue
		}
		// cells a player can stand in, flood-filled from the doorway's row above
		type cell struct{ r, c int32 }
		start := cell{exit.Y/16 - 1, exit.X / 16}
		open := func(c cell) bool { return s.isTraversableOnGrid(world, grid, c.c*16, c.r*16) }
		if !open(start) {
			t.Errorf("%s: the floor inside the door is blocked", grid)
			continue
		}
		seen := map[cell]bool{start: true}
		queue := []cell{start}
		for len(queue) > 0 {
			c := queue[0]
			queue = queue[1:]
			for _, n := range []cell{{c.r + 1, c.c}, {c.r - 1, c.c}, {c.r, c.c + 1}, {c.r, c.c - 1}} {
				if n.r < 0 || n.c < 0 || uint32(n.r) >= g.RowCount || uint32(n.c) >= g.ColCount || seen[n] || !open(n) {
					continue
				}
				seen[n] = true
				queue = append(queue, n)
			}
		}
		for _, e := range s.entitiesOnGrid(world, grid) {
			def := s.entityDefinitions[e.Definition]
			if def == nil || def.Appearance == nil {
				continue
			}
			if !s.isTraversableOnGrid(world, grid, e.X, e.Y) {
				t.Errorf("%s: %s at (%d,%d) stands in furniture", grid, e.Definition, e.Y/16, e.X/16)
			}
			if def.Wander != nil && def.Wander.RangePx > 0 {
				for dx := -def.Wander.RangePx; dx <= def.Wander.RangePx; dx += 4 {
					if !s.isTraversableOnGrid(world, grid, e.X+int32(dx), e.Y) {
						t.Errorf("%s: %s's stroll is blocked %d px from home", grid, e.Definition, dx)
						break
					}
				}
			}
			if e.Definition == "mannequin" {
				continue
			}
			// a reachable cell within talking range (entity interactRange or 16 px around)
			reach := false
			for c := range seen {
				dx, dy := c.c*16-e.X, c.r*16-e.Y
				if dx < 0 {
					dx = -dx
				}
				if dy < 0 {
					dy = -dy
				}
				rng := int32(def.InteractRange)
				if rng == 0 {
					rng = 20
				}
				if dx <= rng && dy <= rng && !(dx == 0 && dy == 0) {
					reach = true
					break
				}
			}
			if !reach {
				t.Errorf("%s: no way from the door to %s", grid, e.Definition)
			}
		}
	}
}
