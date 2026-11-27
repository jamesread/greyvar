---
title: Greyvar - Custodian mode - Game Design Document
game_type: Cozy co-op life sim (Simulation + Puzzle + Local Multiplayer UX)
platforms: [web browser: desktop, mobile, TV as a shared screen]
created: 2026-11-21
updated: 2026-11-22
source: GDD.md (imported 2026-11-21); narrative-design.md (2026-11-22 update)
status: draft
---

# Greyvar: Custodian mode - Game Design Document

**Author:** jamesread
**Game Type:** Cozy co-op life sim: rift puzzles, a shared workshop and island life (no combat)
**Target Platform(s):** Web browser on desktop and mobile; an optional TV shared screen
**Project:** open source: anyone can host a server, configure its rules and add content

The canonical design document for Greyvar's **Custodian** game mode, and
for the core game it is built on. Anything not yet built is marked **Not built**
or listed in Development Epics and Open Questions. Every level, puzzle, NPC
and system is checked against the Core Design Rules.

---

## Greyvar and the Custodian Mode

**Greyvar** (*grey*: grey areas, morally and undefined; *var*: variation) is a
**framework for game modes**. A server loads a single mode when it starts.

| Layer | What it is | Where in this GDD |
|---|---|---|
| **The core game** | the island, rifts and their generator and solver, the workshop, the economy, islanders, players, the mode scripting API | most sections |
| **The Custodian mode** | the story, the live-LLM Custodian and its little robot Jiles, story systems (item descriptions, relics, lore journal, the island changing) | The Custodian; World and Story; Art, Audio, Technical Specifications; Epics 5 and 11 |
| **Other modes** | hand-written script modes (e.g. island_tour, rift_trials) that play separately from the Custodian game | Sandbox vs. Scenario |

Rules for every mode: the Core Design Rules and the pillars apply; a mode
uses the core's primitives and cannot break them. **One mode per server**,
chosen by the host at start; players choose a mode only by choosing which
server to join. Changing a server's mode means the host restarts it with
another one.

---

## Executive Summary

### Core Concept

Greyvar is an easy, casual multiplayer game of puzzles, building and island
life, drawn in an 8-bit top-down style. Everyone on a server shares one
island: they gather resources, run machines that keep working while they are
away, help the islanders, and step through a portal into generated puzzle
worlds (**rifts**) that they solve alone or together. There is no combat,
and failure is never forced. Players are in the same room, each on their
own phone or computer, with an optional TV showing the group's progress; or
they play remotely in the same world.

**The Custodian mode:** centuries ago a friendly AI, **the Custodian**, took
over Earth and terraformed it into comfortable islands, and humanity became
utterly reliant on it. It now challenges the players to win back their
independence by rebuilding and passing its trials (the rifts). Players who
look closer learn that their progress builds a better AI and a better cage;
whether that is bad is up to them. The Custodian is real: a **live LLM**
watches the players' progress and adapts the game. The story is optional:
casual players can simply enjoy the puzzles.

### Target Audience

- **Adult casual players**, playing with friends and family.
- **Sessions:** a few minutes (collect from machines, do a notice-board
  request) to an evening (a run of rifts with friends).
- **Never punished for being away:** machines keep working, a left rift
  waits, progress is saved.
- **Server hosts and content authors** (open source): people who run a server
  for their group, change its rules or write game modes.

### Unique Selling Points (USPs)

1. **Puzzle rifts built on immersive-sim design rules:** generated puzzle
   worlds, each proven solvable by a solver before anyone enters, designed by
   Spector's and Smith's *Deus Ex* rules (show the goal, several solutions,
   no forced failure).
2. **A shared world in the browser, with no install:** open a link or scan a
   QR code to join; a TV in the room becomes the group's shared screen.
3. **Puzzles and the workshop feed each other:** deeper rifts ask for crafted
   supplies, and rifts pay for machines; a left rift waits while the party
   goes home to make what it needs.
4. **Open and data-driven:** rules, content and game modes live in data and
   scripts, so a server host can run a different game without changing the
   core.
5. **The Custodian is real:** in Custodian mode a live LLM adapts the game to
   the players, so the story's claim ("an AI is shaping your world to keep
   you engaged") is literally true. Disclosed on joining; within strict
   guard rails.

---

## Goals and Context

### Project Goals

1. A co-operative game where casual players feel **co-operation and
   satisfaction**, in sessions of a few minutes or a whole evening.
2. Every action playable by **keyboard, mouse, touch or gamepad**, at WCAG
   2.2 AA.
3. A **TV shared screen** for players in the same room (Not built).
4. A **background story and world** that gives the island and the rifts
   meaning: designed (see World and Story); its in-game systems are Not
   built.
5. An **open source** game others can host, configure and extend.
6. A **live Custodian**: an LLM that adapts the game, bound by the Core
   Design Rules (Not built; see The Custodian).

### Background and Rationale

Greyvar's design rules come from Ion Storm's *Deus Ex* (2000), adapted for a
casual co-op puzzle game rather than an action role-playing game. Combat is
left out on purpose: obstacles are problems to reason out together, and the
other players are always collaborators. The game runs in the browser so a
whole room can join from the phones in their pockets.

---

## Core Design Rules

These rules are **core** to Greyvar: every level, puzzle, system and NPC is
checked against them. They come from Ion Storm's *Deus Ex* (2000): Warren
Spector's "Rules of Role-Playing" (1997) and Harvey Smith's "Amendments &
Addenda" (1998), as published in Spector's postmortem (see Sources). The
headings are their titles; the bodies paraphrase them. Each has a note on
what it means for Greyvar. A design that breaks a rule on purpose says so.

### Rule set 1: The Rules of Role-Playing (Spector, 1997)

1. **"Always show the goal."** Players should see the next goal, or an
   intriguing mystery, before they can reach or explain it.
   *Greyvar:* a rift's exit, a locked door or a chest should be visible (or
   hinted at) before the way to it is. The portal is in sight from the hub's
   spawn.

2. **"Problems not puzzles."** Build obstacle courses, not jigsaws.
   Situations make logical sense, solutions never depend on reading the
   designer's mind, and there is always more than one way past an obstacle.
   *Greyvar:* every mechanic behaves the same everywhere (a lever is always
   a lever), so players reason from the world rather than guessing. See rule
   set 2, rule 1 for multiple solutions.

3. **"No forced failure."** Avoid situations the player has no chance to
   react to; use them sparingly, and only to drive a story.
   *Greyvar:* nothing should become unsolvable through no fault of the
   player. Existing examples: a push block pushed into a corner can be
   pulled back out; timed levers warn ("Tick, tock... hurry!"); a rift can be
   abandoned by stepping back on its entry teleporter.

4. **"It's the people, stupid."** Role-playing is about interacting with
   people in varied ways, not only fighting or talking.
   *Greyvar:* islanders do things for and with the player: Claire and
   Geraldine restyle, Herman banks, Ivan studies shards and shares his notes,
   and the notice board's requests come from named islanders. The other
   players are people too: puzzles that need two (a friend on a pressure
   plate) are encouraged.

5. **"Players do; NPCs watch."** If something is cool, the player does it.
   Boring or mundane things are for NPCs.
   *Greyvar:* the player pulls the lever, solves the room and brings back the
   shard; NPCs explain, react and reward. Never let an NPC solve a puzzle or
   take the satisfying action.

6. **"Have you patted your player on the back today?"** Reward regularly,
   with rewards that grow more impressive over time.
   *Greyvar:* rift coins at every rift exit, notice-board rewards, Ivan's
   notes unlocking at 1, 5, 12, 25 and 50 shards, new looks from the shops.
   Later rewards should be bigger than early ones.

7. **"Players get smarter so games get harder."** Difficulty rises as the
   player learns the controls and the world.
   *Greyvar:* each rift opens one level above the player's best, and new
   mechanics are introduced one at a time before being combined.

8. **"Think 3D."** A 3D map can't be laid out on graph paper: use what is
   above and below the player. If there is no need to look up and down, make
   a 2D game.
   *Greyvar (2D, top-down):* the equivalent is **layers and depth**: hills
   and cliffs with steps up, caves and interiors, walking behind roofs, trees
   and tall furniture, and places seen from one level and reached from
   another. A map that is one flat field is a missed opportunity.

9. **"Are You Connected?"** Maps need massive interconnectivity. Straight
   tunnels from A to B are bad; loops (horizontal and vertical) and areas
   with several entrances and exits are good.
   *Greyvar:* island maps and rifts should loop back on themselves, with
   shortcuts that open later (a door unlocked from the far side). Avoid
   corridors that only lead to one room and back.

### Rule set 2: The Deus Ex Rules: Amendments & Addenda (Smith, 1998)

1. **"Problems will have multiple solutions."** Places can be reached in
   several ways, and missions and obstacles are built around the player's
   abilities, items and tools.
   *Greyvar:* where possible, a door can be opened by a lever *or* a
   pressure plate held by a friend *or* a push block; a chest by its key
   *or* another route. The rift generator should aim for more than one
   solution, not just "solvable".

2. **Several "tools":** play draws on character abilities, resource
   management, combat and interaction with people.
   *Greyvar:* the tools are movement and pushing/pulling, items and the
   inventory, the world's mechanics (levers, plates, doors, teleporters,
   tides), co-op, and the islanders.

3. **Combat needs more thought than "What's the biggest gun in my
   inventory?"**
   *Greyvar (no combat):* likewise, a problem needs more thought than "which
   item do I have?". An item should open possibilities, not be the whole
   answer.

4. **"Geometry should contribute to gameplay."**
   - Show a destination before the player can reach it.
   - Give every destination more than one route.
   - Avoid dead ends unless they matter tactically.
   - Routes should pass something interesting. Rarely, they force the
     player through an area they'd rather avoid.
   *Greyvar:* the layout is part of the puzzle. Every wall, ledge and gap is
   there for a reason; a dead end should hold a reward, a secret or a view.

5. **Mood and tone are clear and consistent:** fear, paranoia, tension,
   release.
   *Greyvar:* the tone is different (casual, curious and warm, with the
   rifts mysterious), but the rule stands: each place has a clear, consistent
   mood, and tension (a timed lever, the tide coming in) is followed by
   release (the hub, the plaza, a bench).

### Rule set 3: Further principles from the Deus Ex team

- **Choice and consequence.** The two words heard most during development.
  The game adapts to the player's way of playing rather than imposing the
  designers'.
- **Great game spaces over literal realism.** Real places were picked because
  they are naturally great to play in (interconnected, multi-level), and
  realism never got in the way of fun. *Greyvar:* the same goes for scale
  (houses are bigger than realistic beside the player; see the art rules).
- **More than one approach per level.** Every Deus Ex level supported
  stealth, combat and hacking, with extras such as bribery. *Greyvar:* every
  rift and puzzle area should support more than one approach, for example
  solo and co-op, or careful planning and quick experiment.
- **Contrast between encounters.** Quiet "negative space" between encounter
  spaces lets each one land. *Greyvar:* rest rooms between puzzle rooms; the
  hub between rifts.
- **No trivial object placement.** Objects have clear uses, placed where they
  suggest them (a crowbar beside crates). *Greyvar:* a push block near a
  plate, a key near its chest's room; decoys (the rift's shard pots) are
  deliberate.

---

## Core Gameplay

### Game Pillars

Three experience pillars. Each design argument is settled by asking which
option serves them better. Rifts, the workshop and island life are the
**content areas** that deliver them.

1. **Better together.** Every system is designed to be easier or richer with
   other players. Shared machines, depot and projects; a
   party in a rift; a friend on a pressure plate; the TV showing the group's
   progress. No combat. Griefing or changing other players' things (emptying the
   depot, refitting a machine) is **allowed as emergent behaviour**: made
   visible (the depot ledger), never prevented by locks.
2. **Satisfaction in minutes.** A session of 5 minutes always ends with
   visible progress: machine output to collect, a deposit to gather from, a
   notice-board request, a rift room solved. Nothing decays while away:
   machines and crops keep working, and a left rift waits until it is cleared
   or abandoned (see Level Structure). Rewards come often and grow over time (rule set 1, rule 6).
3. **Problems you reason out.** Obstacles follow the world's consistent rules
   and have more than one solution (rule set 1, rule 2; rule set 2, rule 1).
   Every rift is proven solvable; nothing becomes unsolvable through no fault
   of the player.

**Tone:** warm, curious and unhurried on the island; mysterious in the rifts.
For those who look, a quiet question underneath: is this comfort good for us?

### Core Gameplay Loop

```
rift ──coins, shards──▶ hub ──coins──▶ machines + upgrades
  ▲                                         │
  │                                  resources (deposits)
  │                                         ▼
  └──── supplies, lantern ◀──────────── crafting
```

| Loop | Player action | Outcome | Reward | Motivation to repeat |
|---|---|---|---|---|
| **Rift** | Step on the plaza portal, solve the generated rift | Clear a level; best level +1 | Rift coins, crystal shards, the next level's needs told | A harder level with a new or paired mechanic |
| **Workshop** | Gather at deposits, build and upgrade machines, craft at stations | Resources in the shared depot; crafted items | Supplies for rifts and projects | Machines fill while away; deeper rifts and projects need more |
| **Island** | Notice-board requests, Ivan's research, shops, group projects | Requests done, shards studied, new land opened | Coins, gems, seeds, Ivan's notes, looks, new areas | Daily and rotating requests; the rift mystery; the next project |
| **Custodian** (mode layer) | Just play: the server reports progress to the Custodian | It adapts challenges, rifts and some lines (at most 3 changes per hour, typically 2) | New, tailored challenges; story hints for those who look | The game keeps meeting the players where they are |

**How they join:** coins buy machine kits and upgrades; deeper rifts have
supply carts that take crafted items, and dark rooms a lantern lights; a left
rift waits, so a party can go home to make what it needs and return.

### Win/Loss Conditions

- **No win and no loss.** Greyvar is open-ended. Progress is the island
  growing (new land, machines, projects), the rift level rising and the world
  story unfolding.
- **No failure states:** a rift can be left and resumed, blocks pulled back,
  timed switches retried; there is no death, no damage and no lost items.
- **End state:** see Systems Map and End State in the genre section.

---

## Game Mechanics

### Primary Mechanics

**Movement and interaction**

- Walk on a 16 px cell grid, with collision; click or tap a spot to walk
  there by the shortest path, including onto the next map near an edge.
- **Use** interacts with the thing at hand (Talk, Sit, Gather, Build, Craft,
  Collect...). The prompt comes from the server, so its label is always what
  will happen.
- **Push and pull** blocks; Use pulls a block back.
- **Sit** on benches, chairs and sofas, alone or side by side. The plaza is
  the meeting point: spawn, portal, fountain, notice board, places to sit
  and meet.

**Gathering:** use a deposit to gather 1 of its resource; that deposit then
rests for that player for 6 s. Deposits never run out.

**Felling trees:** the island's trees (pines, and broad-leaved oaks) are cut
down with an axe: three swings (the trunk is notched twice), then the tree
falls for wood (a pine 4, an oak 5) and leaves its stump, drawn like its
trunk, which gives wood by hand like any deposit. Holding a shovel, a stump
is dug out for its roots (2 wood), clearing the ground. Felled trees and
dug-out stumps stay gone (the island can be cleared). Rocks smashed with a
pickaxe work the same way, but leave nothing.

**Planting trees:** a felled tree drops its seeds (an oak 2 acorns, a pine 2
pine cones), new players start with 2 of each, and Bill the farmer sells
them (acorn 3 rift coins, pine cone 2; his hay seeds stay free). Held and used on grass
or a hill's grass top (not sand, not right by another trunk), a seed grows
through sprout, sapling and young tree (a few minutes each) into a tree
that can be felled like any other, so wood is never gone for good.

**Machines:** use a kit on a matching deposit to build a machine there. It
produces on a timer, also while the server is down, until its storage is
full. Checking a machine (or opening the depot) moves its output to the
depot.

| Machine | Works | Every | Storage | Kit price (coins) |
|---|---|---|---|---|
| Woodcutter | wood | 20 s | 20 | 12 |
| Quarry | stone | 25 s | 20 | 12 |
| Pump | water | 15 s | 20 | 10 |
| Sifter | sand | 20 s | 20 | 10 |
| Drill | iron ore, coal, copper ore, clay | 40 s, 1 water per cycle | 15 | 30 |

**Upgrades:** 3 slots per machine, bought from Mabel. Slots force a choice.

| Upgrade | Effect | Price (coins) |
|---|---|---|
| Speed | cycles 25% faster | 18 |
| Yield | +1 per cycle | 24 |
| Storage | +10 | 12 |
| Efficiency | half the water (drill only) | 15 |

**The depot:** the world's shared stockpile on the beach. Anyone can take any
item or put in what they carry; a ledger lists the latest moves.

**Crafting:** a station lists its recipes; ingredients come from what the
player carries, then from the depot.

| Station | Makes |
|---|---|
| Workbench | planks (2 wood → 3), rope (2 hay), ladder (4 planks, 1 rope), bridge kit (6 planks, 2 rope) |
| Kiln | bricks (2 clay, 1 coal → 2), glass (3 sand) |
| Forge | iron ingot (2 iron ore, 1 coal), iron key (1 ingot), gear (1 ingot, 1 copper ore), lantern (1 glass, 1 ingot) |

**Farming:** hold hay seeds and use an empty grass cell to plant. Hay grows
in about 75 s (also while away) and gives 2 hay and 1 seed back. New players
start with 5 seeds; Bill gives more.

**Looks:** hairstyles and colours, beards (Claire), dresses, shirts, trousers
and shoes (Geraldine), skin tones (Ivan's Chromatic Tonifier). Mannequins let players try an
outfit on. Looks are free: self-expression, not progress.

**Persistence:** the browser keeps a random player id and sends it when
connecting; the server names the player by it, so their progress survives
reconnects and server restarts. Saved per player: inventory, banked coins, best rift level,
Ivan's research tally, notice-board progress. Saved per world: machines, the
depot, crops, group projects. **Custodian mode adds (Not built):** per world,
the story stage, the world total of shards studied, LLM-made rifts, events
and changes, and an archive of solved rift layouts (for Familiar Walls); per
player, whether they have seen the disclosure, their lore journal and the
relics they found. A second tab with the same player id plays as
an unsaved guest. **Not saved across a server restart:** rifts (including
saved ones) and where players stand (everyone starts at the plaza).

### Controls and Input

Every action works by keyboard, mouse, touch and gamepad.

| Action | Keyboard | Mouse | Touch | Gamepad |
|---|---|---|---|---|
| Walk | WASD / arrows | click a spot | on-screen D-pad, or tap a spot | stick / d-pad [ASSUMPTION: in the world as well as menus] |
| Use | E | | a **Use** button, shown only when Use would do something, labelled with what | A [ASSUMPTION] |
| Hotbar | 1-8 | wheel, click | tap | not mapped yet [ASSUMPTION] |
| Menus | Esc, arrows/WASD, Enter/E, Tab | hover, click | Menu button, tap, swipe long lists | d-pad/stick, A choose, B back |
| Music, fullscreen | M, F (anywhere) | Settings, Menu | Settings, Menu | via Settings, Menu |

**Interface and accessibility** (requirement, not extra). Menus and NPC
dialogs are one system, drawn over the game in the same pixel style as the
HUD:

- One focus model: keys, gamepad, mouse and touch move the same focus, shown
  by a yellow ring; on-screen hints follow the last input used.
- Controls: list items, radio groups (yes/no in place of checkboxes),
  sliders.
- NPC dialogs: a box at the bottom of the screen (top when the speaker is
  low) with nameplate, portrait, typed-out text (a press skips), pages with a
  continue mark, then choices.
- Item amounts show as a count and the item's icon ("6x" + planks), read
  aloud as "6 planks".
- WCAG 2.2 AA contrast, tested: 4.5:1 text, 3:1 controls and focus.
- Text 16 px or larger; touch targets 44 px or larger.
- State never by colour alone: selected options have a check mark, disabled
  items a cross and a reason.
- Screen readers hear names, roles, values, dialog text and HUD messages.
- Reduced motion respected.
- Settings (per device): text size up to 200%, pixel or plain font, dialog
  speed (including instant), high contrast, reduced motion, menu size,
  control hints, touch controls, music.

---

## Cozy Co-op Life Sim Specific Design

Greyvar's genre is not in the BMAD taxonomy. This section combines the
Simulation guide (the shared island and workshop), the Puzzle guide (rifts)
and the Party Game guide's Local Multiplayer UX (players in one room).

### Core Simulation Systems

- **What is simulated:** a shared island economy: resource deposits,
  machines, a depot, crops, crafting, and group projects that open new land.
  Abstract, not realistic.
- **Time:** machines and crops run on real time, including while the player
  or the server is away, bounded by storage. No day/night or seasons
  [NOTE FOR DESIGNER: day/night or seasons would suit the genre; decide
  whether they are wanted].
- **Interconnections:** see Systems Map below.

### Management Mechanics

- Resources: raw resources by hand (1 per 6 s per deposit) or by machine
  (1 per 15-40 s each); coins mainly from rifts.
- Decisions: which machine to buy, which 3 upgrades to fit, what to craft
  for carts or projects, whether to take a rift's shortcut.
- Automation: machines replace gathering tier 1 and 2 resources by hand;
  hay is farmed and crafting is done by hand at stations.
- No delegation to NPCs (rule set 1, rule 5: NPCs don't take the satisfying
  action).

### Building and Construction

- Machines are built only on matching deposits.
- Crops are planted on empty grass cells.
- **Group projects** rebuild structures (the causeway) from contributed
  materials to open new areas.
- **Not built:** free placement of buildings or furniture by players.
  [NOTE FOR DESIGNER: cozy life sims usually let players decorate or build;
  decide whether player building is in scope.]

### Economic and Resource Loops

| Good | Comes from | Goes to |
|---|---|---|
| Rift coins | rifts (2 + level/2 by the exit, up to 8; hard-way bonus 3 + level/2 each); notice board (2-14); Ivan (2 per shard studied) | machine kits (10-30), upgrades (12-24); Herman's Rift Bank |
| Crystal shards | rift decoy pots; a notice-board reward | Ivan; gems (2 shards each) [NOTE FOR DESIGNER: where gems are made and what they are for is open]; requests |
| Raw resources | deposits by hand or machines; hay crops; Custodian gifts (small, capped; Custodian mode) | crafting; requests; group projects |
| Crafted items | stations | supply carts, group projects, lanterns for dark rooms |
| Looks | free, from the islanders | |

**Resource tiers:** tier 1 (hub): wood, stone, water, sand. Tier 2 (the
Southern Reach): iron ore, coal, clay, copper ore. Farmed: hay. Rift only:
crystal shards, rift coins.

**Banking:** Herman banks carried coins; banked coins are safe and spend
directly in shops. **Not built:** withdrawing.

**Shops:** any NPC can sell items for coins; Mabel (machine kits, upgrades)
is the first.

**Guard rails:** coins come mainly from rifts; requests are daily or
rotating and capped per player; storage caps bound what machines make while
away; upgrade slots bound one machine's growth.

### Progression and Unlocks

- **Rift level:** each rift opens one level above the opener's best.
- **Research:** Ivan's 5 notes unlock at 1, 5, 12, 25 and 50 shards studied
  (per player today; in Custodian mode, by the world: Not built).
- **Land:** group projects open closed areas (see Level Design Framework).
- **Workshop:** kits and upgrades for coins; tier 2 resources after the
  Southern Reach opens.
- **Long-tail balance** (Simulation special section): **unchecked.** Whether
  a farm of machines feeding requests out-earns rifts, and whether prices pace
  a casual player well, needs playtesting (Epic 4).

### Sandbox vs. Scenario

- **Default:** the open-ended shared island.
- **Game modes:** a server runs a single game mode, loaded when it starts:
  a set of scripts that adds goals and rules on top of the core game. This
  GDD's mode is **Custodian**. With no mode, the core game runs without the
  Custodian layer.
  - The core keeps its primitives (movement, collision, inventory, entities,
    dialogs, rifts, workshop, economy); scripts can use them but not break
    them.
  - Scripts react to events (a player joins, arrives on a map, gains or loses
    items, picks something up, uses something, an entity changes state, a
    dialog choice, a rift entered, cleared or left, stepping into an area, a
    tick) and can take over a Use, e.g. to give an NPC its own conversation.
  - The API: players (inventory, messages, teleport), entities (find, spawn,
    change state), timers, saved state per mode and per player, dialogs.
  - Modes refer to places by invisible **markers** and **areas**, so one map
    serves several modes, and a mode that doesn't use a marker ignores it.
  - Modes can generate rifts (level, seed, mechanics, rooms) and use a quest
    library (carry, collect, stand at, reach a map, talk to, clear a rift)
    shown in a **Quests** menu.
  - Safety: no file or OS access, a time budget per call; a script error is
    logged without stopping the server or other handlers.
  - Examples: **island_tour** (a first-day quest chain across the hub; steps
    count items however they arrive, so they have several solutions) and
    **rift_trials** (a ladder of fixed-seed rifts offered by a stone beside
    the portal, never forced: no forced failure).
  - Modes are checked against the Core Design Rules like any content, and
    note how they meet them at the top of their main script.
  - **One mode per server**, not chosen by players (see Greyvar and the
    Custodian Mode). **Not built:** per-mode changes to core rules (e.g.
    turning off the shared depot).

### Systems Map and Emergence Boundaries

```
deposits ──gather──▶ player ──put──▶ depot ◀──collect── machines ◀──kit, upgrades── coins
                       │               │                                          ▲
                       └──── craft ◀───┘                                          │
                              │                                                   │
              ┌───────────────┼──────────────┐                                    │
              ▼               ▼              ▼                                    │
        supply carts    group projects   lanterns                                │
              │               │              │                                    │
              └───────▶ rifts ◀──────────────┘ ──coins, shards────────────────────┘
                              │ shards ──▶ Ivan ──▶ coins, notes (story)
                              └─ requests (notice board) ◀── hay, shards, gems, coins

Custodian mode:  world progress ──▶ story stage (server)
                 progress report ──▶ LLM (≤3/h) ──▶ rifts (solver-checked), events, lines
```

**Emergence boundaries** (Simulation special section):

- **Allowed:** any player may take from the depot, refit another's machine,
  abandon a party's saved rift or load a cart with their own supplies. There
  are no permissions, claims or locks between players.
- **Made visible, not prevented:** the depot ledger shows who moved what.
- **Rationale:** servers are run among friends (pillar 1).
- **Prevented:** anything that makes a rift unsolvable or loses a player's
  items (pillar 3; loaded supplies return if a rift closes uncleared). The
  same holds for everything the LLM makes.

### End State

Open-ended: no ending, credits or reset. The long arc is the world story
(see World and Story) and the island growing.
The story has no ending (narrative design): the Custodian is unchanged and
play goes on. [NOTE FOR DESIGNER: long-term goals for an established island
are open.]
No prestige or reset system [ASSUMPTION].

### Core Puzzle Mechanics

Rifts are generated puzzle worlds; each is checked by a solver before anyone
enters.

- **Layout:** 2-4 stone rooms joined by locked doors; the exit teleporter in
  the last room. A sign by the entry says where the exit lies and how many
  doors stand between. Stepping back on the entry teleporter leaves.
- **The portal:** draws in anyone within 28 px and takes them at its centre;
  coming back, it throws them 2 cells clear.

| Mechanic | First level | What it asks |
|---|---|---|
| Levers | 1 | set a combination (a sign or a note in a chest gives it) |
| Key pots and chests | 2 | break the pot with the key, open the chest |
| Push blocks on plates | 3 | push (or pull back with Use) blocks onto plates, or stand on one |
| Supply carts | 4 | load the cart with crafted items |
| Timed switches | 5 | a lever that springs back: reach the door in time |
| Decoys | 5 | pots and levers that do nothing useful (pots give crystal shards) |
| Loop gate | 6 (four rooms) | a gate back to the start, opened from the far side |
| Dark rooms | 7 | see a little way, much further with a lantern |

**Interactions:** plates take a block or a standing player (co-op); carts
link the workshop to rifts; a lantern lights dark rooms but is never needed
to see the way (level 8's cart takes one as cargo).

### Puzzle Progression

- **Tutorial levels 1-3:** one mechanic each (levers, keys, blocks).
- **Workshop teaching 4-8:** carts at levels 4, 6 and 8 need 3 planks, 2
  rope and a lantern (common items). These carts are **required**, on
  purpose: they teach the workshop. Timed switches, decoys, loop gates and
  dark rooms come in one at a time. *Rule break on purpose:* level 5 adds
  both timed switches and decoys; decoys are a light extra, not a new way
  to solve.
- **Combined, level 9+:** the seed pairs mechanics, with longer lever
  combinations, more blocks, more decoys and tighter timers. A cart becomes a
  **shortcut**: a second way through its door, asking for planks, rope, a
  ladder, bricks, a lantern or a gear. The solver proves every level without
  carts.
- **Before entry:** if the next level has a cart or a dark room, the portal
  says so, what to bring and where it is made, and offers Enter / Not now.

### Level Structure

- Endless numbered rift levels, all generated and solver-checked. Levels 1-8
  have hand-tuned settings (the seed varies only the layout); from 9 the seed
  also picks and pairs the mechanics.
- **Saved rifts:** an unfinished portal rift **waits until it is cleared or
  abandoned**, as it was (design change 2026-11-21; built today: it expires
  after 1 hour, Epic 3). The portal offers to go back in (listing what its
  carts still need), abandon it, or not now. Cleared and abandoned rifts
  close; items
  loaded into an uncleared rift return (to the player, or the depot if
  they are away).
- **Parties:** players who step on the portal while its rift is open join it
  together. **Design (2026-11-21):** a party is up to **4 players**, and
  the rift's level is the **lowest** best level in the party, so nobody is
  left behind (built today: the opener's level, no cap; Epic 3).
- **Optional content:** the rift_trials mode's fixed-seed ladder (other
  modes only; not on a Custodian server).

### Player Assistance

- **Undo:** blocks can be pulled back out of corners.
- **Leave:** step back on the entry teleporter; the rift waits as it was
  (nothing is reset).
- **Hints:** entry sign (where the exit is, how many doors), lever combinations
  on signs or chest notes, the portal's supply preview.
- **No hint system and no skip, on purpose: co-op is the hint.** (In
  Custodian mode, the Custodian's hints are about the story, never the
  puzzle.) A stuck
  player asks a friend, brings one into the rift, or leaves and comes back
  (the rift waits). This serves pillar 1; solutions follow the world's rules
  (rule set 1, rule 2), so they can always be reasoned out.

### Replayability

- Every rift is a new seed; levels 1-8 keep the same mechanics but vary the
  layout.
- One daily notice-board request (the same for everyone, new at midnight UTC)
  and three rotating ones (every 4 hours), each once per player per period.
- Hard-way bonus for clearing a level without its shortcut cart.
- Fixed-seed ladders through game modes (rift_trials; other modes only).
- **Not built:** daily or weekly shared rifts.

### Local Multiplayer UX

- **Devices:** every player uses their own device: a phone (personal screen,
  touch controls) or a computer. No split screen; no several controllers on
  one screen.
- **Join:** open the link, or scan the **Join QR code** shown from the pause
  menu (and on the TV).
- **TV shared screen (Not built):** an optional second screen for the room,
  showing **group progress only**: the Join QR code, the shared current
  objective, project progress and recent achievements. No per-player
  ranking.
  **View-only:** no input; it cycles through its panels on its own.
  [NOTE FOR DESIGNER: decide whether the TV also shows the world map, who
  is where, or a live view into a rift.]
- **Join/drop:** players can join or leave at any time; progress is per
  player and per world, so nobody waits for anyone.
- **Spectating:** the TV is the spectator view.
- **Tutorials for new players:** no guided first session yet (Epic 2).

---

## The Custodian (live LLM)

**Not built.** The Custodian mode **requires an LLM**: it is both the meta
and the mode.

- **Cadence:** the server sends the LLM a status report **at most 3 times per
  hour (typically 2)**; each reply may make one change. Most play comes from the
  ordinary generator.
- **What it reads:** a summary of the world's and players' progress and
  status, including signs of how players are taking it (lore-journal
  progress, time in rifts, abandoned rifts). No personal data.
- **What it may change:**
  - **Rifts:** mechanics, parameters, layouts and text that the solver
    understands. Every LLM rift passes the solver like any other: **every
    rift is still proven solvable.**
  - **Challenges and events:** scripts in the mode sandbox for world events
    and flavour, never anything that can block a rift's exit or break a
    core primitive.
  - **Gifts:** small amounts of common items (e.g. supplies for the next
    rift), capped per player per day (cap tuned in Epic 4); **never coins**.
  - **Any rift**, including the teaching levels 1-8 and the level chosen,
    always within the solver and the Core Design Rules.
  - **Lines:** some of the Custodian's messages (rift intros, praise, small
    story hints: about the world, never how to solve a puzzle), in its
    voice. It never writes islanders' or Ivan's lines;
    everything else is hand-written.
- **How it adapts:** more comfort for frustrated players, more challenge for
  content ones. It encourages engagement and progress.
- **Guard rails:** the Core Design Rules and the pillars bind it. Every change
  is checked against them. It never lies, never punishes absence, never
  forces failure, is never pushy, and never uses dark patterns (streaks,
  FOMO, timers that punish leaving). It leaves out what the progress is
  *for*, and never mentions the Refusers. It **never touches what players
  make**: machines, crops, the depot, group projects. The **server** holds the story stage; the LLM may add
  small hints within the current stage but never moves the story on.
- **Disclosure:** the first time a player joins a Custodian server, the join
  screen says that a live LLM adapts the game (not how: its output is not
  predictable). It is shown once per player (a new browser id sees it again).
  Playing there is an opt-in: a player who declines doesn't join, and plays
  on a server running another mode.
- **Outage:** if the LLM provider is down or out of credit, **the Custodian
  sleeps**: play goes on with the generator and hand-written lines, and Jiles
  is "resting". A Custodian server needs an LLM configured to start.
- **Hosts:** told up front that the mode needs an LLM provider and costs a
  little per hour.
- **Jiles:** the Custodian's little robot, the face it speaks through
  (welcomes, rift messages). Formal, gentle, encouraging, slightly too
  perfect; never jokes.
- **Messages** are short and waved away with one press; they never block
  play.

---

## World and Story

The full story and world are in the narrative design document:
**[narrative-design.md](../../../narrative-design.md)**. Summary:

- **Premise:** the Custodian took over Earth without war and provided for
  every need; humans became reliant. It now challenges the players to win
  back their independence. Their progress builds a better AI and a better
  cage; whether that is bad is the players' grey area.
- **Themes:** dependence vs autonomy; the comfortable cage; grey areas (do
  you enjoy it?); "Is being kept engaged good for us?"
- **Structure:** four parts (comfort, autonomy, realisation, open) and 16
  story beats, unlocked by **shared world progress**. No ending: play goes
  on.
- **Characters:** the players (ordinary reliant humans); the Custodian
  through Jiles; six islanders (content, reliant humans; Ivan the curious
  one, the only one with an arc). Factions: the Content and the (rumoured)
  Refusers.
- **Delivery:** shown, never cutscenes; all optional (casual players can
  ignore it).
- **Intent:** the Custodian is not a villain; it may really be care. Players
  may embrace the comfort, push against it, or ignore the story and enjoy
  the puzzles: all three are valid, and the game never picks. Independence is
  "earned" with the Custodian's own rewards, on purpose. What players make
  *together* stays theirs. The story never punishes play.

### Story Systems (Not built)

| System | What players get | Rules |
|---|---|---|
| **Story stage** | beats unlock from shared world progress: world rift depth (the deepest rift level cleared by anyone), group projects, first machine, world total of shards studied. Beats 1-2 are per player (first join, first arrival). | held by the server; the LLM never advances it. Beats 9 and 12 are LLM content within the current stage, not triggers. The story never unlocks mechanics. |
| **Ivan's notes** | the 5 notes unlock at 1, 5, 12, 25 and 50 shards studied **by the world** | Custodian mode only (other modes: per player); any player can read a note once the world has unlocked it |
| **Item descriptions** | every item has a one-line description; a few carry hints | about 25 items today |
| **Relics** | rare old-world finds dug up while gathering or in certain spots; Ivan identifies them | about 10 to start; find rate and reward [NOTE FOR DESIGNER] |
| **Lore journal** | a menu collecting every found item description, relic and note | shows only what a player has found (a note enters it once read); never hints at what's missing |
| **The coin's mark** | the mark on rift coins recurs on the portal, in rifts, on Jiles and in island stonework | flavour only |
| **The island changes** | at rift-depth milestones the island grows more beautiful, tidier and more enclosed ("for your safety") | never blocks a route needed for play; milestones [NOTE FOR DESIGNER] |
| **Familiar walls** | a later rift or area reuses a layout the players solved earlier | still solver-checked; trigger level [NOTE FOR DESIGNER] |
| **Join screen** | the Custodian's first words and the LLM disclosure | shown on first joining a Custodian server |

---

## Progression and Balance

### Player Progression

| Track | Measure | Gates |
|---|---|---|
| Rift depth | best rift level cleared | the next rift's level; group projects (Southern Reach needs level 2) |
| Workshop | machines and upgrades owned by the world | resource rate |
| Research | shards studied (notes at 1, 5, 12, 25, 50; per player today, the world total in Custodian mode) | the world story |
| Island | projects completed | new land and resource tiers |
| Looks | free | none (self-expression) |

### Difficulty Curve

One new rift mechanic per level for levels 1-8 (level 5 adds decoys too, on
purpose), then pairs and tighter
parameters from level 9 (see Puzzle Progression). The workshop is taught as
rifts start to need it: the portal and the "cleared" message say what the
next level needs and where it is made.

### Economy and Resources

See Economic and Resource Loops for sources, sinks and guard rails, and
Primary Mechanics for rates and prices.

**Rewards:** rift coins by the exit (2 + level/2, up to 8); hard-way bonus
(3 + level/2 each) for clearing without the shortcut cart; crystal shards from
decoy pots; notice-board requests pay 2-14 coins, gems or seeds.

**Unchecked:** whether prices pace a casual player well, and whether
machines plus requests out-earn rifts (Epic 4).

---

## Level Design Framework

### Level Types

| Type | Description |
|---|---|
| **Hub maps** | the island, made of 16x16-cell maps with hills, ladders, interiors and walking behind roofs and trees |
| **Interiors** | each house has its own interior (shops, homes, the bank) |
| **Rifts** | generated 2-4 room puzzle worlds |
| **Closed areas** | places that open when a group project is done: a broken bridge that won't carry you until it is repaired (the Southern Reach), or whole maps that refuse you at the edge; either way you are told why |

**The hub: isleOfStarting**

| Map | Contents |
|---|---|
| 1.1 | **The plaza** (spawn): the rift portal on its dais, the notice board, fountain, benches, lamps |
| 1.0 | **The beach and hill:** woodpile, stone outcrop, sand mound and spring (tier 1 deposits); Mabel the Machinist; the depot; the broken bridge south; ladders up the cliff |
| 1.2 | **The village:** Claire's salon, Bill's farmhouse; a lane south to the craft quarter |
| 2.2 | **The craft quarter:** the carpenter's workshop (workbench), the pottery (kiln) and the smithy (forge), each with its station inside, round a small square; paths to the beach and west towards the Southern Reach |
| 0.0 | **The upper hill:** Geraldine's tailor shop, Professor Ivan's house |
| 0.1 | Herman's Rift Bank |
| 2.0 | **The Southern Reach:** an island cut off by the sea, reached only over the bridge from 1.0's beach, which starts broken (repairing it is the group project): iron, coal, clay and copper deposits, the washed-up chest |
| 2.1 | **The sandy cove:** the main island's south shore, open from the plaza |
| 0.3, 1.3, 2.3, 3.2 | **The shore:** where the island runs off the 3x3 it tapers into the sea (the east headland past the village, a spit of beach south of the smithy); beyond them, open sea all round |

**Islanders**

| Who | Where | Does |
|---|---|---|
| Bill | farmhouse, 1.2 | farmer; gives hay seeds |
| Claire | salon, 1.2 | hairstyles, hair colour, beards |
| Geraldine | tailor shop, 0.0 | dresses, shirts, trousers, shoes |
| Herman | bank, 0.1 | banks rift coins |
| Professor Ivan | house, 0.0 | the rift scholar: studies shards, shares his notes; skin tones |
| Mabel the Machinist | beach, 1.0 | sells machine kits and upgrades |
| **Jiles** (Custodian mode, Not built) | [NOTE FOR DESIGNER: where] | the Custodian's little robot: welcomes, rift messages |

### Level Progression

- **The Southern Reach** (2.0, 2.1): rebuild the causeway on the 1.0 beach
  with 12 planks, 4 rope and 10 stone, after someone has cleared rift level 2.
  Brings the tier 2 deposits, needed for bricks, ingots, gears and lanterns
  (and so for level 8's cart).
- Players contribute to a project at its site, from their pockets or the
  depot.
- Every project's materials must be makeable before it opens (tested).
- **Not built:** new regions of the island (or islets reached from it) with
  tier 3 (crystal veins, gold, rare
  woods); a visible barrier along 1.1's south edge.

---

## Art and Audio Direction

### Art Style

- 8-bit pixel art, **flat 2D top-down front view** (never 3/4 or isometric).
- **Grids:** world 16 px (terrain, walls, movement, collision); fine 8 px
  (props, furniture placement, footprints, decals).
- **Characters:** a character is one tile; adults 33x33 frames on a layered
  rig (looks combine parts).
- **Scale:** game spaces over realism: houses and furniture larger than
  strict scale beside the player.
- **Colour:** at most 16 colours per asset; binary alpha; every character
  and prop contrasts against every ground it stands on (checked by tool).
- **UI:** HTML over the game in the same pixel style, colours from one token
  set, WCAG AA tested.
- **Custodian mode:** Jiles, a little robot (one tile, like any character);
  the coin's mark as a recurring symbol; relic icons; rifts cool and
  clinical against the warm island; at later story stages the island looks
  subtly "more perfect"; old-world fragment props (concrete, a road sign,
  rusted metal) at the edges, under cliffs and in the Southern Reach's sand;
  Ivan's relic collection on display in his house.

### Audio and Music

- **Built:** music, with on/off.
- **Not built:** music per place and sound for actions. Custodian mode:
  natural island ambience, near-silence and a soft hum in rifts; the
  portal's hum is the Custodian's only sound; cozy themes on the island,
  sparse tones in rifts, no theme for the Custodian; text only, no voice.
  [NOTE FOR DESIGNER: core (non-Custodian) audio direction is open.]

---

## Technical Specifications

### Performance Requirements

[ASSUMPTION: targets below are proposals, not yet measured.]

- 60 FPS on desktop browsers; 30 FPS or better on a mid-range phone from
  2021, measured over a 10-minute session in the hub with 8 players.
- A rift is generated and solver-checked in under 2 s.
- Time from opening the link to playing: under 10 s on a home connection.
- Supports 2-16 players per server.

### Platform-Specific Details

- **Browsers:** current desktop and mobile browsers; no install.
- **Mobile:** touch controls (D-pad, Use button), portrait or landscape
  [ASSUMPTION].
- **TV:** any browser on or connected to the TV (smart TV, laptop on HDMI)
  as the TV shared screen (Not built).
- **Server:** self-hosted and authoritative: the server decides every outcome
  (movement, interactions, puzzles, production, the economy), which is what
  lets a host run different rules and game modes. Rules and content live in server data so hosts can
  configure a server differently.
- **Open source:** documented hosting, content and game-mode authoring.
- **Custodian mode:** an LLM provider configured by the host (required to
  start); at most 3 LLM calls per hour (typically 2); only summarised game progress is
  sent; LLM-written scripts run in the mode sandbox (time budget, no files
  or OS). Text in data files, English only [ASSUMPTION], LLM lines
  included.

### Asset Requirements

- Characters, props, buildings, deposits, machines and UI follow the art
  rules above and pass the contrast check.
- Every new islander needs a rig look, portrait and dialog.
- Every new mechanic needs world art readable on all grounds, and a sign or
  hint text.
- Custodian mode: Jiles (rig or sprite, portrait); about 10 relics (icons,
  description, Ivan's line); a description for every item; the coin's mark;
  island variants for the "more perfect" stages. About 3,000-5,000
  player-facing words plus a 2,000-3,000-word lore brief for the LLM.

---

## Development Epics

### Epic Structure

Proposed from GDD.md's Not built items, open questions and the new TV,
story and open-source goals. Details in `epics.md`.
[NOTE FOR DESIGNER: confirm, reorder or cut.]

| # | Epic | Delivers | Pillar |
|---|---|---|---|
| 1 | TV shared screen | room view: Join QR code, objective, group progress | Better together |
| 2 | First session | a guided first 10 minutes for a new player | Satisfaction in minutes |
| 3 | Rift persistence and parties | saved rifts survive restarts; party level and size | Problems you reason out, Better together |
| 4 | Economy playtest and tuning | measured pacing; Herman withdrawals | Satisfaction in minutes |
| 5 | Custodian story systems | story stage, world shard tally, item descriptions, relics, lore journal, Jiles, the island changing, familiar walls, the join screen, the coin's mark, the LLM lore brief | all (tone, motivation) |
| 6 | New regions and tier 3 | new regions of the island, tier 3 resources, hazards | Satisfaction in minutes |
| 7 | Game modes for hosts | per-mode core rules; a second full mode (one mode per server, chosen by the host) | Better together |
| 8 | Audio | music per place, sound for actions | all (mood) |
| 9 | Accessibility pass | real screen-reader test, key remapping, colour-blind check of world art | Better together |
| 10 | Open-source hosting and content | hosting guide, content and mode authoring docs, examples | (project goal 5) |
| 11 | The live Custodian | status reports, the LLM loop (at most 3 calls per hour), solver-bound LLM rifts, voice-bound lines, sandboxed event scripts, design-rule checks, sleeping on outage, host setup | all (project goal 6) |

**Suggested sequence:** 2 → 1 → 3 → 5 → 11 → 4 → 6, with 8-10 alongside
and 7 when a second mode is wanted. Story systems (5) come before the live
Custodian (11) so the Custodian has a story stage to follow.

---

## Success Metrics

### Technical Metrics

[ASSUMPTION: targets proposed, not yet agreed.]

- Performance targets in Technical Specifications met on the reference
  devices.
- Zero unsolvable rifts, including LLM-made ones (solver-checked; any report
  is a bug).
- Custodian mode: never more than 3 LLM calls per hour; zero generated
  changes that break the Core Design Rules; every player sees the LLM
  disclosure before playing; an LLM outage never stops play.
- No lost player items or progress across a server restart (today saved
  rifts and items loaded into them are lost; Epic 3).
- Accessibility: all UI contrast tests pass; every action works by each of
  the four inputs.

### Gameplay Metrics

[ASSUMPTION: proposed; measured in playtests (Epic 4).]

- A new player clears rift level 1 within 10 minutes of joining.
- A 5-minute return session ends with at least one reward (collect, request
  or rift room).
- In co-op playtests, most rift parties have 2+ players, and players report
  that others helped.
- No playtester feels a rift was unfair or needed guessing (rule set 1,
  rule 2).

---

## Out of Scope

**Cut for good:**

- Combat, damage, death.
- Split screen, or several controllers on one screen.
- Per-player competitive ranking in the core game (the TV shows group
  progress only; a competitive game mode stays an open question).
- RPG systems: stats, levelling, classes.
- Permissions, claims or locks between players.
- Choosing a mode in game, or more than one mode at once on a server.
- Custodian mode: the LLM deciding the story stage; LLM scripts that can
  block a rift's exit; dark patterns of any kind; branching story dialogue or
  endings; cutscenes; voice acting.

**Deferred** (see Development Epics and Open Questions):

- Tier 3 regions; daily shared rifts.

**Undecided** (see the NOTE FOR DESIGNER tags): player building or
decorating; day/night and seasons.

**Assumed out of scope** [ASSUMPTION]: native app-store builds,
monetisation.

---

## Assumptions and Dependencies

**Dependencies:** players have a modern browser; a host runs the server;
in-room play assumes a local network or internet access for every device.
Custodian mode depends on an LLM provider the host configures.

### Open Questions

- **Game modes:** which modes and rule sets to offer next (e.g. a timed or
  competitive mode, a creative mode, stronger co-op rules); which core rules a mode may change.
- **Progression and the long game:** beyond rift level and coins;
  long-term goals for an established island.
- **Gems:** where they are made and what they are for.
- **Economy tuning:** prices, rates and payouts after playtesting.
- **Hazards:** fire is an **obstacle only**: it blocks a path or a deposit until put out with water, and never hurts or destroys anything (Epic 6).
- **Onboarding:** a first-session flow for a new player (Epic 2).
- **An endgame:** the story has no ending (decided in the narrative design);
  long-term goals for an established island are still open.
- **Saved rifts across restarts** (Epic 3).
- **Herman withdrawals** (Epic 4).
- **New regions and tier 3** (Epic 6). Each server is one island; new land is regions of it.
- **Audio:** music and sound for places and actions (Epic 8).
- **Accessibility:** a screen-reader pass with real assistive technology;
  remapping keys; colour-blind checks on the world art (Epic 9).
- **Custodian mode** (details in the narrative design):
  - Jiles's home, and whether players know at first that Jiles is the
    Custodian.
  - What players find at the Centre of the lattice (beat 15).
  - What the Refusers do, and whether a lore hunter ever finds them.
  - The rift levels that trigger Familiar Walls (beat 11) and the island's
    changes (beat 13).
  - Relic find rate and reward.
  - Personalities of the five islanders other than Ivan.
  - How LLM changes are checked against the Core Design Rules (automated
    checker, solver only, or both) and what "one change" covers: for
    `gds-game-architecture`.
  - "No personal data": exactly what the report leaves out (player ids,
    names, chat) [ASSUMPTION: no ids, names or free text; only counts and
    progress].

### Design review against the Core Design Rules

How the built game meets the rules:

- **Always show the goal (1.1):** the portal is in sight from spawn; it
  previews a rift's carts and dark rooms; an entry sign points to the exit;
  the south is visible from the hub.
- **No forced failure (1.3):** blocks can be pulled back; a rift can be left
  and resumed; loaded supplies come back if it closes uncleared; the solver
  proves every rift solvable, and from level 9 solvable without carts
  (carts at levels 4, 6 and 8 are required on purpose, to teach the
  workshop).
- **It's the people (1.4):** six islanders, a notice board of their
  requests, shared machines, depot and projects, parties in rifts.
- **Pat on the back (1.6):** coins at every exit, growing with depth; the
  hard-way bonus; Ivan's notes; new land.
- **Smarter, harder (1.7):** one new mechanic per level, then pairs; the
  portal and "cleared" message teach the workshop as rifts start to need it.
- **Think 3D (1.8):** hills, ladders, interiors, walking behind roofs and
  tall furniture.
- **Connected (1.9):** four-room rifts loop back to the start.
- **Multiple solutions (2.1):** from level 9 a cart is a second way through
  a door; plates take a block or a friend.
- **Not "which item do I have?" (2.3):** carts take common, many-use items;
  lanterns help in dark rooms but are never needed to see the way.
- **Mood (2.5):** calm island, mysterious rifts; benches and the plaza for
  release.
- **Choice and consequence (3):** three upgrade slots; shortcut or the hard
  way.

**Custodian mode** (design; deliberate tensions noted):

- **No forced failure (1.3):** LLM rifts are solver-checked; LLM scripts
  never block a rift's exit; an LLM outage never stops play.
- **Players do; NPCs watch (1.5):** Jiles and the Custodian praise and
  adapt; they never solve or take the satisfying action.
- **Connected and geometry (1.9, 2.4), tension on purpose:** the island's
  "more enclosed" stages (beat 13) add barriers, but never block a route
  needed for play, and never remove a loop.
- **No blocking text, one break on purpose:** the join-screen disclosure is
  shown once per player, because honest disclosure is required.
- **Pat on the back (1.6), tension on purpose:** independence is earned with
  the Custodian's own rewards; dependence is built into the reward loop as
  the theme.
- **Dark patterns:** daily and rotating requests reward presence but never
  punish absence, so they stay within the Custodian's own rule.

**Known weaknesses:**

| Weakness | Rule at stake | Status |
|---|---|---|
| One player can empty the depot or misuse shared things | Better together, rule set 1, rule 4 | accepted as emergent behaviour; the ledger makes it visible |
| Saved rifts are lost on a server restart, and expire after 1 hour (design: never expire) | rule set 1, rule 3; pillar 2 | open (Epic 3) |
| A party's rift level is the opener's, not the party's (design: lowest in the party, up to 4) | rule set 1, rule 7 | open (Epic 3) |
| Levels 1-8 have the same mechanics every time; carts and dark rooms fixed per level | variety | open |
| Fetching supplies can still feel like errands | rule set 1, rule 2 | mitigated: previews, depot crafting, saved rifts, loops, optional carts from level 9 |
| The economy is untested in play | rule set 1, rule 6 | open (Epic 4) |
| Many systems meet a new player at once | rule set 1, rule 7 | partly: workshop taught as rifts need it; no guided first session (Epic 2) |

### Assumptions Index

1. Gamepad walks and uses in the world; the hotbar has no gamepad mapping yet (Controls).
2. No prestige or reset system (End State).
3. Performance targets (Technical Specifications).
4. Mobile works in portrait and landscape (Platform-Specific Details).
5. Technical success metrics (Success Metrics: Technical Metrics).
6. Gameplay success metrics (Success Metrics: Gameplay Metrics).
7. Native app-store builds and monetisation out of scope.
8. Text is English only, LLM lines included (Technical Specifications: Platform-Specific Details).
9. The LLM's report holds no player ids, names or free text (Open Questions).

---

## References

### Related documents and code

| Document or code | Covers |
|---|---|
| `res/ART_RULES.md` | art: grids, scale, perspective, colour, props and buildings |
| `res/UI_RULES.md` | menus, dialogs and HUD: tokens, controls, input, accessibility |
| `res/sprites/README.md` | the character rig and sprite pipeline |
| `res/sprites/interiors/README.md` | furniture, buildings, the plaza, seats |
| `res/sprites/workshop/README.md` | resource, machine and station art |
| `server/dat/worlds/PUZZLES.md` | puzzle mechanics, doors, caves and rifts |
| `server/dat/NPCS.md` | NPCs, dialogs, Ivan's research, the notice board, shops, player profiles |
| `server/README.md` | running the server; joining from another device |
| `server/dat/{machines,shops,unlocks,supplies,requests}.yml` | the workshop, shops, projects, supply sources, requests |
| `server/dat/worlds/isleOfStarting_dev_tiled` | the hub maps |
| `world-generator/pkg/puzzlegen` | the rift generator and solver |
| `_bmad-output/narrative-design.md` | the Custodian mode's story, world, characters and story systems |
| `server/dat/modes/README.md` | game modes: the Lua API, events, quests, examples |

### Sources

- Warren Spector, [Postmortem: Ion Storm's *Deus Ex*](https://www.gamedeveloper.com/design/postmortem-ion-storm-s-i-deus-ex-i-),
  Game Developer, 2000: the Rules of Role-Playing and the Amendments &
  Addenda.
- [The story behind Liberty Island, Deus Ex's most iconic level](https://pcgamer.com/the-story-behind-liberty-island-deus-exs-most-iconic-level),
  PC Gamer: every level supports stealth, combat and hacking; negative space
  between encounter spaces.
- [Level design analysis: Deus Ex's Liberty Island, part 1](https://www.gamedeveloper.com/design/level-design-analysis-deus-ex-s-liberty-island---part-1),
  Game Developer: object placement.
