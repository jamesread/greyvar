package gridgen

// Entity placement patterns (EntityPlacement): plain scatter, clusters,
// groves (spaced groups), a per-map chance, and placing next to other
// entities. All draws come from the map's rng, so a map is the same every
// time its seed is.

// place places one EntityPlacement on the map, marking cells used. It
// returns how many it placed and how many it meant to.
func (m *mapBuilder) place(ep EntityPlacement, level int, used map[cellPos]bool) (int, int) {
	if ep.Chance > 0 && ep.Chance < 1 && m.rng.Float64() >= ep.Chance {
		return 0, 0
	}
	plain := ep.Cluster == [2]int{} && ep.Spacing == [2]int{} && len(ep.Near) == 0 && len(ep.Choices) == 0
	if plain {
		return m.scatter(ep.Definition, level, ep.PerMap, used), ep.PerMap
	}
	free := m.inner(m.cellsAtLevel(level), used)
	switch {
	case ep.Cluster != [2]int{}:
		placed, want := 0, 0
		for i := 0; i < ep.PerMap; i++ {
			size := ep.Cluster[0] + m.rng.Intn(ep.Cluster[1]-ep.Cluster[0]+1)
			want += size
			placed += m.cluster(ep, size, free, used)
		}
		return placed, want
	case ep.Spacing != [2]int{}:
		return m.grove(ep, free, used), ep.PerMap
	}
	placed := 0
	for i := 0; i < ep.PerMap; i++ {
		if p, ok := m.pickCell(ep, free, used); ok {
			m.put(ep, p, used)
			placed++
		}
	}
	return placed, ep.PerMap
}

// inner keeps the candidate cells off the map's edge (the way between maps)
// and free, as a set.
func (m *mapBuilder) inner(cells []cellPos, used map[cellPos]bool) map[cellPos]bool {
	out := map[cellPos]bool{}
	for _, p := range cells {
		if p.row > 0 && p.col > 0 && p.row < m.cfg.MapRows-1 && p.col < m.cfg.MapCols-1 && !used[p] {
			out[p] = true
		}
	}
	return out
}

// sorted lists a cell set in row-major order (map iteration order is random,
// and placement must be reproducible).
func sorted(set map[cellPos]bool) []cellPos {
	var out []cellPos
	for p := range set {
		out = append(out, p)
	}
	for i := 1; i < len(out); i++ {
		for j := i; j > 0 && (out[j].row < out[j-1].row || out[j].row == out[j-1].row && out[j].col < out[j-1].col); j-- {
			out[j], out[j-1] = out[j-1], out[j]
		}
	}
	return out
}

func (m *mapBuilder) anyOf(cells []cellPos) (cellPos, bool) {
	if len(cells) == 0 {
		return cellPos{}, false
	}
	return cells[m.rng.Intn(len(cells))], true
}

// pickCell is a free cell for one item: next to a Near entity (NearChance of
// the time, or always when NearChance is 0) if there is one, else anywhere.
func (m *mapBuilder) pickCell(ep EntityPlacement, free, used map[cellPos]bool) (cellPos, bool) {
	if len(ep.Near) > 0 && (ep.NearChance == 0 || m.rng.Float64() < ep.NearChance) {
		near := map[string]bool{}
		for _, t := range ep.Near {
			near[t] = true
		}
		var by []cellPos
		for _, p := range sorted(free) {
			if used[p] {
				continue
			}
			for _, q := range neighbours(p) {
				if near[m.types[q]] {
					by = append(by, p)
					break
				}
			}
		}
		if p, ok := m.anyOf(by); ok {
			return p, true
		}
	}
	var all []cellPos
	for _, p := range sorted(free) {
		if !used[p] {
			all = append(all, p)
		}
	}
	return m.anyOf(all)
}

// cluster places up to size items in touching cells, starting from a cell
// picked as for one item. Returns how many it placed.
func (m *mapBuilder) cluster(ep EntityPlacement, size int, free, used map[cellPos]bool) int {
	start, ok := m.pickCell(ep, free, used)
	if !ok {
		return 0
	}
	members := []cellPos{start}
	m.put(ep, start, used)
	for len(members) < size {
		var edge []cellPos
		seen := map[cellPos]bool{}
		for _, c := range members {
			for _, q := range neighbours(c) {
				if free[q] && !used[q] && !seen[q] {
					seen[q] = true
					edge = append(edge, q)
				}
			}
		}
		p, ok := m.anyOf(edge)
		if !ok {
			break
		}
		members = append(members, p)
		m.put(ep, p, used)
	}
	return len(members)
}

// gap is how many cells lie between a and b in a straight or diagonal line
// (touching cells have a gap of 0).
func gap(a, b cellPos) int {
	dr, dc := a.row-b.row, a.col-b.col
	if dr < 0 {
		dr = -dr
	}
	if dc < 0 {
		dc = -dc
	}
	return max(dr, dc) - 1
}

// grove places up to PerMap items as one group: each new one Spacing[0] to
// Spacing[1] empty cells from some member and at least Spacing[0] from all.
func (m *mapBuilder) grove(ep EntityPlacement, free, used map[cellPos]bool) int {
	start, ok := m.pickCell(ep, free, used)
	if !ok {
		return 0
	}
	members := []cellPos{start}
	m.put(ep, start, used)
	for len(members) < ep.PerMap {
		var fit []cellPos
		for _, p := range sorted(free) {
			if used[p] {
				continue
			}
			closest := -1
			for _, c := range members {
				if g := gap(p, c); closest < 0 || g < closest {
					closest = g
				}
			}
			if closest >= ep.Spacing[0] && closest <= ep.Spacing[1] {
				fit = append(fit, p)
			}
		}
		p, ok := m.anyOf(fit)
		if !ok {
			break
		}
		members = append(members, p)
		m.put(ep, p, used)
	}
	return len(members)
}

// put places one item on p: Definition, or one of Choices by weight.
func (m *mapBuilder) put(ep EntityPlacement, p cellPos, used map[cellPos]bool) {
	def := ep.Definition
	if len(ep.Choices) > 0 {
		total := 0.0
		for _, c := range ep.Choices {
			total += c.Weight
		}
		pick := m.rng.Float64() * total
		def = ep.Choices[len(ep.Choices)-1].Definition
		for _, c := range ep.Choices {
			if pick < c.Weight {
				def = c.Definition
				break
			}
			pick -= c.Weight
		}
	}
	used[p] = true
	m.addObject(def, "", p)
}

func neighbours(p cellPos) []cellPos {
	out := make([]cellPos, 0, 8)
	for dr := -1; dr <= 1; dr++ {
		for dc := -1; dc <= 1; dc++ {
			if dr != 0 || dc != 0 {
				out = append(out, cellPos{p.row + dr, p.col + dc})
			}
		}
	}
	return out
}
