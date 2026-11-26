---
title: 'Game Architecture'
project: 'Greyvar'
date: '2026-11-22'
author: 'jamesread'
version: '1.0'
stepsCompleted: [1, 2, 3, 4, 5, 6, 7, 8, 9]
status: 'complete'
engine: 'Phaser 4.2.1 (client) + custom Go server'
platform: 'web browser: desktop, mobile, TV view'

# Source Documents
gdd: '_bmad-output/planning-artifacts/gdds/gdd-Greyvar-2026-11-21/gdd.md'
epics: '_bmad-output/planning-artifacts/gdds/gdd-Greyvar-2026-11-21/epics.md'
brief: null
narrative: '_bmad-output/narrative-design.md'
---

# Game Architecture

## Document Status

Created through the GDS Architecture Workflow (2026-11-22).

**Steps Completed:** 9 of 9 (complete)

---

## Executive Summary

**Greyvar: Custodian mode** architecture is designed for a **Phaser 4.2.1**
browser client and an **authoritative Go server**, targeting web browsers on
desktop and mobile, with a TV spectator view. It records the existing,
working architecture and adds the Custodian mode on top.

**Key Architectural Decisions:**

- The Custodian's LLM can only **propose** typed changes (`rift`, `event`,
  `line`, `gift`). Deterministic Go checks (the solver, caps, allow-lists,
  banned patterns) decide; a failed check means drop and log.
- A **generic** `llm` package (OpenAI-compatible and Anthropic adapters, a
  fake for tests, no SDKs) and a `custodian` package, connected to the game
  only through small interfaces. At most 3 calls an hour, anonymous reports.
- **The client and protocol stay mode-agnostic:** modes, the Custodian
  included, use only entities, dialogs, messages, inventory and map changes.
- **JSON state** with one atomic writer; rifts saved as generator Spec +
  seed + changes, which also serves LLM rifts and the layout archive.
- The **story stage** belongs to the Custodian Lua mode and moves only with
  shared world progress.

**Project Structure:** domain-driven monorepo organisation with 16 core
systems (10 built, 6 new).

**Implementation Patterns:** 4 novel and 5 standard patterns, plus
consistency rules, ensuring AI agent consistency.

**Ready for:** epic implementation (`gds-create-epics-and-stories`).

---

## Project Context

### Game Overview

**Greyvar: Custodian mode**: a casual co-op browser game of rift puzzles, a
shared workshop and island life, without combat. In Custodian mode a
benevolent AI that rules the world adapts the game to its players through a
live LLM, and the story is optional.

### Technical Scope

**Platform:** web browser on desktop and mobile; an optional TV as a shared screen.
**Genre:** cozy co-op life sim (simulation + puzzle + same-room multiplayer).
**Project Level:** brownfield and fairly far along: a working Go server and
Phaser client. Overall complexity is medium-high, driven by the new
Custodian systems.

**Existing stack:**

- **Server:** Go 1.25 workspace (server, datlib, datlint, world-generator,
  sprite-generator, dat-editor), authoritative at 15 frames a second.
  `coder/websocket`, protobuf, logrus, YAML data, `gopher-lua` for game
  modes.
- **Client:** Phaser 4 + Vite 8, protobufjs, with HTML UI drawn over the game.
- **Protocol:** shared `.proto` files (`make proto`).
- **Data and state:** game data as YAML in `server/dat`; maps are Tiled
  projects. Saved state is JSON files in `$GREYVAR_STATE_DIR`, written
  atomically (write to a temp file, then rename).

### Core Systems

| System | State | Complexity | GDD reference |
|---|---|---|---|
| Authoritative game loop (movement, collision, interactions, dialogs) | built | medium | Game Mechanics; Platform-Specific Details |
| Networking: WebSocket + protobuf, client-server | built | medium | Multiplayer; Technical Specifications |
| World: Tiled maps, 16 px grid, map transitions, interiors | built | medium | Level Design Framework |
| Rift generator + solver | built | high | Core Puzzle Mechanics |
| Workshop: machines (timer-based), depot, crafting, crops, upgrades | built | medium | Primary Mechanics |
| Economy: shops, bank, notice board, group projects | built | medium | Economic and Resource Loops |
| Saved state (JSON per file, per player and per world) | built, growing | medium | Persistence |
| Game modes: Lua sandbox, events, API, quests | built | medium | Sandbox vs. Scenario |
| UI system (one focus model, accessibility, settings) | built | medium | Controls and Input |
| Character rig and sprite pipeline | built | medium | Art Style |
| The live Custodian (LLM loop, status reports, changes) | new | high, novel | The Custodian; Epic 11 |
| Change checker (Core Design Rules, gifts, limits) | new | high, novel | The Custodian; Epic 11.6 |
| Story systems (story stage, world shard total, journal, relics, item descriptions, island variants, layout archive) | new | medium | Story Systems; Epic 5 |
| Saved rifts across restarts; parties (up to 4, lowest level) | new | medium | Level Structure; Epic 3 |
| TV shared screen (a view with no player character) | new | low-medium | Local Multiplayer UX; Epic 1 |
| First session | new | low | Epic 2 |

### Technical Requirements

- **Performance** (GDD assumptions, not yet measured): 60 FPS on desktop;
  30 FPS or better on a mid-range 2021 phone; 8 players in the hub; 2-16
  players per server; a rift is generated and solver-checked in under 2 s;
  under 10 s from opening the link to playing.
- **Networking:** online, server-authoritative, WebSocket over TLS. Players
  in the same room each use their own device; there's no split screen.
- **Custodian mode:** an LLM provider is required to start the server; at
  most 3 calls an hour (typically 2), one change per reply; reports hold
  summaries only (no player ids, names or free text); the Custodian sleeps
  when the LLM is unavailable.
- **Accessibility:** WCAG 2.2 AA, tested; keyboard, mouse, touch and gamepad.
- **Open source:** self-hosted. Hosts configure everything through data and
  environment.

### Complexity Drivers

**High complexity:**

- **The LLM director:** its output isn't predictable, but the game's
  guarantees must hold: every rift solvable, no dark patterns, never
  touching what players made, small gifts with no coins, story stage owned
  by the server.
- **The change checker:** turning "bound by the Core Design Rules" into
  checks a machine can run.
- **Saving rifts and LLM content across restarts:** today saved rifts live
  only in memory.

**Novel concepts:**

- An LLM as a slow game director on a hard call budget, whose output is
  limited to a fixed set of change types.
- A story stage driven by world progress, with LLM content allowed only
  inside the current stage.
- Rifts reusing layouts players solved earlier (Familiar Walls).

### Technical Risks

1. **Invalid or unsafe LLM output:** bad rifts, scripts that misbehave,
   lines that break the voice. Direction: typed change proposals, the
   solver, the checker, and dropping anything that fails.
2. **Cost and dependency on the provider:** the call budget and outages;
   each host chooses and pays for a provider.
3. **Hard to reproduce:** LLM changes need logging (request, response,
   accepted or rejected) to debug and replay.
4. **Prompt injection and privacy:** player-written text must never reach
   the prompt. The report contains counts and progress only.
5. **Generated scripts using too much:** CPU, memory or game state. The
   sandbox's time budget exists already; memory and API scope still need
   limits.
6. **Growing JSON state:** more files and bigger documents (layout archive,
   LLM content), and writes from several systems at once.
7. **Hosts' environments vary:** the setup has to work with no configuration
   beyond an LLM key.

---

## Engine & Framework

### Selected Engine

**Phaser 4.2.1** (client) + a **custom Go game server** (Go 1.25 workspace)

**Rationale:**

- **Browser-first:** desktop, mobile and TV with no install; joining is a
  link or a QR code.
- **Server-authoritative:** Phaser only draws the game and collects input.
  All rules live in Go, which lets hosts run different modes.
- **Already built:** the game loop, networking, UI system and tooling all
  work today.

### Project Initialization

None needed; it's an existing project. The dev loop: `air` in `server/` runs
the game server (HTTPS on :8443), and `vite` in `webclient/` serves the
client (:5173, serves `../res`, proxies the WebSocket to :8443).

### Engine-Provided Architecture

| Component | Solution | Notes |
|---|---|---|
| **Rendering** | Phaser 4 (WebGL), flat 2D top-down, 16 px grid | pixel art; art rules in `res/ART_RULES.md` |
| **Physics** | none from the engine | collision and movement are server-side, on a grid (Go) |
| **Audio** | Phaser sound | background music today; more in Epic 8 |
| **Input** | Phaser input + Greyvar's own input layer, and HTML UI with one focus model | keyboard, mouse, touch, gamepad |
| **Scene management** | Phaser scenes (Splash, Grid, Hud, Console) | the world arrives from the server as messages |
| **Build system** | Vite 8 (client), Go modules + `go.work` (server and tools), `make proto` | `air` rebuilds the server in development |
| **Networking** | WebSocket (`coder/websocket`) + protobuf (Go: `google.golang.org/protobuf`; JS: protobufjs) | shared `.proto` in `protocol/` |
| **Scripting** | `gopher-lua` sandbox for game modes | events, API, quests, time budget per call |
| **Data** | YAML in `server/dat`, Tiled maps, `datlib` loaders, `datlint` | hosts change rules through data |
| **State** | JSON files in `$GREYVAR_STATE_DIR`, atomic write | per player and per world |

### Remaining Architectural Decisions

1. **LLM integration:** how the server calls an LLM, whether it supports more
   than one provider, and how hosts configure it.
2. **The Custodian director:** scheduling (at most 3 calls an hour), what goes
   in the status report, the prompt and lore brief, and the outage ("sleep")
   behaviour.
3. **Change proposals:** what LLM output may contain (rift specs, events,
   lines, gifts) and in what format.
4. **The change checker:** the solver, the rule checks, gift caps,
   protection for what players made, and dropping failed changes.
5. **LLM scripts:** sandbox limits (memory, API scope) beyond today's time
   budget.
6. **Story stage service:** triggers from world progress, and who owns the
   state.
7. **Saved state:** whether to keep JSON files for the new state (saved
   rifts, layout archive, LLM content, journal, relics) or move to an
   embedded store.
8. **Saved rifts across restarts:** how a rift is written out, and how
   parties work.
9. **TV shared screen:** a client mode and a protocol role for a view with
   no player character.
10. **Story data:** item descriptions in item definitions, relics, journal
    entries.
11. **Logging and replay** of LLM changes.
12. **Testing the Custodian:** a fake LLM provider and deterministic tests.
13. **Protocol additions:** generic only (the TV spectator view, group
    progress, item descriptions). Custodian features use the existing
    generic tools: entities, dialogs, messages, inventory and map changes.

---

## Architectural Decisions

### Decision Summary

| # | Category | Decision | Version | Rationale |
|---|---|---|---|---|
| 1 | LLM integration | Go `Provider` interface with two adapters on `net/http`: OpenAI-compatible chat completions and Anthropic Messages | stdlib only | hosts choose their own provider, including free local models; no SDK dependencies |
| 2 | Change proposals | Typed JSON: a closed set of kinds (`rift`, `event`, `line`, `gift`), one change per reply | n/a | can be checked; anything unknown is rejected |
| 3 | Change checker | Deterministic Go validators per kind; a failure means drop and log | n/a | the GDD's guarantees are enforced in code, not left to the LLM |
| 4 | Saved state | JSON in `$GREYVAR_STATE_DIR`, one shared atomic-write helper, one file per item for growing collections | n/a | matches today's pattern; easy for hosts to inspect and back up |
| 5 | Mode shape | Custodian = Lua mode (`server/dat/modes/custodian`) + a Go director service the mode turns on | gopher-lua 1.1.2 | story stays in data; safety stays in Go |
| 6 | Saved rifts | Save the Spec, seed and generator version plus what changed; regenerate on load | n/a | small files; the layout archive is a list of Specs |
| 7 | TV screen | Same web client with a TV view; joins as a spectator; the server sends a group-progress message | n/a | one client and one protocol |
| 8 | LLM log | JSONL log of every call, plus a replay tool | n/a | debugging, tests, accountability |
| 9 | LLM scripts | Each event gets its own Lua state with a restricted API, the existing 200 ms budget, a size cap, a cap on active events, and an expiry | gopher-lua | can't touch what players made or the core primitives |
| 10 | Testing | Fake provider, logged replies as test fixtures, fixed seeds, no network in tests | n/a | Custodian tests are deterministic |
| 11 | Configuration | Environment variables; a Custodian server refuses to start without a provider configured | n/a | the existing `GREYVAR_*` convention |
| 12 | Story data | `description:` on item definitions (a generic core feature); relics are items in a `relic` category; the journal is a list of entry ids in the mode's per-player state, shown through a dialog | datlint | data-driven, lint-checked, no Custodian-specific client code |
| 13 | Mode-agnostic client and protocol | No mode-specific messages or client code. Modes, the Custodian included, work only through generic tools: entities (Jiles is an NPC), dialogs (the disclosure on first join, the journal, Ivan), messages (Custodian lines), inventory (gifts), map changes (island variants, events) | n/a | other modes have no Custodian; the client stays one generic game client |
| - | State management (existing) | Server-authoritative Go state per subsystem (`frame_*.go`), one 15 Hz loop; the client mirrors state from messages | - | unchanged |
| - | Asset loading (existing) | Unchanged; the client loads `res/` through Vite | Vite 8.2.1 | unchanged |

**No new dependencies.** Everything new uses the Go standard library and the
existing gopher-lua.

### State Management

**Approach:** unchanged. The server owns all state, in Go per subsystem,
advanced by one loop at 15 frames a second. Clients send intentions and draw
what the server sends. The Custodian director runs **outside the frame
loop**: LLM calls are asynchronous, and accepted changes are applied on the
next frame through the same paths as everything else.

### Data Persistence

**Save System:** JSON files on the server, in `$GREYVAR_STATE_DIR`.

- **One helper:** `writeJSONAtomic(path, v)` (write to a temp file, then
  rename) replaces the 8 copies of that code today.
- **New files:**
  - `rifts/<id>.json`: saved rifts (Spec + seed + generator version + what
    changed).
  - `custodian/state.json`: call budget, active events, gifts given today,
    sleep state.
  - `custodian/archive.json`: the layout archive, as Specs of solved rifts.
  - `custodian/log.jsonl`: the LLM log, rotated at 10 MB.
- **The mode's saved state** (existing API): the story stage and the world
  total of shards studied. The mode pushes the stage to the director with
  `custodian.set_stage(n)`; the director keeps a read-only copy.
- **Per player**, in the mode's per-player saved state (existing API):
  disclosure seen, journal entry ids, relics found.

**Restoring a rift:** regenerate it from the Spec and seed, then apply what
changed. If the generator version differs, rebuild the rift fresh and return
its loaded items. Nothing is lost, and failure is never forced.

### Asset Management

**Loading Strategy:** unchanged. New art (Jiles, relics, old-world props, the
coin's mark, island variants) follows the existing pipelines and art rules.

### The Custodian (LLM)

- **Provider:** `Provider.Complete(ctx, Request) (Response, error)`.
  Adapters: `openai` (chat completions, JSON response format where the
  service supports it) and `anthropic` (Messages). 60 s timeout and one
  retry. A failure puts the Custodian to **sleep** until its next slot.
- **Director:**
  - **Call budget:** at most 3 calls an hour, kept as a count over a rolling
    hour.
  - **When it calls:** on a slow timer (about every 25 minutes), or earlier
    on notable events (story stage changes, many abandoned rifts), always
    within the budget.
- **Snapshot:** before each call, the director takes a snapshot on the game
  loop (report data + checker state: gifts given today, active events). The
  checker checks against the snapshot only; on apply, `Applier` re-checks
  caps against live state and drops the change if anything has changed.
- **Report:** counts and progress only: world progress, story stage, and
  per-player *anonymous* counters (time in rifts, abandoned rifts, journal
  progress) under **aliases for each call** (`P1...Pn`). The director maps
  aliases back to server names; the alias table is never sent or logged.
  No ids, names or text players typed, so nothing players write can be
  injected into the prompt.
- **Prompt:** the system part holds the voice spec, the lore brief, the
  current stage, the rules and the JSON schema; the user part is the report.
  The prompt has a version, which is logged.
- **Proposal kinds and their checks:**

| Kind | Contents | Check |
|---|---|---|
| `rift` | Spec fields (level, rooms, locks, decoys, timer slack, dark rooms); the **server** picks the seed | generate + `Solve()`; must be solvable |
| `event` | Lua source (<= 4 KB), parameters, duration (<= 24 h) | parses; uses only the event API; dry run against a stub API; at most 3 active events |
| `line` | Custodian text (<= 200 chars), allowed slots | length; slots from an allow-list; banned patterns (urgency, FOMO, streaks, the Refusers, URLs) |
| `gift` | player alias + item + count | common items only (from data); never coins; cap per player per day (data, tuned in Epic 4) |

- **Event API (restricted):** decoration, messages, timers and world flavour.
  **No writes** to inventories (gifts go only through `gift`), machines,
  crops, the depot or group projects.

### Mode-Agnostic Client and Protocol

The client and protocol know nothing about the Custodian. Every Custodian
feature maps onto a generic tool any mode can use:

| Custodian feature | Generic tool |
|---|---|
| Jiles | an NPC entity with a dialog |
| The disclosure on first join | a dialog the mode shows on `player_join` |
| Custodian lines, rift messages | player messages and dialogs |
| The lore journal | a dialog built from the player's entries |
| Relics, gifts | items and the inventory |
| Island variants, events | map changes and entities |
| The Custodian sleeping | Jiles's dialog and state |

New generic features (any mode may use them): **item descriptions**, the
**TV spectator view** and **group progress**.

### TV Screen

The web client opened with `?view=tv` joins as a **spectator**: no player
character, and not counted as a player. The server sends a `GroupProgress`
message whenever something changes (objective, projects, recent
achievements, join link), and the client draws a view-only layout that
cycles on its own.

### Configuration

- `GREYVAR_GAME_MODE=custodian`
- `GREYVAR_LLM_PROVIDER`: `openai` or `anthropic`
- `GREYVAR_LLM_URL`, `GREYVAR_LLM_MODEL`
- `GREYVAR_LLM_API_KEY`, or `GREYVAR_LLM_API_KEY_FILE` to read the key from a
  file

A Custodian server checks this configuration at start and refuses to start
without it.

### Architecture Decision Records

- **ADR-1: Typed proposals, not free-form Lua.** The LLM chooses *what* to
  change from a fixed menu; Go decides whether it's allowed. Lua appears only
  inside `event`, under its own restricted API. Rejected: Lua for
  everything, because it can't be checked.
- **ADR-2: No reviewer LLM.** The checks are deterministic, testable, and
  cost nothing from the call budget. Tone is covered by the voice spec in the
  prompt plus the banned patterns. Revisit if lines drift in playtests.
- **ADR-3: JSON files stay.** Servers are small (2-16 players); hosts can
  read and back up the files. Revisit if a single file goes past about 5 MB,
  or if writes start contending.
- **ADR-4: Saved rifts store the Spec plus changes.** Generation is
  deterministic from Spec and seed, so this one format covers saved rifts,
  LLM rifts and the layout archive.
- **ADR-5: The Custodian lives in a Lua mode plus a Go service.** Content
  changes without recompiling; the guarantees live where they can be tested.

---

## Cross-cutting Concerns

These patterns apply to ALL systems and must be followed by every
implementation.

### Error Handling

**Strategy:** Go errors as return values, handled at the subsystem boundary.
**Nothing stops the game.** A failing system logs, degrades, and the frame
loop carries on.

**Error Levels:**

- **Fatal at start only:** configuration that makes the server unusable,
  such as a Custodian server with no LLM provider configured, or unreadable
  game data. The server refuses to start, with a clear message.
- **Recoverable:** the subsystem logs a warning and falls back to safe
  behaviour: an unreadable state file is kept aside as `<file>.bad` and
  defaults are used; a Lua error is caught per handler (today's behaviour);
  an LLM failure puts the Custodian to sleep; a rejected proposal is dropped
  and logged.
- **Player-visible:** only through the game's own voice: a refused action
  gets a message ("The causeway isn't rebuilt yet"), and the sleeping
  Custodian shows as "Jiles is resting". No stack traces or error codes
  reach players.

**Example:**

```go
change, err := checker.Check(proposal)
if err != nil {
    log.WithFields(log.Fields{"kind": proposal.Kind, "reason": err}).Warn("custodian: proposal rejected")
    custodianLog.Record(call, proposal, err) // JSONL: dropped
    return // the game carries on unchanged
}
```

### Logging

**Format:** logrus (existing), with structured fields through `WithFields`.
**Destination:** standard output (hosts capture it), plus the Custodian's own
`custodian/log.jsonl` for LLM calls.

**Log Levels:**

- **Error:** something broke that a host should fix (a state file can't be
  written).
- **Warn:** something unexpected was handled (a bad save file was set aside,
  a proposal was rejected, the LLM timed out).
- **Info:** milestones (start, mode loaded, a player joined or left, the
  story stage changed, a change was applied, the Custodian slept or woke).
- **Debug:** detail for diagnosis, off by default; never inside the
  per-frame loop unless guarded.

**Rules:** messages are prefixed with their subsystem (`custodian:`,
`rifts:`); players appear only as their server name (`p-<id>`); **never log
API keys or the full prompt** (the JSONL log stores the prompt *version* and
the report, not the system prompt).

**Example:**

```go
log.WithFields(log.Fields{"stage": 2, "trigger": "rift_depth"}).Info("custodian: story stage advanced")
```

### Configuration

**Approach:** three layers, as today.

| Type | Where | Examples |
|---|---|---|
| **Server and host settings** | environment variables `GREYVAR_*` | state dir, game mode, LLM provider, URL, model, key or key file |
| **Game rules and balance** | YAML in `server/dat` (lint-checked by datlint) | machines, shops, recipes, unlocks, requests; new: `custodian.yml` (call budget, timer, event limits, gift caps, allowed gift items, banned line patterns) |
| **Mode content** | `server/dat/modes/custodian/` (Lua + data) | story stage triggers, Jiles's lines, the lore brief, the voice spec, prompt templates |
| **Player settings** | the browser, per device (existing) | text size, contrast, motion, music |

Game code must not hard-code a number that GDD tuning could change. It goes
in YAML.

### Event System

**Pattern:** the existing core event bus (`events.go`): string-named events
that Go listeners and the mode's Lua handlers hear, run **synchronously** on
the game loop. Events never change what the core does, except `interact`.

**Event Naming:** lower snake case, `noun_verb` past tense (`rift_cleared`,
`item_gained`).

**New core events (generic only):** `shards_studied` (a player studied Count
shards). `item_gained` and `item_lost` gain a **Cause** field (rift,
machine, shop, gift, request, craft, ...). Relics are items, so `item_gained` covers them. The Custodian's own
signals (stage changed, a change applied, sleeping or waking) are **not core
events**: they stay inside the mode (the Lua mode's state and the Go
director's own hooks).

**New Lua API (server-side, generic):** `disconnect(player, message)` (a
player who declines the disclosure can leave) and `progress()` (world
progress: deepest rift, projects, shard total).

**Async work** (LLM calls) never runs on the bus: the director gets its
result off the loop and applies it on the next frame.

**Example:**

```go
s.events.raise("shards_studied", eventArgs{"Player": rp, "Count": 3})
```

### Debug Tools

**Available Tools:**

- **No Custodian commands in the client console.** The console and cheats
  stay as they are.
- **Server-side only:**
  - **Logs:** logrus output, plus `custodian/log.jsonl`.
  - **Debug HTTP API:** a generic read-only *mode status* endpoint. Any mode
    can publish its status there; the Custodian publishes its budget, sleep
    state, stage and active events.
  - **Offline replay tool:** a server-side command that runs `log.jsonl`
    through the checker.
  - **Fake provider:** `GREYVAR_LLM_PROVIDER=fake`, for development and tests
    only.
  - **Economy log:** a generic `economy.jsonl` writer listening to
    `item_gained`, `item_lost` and coin spends (with Cause), off by default,
    on with `GREYVAR_ECONOMY_LOG=1`. For Epic 4 tuning.

**Activation:** unchanged; cheats and debug use today's gating. The fake
provider and the replay tool are development and testing tools only.

---

## Project Structure

### Organization Pattern

**Pattern:** domain-driven monorepo, as today. Each top-level directory is
one program or shared library, tied together by `go.work`. Inside the
server, one file per subsystem (`frame_*.go`, `lua_*.go`, `machines.go`...),
with tests beside them.

**Rationale:** server, client, protocol, data and tools change together, and
one repository keeps them in step. Adding packages for new domains keeps the
subsystems independent.

### Directory Structure

New items are marked ★.

```
greyvar/
├── server/                      # Go game server (authoritative)
│   ├── main.go
│   ├── cmd/
│   │   └── custodian-replay/ ★  # re-check a custodian log.jsonl offline
│   ├── pkg/
│   │   ├── greyvarserver/       # core game: one file per subsystem + _test.go
│   │   │   ├── state_json.go ★  # writeJSONAtomic (replaces 8 copies)
│   │   │   ├── rift_save.go ★   # saved rifts: Spec + seed + version + changes
│   │   │   ├── spectator.go ★   # TV spectator view, group progress
│   │   │   ├── lua_progress.go ★ # generic Lua API: progress(), disconnect()
│   │   │   └── lua_custodian.go ★ # Lua binding that turns the director on
│   │   ├── llm/ ★               # generic LLM client: Provider, openai, anthropic, fake
│   │   ├── custodian/ ★         # director, report, proposals, checker, event sandbox, log
│   │   └── worlds/
│   ├── dat/                     # game data (YAML, Tiled), lint-checked
│   │   ├── itemdefs/            # + description: ★, relic items ★
│   │   ├── custodian.yml ★      # budget, timer, limits, gift caps and items, banned patterns
│   │   └── modes/
│   │       ├── island_tour/  rift_trials/
│   │       └── custodian/ ★     # main.lua, mode.yml, story stages, Jiles, lore brief, voice spec, prompts
│   └── state/                   # $GREYVAR_STATE_DIR in development (+ rifts/ ★, custodian/ ★)
├── webclient/                   # Phaser 4 + Vite client (mode-agnostic)
│   └── js/                      # scenes/, ui/, menu/, hud/, gen/ (protobuf)
│       └── tv/ ★                # TV spectator layout (?view=tv)
├── protocol/                    # shared .proto (+ spectator join, GroupProgress, item descriptions ★)
├── world-generator/             # pkg/puzzlegen (rift generator + solver), pkg/gridgen, cmd/worldgen
├── datlib/  datlint/            # shared data loaders; data linter (+ custodian.yml, descriptions ★)
├── dat-editor/                  # data editor (Go service + Vue frontend)
├── sprite-generator/            # sprite/rig tooling
├── res/                         # art, sound, fonts, Tiled project; ART_RULES.md, UI_RULES.md
├── site/                        # GitHub Pages
├── _bmad/  _bmad-output/        # BMAD config; GDD, narrative, architecture
└── go.work  Makefile
```

### System Location Mapping

| System | Location | Responsibility |
|---|---|---|
| Game loop, rules, primitives | `server/pkg/greyvarserver` | authoritative state at 15 Hz; one file per subsystem |
| Event bus | `greyvarserver/events.go` | synchronous, string-named events (+ `shards_studied`) |
| Game modes (Lua) | `greyvarserver/modes.go`, `lua_*.go`; content in `server/dat/modes/<name>` | sandbox, API, quests; `mode.yml` `core:` switches the core reads (e.g. `shared_depot: false`), contents deferred to Epic 7 |
| Rift parties | existing `greyvarserver/rifts.go`, `rift_entry.go` | at most 4 players; level = the lowest best level in the party; enforced on entry |
| Economy log | `greyvarserver/economy_log.go` → `state/economy.jsonl` | generic; off by default (`GREYVAR_ECONOMY_LOG=1`) |
| Saved state helper | `greyvarserver/state_json.go` | the one atomic JSON writer |
| Saved rifts | `greyvarserver/rift_save.go` → `state/rifts/<id>.json` | save and restore through the generator |
| TV spectator | `greyvarserver/spectator.go`; `webclient/js/tv/` | spectator join; group progress |
| Generic LLM client | `server/pkg/llm` | `Provider`; `openai`, `anthropic`, `fake` adapters; no game knowledge |
| Custodian director | `server/pkg/custodian` | schedule and budget, report, prompt, proposal parsing, checker, event sandbox, gifts, log |
| Custodian content | `server/dat/modes/custodian` | story stages, Jiles, lines, lore brief, voice spec, prompt templates |
| Custodian settings | `server/dat/custodian.yml` | numbers and lists the checker uses |
| Rift generation + solving | `world-generator/pkg/puzzlegen` | `Generate`, `Solve`; used by rifts and by the checker |
| Protocol | `protocol/*.proto` → `make proto` | generic messages only |
| Client | `webclient/js` | draws, collects input; knows no modes |
| Data loading and lint | `datlib`, `datlint` | YAML loaders; checks the new fields |
| Replay tool | `server/cmd/custodian-replay` | offline checker run over a log |

**Dependency rule:** `custodian` imports `llm` and `puzzlegen`.
`greyvarserver` imports `custodian`, connected only through
`lua_custodian.go` and a small interface. `llm` imports nothing from the
game.

### Naming Conventions

**Files:**

- Go: lower snake case, grouped by subsystem prefix (`frame_collision.go`,
  `lua_world.go`); tests are `<file>_test.go` beside the file.
- JS: modules and classes in PascalCase (`GameState.js`, `MenuSystem.js`),
  helpers in camelCase (`cameraMode.js`); tests are `<file>.test.js` beside
  the file.
- Data: lower snake case YAML (`machines.yml`, `deposit_*.yml`); a mode is a
  directory with `main.lua` + `mode.yml`.
- Assets: lower snake case (`plaza/planter.png`); follow `res/ART_RULES.md`.

**Code Elements:**

- Go: standard Go: exported names in PascalCase, unexported in camelCase, no
  underscores; package names one lower-case word (`llm`, `custodian`).
- JS: classes in PascalCase, functions and variables in camelCase, constants
  in UPPER_SNAKE.
- Lua: snake case functions (`on_player_join`).

**Game-Specific:**

- Events: lower snake case, `noun_verb` past tense (`rift_cleared`).
- Item ids: lower snake case (`rift_coin`, `iron_ingot`); relics
  `relic_<name>`.
- Environment variables: `GREYVAR_<AREA>_<NAME>` (`GREYVAR_LLM_MODEL`).
- Proposal kinds: lower case single words (`rift`, `event`, `line`, `gift`).

---

## Implementation Patterns

These patterns ensure consistent implementation across all AI agents. Go
names in the examples are illustrative; the Lua calls match the existing API.

### Novel Patterns

#### 1. Propose → Check → Apply (the Custodian director)

**Purpose:** let a non-deterministic LLM change the game without ever
breaking the GDD's guarantees.

**Components:** `llm.Provider`; `custodian.Director` (schedule, budget);
`custodian.Report` (builds the status report); `custodian.Parse` (JSON into
a typed `Proposal`); `custodian.Checker` (one validator per kind);
`custodian.Log` (JSONL); `Applier` (an interface `greyvarserver` implements).

**Data Flow:**

```
timer/notable event ─▶ Director (budget ok?) ─▶ Report ─▶ Provider (off the game loop)
      ─▶ Parse ─▶ Checker ─┬─ fail ─▶ Log(dropped) ─▶ done
                           └─ ok ───▶ queue ─▶ next frame: Applier.Apply ─▶ Log(applied)
```

**Rules:** the director never touches game state; only `Applier` does, on
the game loop, through the same paths as player actions. One proposal per
call; an unknown kind or extra fields means reject. Every call is logged,
whatever the outcome. On a provider error the Custodian sleeps until its
next slot.

**Implementation Guide:**

```go
type Applier interface { // implemented by greyvarserver, faked in tests
    SpawnRift(spec puzzlegen.Spec) error
    StartEvent(src string, params map[string]any, d time.Duration) error
    SayLine(slot, text string) error
    Gift(player string, item string, count int) error
}

func (d *Director) handle(reply llm.Response) {
    p, err := Parse(reply.Text)
    if err == nil { err = d.checker.Check(p, d.state) }
    d.log.Record(d.call, p, err)
    if err != nil { return }
    d.queue <- p // applied on the next frame
}
```

**Usage:** every Custodian change. No other code path may let LLM output
reach the game.

#### 2. Story Stage from World Progress

**Purpose:** move the story on from shared progress only; the LLM only adds
content inside the current stage.

**Components:** the Custodian Lua mode (owns the stage, in mode state); the
generic `progress()` API; core events (`rift_cleared`, `shards_studied`,
group projects).

**Data Flow:** a core event → the mode recomputes world progress → if a
trigger is met, the stage goes up by one (never down) → the mode updates
Jiles, Ivan's notes and map variants → the director reads the stage for its
next report.

**Implementation Guide:**

```lua
function on_rift_cleared(e)
  local p = greyvar.progress()            -- deepest rift, projects, shards
  if state.stage == 2 and p.deepest_rift >= STAGES[3].rift then
    state.stage = 3; apply_stage(3)       -- map variants, notes, Jiles
  end
end
```

**Usage:** every story beat. Never a timer, and never LLM output.

#### 3. Spec-Based Rift Persistence

**Purpose:** one format for saved rifts, LLM rifts and the Familiar Walls
archive.

**Format:** `{spec, seed, genVersion, delta}`, where `delta` is levers,
blocks, doors, carts, players inside and loaded items.

**Restore:** `Generate(spec, seed)` → apply `delta`. If `genVersion` doesn't
match, rebuild fresh and return loaded items.

**Archive:** on `rift_cleared`, append `{spec, seed}` to
`custodian/archive.json`. A Familiar Walls rift reuses an archived Spec with
a new seed or the same layout, and is solver-checked again.

#### 4. Mode-Agnostic Effects

**Purpose:** keep the client and protocol free of mode code.

**Rule:** a mode feature must be expressible with entities, dialogs,
messages, inventory and map changes. If it can't be, add a **generic** core
primitive that any mode could use, then use that. Never a mode-specific
message.

### Communication Patterns

**Pattern:** inside the server, subsystems hang off one server struct and
call each other directly; cross-cutting reactions go through the **event
bus**, synchronously on the game loop. Between packages: small interfaces
(`Applier`, `Provider`), never imports back into `greyvarserver`. Server to
client: protobuf messages only.

**Example:**

```go
s.events.raise("shards_studied", eventArgs{"Player": rp, "Count": n}) // listeners: modes, director
```

### Entity Patterns

**Creation:** data-defined. Entity types live in `server/dat/entdefs/*.yml`,
and maps or modes place instances. The server spawns them, and clients only
draw them. Jiles, relic spots, old-world props and LLM event decorations all
come from entdefs.

**Example:**

```lua
greyvar.spawn{type = "jiles", world = "isleOfStarting", grid = "1.1", x = 7, y = 5}
```

### State Patterns

**Pattern:** named entity states plus subsystem structs. Interactive entities
(levers, doors, carts) have a string `state` that changes through the core,
and raises `entity_state`. Subsystems (machines, depot, rifts, the director)
keep their own Go struct and save it with `writeJSONAtomic`. Time-based
production is calculated from timestamps (machines, crops, budget windows),
never counted per frame.

**Example:**

```go
s.setEntityState(door, "open") // raises entity_state{Old:"closed"}
```

### Data Patterns

**Access:** game data is loaded once at start through `datlib` and treated
as read-only, reloaded by `world-reload` or a restart. Saved state is read at
start and written on change, each subsystem with its own file. No direct
file reads in gameplay code.

**Example:**

```go
defs := s.data.Items             // loaded via datlib
cfg  := s.data.Custodian         // custodian.yml: caps, limits, banned patterns
```

### Consistency Rules

| Pattern | Convention | Enforcement |
|---|---|---|
| State writes | only `writeJSONAtomic` | review; a CI grep for `os.WriteFile` in `greyvarserver` |
| LLM output | only through Propose → Check → Apply | `custodian` is the only package importing `llm`; tests |
| Mode features | generic tools only; no mode-specific protocol | `.proto` review; the client has no mode names |
| Numbers | tunables in YAML, not code | datlint; review |
| Events | `noun_verb` past tense, documented in `events.go` | review |
| Tests | beside the file, deterministic (fake provider, fixed seeds, temp state dir) | `go test ./...`, `vitest run` |
| Design rules | new content is checked against the GDD's Core Design Rules | CLAUDE.md; review |

---

## Architecture Validation

### Validation Summary

| Check | Result | Notes |
|---|---|---|
| Decision Compatibility | pass | after fixes 1-2: the director checks against snapshots taken on the game loop; the mode pushes the story stage to the director |
| GDD Coverage | pass | after fixes 3-4: per-call player aliases for gifts; generic economy log with a Cause on item events |
| Pattern Completeness | pass | entity creation, communication, state, errors, data, events |
| Epic Mapping | pass | after fixes 5-6: party rules in rifts.go/rift_entry.go; `mode.yml` `core:` switches (contents deferred to Epic 7) |
| Document Completeness | pass | engine and versions, decisions, structure, cross-cutting, patterns, naming; no placeholders |

### Coverage Report

**Systems Covered:** 16/16 (Project Context core systems)
**Epics Mapped:** 11/11
**Patterns Defined:** 4 novel + 5 standard + consistency rules
**Decisions Made:** 13 (plus 2 existing recorded)

### Issues Resolved

1. Director state off the game loop: snapshots, re-check on apply.
2. Story stage to Go: `custodian.set_stage(n)` from the mode.
3. Gift targeting with an anonymous report: per-call aliases.
4. Economy data for Epic 4: generic economy log, Cause on item events.
5. Party rules placed in the existing rift code.
6. Per-mode core rules: `mode.yml` `core:` switches, contents deferred.

### Validation Date

2026-11-22

---

## Development Environment

### Prerequisites

- Go 1.25 or newer (workspace in `go.work`)
- Node.js and npm (for `webclient/`, `protocol/`)
- `buf` (protobuf generation, `make proto`)
- `air` (server live rebuild in development)
- Python 3 (art and map tools in `res/tools/`)
- For Custodian mode: an LLM provider (a hosted API key, or a local
  OpenAI-compatible runner); in development, `GREYVAR_LLM_PROVIDER=fake`

### AI Tooling (MCP Servers)

No engine-specific MCP servers were selected. Context7 (`upstash/context7`)
can be added later for current Phaser, Vite and Go library documentation.

### Setup Commands

```bash
make proto                      # generate protobuf code for server and client
make -C server certs            # local TLS certificates (first time)
cd server && air                # game server, https :8443
cd webclient && npm install && npx vite   # client, :5173
make test                       # sprites check + Go tests (sprite-generator, datlib, server)
cd webclient && npm test        # client tests (vitest)
```

Custodian mode in development:

```bash
GREYVAR_GAME_MODE=custodian GREYVAR_LLM_PROVIDER=fake air
```

### First Steps

1. Add `writeJSONAtomic` and move the 8 existing writers to it (no
   behaviour change).
2. Add the generic pieces: `Cause` on item events, `shards_studied`,
   `progress()` and `disconnect()` in Lua, item descriptions.
3. Build `server/pkg/llm` with the fake provider and its tests.
4. Build `server/pkg/custodian` (Propose → Check → Apply) against the fake
   provider, then the Custodian Lua mode.
