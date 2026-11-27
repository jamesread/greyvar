# server

The Greyvar server that clients connect to.

## Camera mode

`CAMERA_MODE` sets how players see the world (`pkg/greyvarserver/camera.go`):

- `continuous-pan` (default): the camera stays centred on the player, and
  the maps around the current one are drawn too, so the world reads as one
  map. You can stand across a seam (collision checks both maps), and the
  map changes when your centre crosses it, at the same spot: nothing jumps.
  Walking into a map still closed by a project stops you at the seam and
  says why. The client draws in world coordinates (the `.world` layout),
  keeps the 5x5 of maps around you (and never zooms out further than they
  cover), bakes the neighbours' still tiles into images in their layer
  order (animated water stays live between them), hides maps off screen,
  and is sent a map's tiles only once, or again when they changed since.
  Past the world's edge the commonest base tile of the maps around (the
  sea) runs on. Interiors still show alone. Entities next door are shown
  (and move), but you use things only on the map you are on. Crops next
  door update when you walk over.
- `map-pan`: one map at a time; walking off an edge scrolls to the next
  map.

`GREYVAR_LISTEN` (default `0.0.0.0:8443`) changes the listen address, e.g. to
run a second server with another mode alongside.

## Tracing jitter

Every update a client gets carries the timing of the server frame it came
from (`FrameStats`, `pkg/greyvarserver/frame_stats.go`): its number and
send time, how late it started and how much of that was waiting for the
server lock, its own work, and the previous frame's total (with its phases
when it was slow). In the game console, `debug trace [seconds]` records a
stretch of play and says whose each hitch was (a slow or late server
frame, the network, or the page itself), then saves it all as JSON;
`debug hitches` prints each hitch to the browser console as it happens
(`webclient/js/perfTrace.js`).

The server also logs:

- `Slow server frame`: a frame over 20ms, with every phase (`requests`,
  `events+lua`, `crops+holes`, `npcs`, `timers`, `rifts`, `endless+rifts` (maps and rifts made in the background),
  `update:<step>` summed over players, `send`), how late it started and
  its lock wait;
- `Server lock held long`: a join, a disconnect (its profile save) or the
  map watcher holding the lock 20ms or more, which delays the next frame;
- `Slow frame write to a client`: a websocket write of 50ms or more.

## Game modes

Set `GREYVAR_GAME_MODE=<name>` to run a game mode: Lua scripts in
`dat/modes/<name>/` that add quests and rules on top of the core game (for
example `island_tour` or `rift_trials`). Without it the game runs as usual.
See [dat/modes/README.md](dat/modes/README.md).

## Joining from another device

The pause menu's **Join QR code** shows a QR code that another device (a
phone, a friend's laptop) scans to open the game. The server makes the code
(`/api/join-qr`, with the address at `/api/join-url`; `pkg/greyvarserver/join.go`)
from its public address:

- `GREYVAR_PUBLIC_URL`, when set: e.g. a hostname, a port forwarded through
  your router, or the vite dev server (`https://<this machine>:5173/`) while
  developing.
- Otherwise `https://<public interface address>:8443/`: the address of the
  network interface the machine's default route uses (typically its LAN
  address), on the server's port. The server logs it at startup ("Players
  join at ...").

The server's certificate is self-signed, so a phone will show a certificate
warning the first time.
