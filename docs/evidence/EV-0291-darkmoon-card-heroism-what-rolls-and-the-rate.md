# EV-0291: Darkmoon Card: Heroism: which hits roll it, and its rate

- Claim: Darkmoon Card: Heroism (19287) rolls its heal (23682, through 23689) on the wearer's landed melee hits that deal
  damage: white swings of both hands, Windfury Totem hits and melee abilities with a direct hit. Each target of
  Cleave, Whirlwind and Swipe rolls on its own. A landing that deals no damage rolls nothing, a DoT's application
  included (Rend, Rip, Garrote, Rupture, Death Mark, Sunder Armor, Demoralizing Shout and Roar, Faerie Fire). Thunder
  Clap, Lacerate, periodic damage, spells, damage shields, weapon damage procs, misses, dodges and parries roll nothing
  either. The rate reads about 4 PPM on the hand's speed in every zone measured, Strongholds and Cities included, and
  the card has no cooldown.
- Sources: Warcraft Logs (forever.warcraftlogs.com, zones 3000 to 3003), every player healed by 23682 in 697 reports.
  The counts come from 389 of them in 524 reports. The report codes are in the scripts' inputs and are not listed
  here. Report 8LDY9QX16HBhtnrK fight 4 is the single-wearer check in the findings.
- Game build: 1.60.1.71346 by the reports' dates; the hotfix each player ran is not recorded
- Date: reports started 2026-12-09 05:24 to 2026-12-11 09:18 UTC
- Pull request: #1527

The heal logs 0 to 60 ms after the hit that rolls it, most often 17 to 30 ms after.

## Method

Split each wearer's own events against enemies into units: runs of events with no gap over 150 ms. Credit a heal 23682
on the wearer to the unit it logs in, from the unit's start to 70 ms after its end.

- Count only the units of a fight strictly between its first and last unit with a heal, so a stretch where the card
  was not worn counts nothing.
- For the rate, take lone white swings: units holding one landed white swing and nothing else.
- Price a white swing on the main hand's speed. For a dual wielder, use 2 / (1 / main-hand speed + 1 / off-hand
  speed).
- Price an ability on the main hand's speed, once for each target it lands on.
- Class a druid's white swing by the gap to the swing before it. A gap of 0.95 to 1.05 s is Cat Form at 1.0 s, and one
  of 2.4 to 2.6 s is Dire Bear Form at 2.5 s. Leave out the other druid swings.
- Class a druid's ability by the form the log tracks.
- Read the rate as heals divided by the sum of speed / 60.
- Draw the interval from the Wilson interval of heals on hits.
- Class a fight's zone by how many of its map's subzones are in AreaGroup 9326 (Strongholds and Cities): every one,
  some or none. A fight whose map is not known gets no class.
- For what rolls, take units made only of one ability's events, its cast and debuff lines included.

## Rates on lone white swings

| Group                | Players |  Heals | Swings |  PPM | 95%          |
| -------------------- | ------: | -----: | -----: | ---: | ------------ |
| All                  |     365 | 10,862 | 82,389 | 3.92 | [3.85, 3.99] |
| Warriors, one weapon |      76 |  2,679 | 17,710 | 3.95 | [3.81, 4.09] |
| Warriors, dual wield |      59 |  2,677 | 19,493 | 3.82 | [3.69, 3.96] |
| Rogues, dual wield   |      62 |  2,680 | 23,114 | 3.93 | [3.80, 4.08] |
| Dire Bear Form       |      90 |  1,712 | 10,544 | 3.90 | [3.73, 4.07] |
| Cat Form             |      56 |    603 |  8,244 | 4.39 | [4.06, 4.74] |
| Paladins, one weapon |      76 |    216 |  1,756 | 3.61 | [3.18, 4.08] |
| Shamans, one weapon  |       7 |    256 |  1,132 | 4.09 | [3.66, 4.54] |
| Hunters, dual wield  |       1 |     39 |    396 | 3.29 | [2.44, 4.41] |

## Rates by zone

| Zone class                              | Players | Heals | Swings |  PPM | 95%          |
| --------------------------------------- | ------: | ----: | -----: | ---: | ------------ |
| Every subzone in Strongholds and Cities |      47 | 1,047 |  7,880 | 3.94 | [3.73, 4.17] |
| Some subzones in it                     |     135 | 3,507 | 28,400 | 3.74 | [3.63, 3.86] |
| None in it                              |     222 | 5,983 | 43,424 | 4.03 | [3.94, 4.13] |
| Map not known                           |      34 |   325 |  2,685 | 3.84 | [3.47, 4.25] |

| Zone                          | Subzones in it | Heals | Swings |  PPM | 95%          |
| ----------------------------- | -------------- | ----: | -----: | ---: | ------------ |
| Hyjal Summit                  | none           | 2,247 | 17,169 | 4.00 | [3.84, 4.15] |
| Onyxia's Lair                 | none           | 2,081 | 14,129 | 4.15 | [3.99, 4.32] |
| The Barrow Deeps              | some           | 1,866 | 15,340 | 3.73 | [3.57, 3.89] |
| Ahn'Qiraj: The Fallen Kingdom | some           |   962 |  7,711 | 3.77 | [3.55, 4.00] |
| Blackrock Spire               | every          |   546 |  4,045 | 3.98 | [3.68, 4.31] |
| Zul'Farrak                    | every          |   210 |  1,806 | 3.91 | [3.44, 4.44] |
| Blackrock Depths              | every          |   123 |    959 | 3.79 | [3.20, 4.45] |
| Stratholme                    | every          |    79 |    449 | 4.23 | [3.45, 5.14] |
| Scholomance                   | every          |    73 |    413 | 4.13 | [3.34, 5.06] |

## Abilities that roll

Units of one ability, priced on the main hand's speed for each target hit.

| Ability                      | Heals | Landed hits |  PPM | 95%          |
| ---------------------------- | ----: | ----------: | ---: | ------------ |
| Swipe (Dire Bear Form)       | 3,331 |      19,941 | 4.01 | [3.89, 4.13] |
| Maul (Dire Bear Form)        |   985 |       6,188 | 3.82 | [3.61, 4.04] |
| Primal Bite (Dire Bear Form) |   515 |       2,934 | 4.21 | [3.89, 4.55] |
| Heroic Strike                |   922 |       5,769 | 3.94 | [3.71, 4.18] |
| Shield Slam                  |   917 |       6,356 | 3.89 | [3.67, 4.13] |
| Cleave                       |   800 |       5,027 | 3.99 | [3.75, 4.25] |
| Revenge                      |   663 |       4,413 | 4.02 | [3.75, 4.31] |
| Bloodthirst                  |   482 |       2,694 | 3.86 | [3.56, 4.18] |
| Hamstring                    |   133 |         666 | 3.82 | [3.28, 4.44] |
| Whirlwind                    |   116 |         515 | 3.90 | [3.31, 4.56] |
| Overpower                    |    86 |         426 | 3.97 | [3.27, 4.77] |
| Sinister Strike              |   473 |       2,549 | 4.05 | [3.73, 4.39] |
| Hemorrhage                   |   342 |       2,215 | 4.26 | [3.86, 4.69] |
| Eviscerate                   |   161 |       1,309 | 3.42 | [2.96, 3.95] |
| Holy Strike                  |   521 |       3,613 | 4.12 | [3.81, 4.46] |
| Stormstrike                  |    87 |         425 | 3.68 | [3.04, 4.42] |

## What rolls nothing

A landing is a cast or a debuff's application, refresh or stack.

| Ability            | Unit                                   | Heals |  Units | Players |
| ------------------ | -------------------------------------- | ----: | -----: | ------: |
| Rend               | landing, no damage                     |     0 |  1,022 |      62 |
| Rip                | landing, no damage                     |     0 |    529 |      46 |
| Garrote            | landing, no damage                     |     0 |    252 |      30 |
| Rupture            | landing, no damage                     |     0 |    475 |      31 |
| Death Mark         | landing, no damage                     |     0 |    550 |      27 |
| Sunder Armor       | landing, no damage                     |     5 |  8,813 |     125 |
| Demoralizing Shout | landing, no damage                     |     0 |  1,716 |     108 |
| Demoralizing Roar  | landing, no damage                     |     1 |  1,950 |      80 |
| Faerie Fire        | landing, no damage                     |     0 |  3,053 |      89 |
| Hamstring          | cast, missed                           |     0 |    140 |      15 |
| Thunder Clap       | landing with damage                    |     0 |  4,360 |      92 |
| Lacerate           | landing with damage                    |     0 | 20,196 |      87 |
| Lacerate           | cast, missed, dodged, parried, immune  |     0 |  3,383 |      83 |
| Lacerate           | cast with no hit, miss or dodge logged |    21 |  1,078 |      27 |
| Lacerate           | damage with no cast                    |     2 | 22,075 |      86 |
| Rend               | periodic damage only                   |     0 |  5,251 |      68 |
| Rip                | periodic damage only                   |     0 |  2,980 |      50 |
| Garrote            | periodic damage only                   |     1 |  3,128 |      40 |
| Rupture            | periodic damage only                   |     0 |  4,913 |      34 |
| Deep Wound         | periodic damage only                   |     0 | 16,957 |      66 |

## Findings

- Landings that deal no damage: Rend, Rip, Garrote, Rupture, Death Mark, Sunder Armor, Demoralizing Shout and Roar and
  Faerie Fire give 6 heals on 18,360 units. Hamstring, whose landing deals damage, gives 133 on 666 landed hits.
- Thunder Clap: 0 heals on 9,518 landed hits, in the 4,679 units of Thunder Clap alone (4,360 with damage, 319
  without).
- Lacerate: 0 heals on 20,196 units holding its cast and its damage. 21 of its 23 heals fall on casts that log no hit,
  miss or dodge at all, so the hit behind each is missing from the log. The other 2 fall on damage with no cast.
- Periodic damage: Deep Wound, Rend, Rip, Garrote and Rupture ticks give 1 heal on 33,229 units.
- Rate: lone white swings read 3.92 PPM [3.85, 3.99] on the swing's speed. Warriors with one weapon read 3.95, dual
  wielders 3.82 and 3.93, Dire Bear Form 3.90 at 2.5 s and Cat Form 4.39 at 1.0 s.
- Windfury Totem: a white swing with a Windfury Totem hit gives about twice the heals of a lone swing. These counts
  take units of any weapon speed, and a druid's form as the log tracks it. Warriors read 779 on 2,647 such units (63
  of them with two heals) against 5,461 on 37,991 lone swings. Dire Bear Form reads 319 on 978 against 1,490 on 9,540.
- Abilities: each reads 3.4 to 4.3 PPM on the main hand's speed. Cleave, Whirlwind and Swipe read 4 with each target
  counted as a roll, so each target rolls.
- Shank: priced on the off hand it reads 4.10 PPM, on the main hand 2.77 (188 heals, 1,766 hits).
- Strongholds and Cities: zones whose every subzone is in AreaGroup 9326 read 3.94, those with none in it 4.03. Spells
  23689 and 23682 carry no area fields, and only the description names the doubling. No log has melee in a capital
  city.
- Missed, dodged and parried white swings: lone ones give 1 heal on 17,827 units of rogues and warriors.
- Spells, damage shields and weapon damage procs: Consecration gives 1 heal on 112,734 landed hits, Deadly Poison 1 on
  9,982 and Thorns 1 on 37,829 units. Retribution Aura, Holy Shield, shield spikes, Iceblade Hacker, Razorsteel,
  Skullforge Brand, Shadow Bolt and Earth Shock give none.
- Cooldown: 3,450 pairs of heals log in the same millisecond, so the card has none.
- Heal: 158 to 238, the spell's 198 ± 40, with no healing power scaling. It crits for 1.5 times at 12 to 18% by class,
  below the 26 to 31% white-swing crit of warriors, rogues and druids. Paladins' heals crit at 15.5% against their 16.1% white-swing crit.
- Report 8LDY9QX16HBhtnrK, a paladin tank on a 2.7 s Thrash Blade: 249 heals on 1,398 rolling hits read 3.96 PPM, and
  the card gave 49% of the tank's healing on itself.
