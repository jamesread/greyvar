# Game modes

A game mode is a directory of Lua scripts the server runs with the core game
(GDD section 5). One mode is active per server:

    GREYVAR_GAME_MODE=<name>      # server/dat/modes/<name>/
    GREYVAR_MODES_DIR=<dir>       # optional: look for modes elsewhere

With no mode the game runs as usual. A mode directory holds:

- `mode.yml`: `title`, `description`, and optionally `world` (the world
  players start in).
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

The event list and the rest of the API arrive with the game modes epic
(greyvar-b2f) and are documented here as they land.
