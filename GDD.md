# Greyvar Game Design Document

A living document: what Greyvar is, and the rules every design decision is
checked against. Started 2026-11-21. Detailed, system-level docs live next
to the data they describe and are linked from here (section 12). Sections
marked **Built** describe what exists; **Proposed** sections are designed
but not built yet.

## 1. The game

Greyvar is a casual-paced, multiplayer, co-op puzzle game in an 8-bit,
top-down art style, played in the browser.

Players live on a small island, **isleOfStarting**, the **hub world**: a
village with a plaza, shops, islanders and a rift portal. **Rifts** are
generated puzzle worlds opened from the portal. Friends who step on the
portal while a rift is open join the same one as a party. Clearing a rift
unlocks a harder one, and what players bring back (rift coins, crystal
shards) feeds the hub: Herman's bank, Professor Ivan's research and the
islanders' requests on the notice board.

The hub is also a **workshop** (proposed). Players build machines on the
island's resource deposits (wood, stone, water, sand), which keep working
while they are away. They buy machines and upgrades with rift coins, craft
the resources into items, and take those items into rifts that need them.
Bridges to neighbouring islands, built from crafted items, open richer
deposits. The two halves feed each other: rifts pay for the workshop, and
the workshop equips the party for harder rifts.

## 2. Core design rules

These rules are **core** to Greyvar: every level, puzzle, system and NPC is
checked against them. They come from Ion Storm's *Deus Ex* (2000): Warren
Spector's "Rules of Role-Playing" (1997) and Harvey Smith's "Amendments &
Addenda" (1998), as published in Spector's postmortem (sources in section 13).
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

## 3. Structure: the two loops

- **The hub (isleOfStarting), built:** the village, the plaza with the
  rift portal and notice board, the shops and homes, the beach and hills.
- **Rift loop, built:** enter a rift from the portal, solve it, bring back
  rift coins and crystal shards, then bank, study or spend them in the hub.
  Rifts are generated (`world-generator/pkg/puzzlegen`), checked solvable,
  and open one level above the player's best. A party shares one rift.
- **Workshop loop, proposed:** deposits feed machines, machines make
  resources, resources are crafted into items (sections 4 to 6).
- **How they join, proposed:** rift coins buy machines and upgrades; harder
  rifts need crafted items; a rift the party leaves is saved, so they can go
  back to the hub to fetch or build what it needs and return (section 8).

```
rift ──coins, shards──▶ hub ──coins──▶ machines + upgrades
  ▲                                         │
  │                                  resources (deposits)
  │                                         ▼
  └────────── crafted items ◀────────── crafting
```

- **Persistence, built:** each player keeps their inventory, banked coins,
  rift progress, research and notice-board requests between sessions
  (`server/pkg/greyvarserver/players.go`).

## 4. Resources (proposed)

A **deposit** is a feature on a map that a machine works: a grove, an
outcrop, a stretch of shore. Players can also gather a little by hand, so a
resource is never locked behind owning a machine; machines are about
quantity and automation.

| Tier | Where | Raw resources (deposit) |
|---|---|---|
| 1 | The hub, near the spawn | Wood (tree grove), stone (rock outcrop, cliff face), water (shore, pond), sand (beach), fibre (hay, already a crop) |
| 2 | The first neighbouring island | Iron ore, coal, clay, copper |
| 3 | Further islands | Crystal (shard veins), gold, rare woods |

- **Rift-only goods.** Rift coins and crystal shards stay rift-only (or come
  from rifts first, as with the tier 3 crystal veins), so the workshop never
  replaces the rifts.
- **Built so far:** the eight resources (items), deposits for all of them
  (`server/dat/entdefs/deposit_*.yml`; tier 1 on 1.0, tier 2 on 2.0 and
  2.1), and hand gathering: use a deposit for one of its item, then it
  rests for that player for six seconds (`deposits.go`).
- **Deposits don't run out.** A deposit yields at its machine's rate,
  forever. Running out would add chores (moving machines), not choices.
- **Raw resources are useful.** Water puts out a fire, stone fills a pit,
  sand covers a pressure plate. This keeps raw resources worth carrying, not
  just crafting inputs.

## 5. Machines and upgrades (proposed)

**Machines** are placed on or beside a matching deposit, at adult scale on
the 16 px grid with a footprint, following `res/ART_RULES.md` like props and
buildings do.

| Machine | Deposit | Makes |
|---|---|---|
| Woodcutter | Tree grove | Wood |
| Quarry | Rock outcrop | Stone |
| Pump | Shore, pond | Water |
| Sifter | Beach | Sand |
| Drill (tier 2) | Ore vein | Iron ore, copper, coal |

- **Built:** all five machines and the four upgrades (`server/dat/machines.yml`,
  `machines.go`, `upgrades.go`): use a kit on a matching deposit to build;
  use the machine to collect, to load the drill's water, or (holding one)
  to fit an upgrade (three slots each). Machines are saved in the state dir
  and produce while the server is down.
- **Stats.** Every machine has:
  - **speed:** how long one cycle takes;
  - **yield:** how much one cycle makes;
  - **efficiency:** how much input or fuel it uses, or its chance of a bonus;
  - **storage:** how much it holds before it stops.
- **Inputs.** Some tier 2 machines need an input (a drill needs water or
  coal). This gives short production chains, two steps at most, not a
  factory to manage.
- **Offline production.** Machines run on timestamps, as crops already do
  (`crops.go`), so they keep producing while everyone is offline, until
  their storage is full. Coming back is rewarded, but being away forever is
  not.
- **Upgrades.** A machinist NPC (built: Mabel, on the beach of 1.0 by the
  deposits, `server/dat/shops.yml`) sells machines and upgrades for rift
  coins, paid from carried coins then Herman's bank. An upgrade is an item; using it on a machine applies it to
  that one machine. Each machine has a few **upgrade slots**, so upgrading
  means choosing (more speed, or more storage?), in the spirit of Deus Ex's
  augmentations and "choice and consequence".
- **Shared ownership (built: the depot on 1.0, `depot.go`).** Machines belong to the world, not to a player:
  anyone can upgrade, move or empty any machine. Output goes into a
  **shared stockpile** per island (a depot) rather than to whoever collects
  first, and the depot keeps a ledger of who put in and took out (like
  Herman's). Section 10 covers the risks.

## 6. Crafting (proposed; one recipe built)

Built: crafting from recipes (`server/dat/recipes/*.yml`, the craft
request); one recipe exists, two crystal shards into a gem.

- **Built:** the workbench, kiln and forge on 1.2 (`crafting.go`, recipes
  with `station:` in `server/dat/recipes`). Using a station lists its
  recipes; ingredients come from what you carry, then the depot.
- **Stations.** Recipes are made at a station:
  - **workbench:** planks, rope, ladders;
  - **kiln:** glass and bricks;
  - **forge:** iron ingots, tools, keys.

  Stations are built like machines or stand in the plaza.
- **Items have uses.** Crafted items solve things (bridge planks, a ladder,
  a lantern, an iron key) and most have more than one use (planks bridge a
  gap, block a doorway or burn as fuel). See section 8.

## 7. Islands (proposed)

- **Seen before reached.** The neighbouring islands are in sight from the
  hub's shore ("always show the goal").
- **Unlocked by building.** An island opens when the players build the way
  there (a bridge or a boat) from crafted items, once they have cleared
  enough rifts. A bridge can be a **group project** that everyone
  contributes to.
- **Built:** the Southern Reach (2.0, 2.1, with the tier 2 deposits) is
  closed until the players rebuild the washed-out causeway on the 1.0 beach
  together: 12 planks, 4 rope, 4 bricks (carried or from the depot) and
  someone having cleared rift level 2 (`server/dat/unlocks.yml`,
  `unlocks.go`). The south is reached over land, so the gate is the map
  edge itself; a visible barrier along 1.1's south edge would help once
  that map's edits settle.
- **Each island adds a tier.** Each island has the next tier's deposits,
  its own mood, and room for machines. Islands follow section 2 like any
  map: layers to climb, loops, more than one way up.

## 8. Rifts and items (proposed)

- **Saved rifts (built).** A portal rift the party leaves unfinished stays
  saved as they left it for an hour (`riftSaveTTL`), then expires. Stepping
  on the portal offers "Go back in (level N)", "Abandon it" or "Not now",
  with the time left and (once item locks exist) what is still missing.
  Cleared and abandoned rifts close. Saved rifts don't yet survive a server
  restart.
- **Built: supply carts.** The rift generator's `supply` mechanic puts a
  supply cart beside a door; loading it with items crafted on the island
  opens that door (with the door's other mechanics). Level 4 needs 3
  planks, level 6 2 rope, level 8 a lantern, and levels 9+ draw from
  planks, rope, a ladder, bricks, a lantern or a gear. The portal lists a
  level's needs before entry, and a saved rift's menu lists what its carts
  still need. Items stay common and many-use, so a cart is a trip to the
  workshop, never a hunt for one rare thing.
- **Built: carts as shortcuts.** From level 9 a cart is a second way
  through its door (`open_when a=x | cart=loaded`): loading it skips that
  room's puzzle. The generator's solver proves every level without carts,
  so supplies are never the only answer (2.2.1); the portal calls them
  optional.
- **Built: dark rooms.** From level 7 (not 8) one room of a rift is dark:
  you see a small circle around you, a wide one carrying a lantern. A
  lantern helps but is never needed, and the portal warns of the dark
  (2.2.3, 2.1.1). Ladders are among the shortcut carts' items; water
  dousing a fire is still to do.
- **Built: loops.** Four-room rifts are a ring: a gate from the last room
  back to the first opens from the far side (a lever beside it), so the way
  back to the entry, to fetch supplies or to leave, is short (2.1.9).
- **Requirement locks.** New lock types for the rift generator, alongside
  today's lever, key chest, push block and timed switch
  (`world-generator/pkg/puzzlegen/spec.go`):

  | Lock | Needs |
  |---|---|
  | Broken bridge | Planks |
  | High ledge | A ladder |
  | Dark room | A lantern |
  | Fire | Water |
  | Forged lock | An iron key |
  | Machine socket | A gear |

- **Needs are shown.** A rift's requirements are shown at the portal before
  entry and are visible in the rift ("always show the goal").
- **Items open options, not answers.** Every requirement lock has an
  alternative (a longer route, a push-block solution) or needs a common item
  with several uses, so a rift is never just "do you have the item?"
  (section 2.2, rules 1 and 3).
- **No lost items.** Items placed in a rift are returned if the party
  abandons it ("no forced failure").

## 9. Economy (proposed)

| Good | Comes from | Goes to |
|---|---|---|
| Rift coins | Rifts (built); notice-board requests (built, daily or rotating); Ivan's study of shards (built) | Machines and upgrades (proposed); Herman's bank (built) |
| Crystal shards | Rifts (built); tier 3 crystal veins (proposed) | Ivan's research (built); gems (built); requests (built) |
| Raw resources | Machines and hand gathering (proposed); hay crops (built) | Crafting; rift requirements; requests; island bridges |
| Crafted items | Crafting stations (proposed) | Rift requirements; island bridges; tools |
| Upgrades | The machinist, for rift coins (proposed) | Machine slots |

Guard rails:

- **Coins come from rifts.** Coins are earned in rifts, and only
  secondarily through requests and Ivan, both of which are limited.
- **No farming coins.** A machine farm feeding the notice board (hay for
  coins exists today) could pay for everything without entering a rift.
  Requests stay daily or rotating and pay less than rifts of the same
  effort.
- **Bounded growth.** Storage caps limit offline income; upgrade slots
  limit how far one machine can be pushed.

## 10. Design review against the core rules

How the workshop pillar fits section 2.

**Where it complements the rules**

- **2.1.1 "Always show the goal":** islands are visible from the shore, and
  a rift's needs are shown at the portal.
- **2.1.5 "Players do; NPCs watch":** players build, place and upgrade;
  NPCs (the machinist, Ivan) sell, advise and react.
- **2.1.6 "Have you patted your player on the back today?":** steady output,
  visible upgrades and new islands are regular, growing rewards.
- **2.1.7 "Players get smarter so games get harder":** tiers and short
  chains add depth as players learn.
- **2.1.8 "Think 3D":** each new island is a fresh layered space.
- **2.3 Choice and consequence:** upgrade slots force real choices.
- **2.1.4 "It's the people, stupid":** a shared stockpile and group projects
  give co-op players reasons to work together outside rifts.
- **2.2.5 Mood:** the calm workshop is the release after a tense rift.

**Opportunities**

- **Placement as a light puzzle:** which deposit, beside which input, in
  limited space.
- **Group projects:** a bridge to a new island that needs everyone's
  resources.
- **Unexpected uses:** rifts whose solutions use hub items in surprising
  ways (sand on a plate, planks as a wall).
- **NPC anchors:** the machinist and Ivan (who could study what the drills
  find) become reasons to visit the plaza.
- **A shared long goal:** saved rifts give a party something to come back
  to together.

**Weaknesses and risks**

| Risk | Rule at stake | Mitigation |
|---|---|---|
| Shuttling between hub and rift becomes fetch-quest chores | 2.1.2 "Problems not puzzles"; flow | Show needs before entry; reach the stockpile from the portal; saved rifts, so a forgotten item isn't a restart |
| Item gates turn rifts into "do you have the item?" | 2.2.3; 2.2.1 multiple solutions | Every requirement lock has an alternative or uses a common, multi-use item |
| A casual puzzle game drifts into a factory game | Tone; 2.2.5 mood | Few machines, no conveyor logistics at first, chains of two steps at most |
| Freeloading under fully shared ownership: one player empties the stockpile | 2.1.4; co-op | Shared depot instead of first-come collection, the ledger, group goals |
| Offline production inflates the economy | 2.1.6 (rewards must stay meaningful) | Storage caps; coins stay rift-first |
| 16×16 maps are tight for machines | 2.2.4 "Geometry should contribute to gameplay" | Compact machines; islands as workshop space |
| New players meet both systems at once | 2.1.7 | Open the workshop after the first few rifts, introduced by a notice-board request |

## 11. Open questions

- How long a saved rift lasts, and how many a party can keep.
- Whether there's one stockpile per island or one for the world, and its
  access rules.
- The upgrade list, slot counts, and machine and upgrade prices.
- Whether any deposit should ever run out (proposed: no).
- What it costs to unlock each island.
- How the rift generator adds requirement locks with alternatives, and
  meets "multiple solutions" (2.2.1) and loops (2.1.9).
- How the island grows beyond the workshop (new areas, upgrades).
- How rifts introduce and combine mechanics, now including items.

## 12. Related documents

| Document | Covers |
|---|---|
| `res/ART_RULES.md` | Art rules: grids, scale, perspective, colour, props and buildings |
| `res/sprites/README.md` | The character rig and sprite pipeline |
| `res/sprites/interiors/README.md` | Furniture, buildings, the plaza and seats |
| `server/dat/worlds/PUZZLES.md` | Puzzle mechanics, doors, caves and rifts |
| `server/dat/NPCS.md` | NPCs, dialogs, Ivan's research, the notice board, player profiles |
| `server/dat/requests.yml` | The notice board's requests |
| `server/pkg/greyvarserver/crops.go` | Timestamp growth: the model for offline machines |
| `server/pkg/greyvarserver/rifts.go` | Rift lifetime: where saved rifts start |
| `world-generator/pkg/puzzlegen/spec.go` | Rift lock types: where requirement locks go |
| `server/dat/recipes/` | Crafting recipes |

## 13. Sources

- Warren Spector, [Postmortem: Ion Storm's *Deus Ex*](https://www.gamedeveloper.com/design/postmortem-ion-storm-s-i-deus-ex-i-),
  Game Developer, 2000: the Rules of Role-Playing and the Amendments &
  Addenda.
- [The story behind Liberty Island, Deus Ex's most iconic level](https://pcgamer.com/the-story-behind-liberty-island-deus-exs-most-iconic-level),
  PC Gamer: every level supports stealth, combat and hacking; negative space
  between encounter spaces.
- [Level design analysis: Deus Ex's Liberty Island, part 1](https://www.gamedeveloper.com/design/level-design-analysis-deus-ex-s-liberty-island---part-1),
  Game Developer: object placement.
