-- Rift trials: a ladder of generated rifts (README: The world generator).
--
-- Design notes (GDD section 2):
--  * Show the goal: stepping by the stone says which trial is next and what
--    it uses; the portal and normal rifts are untouched.
--  * No forced failure: a trial is offered, never forced; leaving one is
--    fine and it can be taken again (the same puzzle, so nothing is lost).
--  * Co-op: everyone gets the same trial for a level (a fixed seed), and a
--    party can go in together.

-- Each trial: the level on the curve, the lock types it uses, its rooms.
local trials = {
  {level = 1, mechanics = {"lever"}},
  {level = 2, mechanics = {"keyChest"}},
  {level = 3, mechanics = {"pushBlock"}},
  {level = 4, mechanics = {"lever", "keyChest"}, rooms = 3},
  {level = 5, mechanics = {"pushBlock", "timedSwitch"}, rooms = 3},
  {level = 6, mechanics = {"lever", "pushBlock", "keyChest"}},
}

local open = {}      -- trial number -> its rift (generated once, shared)
local by_world = {}  -- rift world id -> trial number

local function trial_rift(n)
  if not open[n] then
    local t = trials[n]
    local r = greyvar.generate{level = t.level, seed = 7000 + n, mechanics = t.mechanics, rooms = t.rooms}
    open[n] = r
  end
  return open[n]
end

local function next_trial(p)
  return math.min((p:get("trial") or 0) + 1, #trials)
end

local function offer(p)
  local n = next_trial(p)
  local t = trials[n]
  local done = (p:get("trial") or 0) >= #trials
  local text = "Trial " .. n .. " of " .. #trials .. ": " .. table.concat(t.mechanics, ", ") .. "."
  if done then text = "You have passed every trial. Take the last one again?" end
  greyvar.dialog(p, {speaker = "Trials stone", text = text, options = {
    {label = "Enter the trial", on_pick = function(ev)
      local r = trial_rift(n)
      local ok, why = r:enter(ev.player)
      if ok then
        by_world[r.world] = n
      else
        ev.player:say("The stone stays dark: " .. tostring(why))
      end
    end},
    {label = "Not now"},
  }})
end

greyvar.area{name = "trials", marker = "trials", radius = 0,
  on_enter = function(ev) offer(ev.player) end}

greyvar.on("rift_cleared", function(ev)
  local n = by_world[ev.world]
  if not n then return end
  local p = ev.player
  if (p:get("trial") or 0) < n then
    p:set("trial", n)
    p:give("rift_coin", n)
    greyvar.broadcast(p.name .. " passed rift trial " .. n .. "!")
  end
end)

greyvar.on("player_join", function(ev)
  ev.player:say("Rift trials: step on the stone by the portal for trial " .. next_trial(ev.player) .. ".")
end)
