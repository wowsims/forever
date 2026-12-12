# R-0013: A rank only a class book teaches registers beside the trainer's top rank

- Skill: wowsims-abilities-auras
- Code: `ui/sim/proto/apl_utils.ts`, `sim/warrior/heroic_strike_cleave.go`, `sim/warrior/battle_shout.go`, `sim/warrior/revenge.go`, `sim/core/buffs/battle_shout.go`, `sim/core/buffs/drivers.go`, `sim/hunter/serpent_sting.go`, `sim/hunter/aspects.go`, `sim/shaman/totems.go`, `sim/warlock/shadowbolt.go`, `sim/warlock/immolate.go`, `sim/warlock/corruption.go`, `sim/core/spelldata/ladder.go`
- Pull request: #736, #746, #794, #1162, #1333
- Evidence: not needed: a sim design choice

A rank that only a class book teaches registers beside the trainer's top rank, and the rotation picks the rank by spell
id. Each simple rotation rank toggle defaults off, which casts the trainer's top rank. The ids swap through
`withSpellIds`, which never swaps a tag -1 id (the raid's copy of a buff). In the rotation editor, the spell dropdown
lists both ranks.

The warlock is the exception: it registers no book rank (Shadow Bolt 25307, Immolate 25309 and Corruption 25311 stay
out). So the rotation editor lists the trainer's top rank as each spell's own row, with the lower ranks behind it. The
warlock presets cast that rank.

- The warrior presets cast the trainer's top rank, so the simple rotation with its toggles off runs them as they are.
  A toggle turned on swaps in the book rank: Heroic Strike 11567 and 25286 (each with its own queue) and Battle Shout
  11551 and 25289. The Protection preset has no simple rotation and casts Revenge 11601. Its book rank is 25288 (one
  window, read by 5302).
- The hunter and shaman presets cast the trainer's top rank too, because the books may not be there at launch. The
  hunter's ranks are Serpent Sting 13555 and 25295 (one sting to a hunter) and Aspect of the Hawk 14322 and 25296. The
  shaman's are Strength of Earth Totem 10442 and 25361, and Grace of Air Totem 10627 and 25359 (one totem to a slot).
  Shaman has no simple rotation.
- The mage, rogue and druid presets cast the trainer's top rank as well. The mage's ranks are Frostbolt 10181 and
  25304, Fireball 10151 and 25306, Arcane Missiles 10212 and 25345, and Frost Ward 10177 and 28609. The rogue's are
  Backstab 11281 and 25300, Feint 11303 and 25302, and Eviscerate 11300 and 31016. The druid's are Ferocious Bite 22829
  and 31018.

A plain SIML name is the trainer's rank, and a book rank takes a suffix. `sim/core/spelldata/book_ranks.go` decides
which ranks are book ranks, since the game files state a book rank like a trained one. Multi-Shot has the one rank,
2643, so its Guide teaches nothing here.

The raid's `battle_shout` has four states: off, Rank 6, Rank 7, and Rank 7 with the tier 2 set. No state holds Rank 6
with the set. The warrior's own copies are labelled by rank.
