-- Island tour: a quest chain across several maps (README: Quests).
--
-- Design notes (GDD section 2):
--  * Show the goal: each step is in the Quests menu and said on screen.
--  * Multiple solutions: "collect" and "have" steps count items however
--    they arrive - gathered, bought, crafted, or taken from the depot.
--  * No forced failure: nothing can be lost; every step can be retried.
--  * Players do, NPCs watch: the islanders ask, the player goes and does.

local quests = require("quests")

quests.define{
  id = "welcome", title = "Welcome to the island", auto = true,
  text = "Get to know the island and the people on it.",
  steps = {
    {text = "Meet Ivan in his house, top left", talk = "ivan"},
    {text = "Walk down to the beach, south of the plaza", area = "beach"},
    {text = "Gather wood from the grove", collect = {item = "wood", count = 3}},
    {text = "Bring Mabel the machinist 2 wood", talk = "machinist", take = {item = "wood", count = 2}},
  },
  reward = function(p) p:give("rift_coin", 2) end,
}

quests.define{
  id = "first_rift", title = "Through the rift", after = "welcome",
  text = "Ivan thinks the portal in the plaza leads somewhere worth seeing.",
  steps = {
    {text = "Step into the rift portal in the plaza", on = "rift_entered"},
    {text = "Reach the exit of a rift", rift = {level = 1}},
  },
  reward = function(p) p:give("shard", 1) end,
}

quests.define{
  id = "planks", title = "Planks for Bill", after = "first_rift",
  text = "Bill in the red house wants planks for his fence.",
  steps = {
    {text = "Get 2 planks (the workbench by the forge makes them)", have = {item = "planks", count = 2}},
    {text = "Take the planks to Bill in the red house", talk = "bill", take = {item = "planks", count = 2}},
  },
  reward = function(p) p:give("rift_coin", 3) end,
}

greyvar.area{name = "beach", marker = "beach", radius = 2}
