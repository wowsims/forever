# EV-0251: Leech heals log as heals that healing taken scales

- Claim: every leech, Touch of the Grave, the warlock and priest drains and the item leeches, heals its caster with a
  self heal under its own spell id for the damage it dealt, less what the target's level takes off (EV-0355); the heal
  never crits, Mortal Strike halves it, Veil of Shadow quarters it, Hex of Weakness cuts it to 0.79, and Dampen Magic,
  Amplify Magic and Blood Fury leave it alone.
- Sources: local combat logs (advanced logging) of level 40 to 60 players, solo and in dungeon groups, 119 files from
  2026-11-08 to 2026-12-02 and one of 2026-10-04; the item leeches also in 1,202 wearer event streams of the local
  Warcraft Logs corpus
- Game build: 1.60.1 builds by log date; the hotfix each player ran is not recorded
- Date: 2026-10-04 to 2026-12-02
- Pull request: #1361

## Method

Pair a heal with the leech's damage event, same spell id and caster, 0 to 0.2 s before it. The ratio is the heal amount
(with overheal, which the logs fill in) over the damage amount. Count a healing reduction when its aura is on the caster
at the heal:

- Mortal Strike, Mortal Wound, Veil of Shadow and Hex of Weakness: within their durations.
- Dampen Magic, Amplify Magic and Blood Fury: while up.

Read a reduction's ratio against the no-reduction ratio on the same target.

## Every leech logs a heal

Direct leeches log `SPELL_DAMAGE` and a self `SPELL_HEAL`. Periodic leeches log `SPELL_PERIODIC_DAMAGE` and a self
`SPELL_HEAL`, never `SPELL_PERIODIC_HEAL`. The heal follows the damage by 0 to 30 ms. A landed hit with no heal is 0.1
to 1.4% per item. A crit's heal follows the crit's damage. No heal crits: none in the local logs and none of about
173,000 self heals in the Warcraft Logs streams. Touch of the Grave 1260198, Drain Life, Siphon Life, Devouring
Plague and Death Coil log the same pair. The item leeches count:

| Leech                                     | Local damage events / self heals | Warcraft Logs reports / self heals |
| ----------------------------------------- | -------------------------------: | ---------------------------------: |
| Life Steal 20004 (Lifestealing)           |                    1,395 / 1,394 |                          4 / 2,454 |
| Wraith Scythe 16414                       |                            0 / 1 |                        73 / 16,935 |
| Demonfork 16603 (periodic)                |                    2,996 / 2,975 |                        74 / 45,294 |
| Demon Forged Breastplate 16608 (periodic) |                        988 / 979 |                         29 / 4,548 |
| The Cruel Hand of Timmy 17505             |                            2 / 2 |                        101 / 8,503 |
| Fist of the Damned 18084                  |                        120 / 151 |                       143 / 25,354 |
| Skullflame Shield 18817                   |                        277 / 277 |                        245 / 7,502 |
| Blood Sacrifice 1294645 (periodic)        |                    1,130 / 1,350 |                         83 / 9,246 |
| Fatal Bite 1295065                        |                      951 / 1,119 |                       190 / 18,400 |
| Corpse Eater 1299869                      |                           7 / 15 |                       273 / 25,987 |
| Blood Siphon 1299943 (periodic)           |                        236 / 291 |                         41 / 4,731 |
| Necropile Drain 1299735                   |                          13 / 13 |                                  – |

Heals with no damage event near them read as a group member's damage out of the logger's range. They are under 0.5% of
the Warcraft Logs streams.

## Healing reductions

| Reduction       | Pairs                                  | Heal against the same target without it |
| --------------- | -------------------------------------- | --------------------------------------: |
| Mortal Strike   | Touch of the Grave 21; item leeches 44 | 0.44 to 0.50, median about 0.49, halved |
| Veil of Shadow  | Touch of the Grave 8                   |                                    0.25 |
| Hex of Weakness | Touch of the Grave 2                   |                                    0.79 |
| Dampen Magic    | Touch of the Grave; Necropile Drain 4  |                               no change |
| Amplify Magic   | Touch of the Grave                     |                               no change |
| Blood Fury      | Fatal Bite 16, Blood Sacrifice 13      |                               no change |

The class drains read halved under Mortal Strike too.

## The target's level

Without a healing reduction the heal is the damage times a factor the target sets, mostly 0.5 to 1.0 on these dungeon
creatures. EV-0355 counts it on raid creatures: a level 60 creature's health over one of the target's level. In one
group log here the item leeches and the class drains read the same factor on the same creature and level:

- 0.917 and 0.867 on a level 57 and a level 58 of one creature.
- 0.815 on a level 59.
- 1.0 and about 0.73 on a level 60 and a level 61 of another.

A creature below that level reads above 1 (1.24 and 1.02 here), as EV-0355 finds in Alterac Valley. A dungeon's
creatures start from their dungeon's level in place of 60 (EV-0022). The sim has no such level for a target.
