# House interiors

**Furniture is props** (res/ART_RULES.md "Furniture sizes" and "Props"):
images sized against the adult on the 8 px grid, placed as objects, drawn
depth-sorted with characters, colliding with a footprint at their base.

- `props/<name>.png`: one image per prop (art cropped to its pixels), made
  with PixelLab for adult scale: `create_1_direction_object` in two batches
  of 16 (48 px, the redrawn small pieces as style images), then
  `create_image_pro` at the exact canvas for pieces that came out too big
  (armchair, wardrobe, bookshelf, fabric shelf, grandfather clock, floor
  lamp, plant, globe); drawers, kitchen counter, rugs and wall pieces are the
  original 32 px set. Six pieces had their outline and wood darkened to pass
  the floor contrast rule.
- `props.yml`: each prop's kind (stand, floor, wall) and footprint.
- `build_props.py`: writes `res/img/textures/tilesets/props.{png,tsx}`
  (48x48 tiles, canvas at the tile's bottom-left; tile type `prop`,
  properties name, kind, canvas; stand footprints as collision rects).
- `build_tileset.py <outdir>`: the room pieces (floors, walls, doormat) in
  `house_interior.{png,tsx}`, and `house_index.json` (a build output). The
  old 16 px furniture tiles are still in that tileset but no map uses them.
- `build_maps.py <worlds/isleOfStarting_dev_tiled> <house_index.json>`:
  rewrites each house's `room` layer and its `props` object layer from
  HOUSES (prop name, column, row; halves for the 8 px grid), keeping the
  map's entity objects (NPCs, mannequins, the way out).

**House exteriors** are props too: `buildings/<name>.png` (whole-house
images made with PixelLab `create_image_pro` at 96x80 and 112x96, Claire's
salon as the style reference) and `buildings.yml` (each house's door x and
wall extent: the footprint is the house below its roof's top 16 px, except
the door cell). `python3 build_props.py buildings.yml` writes
`res/img/textures/tilesets/buildings.{png,tsx}`. The craft quarter on 2.2
adds the carpentry, pottery and smithy (made the same way, the salon as the
style image), each with an interior (`2.2.<name>.tmj`) holding its station.

Tile ids are stable: `build_props.py` keeps every prop's id and adds new
props after them, so maps never need remapping.

**Animated parts**: a building (any prop) can list `anim` parts in its spec,
drawn into extra frames and played as the tile's animation (in the game and
in Tiled): `smoke` from a chimney top, `fire` in a kiln or forge mouth,
`glow` on warm lights, `light` on a window's glass (lit from inside). See
`build_props.py`; the farmhouse, professor's house, pottery and smithy use
them. In the maps (isleOfStarting
0.0, 0.1, 1.2) each house is a tile object on the `buildings` layer, placed
so its painted door is on the `houseDoor` entity's cell; the door and shop
sign entities keep working but draw nothing (the façade has them). Spare
designs: cottage_orange, cottage_teal.

**The plaza** (isleOfStarting 1.1, the rift hub) uses `plaza.yml` and
`plaza/<name>.png`: fountain, notice_board, street_lamp, park_bench, planter
(stand) and rift_dais, plaza_paving (floor), made with `create_image_pro`
at 48x48 with the salon as the style image. PixelLab's background removal
erased the paving's light cobbles, leaving only the mortar lines: each
enclosed cobble was refilled with one of three stone greys. Check every
candidate on a dark background for erased light areas before picking it.
The square paving (`town_square_paving`, the one on 1.1) is drawn by
`python3 plaza_paving_gen.py` in the planter's stone (its taupe palette, lit
rim and carved key band); run it before building. `artcheck.py --ground
plaza` checks sprites against it.
`python3 build_props.py plaza.yml` writes `res/img/textures/tilesets/plaza.{png,tsx}`;
the props are on 1.1's `plaza` layer (floor props draw in layer order, so
the paving comes before the dais).

**Use messages**: a prop with `use_msg: "..."` in its spec says it when
any of them is used (the tile property `use_msg`); a placed prop can have
its own `use_msg` object property in Tiled instead, which wins (server
`use_msg.go`, `server/dat/worlds/PUZZLES.md`).

**Seats**: a prop with `seats: N` in its spec (chairs, stools, armchairs
1; benches, sofas 2) can be sat on with the use key (server `sit.go`): the
player takes the nearest free place within 24 px (places spread evenly
across the canvas), sits facing south in the rig's `sit` pose with feet 2 px
above the seat's base (the client draws them just in front of it), and any
move or the use key stands them up where they were.

Rebuild: `python3 build_props.py`, `python3 build_props.py buildings.yml`, `python3 build_props.py plaza.yml`, `python3 build_tileset.py /tmp/idx`,
`python3 build_maps.py ../../../server/dat/worlds/isleOfStarting_dev_tiled
/tmp/idx/house_index.json [house.tmj ...]` (only those houses when named; a
new house gets its `entities`, e.g. its station and way out); check with `python3 res/tools/artcheck.py
--props`, `make datlint` and the server's `TestInteriorPropsLeaveRoomForNPCs`
(NPCs clear of furniture, their strolls free, the door reaches them).

## Before props (history)


`res/img/textures/tilesets/house_interior.{png,tsx}` and the isleOfStarting
house interiors (`0.0.tailorShop`, `0.0.professorHouse`, `1.2.salon`,
`1.2.redHouse`, `0.1.hermanHouse`) are built by the scripts here.

- `furniture/<n>.png`: 64 pieces made with PixelLab in one call
  (`create_1_direction_object`, size 32, one description per piece): beds
  0-1, table 2, chair 3, bookshelf 4, fireplace 5, plant 6, drawers 7, rugs
  8-9, lamp 10, barrel 11, stove 12, kitchen counter 13, clock 14, painting
  15, window 16, study desk 17, globe 18, chalkboard 19, mannequin 20, fabric
  rolls 21, sewing table 22, barber chair 23, vanity 24, basin 25, teller
  counter 26, vault 27, coin table 28, ledger desk 29, side table 30, crate
  31, armchair 32, grandfather clock 33, coat stand 34, sofa 35; 36-63 are
  extra pieces in the same style. Packed onto the 16px grid; rugs (8, 9) and
  wall hangings (14, 15, 16, 47, 50) have no collision.
- `build_tileset.py`: draws the room pieces (plank floors, 2-tile back wall
  in five wallpapers, beam walls, doormat) and packs the furniture.
  `python3 build_tileset.py <outdir>` writes the png, tsx and
  `house_index.json`.
- `build_maps.py <worlds/isleOfStarting_dev_tiled> <house_index.json>`
  rewrites each house's layers (room, rugs, wall decor, furniture) from its
  room box and furniture list, keeping the map's objects.

## Scale: small pieces (`furniture-small/`)

The player is one tile (16px); most original pieces are 2x2. Pieces that
should be smaller were redrawn by PixelLab (`create_image_pro`, the original
piece as a reference image, 64 candidates each) at 1x1, 1x2 or 2x1, and the
candidate closest to the original kept. They are named (`chair.png`,
`bed.png`, ...) and packed after the originals; `build_maps.py` uses names
for them and numbers for the 2x2 showpieces it keeps (fireplace, wardrobe,
chalkboard, teller counter, vault, window, painting, pans, rugs). The
originals all stay in the tileset.

  | piece | redrawn from | job | candidate |
  |---|---|---|---|
  | armchair | 32 | 5c9576af | 0 |
  | barber | 23 | 535be7a9 | 23 |
  | barrel | redrawn (art rules) | a67ce4c5 | 1 |
  | basin | 25 | 006874a4 | 30 |
  | bed | 0 | d501c97d | 0 |
  | bench | redrawn (art rules) | 66f037d0 | 12 |
  | bookshelf | 4 | ca09d2f5 | 32 |
  | chair | redrawn (art rules) | 29dc244f | 2 |
  | clock | 14 | 85c9112e | 24 |
  | coatstand | redrawn (art rules) | 8b1f08c7 | 5 |
  | cointable | 28 | f273d9ae | 0 |
  | counter | redrawn (art rules) | df068392 | 8 |
  | crate | redrawn (art rules) | f3c0d75f | 53 |
  | desk | redrawn (art rules) | 4a1a4656 | 8 |
  | drawers | redrawn (art rules) | a4997730 | 18 |
  | fabricshelf | 21 | b611dd10 | 0 |
  | globe | 18 | e36256c1 | 4 |
  | grandfather | redrawn (art rules) | 4741828e | 4 |
  | lamp | redrawn (art rules) | 6b773687 | 4 |
  | ledger | redrawn (art rules) | 01a2181e | 2 |
  | mannequin | 20 | b7d1cdc9 | 33 |
  | mirror | 51 | 6285a9ad | 48 |
  | plant | 6 | 196ac55e | 1 |
  | sewing | redrawn (art rules) | 2a9336ef | 1 (outline darkened) |
  | sidetable | 30 | e5ea59ad | 8 |
  | sofa | 35 | 68c608eb | 2 |
  | stool | redrawn (art rules) | 4a92af30 | 1 |
  | stove | 12 | 1cbe8705 | 19 |
  | table | redrawn (art rules) | ae528d4e | 0 |
  | vanity | redrawn (art rules) | 1f93e5a6 | 3 |

Pieces marked "redrawn (art rules)" were redrawn again to follow
[../../ART_RULES.md](../../ART_RULES.md): a flat front view (no rotation), dark
walnut instead of mid-brown wood so they stand out from the floor, and a
fixed 15-colour palette. Candidates were kept only if they passed
`res/tools/artcheck.py` on the house floor.

For wide/tall pieces the prompt must say the object spans the FULL width
(or height) of the canvas, or PixelLab draws a 1-tile object in the middle.

The prison (cellOfEscape) still uses the old `interior.tsx`.
Rebuilding the maps overwrites hand edits to those layers: add furniture to
`build_maps.py` instead, or stop using the script for a house you edit in
Tiled.
