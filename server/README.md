# server

The Greyvar server that clients connect to.

## Camera mode

`CAMERA_MODE` sets how players see the world (`pkg/greyvarserver/camera.go`):

- `map-pan` (default): one map at a time; walking off an edge scrolls to
  the next map.
- `continuous-pan` (experimental): the camera stays centred on the player,
  and the maps around the current one are drawn too, so the world reads as
  one map. You can stand across a seam (collision checks both maps), and
  the map changes when your centre crosses it, at the same spot: nothing
  jumps. The client draws in world coordinates (the `.world` layout), keeps
  the 3x3 of maps around you, bakes the neighbours' still tiles into one
  image each, hides maps off screen, and is sent a map's tiles only once.
  Interiors still show alone. Entities next door are shown (and move), but
  you use things only on the map you are on. Crops next door update when you
  walk over.

`GREYVAR_LISTEN` (default `0.0.0.0:8443`) changes the listen address, e.g. to
run a second server with another mode alongside.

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
