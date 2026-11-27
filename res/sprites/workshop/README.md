# Workshop art

Resources, deposits, machines and crafting stations (GDD sections 4 to 6),
made with PixelLab `create_1_direction_object` in the sidescroller view (a
flat front view, as res/ART_RULES.md asks), many items per call:

- `icons/<item>.png`: 16x16 item icons (resources, machine kits, upgrades,
  crafted items).
- `art/deposit_*.png`: 16x16 resource deposits (see below).
- `art/<name>.png`: 48x48 map pieces: machines (woodcutter, quarry, pump, sifter,
  drill) and stations (workbench, kiln, forge).

**Resources are drawn by hand, not PixelLab**, to res/ART_RULES.md section
3b. The deposits (`art/deposit_*.png`, 16x16, one cell, seen straight down)
and the raw resource icons (`iron_ore`, `copper_ore`, `coal`, `stone`,
`clay`, `sand`, `wood`, `water`) come from `resources_gen.py`: character
grids in the project's colours with a closed black outline. Rock is rough
and angular; stone comes large, medium and small (`deposit_stone`,
`deposit_stone_medium`, `deposit_stone_small`: 3, 2 and 1 stone a gather,
set by `deposit.amount` in the entdef), and the ores are the large rock with
seams. Wood is a tree stump. Edit the grids, rerun the generator, then
`build.py`, then `python3 res/tools/artcheck.py --resources`. The PixelLab
originals are in `backup-pixellab/` (git-ignored, local only).

```bash
python3 res/sprites/workshop/resources_gen.py   # redraw deposits + resource icons
python3 res/sprites/workshop/build.py           # pack for the game
```

`python3 res/sprites/workshop/build.py` copies the icons to
`res/img/textures/items/icons/`, packs the deposits into
`res/img/textures/entities/deposits.png` + `server/dat/entdefs/deposits.tsx`
(16px tiles, placed in maps as plain 16x16 tile objects), and packs the
other map pieces into
`res/img/textures/entities/workshop.png` + `server/dat/entdefs/workshop.tsx`.
The pieces are entities 48px tall on a 16px cell: the client draws the frame
bottom-centred on the cell, and the server blocks that one cell.

In maps, place them as 16x16 tile objects (scale the tile object down) on
the cell they stand on, with `type` set to the entdef name.
