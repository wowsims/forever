# EV-0226: Consecration's pulses and landings that deal no damage roll no proc of a melee, ranged and spell mask

- Claim: a hit of Consecration's pulse rows (1280345 to 1280349, Treat As Periodic and no Not A Proc) rolls none of
  Bolt's Charged Eyeball (trigger 1311505), Cursed Murloc Eye (1292674) and Vengeance (20049). Deep Wound and Ignite,
  the other Treat As Periodic hits counted, roll neither the Eyeball nor Murloc Eye. A periodic tick rolls the Eyeball,
  whose mask holds the periodic bit, at one chance whoever laid the dot: a proc's dot rolls it as the wearer's own do,
  whatever defense type its row states (Deadly Poison, Wound, Immolation Trap, Seeping Willow, Skullforge Brand,
  Demonfork, and Venomhide Poison and Cloud of Chained Essence with none), and the rolling spell's level does not scale
  it. The direct hit of a proc (Instant Poison, Lightning Shield, Fiery Weapon, Shadowguard, Touch of
  Weakness) rolls none of it. Flametongue Totem's crits (Flametongue Attack) set off Vengeance, which can proc from
  procs, as Fiery Weapon's do. A spell landing that deals no damage (a debuff, a dot's application, the Consecration
  cast) rolls none of the Eyeball and Murloc Eye, whose masks pair the harmful-spell bit with melee and ranged bits, as
  it rolls no Highborne Research Tablet (EV-0021). A warrior ability landing that deals no damage rolls no Murloc Eye
  either.
- Sources: Warcraft Logs (forever.warcraftlogs.com, zone 3000). The Eyeball: every player whose gear lists item 280032
  or who deals 1315996, 1,014 players in 922 reports. Murloc Eye: wearers of 273840 in the reports from 2026-11-26 on,
  396 players in 329 reports. Vengeance: paladins who gain 20050 from 2026-11-24 on, 3,463 players in 2,601 reports. The report codes are in the
  scripts' inputs and are not listed here.
- Game build: 1.60.1.70862 to 1.60.1.71139 by each report's region and start, against the time the CDN first listed
  each build (70862 from 2026-11-07 04:43 UTC, 70888 from 2026-11-10 15:11 UTC in the US and 2026-11-11 02:19 UTC in
  the EU, 70938 from 2026-11-13 01:36 UTC, 70959 from 2026-11-17 15:19 UTC in the US, 71037 from 2026-11-20 18:23 UTC,
  71091 from 2026-11-24 15:21 UTC in the US, 71139 from 2026-11-25 19:14 UTC in the US and the EU). The Eyeball's
  reports by build: 2, 13, 135, 117, 279, 134 and 242; Murloc Eye's are all 71139, and Vengeance's 784, 706 and 1,111 from 71037 on. The first and the last raidbots hotfix cache of
  each build from the oldest file raidbots' list serves (70938, 2026-11-13 18:31 UTC, push 114060) to the newest
  (71139, 2026-11-27 11:25 UTC, push 114448) hold no record of the rows of 1311505, 1315996, 1292674, 1292675,
  1280345 to 1280349 or 20049, and the same records of the Consecration casts (push 113341), the
  ground's mark 1280353 (113792) and 20050 (113542). No cache covers 2026-11-10 to 2026-11-13; no hotfix export after
  2026-11-09 21:42 UTC lists any of these spells, though only some exports carry a spell diff. The hotfix each player
  ran is not recorded.
- Date: 2026-11-10 to 2026-11-27
- Pull request: #1277
- Later count: the ticks of the dots a proc lays, and the spell level, §Count of the 2026-11-10 to 2026-11-28 reports
- Later count: Cursed Murloc Eye on landings that deal no damage, warrior abilities included, §Count of the
  2026-11-09 to 2026-12-19 reports

## Method

A roll is one of the player's own events:

- a landed hit by ability
- a periodic tick
- a debuff apply or refresh on another unit with no damage of its own
- an avoided hit (miss, dodge, parry, immune, resist)

Count a roll only when both of these hold:

- No other landed hit of the player falls within 300 ms of it. So the proc that follows has one candidate.
- The item's cooldown has run out (the Eyeball's 3 s, with no proc in the 3.1 s before the event).

A roll procs when the item's damage (1315996 or 1292675) by the same player follows within 75 ms. A landed hit is any
hit type outside the avoided ones, a partial resist included. Count a fight another report holds for the same character
once.

Count a Consecration cast as a roll on its cast event. Leave it out when a landed hit of the paladin falls within 300 ms
either side.

Count a Vengeance gain within 75 ms after a paladin crit that is its only crit within 300 ms. A gain is an apply, a
refresh or a new stack of 20050 on the paladin. Split the count by whether the buff was up. Count a crit only when
another gain falls within 20 s of it and more than 1 s away. Then the talent is in play. In 6,112 of 17,789 fights,
counted once per paladin, the paladin gains none at all. 10,600 Seal of Fury crits fall in those. A crit at five stacks
logs no refresh (EV-0224), so the rate with the buff up reads low for every source alike.

The rates count every stretch a player is selected for, stretches with the item swapped away included, so they
read below the trigger's 15%. Within 60 s after a shock, an isolated white swing past the cooldown casts one 12,040
times in 84,290 (14.3%). The rate runs from 14.7% at 3 to 4 s to 13.3% at 20 to 60 s. 15 of the 48,906 gaps between two
shocks under 6 s are shorter than 2.75 s. The zero readings stand against the landed hits of the same stretches.

Instant Poison and Fiery Weapon land with the weapon hit that casts them, so few of their hits pass alone. Take a white
swing past the cooldown and within 60 s after a shock. Keep it only when one other landed hit lies beside it. It shows
whether that hit rolls too. A second roll beside the swing reads about 27.75% (1 − 0.85²).

## The Eyeball

| Roll                                                                                                       | Procs  | Rolls   | Rate  |
| ---------------------------------------------------------------------------------------------------------- | ------ | ------- | ----- |
| Consecration pulse                                                                                         | 0      | 7,797   | 0%    |
| Deep Wound                                                                                                 | 0      | 9,160   | 0%    |
| Ignite                                                                                                     | 0      | 482     | 0%    |
| Consecration cast (20924 and 20923)                                                                        | 0      | 3,754   | 0%    |
| Periodic tick                                                                                              | 11,233 | 168,545 | 6.66% |
| Landed direct hit, damage shields left out                                                                 | 30,376 | 473,890 | 6.41% |
| Damage shield (Retribution Aura, Thorns, Fire Shield, Holy Shield's block damage, spikes)                  | 0      | 42,907  | 0%    |
| Direct hit of a proc: Lightning Shield's orb                                                               | 0      | 742     | 0%    |
| Direct hit of a proc: Instant Poison                                                                       | 0      | 307     | 0%    |
| Direct hit of a proc: Shadowguard                                                                          | 0      | 144     | 0%    |
| Direct hit of a proc: Fiery Weapon                                                                         | 0      | 108     | 0%    |
| Direct hit of a proc: Touch of Weakness                                                                    | 0      | 27      | 0%    |
| Landing with no damage, all                                                                                | 2      | 118,402 | 0.00% |
| Of those: Hunter's Mark, Faerie Fire, Sunder Armor                                                         | 0      | 16,836  | 0%    |
| Of those: Demoralizing Shout and Roar                                                                      | 0      | 9,288   | 0%    |
| Of those: the application of Corruption, Shadow Word: Pain, Serpent Sting, Insect Swarm and Curse of Agony | 0      | 27,616  | 0%    |
| Avoided hit                                                                                                | 3      | 69,732  | 0.00% |

| White swing, and the one landed hit beside it     | Procs  | Rolls  | Rate  |
| ------------------------------------------------- | ------ | ------ | ----- |
| None                                              | 12,040 | 84,290 | 14.3% |
| Instant Poison                                    | 689    | 4,940  | 13.9% |
| Fiery Weapon                                      | 193    | 1,338  | 14.4% |
| Flametongue Attack (Flametongue Weapon and Totem) | 110    | 807    | 13.6% |
| Windfury Totem's attack, a second roll            | 1,166  | 4,464  | 26.1% |

## Cursed Murloc Eye

- Count: §Count of the 2026-11-09 to 2026-12-19 reports

| Roll                                       | Procs   | Rolls   |
| ------------------------------------------ | ------- | ------- |
| Landed direct hit, damage shields left out | 107,163 | 122,860 |
| Consecration pulse                         | 0       | 2,888   |
| Periodic tick                              | 1       | 71,954  |
| Deep Wound                                 | 0       | 247     |
| Ignite                                     | 1       | 304     |
| Avoided hit                                | 17      | 23,095  |

Murloc Eye's tooltip reads "Spells and attacks deal" with no word about damage, and it needs damage as the Eyeball
does.

## Vengeance

| Crit                  | Gains with the buff down | Crits  | Gains with the buff up | Crits   |
| --------------------- | ------------------------ | ------ | ---------------------- | ------- |
| Consecration pulse    | 0                        | 38,843 | 0                      | 173,358 |
| Seal of Command       | 6,043                    | 6,146  | 17,119                 | 22,197  |
| Seal of Righteousness | 2,102                    | 2,194  | 13,076                 | 18,599  |
| Seal of Fury          | 135                      | 139    | 520                    | 750     |
| Hammer of Wrath       | 403                      | 436    | 3,593                  | 5,758   |
| Fiery Weapon          | 805                      | 818    | 2,301                  | 3,285   |
| Flametongue Attack    | 159                      | 163    | 472                    | 625     |
| Holy Strike           | 4,538                    | 4,613  | 11,539                 | 15,899  |
| White swing           | 24,058                   | 24,462 | 63,199                 | 83,051  |

Vengeance's row carries Can Proc From Procs. Seal of Righteousness, Fiery Weapon and Flametongue Attack (10444, 16368
and 29469, the hit Flametongue Totem gives), procs without Not A Proc, set it off. Its mask holds no periodic
bit.

## Count of the 2026-11-10 to 2026-11-28 reports

- Sources: Warcraft Logs (forever.warcraftlogs.com, zone 3000), every player whose gear lists item 280032 or who
  deals 1315996: 1,205 players in 1,088 reports. The report codes are in the scripts' inputs and are not listed here.
- Game build: 1.60.1.70862 to 1.60.1.71139, as above; the reports by build at their start: 2, 13, 135, 117, 280, 134
  and 407. The hotfix each player ran is not recorded.
- Date: 2026-11-10 to 2026-11-28
- Pull request: #1289

A roll is a landed tick of the wearer's with no other landed hit of the wearer within 300 ms, past the Eyeball's
cooldown (no shock in the 3.1 s before it), with a shock within 60 s before it, another within 60 s after it other
than the one the roll casts, and the fight's latest gear snapshot at or before it listing the item. These gates keep
out the stretches with the item swapped away, so the rates read far nearer the trigger's 15% than the diluted ones
of §Method, though every tick's 14.3% still sits under it. It procs when a shock follows within 75 ms.

| Tick                                                 | Procs | Rolls  | Rate  | 95% range      |
| ---------------------------------------------------- | ----- | ------ | ----- | -------------- |
| Every periodic tick                                  | 8,212 | 57,326 | 14.3% | 14.0% to 14.6% |
| Deadly Poison IV                                     | 412   | 2,853  | 14.4% | 13.2% to 15.8% |
| Wound (17407)                                        | 106   | 686    | 15.5% | 12.9% to 18.3% |
| Immolation Trap                                      | 58    | 496    | 11.7% | 9.2% to 14.8%  |
| Seeping Willow                                       | 37    | 289    | 12.8% | 9.4% to 17.1%  |
| Skullforge Brand                                     | 30    | 210    | 14.3% | 10.2% to 19.7% |
| Demonfork (16603)                                    | 25    | 179    | 14.0% | 9.6% to 19.8%  |
| Venomhide Poison (14795), a row with no defense type | 19    | 181    | 10.5% | 6.8% to 15.8%  |
| Tick of spell level 1, wearers at level 60           | 60    | 406    | 14.8% | 11.7% to 18.6% |
| Tick of spell level 52 and over, wearers at level 60 | 7,521 | 52,434 | 14.3% | 14.0% to 14.6% |

Cloud of Chained Essence (1300240, no defense type) ticks on several enemies in the same millisecond, so it is
counted by the batch: one period's ticks within 50 ms of each other, with no other landed hit within 300 ms, past the
cooldown and within 60 s after a shock. 104 batches of 147 ticks cast 13 shocks; one roll a tick, 1 − (1 − p)^m,
fits p at 9.4% (5.4% to 15.0%), and better than one roll a batch, by 4.1 in log likelihood. Under all the gates
above, the snapshot listing both trinkets, 31 batches of 58 ticks cast 5 shocks: 10.0% (3.7% to 20.3%).

No player in any of the 58,848 reports wears Barovian Family Sword (14541), Demon Forged Breastplate (12628) or
Sul'thraze the Lasher (9372) together with Bolt's Charged Eyeball or another item or enchant proc whose mask holds the
periodic bit, so their dots' ticks are not counted.

## Count of the 2026-11-09 to 2026-12-19 reports

- Sources: Warcraft Logs (forever.warcraftlogs.com, zone 3000), every stream on disk of a wearer of 273840, 228 runs in
  213 reports (30 warriors, 46 hunters, 43 rogues, 26 mages, 26 shamans, 21 druids, 17 warlocks, 13 priests and 6
  paladins). The report codes are in the scripts' inputs and are not listed here.
- Game build: by report start, 1.60.1.70862 in 2 reports, 70938 in 23, 70959 in 15, 71037 or 71091 in 2, 71091 in 1,
  71139 in 52, 71309 in 14, 71346 in 39, 71427 in 39 and 71542 in 8. The reports are other players', so the hotfix each
  player ran is not recorded.
- Date: 2026-11-09 to 2026-12-19
- Pull request: #1736

Count as one unit one ability of the wearer's on one target within 5 ms. Count a unit as a lone moment only when no
other landed moment of the wearer falls within 300 ms of it. An area landing is one moment. Leave out the stretches
where the last combatantinfo in the stream before the event does not list the item. A moment procs when a 1292675
damage event of any outcome lands on its target from 10 ms before to 100 ms after it. Split the count by event time at
the hotfix of 2026-12-08 21:00 UTC.

A landing that deals no damage is a debuff the wearer's own ability put up with no damage of its own. Give a share the
interval from draws that resample the wearers, and a row of 0 the Wilson 95% upper bound.

| Lone moment                                                                                                          | Before the hotfix                 | After                             |
| -------------------------------------------------------------------------------------------------------------------- | --------------------------------- | --------------------------------- |
| Warrior, magic DefenseType: Charge Stun, Taunt, Demoralizing Shout, Challenging Shout, Piercing Howl                 | 0/950 (< 0.5%), 21 wearers        | 0/358 (< 1.1%), 9 wearers         |
| Of those: Charge Stun                                                                                                | 0/483, 21 wearers                 | 0/210, 9 wearers                  |
| Of those: Taunt                                                                                                      | 0/222, 9 wearers                  | 0/73, 4 wearers                   |
| Of those: Demoralizing Shout                                                                                         | 0/230, 15 wearers                 | 0/67, 7 wearers                   |
| Warrior, melee DefenseType: Sunder Armor, Rend's landing, Concussion Blow, Disarm                                    | 0/975 (< 0.4%), 18 wearers        | 0/626 (< 0.7%), 8 wearers         |
| Of those: Sunder Armor                                                                                               | 0/459, 12 wearers                 | 0/469, 6 wearers                  |
| Of those: Rend's landing                                                                                             | 0/498, 15 wearers                 | 0/139, 6 wearers                  |
| Druid: Faerie Fire                                                                                                   | 0/276, 8 wearers                  | 0/208, 8 wearers                  |
| Druid: Growl                                                                                                         | 0/60, 5 wearers                   | 0/29, 4 wearers                   |
| Druid: Rip's landing                                                                                                 | 0/56, 4 wearers                   | 0/30, 4 wearers                   |
| Every class, every landing that deals no damage (Serpent Sting, Hunter's Mark, Corruption, Judgements, Cheap Shot …) | 0/6,154 (< 0.07%)                 | 0/5,383 (< 0.08%)                 |
| Landed damage event of 0 damage (a full absorb)                                                                      | 0/102                             | 0/49                              |
| White swing, auto shot or wand shot                                                                                  | 43,069/46,961, 91.7% [89.8, 93.2] | 17,775/19,249, 92.3% [90.4, 94.0] |

- Murloc Eye answers no landing that deals no damage, the warriors' included, in either period.
- Warrior specials that deal damage proc it on most lone moments, both periods together: Thunder Clap 1,233/1,246, Cleave
  909/936, Revenge 829/932, Heroic Strike 699/793 and Shield Slam 226/257.
- Howling Hide and Swine Fists share Murloc Eye's mask and roll on such landings (EV-0327).
