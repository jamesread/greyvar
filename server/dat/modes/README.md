# Game modes

A game mode is a directory of Lua scripts the server runs with the core game
(GDD section 13). One mode is active per server:

    GREYVAR_GAME_MODE=<name>      # server/dat/modes/<name>/
    GREYVAR_MODES_DIR=<dir>       # optional: look for modes elsewhere

With no mode the game runs as usual. A mode directory holds:

- `mode.yml`: `title`, `description`, and optionally `world` (the world
  players start in) or `endless` (start in an endless world, below).
- `main.lua`: run once the world is loaded; then `mode_start` is raised.
- other `<name>.lua` files, loaded with `require("<name>")`.

The server keeps every primitive (movement, collision, inventory, entities,
rifts, the workshop); scripts listen to events and call the `greyvar` API:

```lua
greyvar.on("mode_start", function() greyvar.log("hello") end)
```

Sandbox: only the base (no `dofile`/`loadfile`), `table`, `string` and `math`
libraries; `require` reads only from the mode's directory. Each script call
has a time budget (an endless loop is cut off), and an error in one handler
is logged without stopping the others or the server.

## Events

`greyvar.on(name, function(ev) ... end)`. Each handler gets one table, `ev`,
with `name` and whichever of these the event has: `player` and `entity`
(tables, below), `item`, `count`, `world`, `grid`, `from_world`,
`from_grid`, `state`, `old`, `choice`, `speaker`, `node`, `level`, `dt`.

| Event | When | Fields |
|---|---|---|
| `mode_start` | main.lua has run | |
| `tick` | about four times a second | `dt` |
| `player_join` / `player_leave` | a player connects / disconnects | `player` |
| `player_enter_grid` | a player arrives on a map (any way) | `player`, `world`, `grid`, `from_world`, `from_grid` |
| `item_gained` / `item_lost` | a player's inventory changes (any cause) | `player`, `item`, `count` |
| `pickup` | a player picks something up in the world | `player`, `entity`, `item`, `count` |
| `interact` | a player uses an entity; **return true** to take the use over | `player`, `entity` |
| `entity_state` | an entity changes state (lever, door, chest) | `entity`, `state`, `old` |
| `dialog_choice` | a player picks a dialog option | `player`, `entity`, `choice`, `speaker`, `node` |
| `rift_entered` / `rift_cleared` / `rift_left` | the rift lifecycle | `player`, `world`, `level` |
| `map_generated` | a map of an endless world joins the live world | `world`, `grid`, `state` (`"new"` the first time ever, `"saved"` when read back from disk after a restart) |

`ev.player`: `id`, `name`, `world`, `grid`, `x`, `y` (cells).
`ev.entity`: `id` (its map `id` property, else a number), `type`, `state`,
`world`, `grid`, `x`, `y`, `props` (map properties).

Events a script causes (giving an item raises `item_gained`) are raised
too; nesting stops at 8 levels. Go code can listen as well (`s.on`).

## API

### Players

| Call | Does |
|---|---|
| `greyvar.players()` | every connected player (a list of player tables) |
| `greyvar.player(id)` | one player, or `nil` |
| `greyvar.broadcast(text)` | a message for everyone |
| `p:count(item)` | how many of `item` they carry |
| `p:inventory()` | `{item = count, ...}` |
| `p:give(item, n)` | add to their inventory (raises `item_gained`) |
| `p:take(item, n)` | remove if they have them; `true` if so (raises `item_lost`) |
| `p:say(text)` | a message on their screen |
| `p:teleport(world, grid, x, y)` | move them to a cell on any map; `false` if unknown or blocked |

Items are item ids from `server/dat/itemdefs`; an unknown one is a script
error. A player who has left returns `nil`, `0` or `false` from methods.

### Markers and areas

A **marker** is an invisible, walk-through spot in a map: an object of type
`marker` (tile from `server/dat/entdefs/marker.tsx`) with a `tag` property.
Modes that don't use it ignore it, so one map can carry markers for several
modes. Example: `beach` on isleOfStarting 1.0.

| Call | Does |
|---|---|
| `greyvar.marker(tag)` | the first marker with that tag: `{tag, world, grid, x, y, props}`, or `nil` |
| `greyvar.markers(tag)` | every marker with that tag (all markers with no tag) |
| `greyvar.area{name=, world=, grid=, x=, y=, w=, h=, on_enter=, on_leave=}` | a rectangle of cells on a map |
| `greyvar.area{name=, marker=tag, radius=n, on_enter=, on_leave=}` | the cells within `n` of a marker |

`on_enter(ev)` / `on_leave(ev)` run when a player steps in or out
(`ev.player`, `ev.area` = the name); `area_enter` / `area_leave` events are
raised too.

### Entities

| Call | Does |
|---|---|
| `greyvar.entities{world=, grid=, type=, id=}` | matching entities (all filters optional; never players) |
| `greyvar.spawn{type=, world=, grid=, x=, y=, props={}}` | a new entity of an entdef type on a cell |
| `e:set_state(s)` | change its state (doors whose `open_when` names it react) |
| `e:set_prop(k, v)` | change a property (e.g. a sign's `msg`) |
| `e:remove()` | take it out of the world |

### Timers

| Call | Does |
|---|---|
| `greyvar.after(seconds, fn)` | run `fn` once, later; returns an id |
| `greyvar.every(seconds, fn)` | run `fn` repeatedly; returns an id |
| `greyvar.cancel(id)` | stop a timer |

### Saved state

Survives restarts: numbers, strings, booleans and tables of them, saved as
JSON in `$GREYVAR_STATE_DIR/modes/<mode>.json`.

| Call | Does |
|---|---|
| `greyvar.get(key)` / `greyvar.set(key, value)` | the mode's own state |
| `p:get(key)` / `p:set(key, value)` | a player's state in this mode |

### Dialogs

```lua
greyvar.dialog(player, {speaker = "Ivan", text = "Ready?", options = {
  {label = "Yes", on_pick = function(ev) ev.player:say("Off we go") end},
  {label = "Not yet"},
}})
```

Shown in the dialog box (keys, gamepad, mouse and touch). In any dialog,
quest or message text, `{item:planks:6}` shows as "6x" and the item's icon
(read as "6 planks"), and `{item:planks}` as the icon alone.
`{item:planks:6:ok}` / `{item:planks:6:short}` show a requirement met
(green, a tick) or not (red, a cross). Picking an option
closes it and runs its `on_pick(ev)` (`ev.player`, `ev.choice`); the
callback can open the next page with another `greyvar.dialog`. No options:
one "OK". A `dialog_choice` event is raised as well. To give an NPC or
object its own conversation, handle `interact` for it and return `true`.

### The world generator

```lua
local r = greyvar.generate{level = 4, seed = 7, mechanics = {"lever"}, rooms = 2}
r:enter(player)   -- true, or false and a reason
```

Opens a generated rift (the same generator and machinery as the portal:
teleporters, saving, `rift_entered` / `rift_cleared` / `rift_left`).

- `level` is 1..20 (the difficulty curve) and is required.
- `seed` defaults to a random one; the same seed gives the same rift.
- `mechanics` limits the lock types: `lever`, `keyChest`, `pushBlock`,
  `timedSwitch`, `supply`.
- `rooms` uses fewer rooms than the level has (2 at least).

Bad parameters are a script error. Everyone sent through the same `r` shares
it; if it has closed, `r:enter` generates it again from the same seed. The
table also has `world`, `level`, `seed`, `rooms`, `mechanics` and `steps`
(the length of the solution).

### Endless worlds

A world with no edge: maps are generated from a **biome** as players come
near them. Ask for one in `mode.yml`; it becomes the start world:

```yaml
endless:
  biome: meadow   # server/dat/biomes/meadow.yml
  seed: 0         # 0: random the first time, then kept
```

Arriving on a map makes sure all eight maps around it exist, so every edge
leads somewhere (in `continuous-pan` too). Maps are `row.col.tmj` at any
coordinates, negative included; `0.0.tmj` holds the spawn. The world is
`endless_<mode>`, saved in `$GREYVAR_STATE_DIR/endless/endless_<mode>/` with
its biome and seed, so the land is the same after a restart (delete that
directory for a new world). It can't be reloaded with `world-reload`.

Use `map_generated` to furnish maps, e.g. `greyvar.spawn{world = ev.world,
grid = ev.grid, ...}`. Spawned entities aren't saved, so do it for `"saved"`
maps too.

A biome (`server/dat/biomes/<name>.yml`) is the world generator's terrain
settings:

| Key | Is |
|---|---|
| `title` | the world's title |
| `tileset`, `wangset` | a `.tsx` in `res/img/textures/tilesets` and its corner wangset (default `terrains`) |
| `terrains` | wangset colours, bottom first (e.g. `[water, sand, grass]`) |
| `thresholds` | one fewer than `terrains`, ascending: noise (about -0.5..0.5) cut-offs between them |
| `scale` | tiles per noise unit; larger gives broader land and water |
| `map_size` | tiles per map side (default 16) |
| `spawn_terrain` | terrain the spawn goes on (default: the top one) |
| `decor` | `{tileset, terrain, density}`: flowers scattered on a terrain |
| `entities` | `[{type, terrain, per_map}]`: entdefs scattered on each map |

### Quests

`require("quests")` loads the quest library that ships with the server
(`server/pkg/greyvarserver/lualib/quests.lua`; a `quests.lua` in your mode
directory would take its place). It follows the events, saves progress per
player and keeps each player's **Quests** menu (pause menu) up to date.

```lua
local quests = require("quests")
quests.define{
  id = "lost_letter", title = "The lost letter",
  text = "Herman dropped a letter somewhere on the beach.",
  auto = true,                              -- start for everyone who joins
  steps = {
    {text = "Search the beach", area = "beach"},
    {text = "Gather wood", collect = {item = "wood", count = 2}},
    {text = "Visit the forge", grid = "1.2.tmj"},
    {text = "Bring Herman a plank", talk = "herman", take = {item = "wood", count = 1}},
  },
  reward = function(p) p:give("rift_coin", 3) end,
}
```

| Step | Met when |
|---|---|
| `have = {item=, count=}` | they carry that many (checked straight away) |
| `collect = {item=, count=}` | they gain that many more from now on (shown as 1/2) |
| `area = "name"` | they stand in that `greyvar.area` |
| `grid = "1.2.tmj"` (`world =` optional) | they arrive on that map |
| `talk = "herman"` | they use an entity of that type or map id |
| `rift = {level = n}` | they clear a rift of level `n` or higher |
| `on = "event", test = fn` | that event happens and `test(ev, p)` returns true |

A step's `take = {item=, count=}` takes the items when it is met (it isn't
met without them). `after = "id"` starts a quest when another one finishes.
Steps can be on any map or world. Also: `quests.start(p, id)`,
`quests.status(p, id)` (`"none"`, `"active"`, `"done"`), `quests.step(p, id)`,
`quests.reset(p, id)`.

`greyvar.quest_log(p, list)` sets the Quests menu directly, for modes that
track their own goals.

### Other

| Call | Does |
|---|---|
| `greyvar.log(...)` / `print(...)` | a line in the server log |
| `greyvar.mode` | the mode's name |

## Examples

| Mode | Shows |
|---|---|
| `island_tour` | a quest chain across the hub's maps: talk, area, collect, take, rewards, follow-on quests, a rift step |
| `rift_trials` | a ladder of fixed-seed generated rifts offered by a marker beside the portal: areas, dialogs, `greyvar.generate`, player state |
| `exploration` | an endless meadow generated as you walk, with no win condition: `endless`, a biome, `map_generated`, a hand-kept Quests entry |

Run one with `GREYVAR_GAME_MODE=island_tour` (or `rift_trials`,
`exploration`) when starting the server. Their markers (`beach` on 1.0, `trials` on 1.1) are in
the isleOfStarting maps.

## Checking a mode

`make datlint` checks each mode: `mode.yml` parses and has a title, the
start world (or endless biome) exists, `main.lua` exists and every `.lua`
file parses. It checks biomes too: thresholds match terrains, the tilesets
and scattered entdefs exist. Design
checks are by hand: hold a mode's quests and puzzles to GDD section 2, and
note any rule a mode breaks on purpose at the top of its `main.lua`.
