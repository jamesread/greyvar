package gridfiles

// Draw order, aligned with Tiled's: object layers draw in layer order, and
// within a layer by the layer's draworder (topdown: by the object's bottom
// edge; index: as listed). Players and NPCs sort by their feet in the
// "character layer" (the spawn's object layer), so standing props in that
// layer interleave with them, as they would in Tiled had the character been
// placed there.
//
// Band: an object layer's position relative to the character layer (0: the
// character layer, below: negative, above: positive). Clients sort by band,
// then within it. The game keeps one rule Tiled can't express: things you
// walk onto (floor props, pressure entities) draw at the bottom of their
// band. Maps keep those in a layer of their own below (datlint checks).

// DrawOrder is where a map object draws.
type DrawOrder struct {
	Layer int   // object layer ordinal (0 = first object layer)
	Band  int32 // Layer relative to the grid's character layer
	Seq   int32 // position in its layer's object list
	Index bool  // the layer's draworder is "index" (list order, not by y)
}

func setDrawBands(g *Grid) {
	for i := range g.Props {
		g.Props[i].Draw.Band = int32(g.Props[i].Draw.Layer - g.CharacterLayer)
	}
	for i := range g.Entities {
		g.Entities[i].Draw.Band = int32(g.Entities[i].Draw.Layer - g.CharacterLayer)
	}
}
