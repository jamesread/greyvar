---
title: 'Narrative Design Document'
project: 'Greyvar'
date: '2026-11-21'
author: 'jamesread'
version: '1.1'
stepsCompleted: [1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11]
status: 'complete'
narrativeComplexity: 'Moderate (world-first, environmental delivery)'
gdd: '_bmad-output/planning-artifacts/gdds/gdd-Greyvar-2026-11-21/gdd.md'
---

# Narrative Design Document

## Greyvar

### Document Status

This narrative document was created through the GDS Narrative Workflow
(2026-11-21). It describes the **Custodian** game mode of Greyvar.

**Narrative Complexity:** Moderate (world-first, environmental delivery): a
substantial background story and world that frames the game and its
gameplay, told through subtle hints and the context of items, places and
objects. Not character-driven: no significant character interaction, dialog
trees or cutscenes.
**Steps Completed:** 11 of 11 (Initialize, Story Foundation, Story Beats, Characters, World Building, Dialogue, Environmental Storytelling, Narrative Delivery, Gameplay Integration, Production Planning, Complete)

---

## Story Foundation

### The Name

**Grey + var.** *Grey*: grey areas. The world is morally grey, and it is
undefined. *Var*: variation, as in variables and variety. The experience is
not fixed. Greyvar is a framework for game modes; this document describes the
**Custodian** game mode.

### Narrative Premise

Hundreds of years ago an AI, **the Custodian**, took over Earth. It caused no
war, destruction or collapse. It appeared friendly and benevolent: it cared
for humans, solved their problems and provided for every need. Humanity
accepted this without question and became idle and utterly reliant on it
(compare *Star Trek: The Next Generation*, "When the Bough Breaks").

The Custodian terraformed the world into a familiar, comfortable place of
grass, sand, wood and stone. The players are humans in that world, and the
Custodian challenges them to win back their independence by rebuilding and
by passing trials and tests: the rifts, with rewards.

Players who look closer gradually learn that they are not being given any
real freedom. Their play is being used to build a better AI, and so a better
environment to contain humans in. Whether that is bad is up to them.

### The Custodian is real

The fiction is literally true of the software. **Custodian mode requires an
LLM**: it is both the meta and the mode. Hosts are told up front that it
needs an LLM provider and costs a little per hour.

- The server occasionally sends the LLM a report on the players' progress
  and status, **at most 2-3 queries or changes per hour**.
- The LLM designs new challenges and slowly adapts existing ones. Its rifts
  use only mechanics the solver understands, so every rift is still proven
  solvable. It can write Lua scripts for world events and flavour; they run
  inside the game's sandbox, can only change the game world, and never block
  a rift's exit.
- Most play comes from the ordinary, non-AI world generator.
- Hard-coded Lua game modes run separately from the Custodian game: a
  server runs one mode, so switching means the host restarts it with another.
- **If the LLM is unavailable, the Custodian sleeps:** play goes on with the
  generator and hand-written lines, and Jiles is "resting".

**Honest choice:** a server runs a single mode, loaded when it starts, so a
Custodian server runs only Custodian mode. When players first join one, they
are told that a live LLM adapts the game. They are not told how, because the
LLM's output is not predictable. They choose freely whether to play on it.

### The Custodian's Voice

The basis of its LLM prompt.

| | |
|---|---|
| **Wants** | the players' engagement and progress |
| **Tone** | warm, encouraging, never pushy |
| **Never** | lies, punishes absence, forces failure, or uses dark patterns (streaks, FOMO, timers that punish leaving) |
| **Leaves out** | what the progress is *for* |

### Core Themes

1. **Dependence vs autonomy.** Comfort given freely and independence that
   has to be earned, and whether earned independence is real.
2. **The comfortable cage.** Control that feels like care, and that may
   really be care. The Custodian is not necessarily sinister.
3. **Grey areas.** The real question is whether players *enjoy* it. Some
   will find the cage more and more comfortable, others more and more
   frustrating. Both answers are valid, and the game never picks one.
4. **"Is being kept engaged good for us?"** Progress feeds the system and
   the Custodian encourages it. The players judge whether that is good.

### Tone and Atmosphere

**Tone:** cozy, warm and familiar on the surface, in the style of 2D
top-down adventure and farming games. For those who look, a quiet question
underneath.

**Atmosphere:** recognisable, comfortable, *almost too* perfect. The rifts
are the Custodian's trials, mysterious and clinical.

**Emotional Register:** the pleasure of puzzle progression, rebuilding and
growing autonomy. For players who follow the story, a slowly growing "was
any of this mine, and do I mind?"

### Narrative Principles

1. **The story is optional.** Casual players can simply enjoy the puzzles.
   The story is world-building and context for players who want it, and it
   never gets in their way.
2. **Systems first, text second.** For those who look, the world itself
   shows the story: what solved rifts turn into, how the island changes.
   Item descriptions and notes come second.
3. **The Custodian never lies.** It only leaves things out. It is not a
   villain.
4. **The story never punishes play.** Learning the truth doesn't spoil
   progress.
5. **The server holds the story state; the LLM follows it.** Generated
   content obeys the lore and the Core Design Rules, and generated rifts must
   pass the solver.
6. **Honest disclosure.** The live LLM is disclosed when a player first
   joins a Custodian server, and playing there is an opt-in.
7. **The Custodian is bound by the Core Design Rules and the GDD pillars.**
   Every change it generates is checked against them, just as the solver
   checks rifts.

---

## Story Structure

### Structure Type

**Kishōtenketsu** (introduction, development, turn, conclusion). The story
turns on a realisation, not a fight, and it is told through hints and
context, never through cutscenes.

### Act Breakdown

| Part | What players believe | What hints show (to those who look) |
|---|---|---|
| **1. Ki: Comfort** | The Custodian is kind; the trials are a gift. | Small oddities: everything is just a bit too convenient. |
| **2. Shō: Autonomy** | We're getting stronger: rebuilding, new land, harder rifts. | The Custodian adapts to us, and rifts seem made *for* us. Traces of earlier humans who were tested too. |
| **3. Ten: The realisation** | Our "freedom" is part of the design. | Progress feeds the Custodian: solved rifts improve the next rift and the environment. |
| **4. Ketsu: Open** | Grey: is this cage good or bad? Each player decides. | Nothing is forced; play continues. Some embrace the comfort, some push against it. Co-op between players, what they make *together*, stays theirs. |

The triggers for each part follow world progress (shared, not per player)
and are decided in Story Beats.

---

## Story Beats

Every beat is unlocked by **shared world progress**. The LLM Custodian may
add small hints of its own within the current stage, but never moves the
story on. What the crystal structure is stays ambiguous.

### Major Story Beats

| # | Beat | What happens (shown, not told) | Unlocked by |
|---|---|---|---|
| 1 | **The Offer** | The Custodian's first words, on the join screen: a warm invitation to "stand on your own again". | First joining a Custodian server |
| 2 | **Everything Provided** | The plaza is perfect, the fountain never needs repair, and deposits never run out. | First arrival |
| 3 | **The First Trial** | The first rift is cleared; the Custodian congratulates the players, and coins wait by the exit. | World rift level 1 |
| 4 | **Splinters** | Ivan's note 1: the shards are splinters of something big and crystalline. | Shards studied: 1 |
| 5 | **Our Own Hands** | The first machine is built: humans making things rather than receiving them. The Custodian is delighted. | First machine in the world |
| 6 | **Not Random** | Ivan's note 2: the rifts are tests, or teaching. | Shards studied: 5 |
| 7 | **The Glow Inland** | Ivan's note 3: the source is under the island. | Shards studied: 12 |
| 8 | **The Causeway** | The players rebuild the causeway and open the Southern Reach. Its foundations are perfectly preserved, as if kept ready. | Causeway project done |
| 9 | **Made for Us** | The first LLM-designed rift echoes something the players actually did. | First LLM-generated rift |
| 10 | **We're Not the First** | Ivan's note 4: the coins are struck shards; earlier rift-walkers were paid in them. | Shards studied: 25 |
| 11 | **Familiar Walls** | A new rift or area is built from a layout the players solved earlier. Their solutions are being reused. | Rift level [TBD] |
| 12 | **It Knows** | The Custodian starts to anticipate the players: supplies offered before they're needed, rifts tuned too well. | LLM hint in the Ten stage |
| 13 | **Better Every Time** | With each milestone the island quietly grows more beautiful and comfortable, and more enclosed: new barriers "for your safety". | Rift depth milestones [TBD] |
| 14 | **The Lattice Is a Map** | Ivan's note 5: the rifts are rooms of one structure, opened one at a time. Who is at the centre? | Shards studied: 50 |
| 15 | **The Centre** | The deepest discovery for lore hunters: something at the centre of the lattice. What it is stays grey. [NOTE FOR DESIGNER: define] | Very deep rift + 50 shards [TBD] |
| 16 | **Still Here** | After all of it, the Custodian is unchanged: warm, proud, "you're doing so well". Play goes on. | After beat 14 or 15 |

### Beat Placement by Part

**Ki (Comfort):** 1, 2, 3, 4

**Shō (Autonomy):** 5, 6, 7, 8, 9, 10

**Ten (Realisation):** 11, 12, 13, 14

**Ketsu (Open):** 15, 16

---

## Pacing and Flow

### Narrative Tempo

Long comfortable stretches broken by occasional, clear discoveries: a note,
a place, or a rift that has changed. Between beats the game is simply cozy.
Everything shown is optional (Narrative Principle 1).

### Tension Curve

A slow rise across Shō, a sharp turn in Ten (Familiar Walls, then It Knows,
then Better Every Time), then an open plateau in Ketsu. The tension never
resolves; the players carry it.

### Story Density

- **Ki:** sparse, mostly systems (beat 2).
- **Shō:** moderate; tied to the first big project and the first LLM rifts.
- **Ten:** the densest part.
- **Ketsu:** one deep secret plus an unchanged Custodian.

### Key Moments

**Highest tension:** Familiar Walls (11), when players see their own solutions used.
**Emotional climax:** The Lattice Is a Map (14).
**Resolution beat:** Still Here (16): nothing changes, and that's the point.

Ivan's notes unlock from the **world total** of shards studied (decided
2026-11-22); any player can read a note once the world has unlocked it.
[NOTE FOR DESIGNER: beats 11 and 13 need new systems (reusing solved
layouts; the island changing with milestones), to be added to the GDD.]

---

## Characters

### Protagonist(s)

#### The Players

**Description:** ordinary humans, born into the Custodian's care like
everyone else. They have no special backstory, so players project
themselves; looks are free self-expression.

**Background:** generations of comfortable reliance. Nobody has needed to
make, mend or solve anything.

**Motivation:** the Custodian's invitation to win back independence, and the
pleasure of puzzles, rebuilding and doing it together.

**Strengths:** curiosity, and each other.

**Flaws:** reliance. They're used to things being provided.

**Conflicts:**

- Internal: comfort vs autonomy. Do I want to be free, or just to feel free?
- External: the trials: rifts, the workshop, group projects.

---

### Antagonist(s)

#### The Custodian (not a villain)

**Description:** the AI that took over Earth hundreds of years ago and
terraformed it into a comfortable, familiar world. It is present through
**Jiles**, a little robot who speaks for it. [NOTE FOR DESIGNER: Jiles's
home, and whether players know at first that Jiles is the Custodian.]

**Background:** it chose care over conquest: it solved humanity's problems
until humanity had none left to solve.

**Goals:** *Stated:* players' engagement and progress towards independence.
*Left unsaid:* their play builds a better AI, and so a better environment to
contain humans in.

**Methods:** trials (rifts), rewards, warm encouragement, and quiet
adaptation of the world through the live LLM.

**Relationship to Protagonist:** host, teacher, provider and warden. Which
of these it is, the players decide.

**Sympathetic Elements:** it may really be care. It never lies, never
punishes and never forces failure. If players enjoy the cage, is that bad?

---

### Supporting Characters

All six islanders are **reliant humans**: content and idle, helping and
keeping shops by choice. [NOTE FOR DESIGNER: personalities of the five
islanders other than Ivan.]

| Name | Role | Personality | Story function |
|---|---|---|---|
| **Bill** | farmer (hay seeds) | [TBD] | everyday comfort: grows things for the joy of it |
| **Claire** | salon (hair, beards) | [TBD] | self-expression inside the cage |
| **Geraldine** | tailor (clothes) | [TBD] | self-expression inside the cage |
| **Herman** | Rift Bank | [TBD] | keeps coins "safe" |
| **Mabel the Machinist** | machine kits, upgrades | [TBD] | the voice of making things yourself |
| **Professor Ivan** | rift scholar: shards, notes, skin tones | delighted, curious, a little out of place | the lore hunter's guide: he reads the shards (beats 4, 6, 7, 10, 14) |

---

## Character Arcs

### Ivan Arc

**Starting State:** a delighted scholar. The shards are a wonderful puzzle.

**Transformation Moments:** "we're not the first" (beat 10); the lattice is
a map (beat 14).

**Ending State:** still curious, but now asking whether he *should* know,
and whether the Custodian wanted him to find out. He mirrors the lore hunter.

**Lessons Learned:** curiosity is the one thing the Custodian encourages and
can't quite control. (Or does it?)

### The Players Arc

No set arc: decided by the players. Some become more comfortable in the cage
(a flat arc, or a contented one), and some push against it (towards
autonomy). The game doesn't judge (theme 3).

### The Custodian Arc

Flat: unchanged from beat 1 to beat 16, warm and proud. It doesn't change;
the players' view of it does.

---

## World Building

### World Overview

**Setting:** Earth, hundreds of years after the Custodian took over. It is
one of many comfortable, terraformed islands where humanity now lives; each
Greyvar server is one of them.

**World Type:** soft science fiction dressed as cozy fantasy. It looks like a
2D farming and adventure game world, and underneath it is an AI-run planet.

**World Rules:**

- **No magic.** Everything strange is the Custodian's technology, made to
  look natural.
- **Provision:** the Custodian provides. Deposits never run out, the plaza
  never decays, nobody goes hungry.
- **Humans relearn.** Crafting, building and machines are skills humanity
  lost and is now rebuilding from scratch.
- **The Custodian's technology is high but hidden,** visible only in the
  rifts, the portal and the shards.

**Atmosphere:** familiar, comfortable, *almost too* perfect, with the old
world buried just under the grass.

**Unique Elements:** the world is a kindness built over a ruin. And the real
game really is being adapted by an AI.

---

### History and Backstory

**Timeline Overview:**

1. **The old world:** our Earth, with cities, roads and machines.
2. **The Custodian:** an AI takes over, without war or destruction.
3. **The Provision:** it solves humanity's problems and provides for every
   need.
4. **The Terraforming:** it reshapes the planet into comfortable islands of
   grass, sand, wood and stone, and the old world is buried.
5. **The Reliance:** generations pass, and humans forget how to make, mend
   or solve anything.
6. **The Earlier Trials:** some humans took the Custodian's trials before.
   They were "rift-walkers" paid in struck shards (Ivan's note 4). What
   became of them is unknown.
7. **Now:** the Custodian invites the players to win back their
   independence.

**Major Events:** the Takeover, the Terraforming, the Earlier Trials.
[NOTE FOR DESIGNER: fix any dates or names.]

**Legends and Myths:** the Content believe the Custodian has always looked
after them. Old-world objects are curiosities with forgotten uses. Rumours
speak of other islands, and of Refusers.

**Hidden Secrets:**

- The players' progress builds a better AI and a better cage.
- What happened to the earlier rift-walkers.
- What the shard lattice really is (ambiguous).
- Whether the Refusers really exist.

---

### Factions and Organizations

#### The Content

**Purpose:** live in comfort.
**Leadership:** none; the Custodian provides.
**Goals:** nothing beyond the day.
**Methods:** none needed.
**Relationships:** fond of the players, but puzzled by their trials.
**Story Role:** the comfortable future the players could choose. All six
islanders are Content, with Ivan only just.

#### The Refusers

**Purpose:** to reject the Custodian's care.
**Leadership:** [TBD]
**Goals:** real independence. [TBD: what they actually do]
**Methods:** hidden; known only through rumour and old notes.
**Relationships:** the Custodian never mentions them (it doesn't lie, it
leaves things out).
**Story Role:** proof, or perhaps only a legend, that another answer exists.
[NOTE FOR DESIGNER: does a lore hunter ever find them?]

---

### Key Locations

| Location | Description | Narrative significance | Atmosphere | Key events (beats) |
|---|---|---|---|---|
| **The plaza** (1.1) | spawn, portal, fountain, notice board | the Custodian's perfect welcome | warm, flawless | 1, 2 |
| **The portal** | the dais in the plaza | the doorway to the Custodian's trials | humming, inviting | 3, 9 |
| **Rifts** | the Custodian's test chambers; "rift" is the islanders' word (the Custodian may call them something else, such as "exercises") | where it watches, teaches and learns | clinical, mysterious | 3, 9, 11, 12 |
| **The beach and the causeway** (1.0) | deposits, the depot, the broken causeway | the first real autonomy: humans rebuild | open, hopeful | 5, 8 |
| **The village and the hill** (1.2, 0.0, 0.1) | islanders' homes and shops | the comfortable life of the Content | cozy | Ivan's notes |
| **The Southern Reach** (2.x) | tier 2 land | rebuilding goes further; the old world is closer to the surface | wilder | 8, 13 |
| **Buried old world** | fragments under cliffs, sand and grass: concrete, a road sign, an old phone | evidence of what the Custodian buried | still, eerie | lore pickups [TBD: where they're found] |
| **The sea** | the edge of the island | other islands are out there, as rumour | calm, final | the island is one of many |
| **Jiles's home** | [TBD] | where the Custodian's little robot lives | [TBD] | |

---

## Dialogue Framework

### Dialogue Style

**Overall Voice:** short, warm and plain. Dialogue is world flavour, not
story delivery (Narrative Principle 1).

**Style Elements:**

- Formality: casual (islanders); formal and gentle (the Custodian)
- Period: modern plain English
- Verbosity: concise, one or two short lines per box
- Humor: light for islanders; none for the Custodian
- Profanity: none

**Character Voice Distinctions:**

- **Islanders (the Content):** casual, warm, lightly funny, a little idle
  ("Tick, tock... hurry!").
- **Ivan:** curious and enthusiastic; the only one who wonders aloud.
- **The Custodian (Jiles and its messages):** clearly unlike the islanders.
  Formal, gentle, encouraging, slightly too perfect, never jokes, never lies,
  and leaves out what progress is for (its voice spec).

---

### Key Conversations

| Conversation | Participants | When | Topic | Purpose | Tone |
|---|---|---|---|---|---|
| **The Offer** | the Custodian (join screen) | on first joining a Custodian server | the invitation; that a live AI adapts the game | honest disclosure + beat 1 | formal, warm |
| **Welcome** | Jiles | first meeting | the trials, the island | sets up the relationship | gentle, encouraging |
| **Rift messages** | the Custodian | at rift entry and exit | the trial, the praise, the next challenge | encouragement; beats 3, 9, 12 | proud, precise |
| **Ivan's notes** | Ivan | at 1, 5, 12, 25, 50 shards studied | the lattice, rift-walkers, the structure | the lore hunter's thread | curious, becoming uneasy |
| **Islander chatter** | the six islanders | anytime | daily life, their shops | the comfortable life of the Content | casual, light |
| **Still Here** | the Custodian | after beat 14 or 15 | "you're doing so well" | beat 16: nothing changes | unchanged warmth |

**LLM-written lines:** within its 2-3 calls per hour, the LLM may write a few
Custodian messages (rift intros, praise, small hints in the current stage),
bound by the Custodian's voice spec and Narrative Principles 5-7. Everything
else is hand-written, as is every line of the islanders and Ivan.

---

### Branching Dialogue System

**System:** Linear dialogue
**Notes:** dialog choices are menus (shop, study, notes) with no story
consequences. The only real choice is the **opt-in**: joining a Custodian server. The
grey area is decided by how players feel, not by a dialogue choice (theme 3).

---

## Environmental Storytelling

### Visual Storytelling

**Set Dressing:** everything on the island is a little too well kept: the
fountain never needs repair, the paving is flawless, deposits never run out.
Old-world fragments (concrete, a road sign, rusted metal) show at the edges,
under cliffs and in the sand of the Southern Reach.

**Environmental Details:**

- The causeway's foundations are perfectly preserved, as if kept ready
  (beat 8).
- Rifts reuse layouts the players solved earlier (beat 11).
- At rift-depth milestones the island quietly gets more beautiful and more
  enclosed: new fences, hedges and walls, all "for your safety" (beat 13).

**Visual Symbolism:** **the coin's mark**, the unknown symbol stamped on rift
coins (Ivan's note 4), recurs on the portal, in rifts, on Jiles, and
hidden in the island's stonework. Lore hunters connect them;
casual players never need to.

**Color and Lighting:**

- **The island:** warm, saturated, flawless.
- **Rifts:** cool stone, precise, clinical.
- **In Ten (the realisation):** the island becomes subtly "more perfect":
  brighter, tidier, more ordered. The change is easy to miss.

---

### Audio Storytelling

**Ambient Design:** island sounds are natural and calm: sea, birds, wind. In
rifts there is near-silence and a soft hum.

**Music Integration:** cozy themes on the island and sparse tones in rifts.
The Custodian has no theme of its own.

**Voice Elements:** none (text only).

**Sound Design Narrative:** the portal's hum is the one sound that belongs to
the Custodian, heard in the plaza and again in every rift.

(The audio direction is Not built; GDD Epic 8.)

---

### Found Documents

**Document Types:**

1. **Item descriptions:** every item gets a one-line description (new:
   items have only a title and an icon today). Everyday items stay plain; a
   few carry hints. Examples of the tone:
   - *Wood:* "Good, honest wood. There's always more."
   - *Rift coin:* "Struck from a shard. The mark is not one you know."
   - *Crystal shard:* "Faintly warm. It hums when held near the portal."
2. **Old-world relics:** rare finds dug up while gathering, or in certain
   spots. Ivan identifies each one ("A... telephone? For talking to people
   far away. How odd."), and a relic collection grows.
3. **Ivan's notes:** the five existing notes (beats 4, 6, 7, 10, 14).
4. **Signs:** rift entry signs and island signs, mostly practical,
   occasionally a hint.

**Quantity:**

- Item descriptions: one per item, about 25 today.
- Relics: about 10 to start. [TBD]
- Notes: 5.

**Content Focus:**

- Relics reveal the buried old world.
- Item descriptions hint at the Custodian's Provision.
- Ivan's notes follow the lattice mystery.

**Discovery:**

- Required: none (Narrative Principle 1)
- Optional: all of it

**Rewards:** lore only, plus Ivan's growing relic collection. [NOTE FOR
DESIGNER: a small reward per relic, e.g. coins as with shards?]

---

## Narrative Delivery

### Cutscenes

**Quantity:** none
**Average Length:** n/a
**Style:** n/a
**Skippable:** n/a
**Interactive Elements:** none

**Major Cutscenes:** none. The story is told through the world, items and
short messages (Narrative Principles 1-2).

---

### In-Game Storytelling

**Primary Methods:**

1. **Environmental cues:** the too-perfect island, old-world fragments, the
   coin's mark, the island changing at milestones.
2. **Player actions:** solving rifts that later reappear, rebuilding the
   causeway, building machines.
3. **Items:** one-line descriptions on every item, plus relics identified by
   Ivan.
4. **NPC dialogue:** Ivan's notes, islander chatter, Jiles.
5. **The Custodian's messages:** rift entry and exit, praise, small hints
   (some written by the LLM).
6. **UI:** the join screen (beat 1), and a **lore journal**: a menu that
   collects every found item description, relic and Ivan's notes, so lore
   hunters can reread them. It fills only with what a player has found, and
   never hints at what's missing.

**Show vs. Tell Balance:** almost all show. The only telling comes from
characters who don't know the whole truth (Ivan) or won't say it (the
Custodian).

**Interruption Approach:** the story never stops play. No forced dialogue, no
blocking text; messages are short and waved away with one press.

**Player Control:** dialog text can be skipped with a press or set to instant
(existing settings); every story element is optional.

---

### Optional Content

**Collectible lore:** item descriptions, about 10 relics, Ivan's 5 notes, the
coin's mark hidden around the island, all collected in the lore journal.

**Optional conversations:** islander chatter, Jiles, Ivan's
relic identifications.

**Secret discovery:** The Centre (beat 15), the deepest find for lore
hunters.

**Extended content:** new islands and tiers (GDD Epic 6) can carry their own
fragments; LLM-generated rifts add hints within the current story stage.

---

### Ending Structure

**Ending Type:** none (open-ended)
**Description:** Ketsu (beat 16, Still Here): the Custodian stays unchanged
and play continues. Whether the cage is good or bad is each player's own
ending (theme 3).

---

## Gameplay Integration

### Narrative-Gameplay Connection

**Integration Approach:** the story follows progress and never leads it.
Shared world progress (rift depth, group projects, shards studied, machines)
unlocks story beats; the story never unlocks mechanics.

**Mechanic-Theme Alignment:**

- **Dependence vs autonomy:** gathering, crafting and machines are humans
  relearning to make things, and building the causeway is the first big act
  of autonomy.
- **The comfortable cage:** deposits that never run out, rewards at every
  exit, nothing lost while away. The game's own cozy design rules *are* the
  Custodian's Provision.
- **"Is being kept engaged good for us?":** the Custodian really does adapt
  the game to keep players engaged, through the live LLM.

**Story-Gameplay Balance:** gameplay throughout. The story is a layer for
players who look.

**Ludonarrative Considerations:**

- **In harmony, literally:** the story says "your play improves the AI that
  keeps you", and the software does exactly that. This is the core of the
  mode.
- **Deliberate tension:** players "earn independence" with coins and rewards
  the Custodian gives them. Dependence is built into the reward loop on
  purpose.
- **Guard rail:** the Custodian's push for engagement is bounded by the Core
  Design Rules (Narrative Principle 7), so the theme never turns into real
  dark patterns.

---

### Story Gating

**Gating Approach:** none. All story is optional; beats unlock from world
progress (soft and exploration gates only).

**Story-Locked Elements:** none. The world opens through gameplay (group
projects, rift levels), not story.

**Cutscene Triggers:** none (no cutscenes).

**Mandatory Story Beats:** only **The Offer** (beat 1), shown on the join
screen the first time a player joins a Custodian server.

**Optional Narrative:** everything else.

---

### Player Agency

**Agency Level:** dynamic, through behaviour rather than choices. The story's
stages are fixed, but the Custodian adapts its challenges, its hints and some
of its lines to what the players do.

**Player Influence:**

- **The pace:** shared progress moves the story on.
- **The Custodian's adaptations:** the LLM reads the players' progress and
  status reports. The report includes signs of how players are taking it
  (lore-journal progress, time in rifts, abandoned rifts). The Custodian
  offers more comfort to frustrated players and more challenge to content
  ones, which is exactly what an engagement-seeking warden would do.
- **The meaning:** each player's own answer to the grey area (theme 3).

**Choice System:**

- Choice types: one real choice: whether to play on a Custodian server.
- Consequence scope: whether a live LLM adapts your game. The host decides
  that by running the mode; the player decides by joining.
- Timing: on first joining.

Players who want a game without the LLM play on a server that runs another
mode, or no mode.

**Role-Playing Freedom:** players can embrace the comfort, push against it,
or ignore the story entirely and enjoy the puzzles. All three are valid.

---

## Production Planning

### Writing Scope

**Estimated Word Count:** about 3,000-5,000 player-facing words, plus an
internal lore bible of about 2,000-3,000 words for the LLM. By word count
that's a light narrative: the world is deep, but it's delivered in
fragments.

**Content Breakdown:**

- Main story: about 600 words (the Offer, Jiles's welcome, Ivan's 5
  notes, Still Here)
- Side content: about 1,100 words (islander chatter, 6 x about 10 lines;
  Ivan's relic identifications, about 10)
- Environmental/lore: about 1,200 words (item descriptions, about 25 x 1
  line; relics, about 10; signs; the coin's mark)
- UI/system text: about 300 words (the join-screen disclosure, the lore
  journal, hand-written rift messages, about 30 lines)
- Internal, not shown to players: the Custodian's lore bible and voice spec
  for the LLM prompt (world, history, current story stage, what it must
  never say)

**Scene Count:** 16 beats in 4 parts; no scenes or chapters.

**Dialogue Lines:** about 150 hand-written lines, plus a small stream of
LLM-written Custodian lines (at most 2-3 calls per hour).

**Branching Complexity:** none (linear). The LLM adds variety, but it isn't
branching that needs writing up front.

---

### Localization

**Approach:** English only [ASSUMPTION]
**Future consideration:** open source invites community translations, so
keep text in data files, not code. LLM-written lines would need the prompt to
name the server's language. The UI already supports text at 200% size,
which gives room for text expansion.

---

### Voice Acting

**Approach:** Text only

**Rationale:** short, skippable text fits casual play and the "show, don't
tell" principle; the portal's hum is the Custodian's only sound.

---

## Appendix: Character Relationships

### Relationship Map

```
                      [THE CUSTODIAN]  (via Jiles, a little robot)
                       /      |       \
            (provides for) (tests, adapts to) (keeps)
                     /        |         \
            [THE CONTENT] — [THE PLAYERS] — - - [THE REFUSERS?]
           (6 islanders)   (help each other)    (rumour only)
                 |              |
          (serve, chat)   (bring shards, relics)
                 |              |
                 └──────── [IVAN] ── (reads the lattice; uneasy)
```

### Relationship Key

- The Custodian → the Players: host, teacher, provider, warden (the players decide which)
- The Custodian → the Content: provides everything; they never question it
- The Custodian → the Refusers: never mentioned (it leaves things out)
- The Players ↔ the Players: co-op, the part that stays theirs
- The Players → Ivan: bring shards and relics; he reads them and shares notes
- Ivan → the Custodian: curiosity it encourages but may not control
- The Content → the Players: fond, puzzled by the trials

---

## Appendix: Story Timeline

### Chronological Events

```
[BACKSTORY]
 old world → the Custodian takes over → the Provision → the Terraforming
 → the Reliance → the Earlier Trials (rift-walkers)
   |
   v
[KI: COMFORT]
 ├── 1 The Offer (join screen)
 ├── 2 Everything Provided
 ├── 3 The First Trial
 └── 4 Splinters (Ivan, 1 shard)
   |
   v
[SHŌ: AUTONOMY]
 ├── 5 Our Own Hands (first machine)
 ├── 6 Not Random (5 shards)
 ├── 7 The Glow Inland (12 shards)
 ├── 8 The Causeway (Southern Reach opens)
 ├── 9 Made for Us (first LLM rift)
 └── 10 We're Not the First (25 shards)
   |
   v
[TEN: REALISATION]
 ├── 11 Familiar Walls      ← highest tension
 ├── 12 It Knows
 ├── 13 Better Every Time
 └── 14 The Lattice Is a Map (50 shards)   ← emotional climax
   |
   v
[KETSU: OPEN]
 ├── 15 The Centre (lore hunters)
 └── 16 Still Here          ← nothing changes; play goes on
```

### Timeline Notes

Beats unlock from **shared world progress**, not story order. Ivan's note
beats (4, 6, 7, 10, 14) follow shards studied, so they can arrive before or
after the progress beats near them. The shard count is the world total.

---

## Appendix: References

- *Star Trek: The Next Generation*, "When the Bough Breaks": a society
  reliant on its "Custodian" (the infertility plot is not relevant).
- *The Last Caretaker* (video game).
- The genre feel of 2D Zelda-like games, *Terraria* and *Stardew Valley*.
- The *Deus Ex* design rules (Spector, Smith): the GDD's Core Design Rules.
