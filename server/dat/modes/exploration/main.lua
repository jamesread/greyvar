-- Exploration: an endless world (mode.yml endless:, server/dat/biomes/meadow.yml)
-- that the server generates map by map as players walk. No win condition.
--
-- This script only keeps each player's tally of maps visited, in their
-- Quests menu, and welcomes them to land nobody has seen before.
--
-- Design notes (GDD Core Design Rules):
--  * Show the goal: there is none to show, on purpose; the Quests menu says
--    so and counts what you have explored. This breaks "a clear goal" by
--    design: the mode is a sandbox for the framework and for wandering.
--  * Connected maps / no forced failure: the meadow biome keeps water to
--    ponds, so there is always a way on; nothing can be lost.
--  * Better together: everyone shares one world, so a friend can follow
--    you to the land you found.

local fresh = {}   -- grid id -> true for maps generated during this run

greyvar.on("map_generated", function(ev)
  if ev.state == "new" then fresh[ev.grid] = true end
end)

local function update_log(p)
  local n = p:get("maps_seen") or 0
  greyvar.quest_log(p, {{
    id = "explore",
    title = "Explore",
    text = "The land goes on for ever. There is no goal: go and see what's there.",
    steps = {{text = "Maps explored: " .. n, done = false}},
  }})
end

greyvar.on("player_join", function(ev) update_log(ev.player) end)

greyvar.on("player_enter_grid", function(ev)
  local p = ev.player
  local seen = p:get("seen") or {}
  if seen[ev.grid] then return end
  seen[ev.grid] = true
  p:set("seen", seen)
  p:set("maps_seen", (p:get("maps_seen") or 0) + 1)
  if fresh[ev.grid] then
    fresh[ev.grid] = nil
    p:say("You are the first to set foot here.")
  end
  update_log(p)
end)
