---
stepsCompleted: [1, 2]
step3Progress: "epics 1-2 written; epics 3-11 to do"
inputDocuments:
  - _bmad-output/planning-artifacts/gdds/gdd-Greyvar-2026-11-21/gdd.md
  - _bmad-output/game-architecture.md
  - _bmad-output/planning-artifacts/gdds/gdd-Greyvar-2026-11-21/epics.md
  - beads (open issues greyvar-1tv, greyvar-28v, greyvar-9g1, greyvar-eeo, greyvar-yrq)
tracking: 'beads: each epic is a parent bead, each story a child bead'
---

# Greyvar: Custodian mode - Epic Breakdown

## Overview

This document provides the complete epic and story breakdown for Greyvar's
Custodian mode, decomposing the requirements from the GDD and the
Architecture into implementable stories. The GDD describes a largely built
game: requirements here cover **only work that is not built yet**; built
features are the baseline.

## Requirements Inventory

### Functional Requirements

**TV shared screen**
FR1: A browser opened with the TV view joins a server as a spectator: no player character, not counted as a player.
FR2: The TV view shows the server's Join QR code, scannable from across a room.
FR3: The TV view shows group progress only: the shared current objective, group-project progress and recent group achievements; no per-player ranking.
FR4: The TV view is view-only and cycles through its panels on its own.

**First session**
FR5: A new player gets a guided first session: movement, Use, the portal and the first rift, without blocking text; a first reward within the first few minutes and a first machine within the first session.
FR6: A returning player is shown what happened while they were away (machine output, requests).
FR7: An NPC dialog option can start the next puzzle (bead greyvar-1tv).

**Rifts and parties**
FR8: Saved rifts survive a server restart.
FR9: A saved rift waits until it is cleared or abandoned; it never expires.
FR10: A rift party has at most 4 players.
FR11: A party rift's level is the lowest best rift level in the party.
FR12: Players in a rift can see who is in the party and where they are.

**Economy**
FR13: The server can record economy events (items and coins gained, lost and spent, with their cause); off by default.
FR14: Players can withdraw banked coins from Herman.
FR15: Prices, rates and payouts are tuned from playtests so machines plus requests don't out-earn rifts.

**Custodian story systems**
FR16: The Custodian mode holds a story stage that moves only with shared world progress (deepest rift cleared by anyone, group projects, first machine, world shards studied) and never goes down; beats 1-2 are per player; the story never unlocks mechanics.
FR17: In Custodian mode, Ivan's notes unlock from the world total of shards studied; any player can read a note once the world has unlocked it.
FR18: Every item has a one-line description, shown in the inventory (a generic feature for every mode).
FR19: About 10 old-world relics can be found rarely while gathering or in set spots; Ivan identifies each one; his relic collection is displayed in his house.
FR20: A lore journal, shown through a dialog, lists the player's found item descriptions, relics and read notes, and never hints at what is missing.
FR21: Jiles, the Custodian's little robot, is an NPC with welcome and rift-message lines in the Custodian's voice.
FR22: On first joining a Custodian server, a player sees the Custodian's first words and the LLM disclosure, once per player; a player who declines leaves.
FR23: At rift-depth milestones the island changes (more beautiful, tidier, more enclosed) without ever blocking a route needed for play.
FR24: Familiar Walls: a later rift or area reuses a layout the players solved earlier, solver-checked again.
FR25: The coin's mark appears on the portal, in rifts, on Jiles and in island stonework.
FR26: Old-world fragment props (concrete, a road sign, rusted metal) appear at the island's edges, under cliffs and in the Southern Reach's sand.

**New regions and tier 3**
FR27: A visible barrier marks 1.1's south edge.
FR28: A new region of the island (or an islet reached from it) opens through a group project whose materials are makeable before it opens.
FR29: Tier 3 resources (crystal veins, gold, rare woods) and what they make.
FR30: Fire hazards block a path or deposit until put out with water and never damage anything (bead greyvar-28v).

**Game modes for hosts**
FR31: A mode can turn named core rules on or off through `mode.yml` (e.g. the shared depot); one mode per server, chosen by the host.
FR32: A second full game mode.

**Audio**
FR33: Music per place (cozy island themes, sparse rift tones).
FR34: Sounds for actions (gather, craft, lever, door, rift clear).
FR35: The portal's hum, heard in the plaza and in every rift.

**Accessibility**
FR36: Players can remap keys.

**The live Custodian**
FR37: A Custodian server needs an LLM provider configured and refuses to start without one.
FR38: The director calls the LLM at most 3 times per hour (typically 2), on a slow timer or earlier on notable events, with one change per reply.
FR39: Each call sends a status report of anonymous counters and progress under per-call aliases; no player ids, names or player-written text.
FR40: The LLM may propose only typed changes (`rift`, `event`, `line`, `gift`); anything else is rejected.
FR41: Rift proposals use generator parameters only; the server picks the seed; every one is solver-checked; any level is allowed.
FR42: Event proposals run in their own sandbox with a restricted API, at most 4 KB of script, at most 24 h, at most 3 active, after a dry run; they never block a rift's exit.
FR43: Line proposals are at most 200 characters, story hints only (never puzzle hints), free of banned patterns (urgency, FOMO, streaks, the Refusers, URLs), and never islanders' or Ivan's lines.
FR44: Gift proposals give only common items, never coins, within a cap per player per day.
FR45: The Custodian never touches player-made things (machines, crops, the depot, group projects).
FR46: The Custodian offers more comfort to frustrated players and more challenge to content ones.
FR47: When the LLM is unavailable, the Custodian sleeps: play goes on, and Jiles is "resting".
FR48: Every LLM call is logged (report, prompt version, reply, check result, outcome), and an offline tool can replay the log through the checker.
FR49: A generic read-only mode-status endpoint in the debug API, which the Custodian uses for its budget, sleep state, stage and active events.

**Hosting and content docs**
FR50: A hosting guide (run, configure, join from other devices).
FR51: A content authoring guide (maps, NPCs, items, recipes, requests).
FR52: A game-mode authoring guide with examples.
FR53: A Custodian setup guide: LLM provider configuration and cost notice.

### NonFunctional Requirements

NFR1: 60 FPS on desktop browsers and 30 FPS or better on a mid-range 2021 phone, over 10 minutes in the hub with 8 players [GDD assumption].
NFR2: Rift generation and solving take under 2 s and never run on the frame loop (bead greyvar-yrq).
NFR3: Under 10 s from opening the link to playing on a home connection.
NFR4: 2-16 players per server.
NFR5: Every new UI meets WCAG 2.2 AA (4.5:1 text, 3:1 controls and focus), text at 16 px or more, touch targets of 44 px or more, no state shown by colour alone, screen-reader names, roles and values, and reduced motion; it follows `res/UI_RULES.md`.
NFR6: Every new action works by keyboard, mouse, touch and gamepad.
NFR7: The server stays authoritative; clients only draw and send intentions.
NFR8: No forced failure: zero unsolvable rifts, LLM-made ones included.
NFR9: No player items or progress lost across a server restart.
NFR10: No personal data in LLM reports; API keys and the full system prompt are never logged.
NFR11: An LLM outage or error never stops or stalls play.
NFR12: The client and protocol stay mode-agnostic: no mode-specific messages or client code.
NFR13: Tests are deterministic: fake LLM provider, fixed seeds, temporary state dir, no network.
NFR14: All new content follows the GDD's Core Design Rules, and deliberate breaks are noted.
NFR15: All new art follows `res/ART_RULES.md` and passes `res/tools/artcheck.py`.
NFR16: Text lives in data files, English only, LLM lines included.
NFR17: Accessibility is verified with real assistive technology (a screen-reader pass) and a colour-blind check of the world art.

### Additional Requirements

From the Architecture (brownfield, so no starter template; Epic 1 Story 1 is not a project set-up):

- AR1: `writeJSONAtomic` replaces the 8 copies of temp-file-then-rename code; it is the only way to write state.
- AR2: Generic core additions: a `Cause` on `item_gained` and `item_lost`; a new `shards_studied` event; Lua `progress()` and `disconnect(player, message)`; an item `description:` field and its protocol field.
- AR3: New packages `server/pkg/llm` (Provider; `openai`, `anthropic`, `fake`) and `server/pkg/custodian`. `custodian` is the only importer of `llm`; `greyvarserver` connects only through `lua_custodian.go` and the `Applier` interface.
- AR4: Propose → Check → Apply: a snapshot on the game loop before each call, checks against the snapshot, a re-check on apply, and changes applied on the next frame.
- AR5: Settings in `server/dat/custodian.yml` (lint-checked by datlint); content in `server/dat/modes/custodian/`; the mode pushes the stage with `custodian.set_stage(n)`.
- AR6: Environment configuration: `GREYVAR_GAME_MODE`, `GREYVAR_LLM_PROVIDER`, `GREYVAR_LLM_URL`, `GREYVAR_LLM_MODEL`, `GREYVAR_LLM_API_KEY` or `GREYVAR_LLM_API_KEY_FILE`.
- AR7: Rift saves as `{spec, seed, genVersion, delta}` in `state/rifts/<id>.json`; on a generator version mismatch, rebuild fresh and return loaded items.
- AR8: Protocol: a spectator join and a `GroupProgress` message (generic).
- AR9: `economy.jsonl`, turned on with `GREYVAR_ECONOMY_LOG=1`.
- AR10: A `core:` block in `mode.yml` with named switches the core reads.
- AR11: `server/cmd/custodian-replay`.
- AR12: Consistency rules: a CI grep for `os.WriteFile` in `greyvarserver`; tunables in YAML; events named `noun_verb` past tense and documented in `events.go`.
- Existing beads with no epic: greyvar-eeo (art review of workshop pieces) and greyvar-9g1 (water rendering bug) stay standalone.

### UX Design Requirements

None: there is no UX design document. New UI follows `res/UI_RULES.md` (NFR5).

### FR Coverage Map

| FRs | Epic |
|---|---|
| FR1-4 | Epic 1: TV view, Join QR code, group progress, cycling |
| FR5-6 | Epic 2: guided first session; while you were away |
| FR7-12 | Epic 3: NPC starts the next puzzle; saves across restarts; no expiry; party of 4; lowest level; party shown |
| FR13-15 | Epic 4: economy log; Herman withdrawals; tuning |
| FR16-26 | Epic 5: stage; Ivan's notes; descriptions; relics; journal; Jiles; disclosure; island changes; Familiar Walls; the coin's mark; props |
| FR27-30 | Epic 6: barrier; new region; tier 3; fire |
| FR31-32 | Epic 7: core switches; second mode |
| FR33-35 | Epic 8: music; action sounds; portal hum |
| FR36 | Epic 9: key remapping |
| FR37-49 | Epic 11: provider required; budget; report; typed proposals; rift, event, line and gift checks; player-made things protected; comfort and challenge; sleep; log and replay; mode status |
| FR50-53 | Epic 10: guides |

All 53 FRs are mapped.

## Epic List

Numbers follow the GDD. **Build order:** 2 → 1 → 3 → 5 → 11 → 4 → 6, with
8, 9 and 10 alongside, and 7 when a second mode is wanted.

### Epic 1: TV Shared Screen
A room with a TV can see the group's progress, and new people can join from across the room.
**FRs covered:** FR1, FR2, FR3, FR4

### Epic 2: First Session
A new player has a guided, rewarding first session, and a returning player sees what happened while they were away.
**FRs covered:** FR5, FR6

### Epic 3: Rifts That Wait, and Fair Parties
A left rift is never lost, even across restarts. Parties of up to 4 play at a level fair to everyone, can see each other, and an NPC can send them to the next puzzle.
**FRs covered:** FR7, FR8, FR9, FR10, FR11, FR12 (+ AR1, AR7)

### Epic 4: A Well-Paced Economy
Casual players earn and spend at a satisfying pace, measured rather than guessed, and can take their coins back out of Herman's bank.
**FRs covered:** FR13, FR14, FR15 (+ AR2 Cause, AR9)

### Epic 5: The Custodian's Story
On a Custodian server, players who look find the story: Jiles, the disclosure, Ivan's notes, relics, item descriptions, the journal, the island changing, Familiar Walls. All of it is driven by shared progress.
**FRs covered:** FR16-FR26 (+ AR2 shards_studied, progress(), disconnect(), descriptions; AR5)

### Epic 6: New Regions and Tier 3
Players open new land together, find tier 3 resources, and put out fires.
**FRs covered:** FR27, FR28, FR29, FR30

### Epic 7: Game Modes for Hosts
Hosts can switch named core rules per mode, and run a second full mode.
**FRs covered:** FR31, FR32 (+ AR10)

### Epic 8: Sound and Music
Places and actions sound right, and the portal hums.
**FRs covered:** FR33, FR34, FR35

### Epic 9: Proven Accessibility
Players can remap keys, and accessibility is checked with real assistive technology and colour-blind review.
**FRs covered:** FR36 (+ NFR17)

### Epic 10: Host and Author Guides
Others can host a server, author content and modes, and set up Custodian mode with an LLM.
**FRs covered:** FR50, FR51, FR52, FR53

### Epic 11: The Live Custodian
A real LLM adapts the Custodian mode safely: proposals, checks, gifts, comfort or challenge, sleeping on outage, a full log and replay.
**FRs covered:** FR37-FR49 (+ AR3, AR4, AR6, AR8 status, AR11, AR12)

**Dependencies:** Epic 11 needs Epic 5's story stage. Epic 11's gift cap
starts at a default, which Epic 4 then tunes. Epic 10's Custodian guide
(FR53) needs Epic 11. Whichever of Epics 1 and 5 comes first adds
`progress()`; the other reuses it.

## Epic 1: TV Shared Screen

A room with a TV can see the group's progress, and new people can join from
across the room. Covers FR1-FR4 and AR8, and adds Lua `progress()` (Epic 5
reuses it). The GDD's open designer note (world map, who is where, a live
rift view) is decided: **group progress only** for now; any of those can be
a later bead.

### Story 1.1: TV view joins as a spectator

As a host,
I want to open the game on a TV with `?view=tv`,
So that the room has a shared screen without adding a player.

**Acceptance Criteria:**

**Given** a browser opens the web client with `?view=tv`
**When** it connects
**Then** the server registers it as a spectator: no character or entity, not in player lists, `playersInWorld`, party checks or the 16-player limit, and no `player_joined` event is raised
**And** move, use, chat and dialog requests from a spectator are ignored (NFR7)
**And** the TV shows a title screen until progress arrives, and reconnects by itself after a server restart
**And** a server test covers a spectator joining and leaving without changing any player count

### Story 1.2: Join QR code on the TV

As a newcomer in the room,
I want to scan a code on the TV,
So that I can join from my phone without asking for the link.

**Acceptance Criteria:**

**Given** the TV view is open
**When** its Join panel shows
**Then** the server's Join QR code (existing `/api/join-qr`) fills at least 40% of the screen height, with the join URL beneath it in text of 32 px or more
**And** the code is on a white card with a quiet zone, and the panel passes `res/UI_RULES.md` contrast checks (NFR5)
**And** the code and URL are fetched again when the join URL changes

### Story 1.3: World progress summary and Lua progress()

As a mode author,
I want one summary of the world's shared progress,
So that the TV and game modes read the same numbers.

**Acceptance Criteria:**

**Given** a world with cleared rifts, projects and studied shards
**When** the server builds its progress summary
**Then** it has the deepest rift level cleared (`bestRiftLevel`), every project (title, materials given and needed, done) and the world total of shards studied, counting offline players too
**And** Lua `greyvar.progress()` returns the same table (`deepest_rift`, `projects`, `shards_studied`)
**And** `progress()` is documented in `server/dat/modes/README.md` and covered by a test with fixed state (NFR13)

### Story 1.4: GroupProgress message and the current objective

As a spectator,
I want the TV to receive progress as it changes,
So that it always shows where the group is.

**Acceptance Criteria:**

**Given** a spectator is connected
**When** it joins, or the summary, objective or join URL changes
**Then** the server sends it a generic `GroupProgress` message (defined in `protocol/`, no mode-specific fields, NFR12), at most once per frame
**And** the objective is the first open project (with what it still needs), or "reach rift level N+1" when every project is done
**And** the message has no player ids, and players are never ranked (FR3)
**And** the TV shows the objective and each project's progress (bar plus numbers, not colour alone)

### Story 1.5: Recent group achievements

As the group,
We want our shared wins shown on the TV,
So that we celebrate them together.

**Acceptance Criteria:**

**Given** a world in play
**When** a new deepest rift level is cleared, a project is finished or the first machine is built
**Then** an achievement is added, worded for the group ("The island reached rift level 4"), keeping the last 5
**And** achievements are saved in `state/achievements.json` through `writeJSONAtomic` (added by this story; Epic 3 moves the other writers onto it) and survive a restart (NFR9)
**And** achievements are sent in `GroupProgress` and shown on the TV's Achievements panel

### Story 1.6: Panels that cycle on their own

As a host,
I want the TV to rotate through its panels with no input,
So that I can leave it running all evening.

**Acceptance Criteria:**

**Given** the TV view has progress
**When** it runs
**Then** it cycles Join, Objective and projects, and Achievements, about 12 s each, skipping Achievements while there are none
**And** it ignores all input (FR4)
**And** with `prefers-reduced-motion` the panels change without animation; text is 24 px or more and colours come only from `webclient/js/ui/tokens.js` (NFR5)
**And** a client unit test covers the rotation order and timing

## Epic 2: First Session

A new player has a guided, rewarding first session, and a returning player
sees what happened while they were away. Covers FR5 and FR6. Decided: the
first session is a **shared Lua library** (`lualib/first_session.lua`) that
modes require (`island_tour` now, the Custodian mode in Epic 5), so a server
with no mode has none; controls are taught with **generic hint prompts**
that name an action, not a key.

### Story 2.1: Hints that name an action, not a key

As a new player on any device,
I want prompts that show my own control for an action,
So that I learn by doing rather than reading.

**Acceptance Criteria:**

**Given** the server sends a hint naming an action (`move`, `use`, `menu`) and optional text and target
**When** the client shows it
**Then** it shows that action's binding for the device in use: the key, the touch button or the gamepad button (NFR6)
**And** the hint never blocks play: one press or doing the action waves it away, and at most one hint shows at a time
**And** the client reads its current bindings, so hints stay correct when key remapping arrives (Epic 9)
**And** the message is generic (NFR12), Lua gets `player:hint(action, text)`, documented in `server/dat/modes/README.md`, and both server and client have tests

### Story 2.2: First-session library: movement, Use, the portal and the first rift

As a new player,
I want a short guided start that gets me into a rift quickly,
So that I know what the game is within minutes.

**Acceptance Criteria:**

**Given** a mode requires `lualib/first_session.lua` (built on `quests.lua`)
**When** an account joins for the first time
**Then** it runs once per account: walk to Ivan, Use to talk, gather by hand, step on the portal, clear rift level 1
**And** the first reward (coins) comes after the gathering step, within the first few minutes
**And** every step uses a hint from Story 2.1; nothing can be lost or failed, and any way of doing a step counts (Core Design Rules)
**And** the lines live in a data file a mode can override (NFR16); `island_tour` is rebuilt on the library; a test drives a scripted player through the chain

### Story 2.3: First machine within the session

As a new player,
I want to build my first machine before I leave,
So that I have a reason to come back.

**Acceptance Criteria:**

**Given** a player has finished the first rift step of the first session
**When** the chain continues
**Then** it leads to buying a machine kit from Mabel and building it on a matching deposit
**And** the rewards up to this point cover the cheapest kit (10-12 coins) without grinding
**And** finishing it tells the player the machine keeps working while they are away and that checking it fills the depot

### Story 2.4: While you were away

As a returning player,
I want a short summary when I come back,
So that I see my progress at once.

**Acceptance Criteria:**

**Given** an account's last-seen time is saved with the account
**When** the player rejoins after at least 10 minutes away
**Then** they see one dismissible card: output waiting in machines they built, crops ready, today's new request, and projects or rift records the group reached meanwhile
**And** empty sections are left out, and no card shows if nothing changed
**And** it is generic (works with or without a mode) and uses the existing message or dialog UI (NFR5)
**And** a test with a fixed clock covers the summary's contents and the threshold
