# Greyvar Game Design Document

A living document: what Greyvar is, the rules every design decision is
checked against, and how each system works today. Started 2026-11-21;
brought up to date with the built game on 2026-11-21. Detailed, system-level
docs live next to the data they describe and are linked from section 15.
Anything not yet built is marked **Not built** or listed in section 14.

## 1. Vision

Greyvar is an **easy, casual multiplayer game** of puzzles, building and
island life, in an 8-bit, top-down art style.

- **Audience:** adult casual players. Sessions can be a few minutes (collect
  from the machines, do a notice-board request) or an evening (a run of
  rifts with friends). Nothing punishes being away: machines keep working,
  a left rift waits, and progress is saved.
- **Platforms:** mobile, desktop and the web, all through the browser. Every
  action works by keyboard, by mouse, or by touch (section 4).
- **One shared game:** everyone connected to a server plays in the same
  world and is assumed to be co-operating. Joining is easy: open the link,
  or scan the **Join QR code** another player shows from the pause menu.
- **Server-authoritative:** the server owns the rules: movement and
  collision, every interaction, dialogs, puzzles, production and the
  economy. Clients draw and send intentions. This is what lets a server
  run **different game modes and gameplay rules** (section 13).
- **Weak co-op rules, emergent behaviour:** co-operation is encouraged by
  design (shared machines and stockpile, group projects, parties in rifts),
  but enforced only lightly. Players can take from the shared depot, refit
  other players' machines, abandon a party's saved rift or load a cart with
  their own supplies. Griefing or changing other players' things is
  **allowed as emergent behaviour**; the game makes it visible (the depot
  ledger) rather than impossible.
- **Three pillars:**
  1. **Rifts:** generated puzzle worlds, solved alone or together, that get
     harder and draw on the workshop (sections 7).
  2. **The workshop:** resources, machines, crafting and building that keep
     working while you are away (section 8).
  3. **Island life:** islanders to help and be helped by, looks to try on,
     places to sit and meet (sections 6 and 9).
- **Tone:** warm, curious and unhurried on the island; mysterious in the
  rifts (2.2.5).

## 2. Core design rules

These rules are **core** to Greyvar: every level, puzzle, system and NPC is
checked against them. They come from Ion Storm's *Deus Ex* (2000): Warren
Spector's "Rules of Role-Playing" (1997) and Harvey Smith's "Amendments &
Addenda" (1998), as published in Spector's postmortem (sources in section 16).
The headings are their titles; the bodies paraphrase them. Each one has a
note on what it means for Greyvar, a casual co-op puzzle game rather than an
action role-playing game.

### 2.1 The Rules of Role-Playing (Spector, 1997)

1. **"Always show the goal."** Players should see the next goal, or an
   intriguing mystery, before they can reach or explain it.
   *Greyvar:* a rift's exit, a locked door or a chest should be visible (or
   hinted at) before the way to it is. The portal is in sight from the hub's
   spawn.

2. **"Problems not puzzles."** Build obstacle courses, not jigsaws.
   Situations make logical sense, solutions never depend on reading the
   designer's mind, and there is always more than one way past an obstacle.
   *Greyvar:* every mechanic behaves the same everywhere (a lever is always
   a lever), so players reason from the world rather than guessing. See 2.2
   rule 1 for multiple solutions.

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

### 2.2 The Deus Ex Rules: Amendments & Addenda (Smith, 1998)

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

### 2.3 Further principles from the Deus Ex team

- **Choice and consequence.** The two words heard most during
  development. The game adapts to the player's way of playing rather than
  imposing the designers'.
- **Great game spaces over literal realism.** Real places were picked because
  they are naturally great to play in (interconnected, multi-level), and
  realism never got in the way of fun. *Greyvar:* the same goes for scale
  (houses are bigger than realistic beside the player; see
  `res/ART_RULES.md`).
- **More than one approach per level.** Every Deus Ex level supported
  stealth, combat and hacking, with extras such as bribery. *Greyvar:* every
  rift and puzzle area should support more than one approach, for example
  solo and co-op, or careful planning and quick experiment.
- **Contrast between encounters.** Quiet "negative space" between encounter
  spaces lets each one land. *Greyvar:* rest rooms between puzzle rooms; the
  hub between rifts.
- **No trivial object placement.** Objects have clear uses, placed where
  they suggest them (a crowbar beside crates). *Greyvar:* a push block near a
  plate, a key near its chest's room; decoys (the rift's shard pots) are
  deliberate.


## 3. Structure: the loops

```
rift ──coins, shards──▶ hub ──coins──▶ machines + upgrades
  ▲                                         │
  │                                  resources (deposits)
  │                                         ▼
  └──── supplies, lantern ◀──────────── crafting
```

- **Rift loop:** step on the portal in the plaza, solve the generated rift,
  bring back rift coins and crystal shards.
- **Workshop loop:** machines on resource deposits fill the shared depot;
  stations turn resources into crafted items.
- **How they join:** coins buy machine kits and upgrades; deeper rifts have
  supply carts that take crafted items, and dark rooms a lantern lights; a
  left rift waits, so a party can go home to make what it needs and return.
- **Island loop:** notice-board requests, Ivan's research and the islanders'
  shops give smaller goals between rifts, and group projects open new land.

## 4. Players

**Identity and persistence.** The browser keeps a random player id
(`webclient/js/playerId.js`) and sends it when connecting; the server names
the player by it, so everything below survives reconnects and restarts. A
second tab with the same id plays as an unsaved guest. Saved per player:
inventory, banked rift coins (Herman), best rift level, Ivan's research
tally, notice-board progress. Saved per world: machines, the depot, crops,
unlock projects. Not saved across a server restart: rifts (including saved
ones; section 14) and where a player stands (everyone starts at the plaza).

**Controls.** Every action has a keyboard, mouse and touch way:

| Action | Keyboard | Mouse | Touch |
|---|---|---|---|
| Walk | WASD / arrows | click a spot: the server finds the path (`walkto.go`); near a map edge, onto the next map | on-screen D-pad, or tap a spot |
| Use | E | | a **Use** button that appears only when using would do something, labelled with what (Talk, Sit, Gather, Build, Craft, Collect...) |
| Hotbar | 1-8 | wheel, click | tap |
| Menus | Esc, arrows/WASD, Enter/E, Tab | hover, click | Menu button, tap options, swipe long lists |
| Music on/off, fullscreen | M, F (anywhere, menus too) | Settings, Menu | Settings, Menu |

A **gamepad** works in menus and dialogs too: d-pad or stick to move, A to
choose, B to go back. The use hint comes from the server (`use_hint.go`), so
the label is always what will happen.

**Interface and accessibility.** Menus and NPC dialogs are one system
(`webclient/js/ui`, rules in `res/UI_RULES.md`), drawn as HTML over the game
in the same pixel style as the HUD:

- **One focus model:** keys, gamepad, mouse and touch all move the same
  focus, shown by a yellow ring. On-screen hints follow the last input
  used.
- **Controls:** list items, radio groups (yes/no in place of checkboxes)
  and sliders.
- **NPC dialogs** are a traditional box at the bottom of the screen, or at
  the top when the speaker is low, so they stay visible. The box has a
  nameplate, the speaker's portrait, text that types out (a press skips
  it), pages with a continue mark, then the choices.
- **Item amounts** show as a count and the item's icon ("6x" and the
  planks icon), read as "6 planks".
- **Accessibility is a requirement, not an extra:**
  - WCAG 2.2 AA contrast, checked by tests: 4.5:1 for text, 3:1 for
    controls and focus.
  - 16px or larger text; touch targets of 44px or more.
  - States are never shown by colour alone: selected options have a check
    mark, and disabled items a cross and a reason.
  - Screen readers hear names, roles and values, the dialog text and HUD
    messages.
  - Reduced motion is respected.
- **Settings** (saved per device): text size (up to 200%), pixel or plain
  font, dialog text speed (including instant), high contrast, reduced
  motion, menu size, control hints, touch controls, music.

**Looks.** Players are adult characters on a layered rig: hairstyles and
colours, beards (Claire), dresses, shirts, trousers and shoes (Geraldine),
skin tones (Ivan's Chromatic Tonifier). Mannequins in the shops let players
try an outfit on. Looks are free: they are self-expression, not progress.

**Social.** Benches, chairs and sofas can be sat on (Use), alone or side by
side. The plaza is the meeting point: spawn, portal, fountain, notice board.

## 5. Multiplayer and co-operation

- **One world, one game:** everyone on a server shares the hub, its
  machines, depot, crops and projects.
- **Parties in rifts:** players who step on the same portal while its rift
  is open join it together; puzzles have parts two can share (a friend on a
  plate). The rift's level is set by the player who opened it.
- **Shared ownership:** machines belong to the world: anyone may build,
  refit or check them. Their output goes to the world's depot, which anyone
  can take from or add to; a ledger shows who did what. Unlock projects take
  everyone's contributions.
- **Weak enforcement:** there are no permissions, claims or locks between
  players. What one player does (empty the depot, fill another's machine
  slots, abandon a saved rift, load a cart) is allowed. The design leans on
  visibility (the ledger, shared goals) and on the server being among
  friends.
- **Server authority:** clients never decide outcomes; the server checks
  every move and use. Rules live in data on the server (`server/dat`), so a
  server can be configured differently, and later run other modes.

## 6. The hub world: isleOfStarting

The hub is a small island of 16x16-cell maps (`server/dat/worlds/isleOfStarting_dev_tiled`):

| Map | What is there |
|---|---|
| 1.1 | **The plaza** (spawn): the rift portal on its dais, the notice board, fountain, benches, lamps |
| 1.0 | **The beach and hill:** woodpile, stone outcrop, sand mound and spring (tier 1 deposits); Mabel the Machinist; the depot; the broken causeway south; ladders up the cliff |
| 1.2 | **The village:** Claire's salon, Bill's farmhouse, the workbench, kiln and forge |
| 0.0 | **The hill:** Geraldine's tailor shop, Professor Ivan's house |
| 0.1 | Herman's Rift Bank |
| 2.0, 2.1 | **The Southern Reach** (closed until the causeway is rebuilt): iron, coal, clay and copper deposits |

Houses are whole-house props with their own interiors. Maps follow section 2:
hills with steps, interiors, walking behind roofs and trees.

**Islanders** (`server/dat/NPCS.md`):

| Who | Where | Does |
|---|---|---|
| Bill | farmhouse, 1.2 | farmer; gives hay seeds |
| Claire | salon, 1.2 | hairstyles, hair colour, beards |
| Geraldine | tailor shop, 0.0 | dresses, shirts, trousers, shoes |
| Herman | bank, 0.1 | banks rift coins |
| Professor Ivan | house, 0.0 | the rift scholar: studies shards, shares his notes; skin tones |
| Mabel the Machinist | beach, 1.0 | sells machine kits and upgrades |

## 7. Rifts

Rifts are generated puzzle worlds (`world-generator/pkg/puzzlegen`); every
one is checked by a solver before anyone enters it. Details:
`server/dat/worlds/PUZZLES.md`.

- **The portal:** its gravity draws in anyone within 28 px and takes them at
  its centre; coming back, it throws them 2 cells clear. A new rift is one
  level above the opener's best.
- **Before entry:** if the next level has a supply cart or a dark room, the
  portal says so, what to bring, where it is made, and offers Enter / Not
  now (2.1.1).
- **Inside:** 2-4 stone rooms joined by locked doors, the exit teleporter in
  the last. A sign by the entry says where the exit lies and how many doors
  stand between. Stepping back on the entry teleporter leaves.
- **Mechanics**, introduced one per level then combined:

  | Mechanic | First level | What it asks |
  |---|---|---|
  | Levers | 1 | set a combination (a sign or a note in a chest gives it) |
  | Key pots and chests | 2 | break the pot with the key, open the chest |
  | Push blocks on plates | 3 | push (or pull back with Use) blocks onto plates, or stand on one |
  | Supply carts | 4 | load the cart with crafted items |
  | Timed switches | 5 | a lever that springs back: reach the door in time |
  | Dark rooms | 7 | see a little way, much further with a lantern |
  | Loop gate | 6 (four rooms) | a gate back to the start, opened from the far side |
  | Decoys | 5 | pots and levers that do nothing useful (pots give crystal shards) |

- **Supply carts:** levels 4, 6 and 8 need 3 planks, 2 rope and a lantern
  (teaching the workshop; common items). From level 9 a cart is a
  **shortcut**: a second way through its door (`open_when ... | cart=loaded`),
  drawn from planks, rope, a ladder, bricks, a lantern or a gear. The solver
  proves every level without carts (2.2.1).
- **Saved rifts:** a portal rift left unfinished waits an hour, as it was.
  The portal then offers to go back in (listing what its carts still need),
  abandon it, or not now. Cleared, abandoned and expired rifts close; items
  loaded into an uncleared rift come back (to the player, or the depot if
  they are away).
- **Rewards:** rift coins by the exit (2 + level/2, up to 8); a hard-way
  bonus (3 + level/2 each) for clearing a level without its shortcut cart;
  crystal shards from decoy pots; the next level's needs told on clearing.
- **Difficulty:** levels 1-8 are hand-tuned; from 9 the seed pairs mechanics,
  with longer lever combinations, more blocks, more decoys and tighter
  timers.

## 8. The workshop

**Resources** (`server/dat/itemdefs`): wood, stone, water, sand (tier 1, the
hub); iron ore, coal, clay, copper ore (tier 2, the Southern Reach); hay
(farmed). Crystal shards and rift coins come only from rifts.

**Deposits** (`server/dat/entdefs/deposit_*.yml`): use one to gather one of
its resource; it then rests for that player for 6 seconds. Deposits never
run out.

**Machines** (`server/dat/machines.yml`, `machines.go`): use a kit on a
matching deposit to build one there. They produce on timestamps, also while
the server is down, until their storage is full; checking a machine (or
opening the depot) sends its output to the depot.

| Machine | Works | Every | Storage | Kit price |
|---|---|---|---|---|
| Woodcutter | wood | 20 s | 20 | 12 |
| Quarry | stone | 25 s | 20 | 12 |
| Pump | water | 15 s | 20 | 10 |
| Sifter | sand | 20 s | 20 | 10 |
| Drill | iron ore, coal, copper ore, clay | 40 s, one water per cycle | 15 | 30 |

**Upgrades** (`upgrades.go`), three slots per machine, bought from Mabel:
speed (cycles 25% faster, 18 coins), yield (+1 per cycle, 24), storage (+10,
12), efficiency (half the water, drill only, 15). Slots make upgrading a
choice (2.3).

**The depot** (`depot.go`): the world's shared stockpile on the beach. Take
any item, put in what you carry; a ledger lists the latest moves.

**Crafting** (`crafting.go`, `server/dat/recipes`): using a station lists
its recipes; ingredients come from what you carry, then the depot.

| Station | Makes |
|---|---|
| Workbench | planks (2 wood → 3), rope (2 hay), ladder (4 planks, rope), bridge kit (6 planks, 2 rope) |
| Kiln | bricks (2 clay, coal → 2), glass (3 sand) |
| Forge | iron ingot (2 iron ore, coal), iron key (ingot), gear (ingot, copper ore), lantern (glass, ingot) |

**Farming** (`crops.go`): hold hay seeds and use an empty grass cell to
plant; hay grows in about 75 s (also while away) and gives 2 hay and a seed
back. New players start with 5 seeds; Bill gives more.

**Where supplies come from** is written for players in `server/dat/supplies.yml`
and told at the portal and on clearing a rift (2.1.7).

## 9. Island life

- **Herman's bank:** deposit carried rift coins; banked coins are safe and
  can be spent directly in shops. **Not built:** withdrawing.
- **Professor Ivan:** studies crystal shards for 2 rift coins each; his five
  notes on the rifts unlock at 1, 5, 12, 25 and 50 shards studied, building
  the island's mystery (the shards are one lattice: a map of a structure
  whose rooms the rifts open one at a time).
- **The notice board** (`server/dat/requests.yml`): one daily request (the
  same for everyone, new at midnight UTC) and three rotating ones (every 4
  hours), each once per player per period. They ask for hay, shards, gems or
  coins and pay 2-14 coins, gems or seeds.
- **Shops:** any NPC can sell items for rift coins (`server/dat/shops.yml`);
  Mabel is the first.

## 10. Islands and unlocks

Areas the players open together (`server/dat/unlocks.yml`, `unlocks.go`):
the area's maps are closed (walking off an edge into them is refused with a
message) until its project is done. Players contribute at the site, from
their pockets or the depot; it also needs someone to have cleared a rift
level.

- **The Southern Reach** (2.0, 2.1): rebuild the causeway on the 1.0 beach
  with 12 planks, 4 rope and 10 stone, and someone having cleared rift level
  2. It brings the tier 2 deposits, needed for bricks, ingots, gears and
  lanterns (and so for level 8's cart).
- Every project's materials must be makeable before it opens (tested).
- **Not built:** further islands with tier 3 (crystal veins, gold, rare
  woods); a visible barrier along 1.1's south edge.

## 11. Economy

| Good | Comes from | Goes to |
|---|---|---|
| Rift coins | rifts (2 + level/2 by the exit, up to 8; hard-way bonus 3 + level/2); notice board (2-14); Ivan (2 per shard) | machine kits (10-30), upgrades (12-24); Herman's bank |
| Crystal shards | rift decoy pots; a notice-board reward | Ivan; gems (2 shards); requests |
| Raw resources | deposits by hand (1 per 6 s) or machines (1 per 15-40 s each); hay crops | crafting; requests; unlock projects |
| Crafted items | stations | supply carts, unlock projects, lanterns for dark rooms |
| Looks | free, from the islanders | |

Guard rails: coins come mainly from rifts; requests are daily or rotating
and capped per player; storage caps bound what machines make while away;
upgrade slots bound one machine's growth. **Unchecked:** whether a farm of
machines feeding requests out-earns rifts, and whether prices pace a casual
player well (section 14).

## 12. Design review against the core rules

**How the built game meets section 2**

- **2.1.1 Always show the goal:** the portal is in sight from spawn; the
  portal previews a rift's carts and dark rooms; an entry sign points to the
  exit; the south is visible from the hub.
- **2.1.3 No forced failure:** blocks can be pulled back; a rift can be left
  and resumed; loaded supplies come back if it closes uncleared; the
  solver proves every rift solvable without items.
- **2.1.4 It's the people:** six islanders, a notice board of their
  requests, shared machines, depot and projects, parties in rifts.
- **2.1.6 Pat on the back:** coins at every exit, growing with depth; the
  hard-way bonus; Ivan's notes; new land.
- **2.1.7 Smarter, harder:** one new mechanic per level, then pairs; the
  portal and "cleared" message teach the workshop as rifts start to need it.
- **2.1.8 Think 3D:** hills, ladders, interiors, walking behind roofs and
  tall furniture.
- **2.1.9 Connected:** four-room rifts loop back to the start.
- **2.2.1 Multiple solutions:** from level 9 a cart is a second way through
  a door; plates take a block or a friend.
- **2.2.3 Not "which item do I have?":** carts take common, many-use items;
  lanterns help but are never required.
- **2.2.5 Mood:** calm island, mysterious rifts; benches and the plaza for
  release.
- **2.3 Choice and consequence:** three upgrade slots; shortcut or the hard
  way.

**Known weaknesses**

| Weakness | Rule at stake | Status |
|---|---|---|
| One player can empty the depot or misuse shared things | co-op, 2.1.4 | accepted as emergent behaviour (section 1); the ledger makes it visible |
| Saved rifts are lost on a server restart | 2.1.3 | open |
| A party's rift level is the opener's, not the party's | 2.1.7 | open |
| Levels 1-8 are the same mechanics every time (only the seed's layout changes); carts and dark rooms are fixed per level | variety | open |
| Fetching supplies can still feel like errands | 2.1.2 | mitigated: previews, depot crafting, saved rifts, loops, optional carts from level 9 |
| The economy is untested in play | 2.1.6 | open |
| Many systems meet a new player at once | 2.1.7 | partly: the workshop is taught as rifts need it; no guided first session |

## 13. Game modes

**Built.** A server can run one **game mode**: a directory of Lua scripts
(`server/dat/modes/<name>/`, chosen with `GREYVAR_GAME_MODE`) that adds
goals and rules on top of the core game. With no mode the game is as above.

- **The core keeps the primitives:** movement, collision, inventory,
  entities, dialogs, rifts, the workshop and the economy stay in Go, along
  with the portal and its rifts. Scripts can't break them, only use them.
- **Events and hooks:** the server raises events at its primitives (a
  player joins, arrives on a map, gains or loses items, picks something up,
  uses something, an entity changes state, a dialog choice, a rift entered,
  cleared or left, stepping into an area, a tick). A script can take over a
  use (`interact`), e.g. to give an NPC its own conversation.
- **Maps are unchanged:** a mode refers to places by **markers** (invisible,
  walk-through map objects with a `tag`) and **areas** around them, so one
  map serves several modes, and a mode that doesn't use a marker ignores it.
- **The API:** players (inventory, messages, teleport), entities (find,
  spawn, change state), timers, saved state per mode and per player,
  dialogs, the **world generator** (`greyvar.generate{level, seed,
  mechanics, rooms}`), and a **quest library** (multi-map objectives: carry,
  collect, stand at, reach a map, talk to, clear a rift) with a **Quests**
  menu in the client.
- **Safety:** a sandbox (no files or OS), a time budget per call, and an
  error in a script is logged without stopping the server or other
  handlers.
- **Examples:**
  - `island_tour`: a first-day quest chain across the hub's maps. Steps
    count items however they arrive, so they have several solutions
    (rule 3).
  - `rift_trials`: a ladder of fixed-seed generated rifts, offered by a
    stone beside the portal and never forced (no forced failure).
- **Design rules apply to modes:** a mode's quests and puzzles are checked
  against section 2 like any other content. The examples note how they do
  this at the top of their `main.lua`.
- **Not built:** choosing a mode in game (it is server config only), more
  than one mode at a time, and per-mode rules for the core (e.g. turning off
  the shared depot).

API reference: `server/dat/modes/README.md`.

## 14. Open questions

- **Game modes:** which modes and rule sets to offer next (e.g. a timed or
  competitive mode, a creative mode, stronger co-op rules); choosing a mode
  in game; which core rules a mode may change.
- **Onboarding:** a first-session flow for a new player.
- **Progression and the long game:** beyond rift level and coins; what the
  rifts' mystery leads to (Ivan's notes); an endgame.
- **Saved rifts across restarts.**
- **Parties:** whose level a shared rift uses; party size.
- **Economy tuning:** prices, rates and payouts after playtesting; Herman
  withdrawals.
- **Further islands and tier 3.**
- **Fire hazards** doused with water (filed as a bead).
- **Audio:** music and sound for places and actions.
- **Accessibility:** a screen-reader pass with real assistive technology;
  remapping keys; colour-blind checks on the world art (the UI is covered
  in section 4).

## 15. Related documents and code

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
| `world-generator/pkg/puzzlegen` | the rift generator and solver |
| `server/dat/modes/README.md` | game modes: the Lua API, events, quests, examples |

## 16. Sources

- Warren Spector, [Postmortem: Ion Storm's *Deus Ex*](https://www.gamedeveloper.com/design/postmortem-ion-storm-s-i-deus-ex-i-),
  Game Developer, 2000: the Rules of Role-Playing and the Amendments &
  Addenda.
- [The story behind Liberty Island, Deus Ex's most iconic level](https://pcgamer.com/the-story-behind-liberty-island-deus-exs-most-iconic-level),
  PC Gamer: every level supports stealth, combat and hacking; negative space
  between encounter spaces.
- [Level design analysis: Deus Ex's Liberty Island, part 1](https://www.gamedeveloper.com/design/level-design-analysis-deus-ex-s-liberty-island---part-1),
  Game Developer: object placement.
