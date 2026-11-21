# Art rules

Every new or redrawn asset follows these rules, so the game reads as one
consistent world. The measurable ones are checked by
`res/tools/artcheck.py` (see [Checking](#checking)); perspective is checked
by eye.

Reference assets that follow the rules: the adult player, the rift portals, shop
signs, the chest, pots, the fireplace, beds and bookshelves, and nearly all
terrain tiles. Examples that break them are named in each section.

## 1. Grids and scale

One art pixel is one game pixel: never scale art up or down, and never mix
pixel sizes in one asset. Three grids, each for its own job:

| Grid | Size | For |
|---|---|---|
| **World** | 16 px | terrain, floors, walls, doors; movement and map collision cells |
| **Fine** | 8 px | furniture and other **props**: canvas sizes, placement, collision footprints; decals (rugs, wall hangings, small items) |
| **Character** | odd frames | characters (adult 33×33, child 16×16), centred on a true centre column |

The world grid stays 16 px. Furniture is no longer forced into whole cells:
it is sized on the 8 px grid and placed as a free prop (see
[Props](#props)), so a sofa can be 48×24, a lamp 16×32 and a rug sit
between cells.

### Scale

- **The adult sets the scale**: a figure 27 px tall (about 1.75 m), 17 px
  wide from the front (13 from the side), so **1 px ≈ 6.5 cm**. Adults stand
  on a one-cell (16 px) footprint. The child size (16×16 frame) is kept for
  child NPCs.
- **Characters are an odd number of pixels wide**, on an odd frame, so they
  have a true centre column to be symmetric about (the adult frame is 33,
  centred on column 16). New character sizes follow this.
- **Furniture is drawn about 1.25× strict scale** (the usual top-down RPG
  exaggeration, so details read), and measured against the adult: a seat
  reaches about mid-thigh (8-10 px off the floor), a table top about the
  hip (13-14 px), a counter a little higher; wardrobes, bookshelves and
  grandfather clocks are taller than the adult (38-40 px); a door is one
  cell wide and two tall.
- Terrain, floors and walls keep the 16 px grid and their current scale.

### Furniture sizes

Canvas sizes (w×h px, multiples of 8) and **footprints** (the solid part at
the base, w×h px on the 8 px grid; above it a piece only draws, so
characters pass behind its top). The art fills the canvas, bottom-aligned
and centred; symmetric pieces keep an odd content width.

| Piece | Canvas | Footprint | Kind |
|---|---|---|---|
| stool | 16×16 | 16×8 | stand |
| chair | 16×24 | 16×8 | stand |
| armchair, barber chair | 24×24 | 24×8 | stand |
| bench | 40×16 | 40×8 | stand |
| sofa | 48×24 | 48×8 | stand |
| side table, basin, globe, plant, barrel | 16×24 | 16×8 | stand |
| crate | 16×16 | 16×16 | stand |
| drawers, coin table, stove | 24×24 | 24×8 | stand |
| kitchen counter, sewing table | 32×24 | 32×16 | stand |
| desk, ledger desk | 40×32 | 40×16 | stand |
| dining table | 48×32 | 48×16 | stand |
| teller counter | 48×32 | 48×16 | stand |
| floor lamp, coat stand | 16×32 | 8×8 | stand |
| standing mirror | 16×32 | 16×8 | stand |
| grandfather clock | 16×40 | 16×8 | stand |
| bookshelf, fabric shelf, wardrobe | 32×40 | 32×8 | stand |
| vanity | 24×40 | 24×8 | stand |
| single bed | 24×40 | 24×32 | stand |
| double bed | 40×40 | 40×32 | stand |
| fireplace | 40×32 | 40×8 | stand |
| vault | 40×40 | 40×16 | stand |
| rug | 32×24 to 48×32 | none | floor |
| painting, wall clock | 16×16 to 24×16 | none | wall |
| window | 24×24 | none | wall |
| chalkboard | 32×24 | none | wall |
| cottage (house exterior) | 96×80 | the house below the roof's top 16 px, except the door cell | stand |
| shop, bank (house exterior) | 112×96 | as above | stand |

A piece not in the table is sized from the scale above, compared with the
nearest entry. **Houses** are props too (res/sprites/interiors/buildings.yml):
not realistic size but roomy beside the adult (about 3× its height), in the
style of Claire's salon (a deep overhanging box roof with rounded eaves, seen
from the front), each with its own roof colour, wall material and details.
The front door is painted in (16 px wide, about 2 tiles tall, on the 8 px
grid) and the houseDoor entity sits on it. Pieces with behaviour (mannequins, chests, levers, signs)
are entities and use the entity canvases below.

### Props

Furniture and decor are **props**: one image each, placed as an object on
the 8 px grid (not painted into tile layers). Kinds:

- **stand**: furniture; drawn depth-sorted with characters (stand behind a
  wardrobe and it hides you, the outline shows); its footprint collides.
- **floor**: rugs and floor decals; under everything, no collision.
- **wall**: wall hangings on the 2-row back wall of an interior; no collision.

## 2. Canvas and aspect ratio

- **Props**: canvas width and height are multiples of 8 (8 to 48 px), from
  the table above.
- **Terrain and wall tiles**: always 16×16.
- **Entities** (things with behaviour): multiples of 16, or **one pixel short
  of the grid: 15 px per cell** (15, or 31 for two cells). The odd size gives
  the sprite a true centre pixel, so symmetric entities (portals, buttons,
  switches, chests) have a middle column and row to centre on. Use 16 when
  the entity fills its cell or tiles against neighbours (push blocks,
  barriers, doors), and 15 when it is centred and symmetric.
- The object sits **bottom-aligned and horizontally centred** in its canvas,
  and uses the canvas (no large empty margins).
- A tall object's footprint is at its **bottom**; its upper part stands in
  front of the wall or air behind it.
- Animation frames share one canvas size; frames sit side by side in the
  sheet.

## 3. Perspective: 2D top-down

The whole game uses one view, the flat 16-bit RPG view:

- **Ground** (terrain, floors, rugs, paths) is seen straight down: flat, no
  perspective, no outline, tiling seamlessly.
- **Anything standing** (characters, furniture, signs, props, buildings) is
  seen from above and in front, and what shows depends on its shape:
  - **Tall, upright things** (characters, bookshelves, wardrobes, clocks,
    signs, mannequins) show mostly their **front face**, with at most a thin
    strip of their top above it.
  - **Low, flat-topped things** (tables, desks, counters, beds, benches'
    seats, chests' lids) show mostly their **top surface**: it fills most of
    the sprite, with a short front edge and the legs below it. A table drawn
    side-on (all front, no top) is wrong even if it is square to the viewer.
- **Edges are horizontal and vertical.** No rotation, no three-quarter
  turn, no isometric or oblique angles, no diagonal sides, no vanishing
  points.
- A symmetric object (chair, bed, barrel, clock) is drawn symmetric.
- Characters have front, back and side views (four directions). Objects
  have one view, the front.
- Wall hangings are drawn flat, straight on.
- Light comes from the top left: highlights on top and left edges, shade on
  bottom and right edges. No cast shadows.

Fits: the player, portals, signs, chest, pot, fireplace, bed, bookshelf.
Breaks it: the **rift lever** (base and handle drawn at an angle), the
**wooden chair** (turned three-quarters), and a **table drawn side-on**
(only its front edge and legs, no table top).

## 4. Pixels and colour

- **Binary alpha**: every pixel is fully opaque or fully transparent. No
  anti-aliasing against transparency, no blur, no soft gradients.
- **A closed 1 px dark outline** around every object and character, darker
  than both the object and the ground beneath it. Ground tiles have no
  outline.
- **Keep the palette small**: aim for 16 colours or fewer per sprite (the
  chest uses 6, the player 13, the fireplace 12). Many near-identical shades
  usually mean soft, muddy shading; prefer a few clearly separated steps.
  This is guidance (artcheck warns), not a hard rule: some good assets, such
  as the shop signs, use more.
- Build from the project's colours: the bright base palette (grass
  `#b5e61d`, hill `#22b14c`, sand `#efe4b0`, water `#00a2e8`, castle
  `#c3c3c3`) and the shading ramps already in the tilesets. A new material
  gets a ramp of 3 or 4 steps (outline, shade, base, highlight).

## 5. Contrast against the ground

Everything placed on the ground must stand out from **every ground it is
placed on** (grass, sand, hill, castle stone, house floor...).

| Rule | Minimum |
|---|---|
| Outline: mean colour difference from the ground | ΔE ≥ 35 |
| Body: share of body pixels clearly unlike the ground (ΔE > 20) | ≥ 70% |
| Body: mean colour difference from the ground | ΔE ≥ 30 |

ΔE is the CIELAB colour difference (CIE76): about 2 is barely noticeable,
20 clearly different, 50 or more strongly contrasting. The thresholds were
set from these examples:

| Example | Verdict | Body clearly unlike ground | Body mean ΔE |
|---|---|---|---|
| fireplace on the house floor | good | 87% | 35 |
| chest on grass | good | 100% | 69 |
| flower on grass | good | 100% | 72 |
| bookshelf on the house floor | good | 74% | 33 |
| wooden table on the house floor | bad | 4% | 17 |
| wooden chair on the house floor | bad | 53% | 27 |
| Herman's ledger desk on the house floor | bad | 43% | 21 |

Ground tiles keep their own detail quiet (speckles and grain within about
ΔE 15 of the base colour), so objects carry the contrast.

When an object fails, change the **object** first, not the ground: a
different material (dark walnut, painted wood, stone, metal), cloth or
cushions in a contrasting colour, or a darker outline. Wooden furniture is
the common case: on the honey-brown house floor (`#9b6937`, L* 49) it must be
clearly darker (L* about 30 or less) or lighter, or carry colour.

Grounds for reference:

| Ground | Mean colour | L* (lightness) | Chroma |
|---|---|---|---|
| grass | `#b7e61c` | 85 | 89 |
| sand | `#efe4aa` | 90 | 30 |
| hill | `#26b24a` | 64 | 72 |
| castle stone | `#8f8f97` | 60 | 5 |
| mud | `#a26926` | 50 | 48 |
| house floor | `#9b6937` | 49 | 38 |

## 5b. Draw order in maps (Tiled and the game agree)

The game draws map objects as Tiled does: object layers in layer order, and
within a layer by its draworder (topdown: by the object's bottom edge;
index: as listed). Players and NPCs sort by their feet in the **character
layer**, the object layer with the Spawn object. So, in Tiled:

- Put everything that stands (stand props, NPCs, signs, lamps, machines)
  in the character layer (`Object Layer 1`), draworder topdown: it sorts
  with the characters, in the editor and in the game.
- Put what you walk onto (floor props such as paving, rugs and the rift
  dais; doors, pads and plates) in a layer below it, e.g. `floor objects`
  (index order) or a props layer. The game keeps those under everything
  standing even in the character layer, which Tiled can't show.
- Wall-hung props (windows, paintings) and layers meant to cover characters
  can stay in other layers; they draw in layer order.

`python3 res/tools/fix_draw_order.py` moves objects into this layout
(keeping how the game drew them); `make datlint` runs it with `--check`.

## 6. Making art with PixelLab

- Ask for the view explicitly: *"flat 2D top-down RPG sprite, front view,
  facing the viewer, straight on, not rotated, symmetrical"*. For tables
  and other flat-topped furniture add *"seen from above: the top surface
  fills most of the sprite, with a thin front edge and short legs"*. Never ask for
  a "3/4 view", "isometric" or "angled" view: that is where the angled
  lever and chair came from.
- **Characters** (`create_character`): use `view: "side"` (eye level). It
  gives a straight-on front and back and a true side profile. The
  `low top-down` and `high top-down` views draw the figure turned and tilted,
  almost isometric. Lock `palette` to the rig's key colours so the parts
  split into layers exactly, then animate with `mode: "skeleton-v3"`: the
  template modes redraw every frame and the figure wobbles. `spritegen
  import-pixellab` also lines each animation's frames up on the head.
- Generate props at their canvas from the [furniture sizes](#furniture-sizes)
  table (e.g. a sofa at 48×24); never draw small and scale up.
- Generate at the native canvas (16×16, 16×32, 32×16, 32×32). For a wide or
  tall piece, say it *"spans the FULL width (height) of the canvas"*, or a
  one-tile object comes back in the middle.
- Pass a `palette` (the project's colours) or reduce colours afterwards to
  16 or fewer.
- To redraw an existing piece, give it as a reference image and say what to
  keep (design, colours).
- Before accepting a result, run `artcheck` against every ground it will
  stand on, and check the perspective by eye.

## Checking

```bash
# one sprite (or one frame of a sheet) on a ground
python3 res/tools/artcheck.py res/img/textures/entities/lever.png --frame 16 16 0 --ground castle
# every interior piece in res/sprites/interiors/furniture-small on the house floor
python3 res/tools/artcheck.py --interiors
# every prop (res/sprites/interiors/props.yml): pixels, contrast on the house
# floor, canvas on the 8 px grid, footprint inside its canvas
python3 res/tools/artcheck.py --props
```

It fails on canvas size and footprint, binary alpha, and outline and body
contrast, and warns on colour count; `-v` also lists what passes. Grounds: `grass`, `sand`,
`hill`, `castle`, `mud`, `house_floor`. Perspective, outline closure and
scale against the character are reviewed by eye.
