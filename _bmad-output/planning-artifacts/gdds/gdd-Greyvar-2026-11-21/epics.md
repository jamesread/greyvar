---
title: Greyvar - Development Epics
gdd: gdd.md
created: 2026-11-21
updated: 2026-11-22
status: proposed (designer to confirm)
---

# Greyvar: Custodian mode - Development Epics

Proposed from the GDD's Not built items, open questions and the TV, story and
open-source goals. Each epic delivers something playable or usable. Numbers
match the summary table in `gdd.md`.

## Epic 1: TV shared screen

**Goal:** a TV in the room shows the group's progress. **Pillar:** Better together.

- 1.1 A TV view anyone can open in a browser, joined to a server without a player character.
- 1.2 It shows the join QR code, large enough to scan across a room.
- 1.3 It shows the shared current objective (e.g. the open project, the deepest rift level).
- 1.4 It shows project progress and recent group achievements (rift cleared, project done).
- 1.5 View-only: the TV cycles through its panels with no input.

## Epic 2: First session

**Goal:** a new player has a guided, rewarding first 10 minutes. **Pillar:** Satisfaction in minutes.

- 2.1 Define the first-session flow (island_tour's quest chain is a starting point; on a Custodian server it must be part of the Custodian mode).
- 2.2 Introduce movement, Use, the portal and the first rift without blocking text.
- 2.3 First reward within the first few minutes; first machine within the first session.
- 2.4 A returning player is shown what happened while they were away (machine output, requests).

## Epic 3: Rift persistence and parties

**Goal:** a left rift is never lost; parties feel fair. **Pillars:** Problems you reason out, Better together.

- 3.1 Saved rifts survive a server restart.
- 3.1a Saved rifts never expire: they wait until cleared or abandoned (today: 1 hour).
- 3.2 A party rift's level is the lowest best level in the party.
- 3.3 Parties are up to 4 players.
- 3.4 Show the party in the rift (who is in it, who is where).

## Epic 4: Economy playtest and tuning

**Goal:** pacing measured and tuned for casual players. **Pillar:** Satisfaction in minutes.

- 4.1 Record economy events (coins earned and spent, by source) on a server.
- 4.2 Playtest plan for casual sessions (5-minute and evening).
- 4.3 Tune prices, rates and payouts from the results; check machines plus requests don't out-earn rifts.
- 4.4 Herman withdrawals.

## Epic 5: Custodian story systems

**Goal:** the Custodian mode's story is in the game, for players who look. **Pillars:** all (tone, motivation).

- 5.1 Story stage held by the server, unlocked by shared world progress (deepest rift level cleared by anyone, projects, first machine, world shards studied); beats 1-2 per player. The story never unlocks mechanics.
- 5.2 Ivan's notes unlock from the world total of shards studied; any player can read an unlocked note.
- 5.3 A one-line description for every item, shown in the inventory.
- 5.4 About 10 old-world relics: rare finds while gathering or in set spots; Ivan identifies them.
- 5.5 Lore journal menu: found item descriptions, relics and notes.
- 5.6 Jiles, the Custodian's little robot: art, portrait, welcome and rift-message lines.
- 5.7 The join screen: the Custodian's first words and the LLM disclosure.
- 5.8 The island changes at rift-depth milestones (more beautiful, more enclosed; never blocks a needed route).
- 5.12 Persist the new state: story stage, world shard total, solved-layout archive (per world); disclosure seen, journal, relics (per player).
- 5.13 Old-world fragment props and Ivan's relic display.
- 5.9 Familiar walls: a later rift or area reuses a layout the players solved earlier.
- 5.10 The coin's mark placed around the island.
- 5.11 The Custodian's lore brief and voice spec for the LLM prompt.

## Epic 6: New regions and tier 3

**Goal:** new land to open together. **Pillar:** Satisfaction in minutes.

- 6.1 A visible barrier along 1.1's south edge.
- 6.2 A new region of the island (or an islet reached from it) and its group project.
- 6.3 Tier 3 resources (crystal veins, gold, rare woods) and what they make.
- 6.4 Fire hazards: an obstacle that blocks a path or deposit until put out with water; never damages anything.

## Epic 7: Game modes for hosts

**Goal:** hosts choose how their server plays: one mode per server, chosen at start; players choose by choosing a server. **Pillar:** Better together.

- 7.1 Decide which core rules a mode may change (e.g. turning off the shared depot) and expose them.
- 7.2 A second full mode (e.g. timed, creative or stronger co-op rules).

## Epic 8: Audio

**Goal:** places and actions sound right. **Pillars:** all (mood).

- 8.1 Audio direction: mood per place, island vs rift.
- 8.2 Music per place.
- 8.3 Sound for actions (gather, craft, lever, door, rift clear).

## Epic 9: Accessibility pass

**Goal:** accessibility proven with real users and tools. **Pillar:** Better together.

- 9.1 Screen-reader pass with real assistive technology.
- 9.2 Key remapping.
- 9.3 Colour-blind check of the world art.

## Epic 10: Open-source hosting and content

**Goal:** others can host, configure and extend Greyvar. **Project goal 5.**

- 10.1 Hosting guide (run, configure, join from other devices).
- 10.2 Content authoring guide (maps, NPCs, items, recipes, requests).
- 10.3 Game-mode authoring guide and examples.
- 10.4 Custodian mode setup: LLM provider configuration and cost notice.

## Epic 11: The live Custodian

**Goal:** a real AI adapts the Custodian mode, safely. **Project goal 6.**

- 11.1 Status report: summarised world and player progress, including how players are taking it; no personal data.
- 11.2 LLM loop: at most 3 calls per hour (typically 2); one change per reply.
- 11.3 LLM rifts: mechanics, parameters, layouts and text the solver understands; solver-checked before opening.
- 11.4 LLM lines in the Custodian's voice (rift intros, praise, story hints within the current stage); never islanders' or Ivan's lines; leaves out what progress is for.
- 11.5 Event scripts in the mode sandbox; never block a rift's exit.
- 11.6 Every change checked against the Core Design Rules and pillars (no dark patterns); rejected changes are dropped.
- 11.7 Comfort for frustrated players, challenge for content ones.
- 11.8 The Custodian sleeps on outage; the server needs an LLM configured to start.
- 11.9 Host setup: provider configuration and cost notice (docs in Epic 10.4).
- 11.10 Gifts: small, capped amounts of common items per player per day; never coins.
- 11.11 Never touches player-made things (machines, crops, depot, group projects).

## Sequence

2 → 1 → 3 → 5 → 11 → 4 → 6; 8, 9 and 10 alongside; 7 when a second mode is wanted.
Story systems (5) come before the live Custodian (11) so it has a story stage to follow.
