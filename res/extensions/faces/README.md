# Tall Faces (live)

Tiled extension that keeps a map's tall south faces in step with its terrain
while you paint, so the terrain brush is all you need. Paint or erase a hill
edge or a castle wall and the generated face layers follow:

- **Hills:** on the one layer `2_hill faces (generated)` (above every layer of
  level 2 or below; res/ART_RULES.md "Map layers"), a cap over each hill face
  tile and its extension in the cell below (a combined tile where a face
  stands right under another), each face in one of several rock variants
  picked per cell (from `cliff_faces.tsx`, added to the map when needed). The
  old `faces (generated)` and `face caps (generated)` layers are removed.
- **Castle walls:** the lower half of each wall tile with `face_below`, in the
  cell below, on `<layer> faces (generated)` directly under the wall's layer,
  e.g. `3_wall faces (generated)` (the short one where two walls stand back
  to back). A wall-face layer whose wall layer is gone, or has no walls left,
  is removed.

Missing layers are created (locked) in those places, so a new map needs
nothing set up. Each update is one undo step, "Update Tall Faces"; undo twice
to take back a stroke and its faces. **Map → Regenerate Tall Faces** redoes the
whole map by hand (e.g. after changing layers or tilesets).

## Install

It is a project extension (`res/extensions/`, next to
`res/greyvar.tiled-project`). Open the project in Tiled and allow project
extensions when Tiled asks. Requires Tiled 1.10+ (tested with 1.12.2).

## How it relates to `make sprites`

The Go generator (`sprite-generator/pkg/faces`, spec `res/sprites/faces/faces.yml`)
is the reference: it draws `cliff_faces.{png,tsx}` and writes the same layers
into every map listed in `faces.yml`. This extension applies the same rules
(`facesCore.mjs`, no Tiled API) live. `webclient/js/facesExtension.test.js`
checks that, for every listed map, it places exactly what `make sprites`
wrote. After a change to the hill art or `faces.yml`, run `make sprites`
first (new tiles), then reload the maps in Tiled.
