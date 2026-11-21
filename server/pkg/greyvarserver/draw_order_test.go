package greyvarserver

import "testing"

// 1.1 draws as Tiled does: the paving's layer, then the floor objects (the
// dais), then the character layer where the lamps, notice board and bench
// sort with the characters (datlib gridfiles/drawOrder.go).
func TestPlazaDrawOrderMatchesTiled(t *testing.T) {
	s := tailorServer(t)
	g := s.gridById("isleOfStarting_dev_tiled", "1.1.tmj")
	if g == nil {
		t.Fatal("no 1.1")
	}
	band := map[string]int32{}
	for _, p := range g.Props {
		band[p.Name] = p.Draw.Band
	}
	if !(band["town_square_paving"] < band["rift_dais"] && band["rift_dais"] < 0) {
		t.Fatalf("paving under the dais, both under the characters: %v", band)
	}
	for _, name := range []string{"street_lamp", "notice_board", "park_bench"} {
		if band[name] != 0 {
			t.Errorf("%s should sort with the characters (band 0), got %d", name, band[name])
		}
	}
	for _, e := range g.Entities {
		if e.Definition == "riftPortal" && e.Draw.Band != 0 {
			t.Errorf("the portal is in the character layer, got band %d", e.Draw.Band)
		}
	}
}
