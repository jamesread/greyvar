-- quests: a quest library for game modes (server/dat/modes/README.md).
--
--   local quests = require("quests")
--   quests.define{
--     id = "lost_letter", title = "The lost letter",
--     text = "Herman dropped a letter somewhere on the beach.",
--     auto = true,                      -- start for everyone who joins
--     steps = {
--       {text = "Search the beach", area = "beach"},
--       {text = "Find the letter", have = {item = "letter", count = 1}},
--       {text = "Bring it to Herman", talk = "herman", take = {item = "letter", count = 1}},
--     },
--     reward = function(p) p:give("riftCoin", 3) end,
--   }
--
-- Step kinds (one per step):
--   have = {item=, count=}     carry at least count (checked straight away)
--   collect = {item=, count=}  gain count more from now on
--   area = "name"              stand in an area made with greyvar.area
--   grid = "1.2.tmj"           arrive on a map (world = "..." optional)
--   talk = "herman"            use an entity of that type or map id
--   rift = {level = n}         clear a rift of level n or higher
--   on = "event", test = fn    any event; test(ev, p) returns true when met
-- A step can also take = {item=, count=}: the items are taken when it is
-- met (a "talk" step that can't take them isn't met).
--
-- Quests can span maps and worlds; progress is saved per player (p:set),
-- and each player's Quests menu shows their active and finished quests.
-- after = "other_id" starts a quest when another is finished.

local quests = {}
local defs, order = {}, {}
local listening = {}

local function progress(p)
  return p:get("quests") or {}
end

local function save(p, all)
  p:set("quests", all)
end

-- refresh sends p's quest log (the Quests menu).
function quests.refresh(p)
  local all = progress(p)
  local log = {}
  for _, id in ipairs(order) do
    local q, st = defs[id], all[id]
    if st then
      local steps = {}
      for i, step in ipairs(q.steps) do
        if i < st.step or st.done then
          steps[#steps + 1] = {text = step.text, done = true}
        elseif i == st.step then
          local text = step.text
          local need = step.collect
          if need and (need.count or 1) > 1 then
            text = text .. " (" .. (st.count or 0) .. "/" .. need.count .. ")"
          end
          steps[#steps + 1] = {text = text, done = false}
        end
      end
      log[#log + 1] = {id = id, title = q.title, text = q.text, done = st.done or false, steps = steps}
    end
  end
  greyvar.quest_log(p, log)
end

function quests.status(p, id)
  local st = progress(p)[id]
  if not st then return "none" end
  if st.done then return "done" end
  return "active"
end

-- step is the current step number (nil when not started or done).
function quests.step(p, id)
  local st = progress(p)[id]
  if st and not st.done then return st.step end
  return nil
end

local advance, advance_now

local function finish(p, id, all)
  local q = defs[id]
  all[id].done = true
  save(p, all)
  p:say("Quest complete: " .. q.title)
  if q.reward then q.reward(p) end
  for _, other in ipairs(order) do
    if defs[other].after == id then quests.start(p, other) end
  end
end

-- met checks whether ev satisfies step for p (st: the quest's progress).
local function met(step, ev, p, st)
  local name = ev and ev.name
  if step.have then
    return p:count(step.have.item) >= (step.have.count or 1)
  elseif step.collect then
    if name == "item_gained" and ev.item == step.collect.item then
      st.count = (st.count or 0) + (ev.count or 1)
    end
    return (st.count or 0) >= (step.collect.count or 1)
  elseif step.area then
    return name == "area_enter" and ev.area == step.area
  elseif step.grid then
    return name == "player_enter_grid" and ev.grid == step.grid and (step.world == nil or ev.world == step.world)
  elseif step.talk then
    return name == "interact" and (ev.entity.type == step.talk or ev.entity.id == step.talk)
  elseif step.rift then
    return name == "rift_cleared" and (ev.level or 0) >= (step.rift.level or 1)
  elseif step.on then
    return name == step.on and (step.test == nil or step.test(ev, p) == true)
  end
  return false
end

-- advance moves p's quest on while its current step is met.
local busy = {}

advance = function(p, id, ev)
  -- Taking or giving items inside a step raises item events; don't re-check
  -- the quest that is already being moved on.
  local key = p.id .. "/" .. id
  if busy[key] then return end
  busy[key] = true
  local ok, err = pcall(function() advance_now(p, id, ev) end)
  busy[key] = nil
  if not ok then error(err, 0) end
end

advance_now = function(p, id, ev)
  local all = progress(p)
  local st = all[id]
  if not st or st.done then return end
  local q = defs[id]
  local changed = false
  while not st.done do
    local step = q.steps[st.step]
    local before = st.count
    local ok = met(step, ev, p, st)
    if st.count ~= before then changed = true end
    if ok and step.take then
      ok = p:take(step.take.item, step.take.count or 1)
    end
    if not ok then break end
    changed = true
    st.step, st.count, ev = st.step + 1, 0, nil
    if st.step > #q.steps then
      finish(p, id, all)
      quests.refresh(p)
      return
    end
    p:say(q.title .. ": " .. q.steps[st.step].text)
  end
  if changed then
    save(p, all)
    quests.refresh(p)
  end
end

-- start gives p a quest (no-op if they have it).
function quests.start(p, id)
  local q = defs[id]
  if not q then error("no quest " .. tostring(id), 2) end
  local all = progress(p)
  if all[id] then return false end
  all[id] = {step = 1, count = 0, done = false}
  save(p, all)
  p:say("New quest: " .. q.title .. " - " .. q.steps[1].text)
  advance(p, id, nil) -- a "have" step may already be met
  quests.refresh(p)
  return true
end

-- reset forgets p's progress on a quest (for testing a mode).
function quests.reset(p, id)
  local all = progress(p)
  all[id] = nil
  save(p, all)
  quests.refresh(p)
end

local function dispatch(ev)
  if not ev.player then return end
  local p = ev.player
  for _, id in ipairs(order) do
    advance(p, id, ev)
  end
end

local function listen(name)
  if listening[name] then return end
  listening[name] = true
  greyvar.on(name, dispatch)
end

for _, name in ipairs({"item_gained", "item_lost", "area_enter", "player_enter_grid", "interact", "rift_cleared"}) do
  listen(name)
end

greyvar.on("player_join", function(ev)
  local p = ev.player
  for _, id in ipairs(order) do
    if defs[id].auto then quests.start(p, id) end
  end
  quests.refresh(p)
end)

function quests.define(q)
  assert(type(q.id) == "string", "a quest needs an id")
  assert(type(q.steps) == "table" and #q.steps > 0, "quest " .. q.id .. " needs steps")
  q.title = q.title or q.id
  if not defs[q.id] then order[#order + 1] = q.id end
  defs[q.id] = q
  for _, step in ipairs(q.steps) do
    if step.on then listen(step.on) end
  end
  return q
end

return quests
