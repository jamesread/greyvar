# Workshop art

Resources, deposits, machines and crafting stations (GDD sections 4 to 6),
made with PixelLab `create_1_direction_object` in the sidescroller view (a
flat front view, as res/ART_RULES.md asks), many items per call:

- `icons/<item>.png`: 16x16 item icons (resources, machine kits, upgrades,
  crafted items).
- `art/<name>.png`: 48x48 map pieces: `deposit_*` (wood, stone, water, sand;
  iron, coal, clay, copper), machines (woodcutter, quarry, pump, sifter,
  drill) and stations (workbench, kiln, forge).

`python3 res/sprites/workshop/build.py` copies the icons to
`res/img/textures/items/icons/` and packs the map pieces into
`res/img/textures/entities/workshop.png` + `server/dat/entdefs/workshop.tsx`.
The pieces are entities 48px tall on a 16px cell: the client draws the frame
bottom-centred on the cell, and the server blocks that one cell.

In maps, place them as 16x16 tile objects (scale the tile object down) on
the cell they stand on, with `type` set to the entdef name.
