# Workshop art

Resources, deposits, machines and crafting stations (GDD sections 4 to 6),
made with PixelLab `create_1_direction_object` in the sidescroller view (a
flat front view, as res/ART_RULES.md asks), many items per call:

- `icons/<item>.png`: 16x16 item icons (resources, machine kits, upgrades,
  crafted items).
- `art/<name>.png`: 48x48 map pieces: `deposit_*` (wood, stone, water, sand;
  iron, coal, clay, copper), machines (woodcutter, quarry, pump, sifter,
  drill) and stations (workbench, kiln, forge).

**Resources are drawn by hand, not PixelLab.** The eight deposits
(`art/deposit_*.png`) and the raw resource icons (`iron_ore`, `copper_ore`,
`coal`, `stone`, `clay`, `sand`, `wood`, `water`) come from
`resources_gen.py`: character grids in the project's colours (push-block
stone greys, cliff/chest browns, water-tile blues), with a closed black
outline and flat 2-3 step shading, like the chest, push block and
cliffs. The rock deposits share one boulder about 25x19 px (to the adult's
scale) bottom-centred in the 48 px frame: stone is plain, and iron (red),
copper (orange and verdigris) and coal (black, in darker stone) show
coloured seams. They pass artcheck on grass, sand, hill and mud. The grey
rocks are too close to castle stone, so don't place them there. Edit the
grids and rerun the generator, then `build.py`. The PixelLab originals
are in `backup-pixellab/` (git-ignored, local only).

```bash
python3 res/sprites/workshop/resources_gen.py   # redraw deposits + resource icons
python3 res/sprites/workshop/build.py           # pack for the game
```

`python3 res/sprites/workshop/build.py` copies the icons to
`res/img/textures/items/icons/` and packs the map pieces into
`res/img/textures/entities/workshop.png` + `server/dat/entdefs/workshop.tsx`.
The pieces are entities 48px tall on a 16px cell: the client draws the frame
bottom-centred on the cell, and the server blocks that one cell.

In maps, place them as 16x16 tile objects (scale the tile object down) on
the cell they stand on, with `type` set to the entdef name.
