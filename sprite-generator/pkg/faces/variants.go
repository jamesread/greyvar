package faces

// Variety for the grown hill faces: instead of repeating one strip of rock
// strata, each face is drawn from one of several hand-made textures (rock
// chunks, a boulder, a crack, moss, pebbles), chosen per cell.
//
// A texture covers the face from row Texture.Top of the face tile down to
// the row above its base outline (15 + extend). It is given as a block map
// (one letter per rock chunk; shading comes from the chunk edges: lit on
// top and left, shadow below and on the right) plus an optional overlay of
// palette letters ('.' keeps the block shading). The chunks meeting the
// tile's left and right edges must line up across every variant (same rows
// in columns 0 and 15), so neighbouring faces always join.
//
// The variant of a cell comes from VariantAt, mirrored in the Tiled
// extension (res/extensions/faces/facesCore.mjs).

import (
	"fmt"

	"github.com/jamesread/greyvar/sprite-generator/pkg/rig"
)

// Texture is the `texture:` block of faces.yml.
type Texture struct {
	// Top is the first row of the face tile the texture replaces (below
	// the face's lit top lip).
	Top      int               `yaml:"top"`
	Palette  map[string]string `yaml:"palette"`
	Variants []Variant         `yaml:"variants"`
}

// Variant is one hand-made rock face.
type Variant struct {
	Name   string   `yaml:"name"`
	Blocks []string `yaml:"blocks"`
	Over   []string `yaml:"over,omitempty"`
}

// textureRows is how many rows a texture has for this spec.
func (f *Faces) textureRows() int {
	return tileSize + f.Spec.Extend - 1 - f.Spec.Texture.Top
}

func (f *Faces) validateTexture() []string {
	t := f.Spec.Texture
	if t == nil {
		return nil
	}
	var errs []string
	if t.Top < 1 || t.Top >= tileSize {
		errs = append(errs, "texture.top must be a row of the tile")
	}
	if len(t.Variants) == 0 {
		errs = append(errs, "texture.variants is empty")
	}
	for k, h := range t.Palette {
		if len([]rune(k)) != 1 || k == "." {
			errs = append(errs, fmt.Sprintf("texture.palette: %q is not one letter", k))
		}
		if _, err := rig.ParseHex(h); err != nil {
			errs = append(errs, fmt.Sprintf("texture.palette %s: %v", k, err))
		}
	}
	for _, need := range []string{"G", "H", "S"} {
		if _, ok := t.Palette[need]; !ok {
			errs = append(errs, "texture.palette needs "+need+" (lit edge, body, shadow edge)")
		}
	}
	if len(errs) > 0 {
		return errs
	}
	rows := f.textureRows()
	var first []string
	for i, v := range t.Variants {
		where := fmt.Sprintf("texture.variants[%d] %s", i, v.Name)
		if len(v.Blocks) != rows {
			errs = append(errs, fmt.Sprintf("%s: blocks has %d rows, want %d", where, len(v.Blocks), rows))
			continue
		}
		if v.Over != nil && len(v.Over) != rows {
			errs = append(errs, fmt.Sprintf("%s: over has %d rows, want %d", where, len(v.Over), rows))
			continue
		}
		bad := false
		for y := 0; y < rows; y++ {
			if len(v.Blocks[y]) != tileSize || (v.Over != nil && len(v.Over[y]) != tileSize) {
				errs = append(errs, fmt.Sprintf("%s: row %d is not %d wide", where, y, tileSize))
				bad = true
				break
			}
			if v.Over != nil {
				for _, ch := range v.Over[y] {
					if _, ok := t.Palette[string(ch)]; ch != '.' && !ok {
						errs = append(errs, fmt.Sprintf("%s: over row %d uses %q, not in the palette", where, y, ch))
						bad = true
					}
				}
			}
		}
		if bad {
			continue
		}
		letters := shadeBlocks(v.Blocks, nil)
		if first == nil {
			first = letters
			continue
		}
		for y := range letters {
			if letters[y][0] != first[y][0] || letters[y][tileSize-1] != first[y][tileSize-1] {
				errs = append(errs, fmt.Sprintf("%s: row %d's edge columns differ from variant 0's; neighbours would not join", where, y))
				break
			}
		}
	}
	return errs
}

// shadeBlocks turns a block map (plus overlay) into palette letters.
func shadeBlocks(blocks, over []string) []string {
	rows := len(blocks)
	out := make([]string, rows)
	for y := 0; y < rows; y++ {
		line := make([]byte, tileSize)
		for x := 0; x < tileSize; x++ {
			b := blocks[y][x]
			c := byte('H')
			switch {
			case y == rows-1 || blocks[y+1][x] != b:
				c = 'S'
			case x < tileSize-1 && blocks[y][x+1] != b:
				c = 'S'
			case y > 0 && blocks[y-1][x] != b:
				c = 'G'
			case x > 0 && blocks[y][x-1] != b:
				c = 'G'
			}
			if over != nil && over[y][x] != '.' {
				c = over[y][x]
			}
			line[x] = c
		}
		out[y] = string(line)
	}
	return out
}

// textures renders every variant as rows of colours; nil without a texture.
func (f *Faces) textures() [][][]rig.RGB {
	t := f.Spec.Texture
	if t == nil {
		return nil
	}
	pal := map[byte]rig.RGB{}
	for k, h := range t.Palette {
		c, _ := rig.ParseHex(h)
		pal[k[0]] = c
	}
	var out [][][]rig.RGB
	for _, v := range t.Variants {
		letters := shadeBlocks(v.Blocks, v.Over)
		img := make([][]rig.RGB, len(letters))
		for y, row := range letters {
			img[y] = make([]rig.RGB, tileSize)
			for x := 0; x < tileSize; x++ {
				img[y][x] = pal[row[x]]
			}
		}
		out = append(out, img)
	}
	return out
}

// variantHash spreads a cell over the variants; facesCore.mjs has the same.
func variantHash(x, y int) uint32 {
	h := uint32(x)*0x9E3779B1 ^ uint32(y)*0x85EBCA77
	h ^= h >> 15
	h *= 0x2C1B3C6D
	h ^= h >> 12
	return h
}

// VariantAt picks each face cell's variant. isFace(x, y) reports whether a
// cell holds a face tile. A face with another face directly above or below
// it (their cap and extension share a cell) uses variant 0, which is the
// only one with combined tiles; otherwise the hash decides, moving on by
// one when it would repeat the face to the left. Columns are walked left
// to right, so the result is the same however a caller visits cells.
func VariantAt(w, h, variants int, isFace func(x, y int) bool) func(x, y int) int {
	out := make([]int, w*h)
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			if variants <= 1 || !isFace(x, y) {
				continue
			}
			if (y > 0 && isFace(x, y-1)) || (y+1 < h && isFace(x, y+1)) {
				continue // stays 0
			}
			v := int(variantHash(x, y) % uint32(variants))
			if x > 0 && isFace(x-1, y) && out[y*w+x-1] == v {
				v = (v + 1) % variants
			}
			out[y*w+x] = v
		}
	}
	return func(x, y int) int { return out[y*w+x] }
}

// combos lists every pair (above, below) of face tiles: hand-painted maps
// can stack any two (not only those whose wang corners agree).
func combos(tiles []*FaceTile) [][2]int {
	var out [][2]int
	for a := range tiles {
		for b := range tiles {
			out = append(out, [2]int{a, b})
		}
	}
	return out
}
