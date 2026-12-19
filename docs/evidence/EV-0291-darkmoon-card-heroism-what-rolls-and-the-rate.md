# EV-0291: Darkmoon Card: Heroism: which hits roll it, and its rate

- Claim: Darkmoon Card: Heroism (19287) rolls its heal (23682, through 23689) on the wearer's landed melee hits that deal
  damage: white swings of both hands, Windfury Totem hits and melee abilities with a direct hit. Each target of
  Cleave, Whirlwind and Swipe rolls on its own. A landing that deals no damage rolls nothing, a DoT's application
  included (Rend, Rip, Garrote, Rupture, Death Mark, Sunder Armor, Demoralizing Shout and Roar, Faerie Fire). Thunder
  Clap, Lacerate, periodic damage, spells, damage shields, weapon damage procs, misses, dodges and parries roll nothing
  either. The rate reads about 2 PPM on the hand's speed outside Strongholds and Cities and about 4 at four bosses of
  The Barrow Deeps, a raid with three subzones in them, and the card has no cooldown.
- Sources: Warcraft Logs (forever.warcraftlogs.com, zones 3000 to 3003), every player healed by 23682 in 697 reports.
  The counts come from 389 of them in 524 reports. The report codes are in the scripts' inputs and are not listed
  here.
- Game build: 1.60.1.71346 by the reports' dates; the hotfix each player ran is not recorded
- Date: reports started 2026-12-09 05:24 to 2026-12-11 09:18 UTC
- Pull request: #1527
- Later count: the rate on white swings and abilities, by raid and by Barrow Deeps boss, Shank, §Count of the
  2026-12-18 to 2026-12-19 reports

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
- For what rolls, take units made only of one ability's events, its cast and debuff lines included.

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
- Windfury Totem: a white swing with a Windfury Totem hit gives about twice the heals of a lone swing. These counts
  take units of any weapon speed, and a druid's form as the log tracks it. Warriors read 779 on 2,647 such units (63
  of them with two heals) against 5,461 on 37,991 lone swings. Dire Bear Form reads 319 on 978 against 1,490 on 9,540.
- Missed, dodged and parried white swings: lone ones give 1 heal on 17,827 units of rogues and warriors.
- Spells, damage shields and weapon damage procs: Consecration gives 1 heal on 112,734 landed hits, Deadly Poison 1 on
  9,982 and Thorns 1 on 37,829 units. Retribution Aura, Holy Shield, shield spikes, Iceblade Hacker, Razorsteel,
  Skullforge Brand, Shadow Bolt and Earth Shock give none.
- Cooldown: 3,450 pairs of heals log in the same millisecond, so the card has none.
- Heal: 158 to 238, the spell's 198 ± 40, with no healing power scaling. It crits for 1.5 times at 12 to 18% by class,
  below the 26 to 31% white-swing crit of warriors, rogues and druids. Paladins' heals crit at 15.5% against their 16.1% white-swing crit.

## Count of the 2026-12-18 to 2026-12-19 reports

- Sources: Warcraft Logs (forever.warcraftlogs.com, zones 3001 to 3003), 621 wearer streams of the card. The counts
  come from 579 wearers (a character in one report) in 560 reports. The report codes are in the scripts' inputs and
  are not listed here.
- Game build: 1.60.1.71427 and 1.60.1.71542 by the reports' dates, after a change between 2026-12-17 20:00 and 23:00
  UTC that no hotfix record shows; the hotfix each player ran is not recorded
- Date: reports started 2026-12-18 00:02 to 2026-12-19 06:09 UTC
- Pull request: #1709

Run §Method with these changes:

- Class a fight by its raid: a boss fight by the boss, a trash fight by the report's zone. Hyjal Summit and Onyxia's
  Lair have no subzone in AreaGroup 9326 (Strongholds and Cities). Three of the eleven subzones of The Barrow Deeps
  are in it: Vor'danar Prison, Vault of Chains and Seat of the Raven.
- Take the rates by class and by ability from Hyjal Summit and Onyxia's Lair only.
- Class a druid's ability by the last Cat Form or Dire Bear Form buff the log shows before it. With none, take the
  form of the swing gaps before it.
- Count an ability's units under its name, so that ids sharing a name are one ability (the two hands of Whirlwind).
- Price Shank on either hand.

### Outside Strongholds and Cities: lone white swings

| Group                | Wearers | Heals | Swings |  PPM | 95%          |
| -------------------- | ------: | ----: | -----: | ---: | ------------ |
| All                  |     405 | 4,843 | 64,682 | 2.16 | [2.11, 2.22] |
| Warriors, one weapon |     103 | 1,238 | 15,687 | 2.24 | [2.12, 2.36] |
| Warriors, dual wield |      90 | 1,994 | 25,406 | 2.12 | [2.04, 2.22] |
| Rogues, dual wield   |      60 |   937 | 14,197 | 2.13 | [2.01, 2.27] |
| Dire Bear Form       |      79 |   386 |  4,217 | 2.20 | [2.00, 2.41] |
| Cat Form             |      41 |   137 |  3,674 | 2.24 | [1.90, 2.63] |
| Paladins, one weapon |      66 |    50 |    616 | 2.48 | [1.90, 3.23] |
| Shamans, one weapon  |      18 |   101 |    885 | 1.99 | [1.66, 2.39] |

### Lone white swings by raid and by Barrow Deeps boss

| Raid or boss                           | Wearers | Heals | Swings |  PPM | 95%          |
| -------------------------------------- | ------: | ----: | -----: | ---: | ------------ |
| Hyjal Summit                           |     217 | 3,438 | 45,102 | 2.20 | [2.13, 2.27] |
| Onyxia's Lair                          |     205 | 1,405 | 19,580 | 2.08 | [1.97, 2.18] |
| The Barrow Deeps                       |     193 | 5,206 | 47,081 | 3.18 | [3.10, 3.27] |
| Barrow Deeps: Sonya Darkhallow         |      83 | 1,155 |  7,447 | 4.32 | [4.10, 4.56] |
| Barrow Deeps: Del'lynar Songwood       |      65 |   356 |  2,300 | 4.45 | [4.04, 4.89] |
| Barrow Deeps: Ravus and Darlissa       |      72 |   337 |  2,435 | 4.10 | [3.71, 4.53] |
| Barrow Deeps: Umbrinoth                |      10 |   110 |    605 | 4.83 | [4.07, 5.70] |
| Barrow Deeps: Chillhowl                |      69 |   135 |  1,722 | 2.41 | [2.05, 2.83] |
| Barrow Deeps: Amethrax                 |      90 |   221 |  3,013 | 2.13 | [1.87, 2.42] |
| Barrow Deeps: Well of Sorrow           |      78 |   261 |  3,726 | 2.04 | [1.81, 2.29] |
| Barrow Deeps: Khalith the Dreadspinner |      72 |   261 |  3,789 | 2.03 | [1.81, 2.29] |
| Barrow Deeps: Elder Tangleclaw         |      74 |   285 |  4,186 | 1.97 | [1.76, 2.20] |
| Barrow Deeps: trash                    |     153 | 2,085 | 17,858 | 3.35 | [3.22, 3.49] |

### Abilities outside Strongholds and Cities

Units of one ability, priced on the main hand's speed for each target hit.

| Ability                      | Heals | Landed hits |  PPM | 95%          |
| ---------------------------- | ----: | ----------: | ---: | ------------ |
| Swipe (Dire Bear Form)       | 1,456 |      15,949 | 2.19 | [2.09, 2.30] |
| Maul (Dire Bear Form)        |   452 |       4,846 | 2.24 | [2.05, 2.44] |
| Primal Bite (Dire Bear Form) |   236 |       2,489 | 2.28 | [2.01, 2.57] |
| Cleave                       |   521 |       5,993 | 2.25 | [2.07, 2.44] |
| Heroic Strike                |   522 |       5,748 | 2.33 | [2.14, 2.53] |
| Whirlwind                    |   484 |       5,377 | 2.00 | [1.84, 2.18] |
| Shield Slam                  |   443 |       5,161 | 2.46 | [2.25, 2.69] |
| Revenge                      |   282 |       3,125 | 2.50 | [2.24, 2.80] |
| Bloodthirst                  |   301 |       3,113 | 2.16 | [1.94, 2.40] |
| Execute                      |   149 |       1,300 | 2.51 | [2.15, 2.91] |
| Hamstring                    |    27 |         239 | 2.44 | [1.70, 3.45] |
| Overpower                    |    21 |         203 | 2.16 | [1.43, 3.19] |
| Hemorrhage                   |   161 |       1,990 | 2.05 | [1.77, 2.38] |
| Sinister Strike              |   138 |       1,291 | 2.40 | [2.04, 2.80] |
| Eviscerate                   |    41 |         773 | 1.58 | [1.17, 2.11] |
| Mutilate                     |    46 |         596 | 2.55 | [1.93, 3.35] |
| Claw (Cat Form)              |    33 |         771 | 2.57 | [1.84, 3.57] |
| Holy Strike                  |   119 |       1,746 | 2.04 | [1.72, 2.43] |
| Stormstrike                  |    26 |         355 | 1.27 | [0.88, 1.82] |

### Findings of this count

- Rate: lone white swings in Hyjal Summit and Onyxia's Lair read 2.16 PPM [2.11, 2.22] on the swing's speed. Each
  class and form reads 2.0 to 2.5.
- Wearers: of 231 wearers with at least 2 minutes of priced swings, 4 fit 4 PPM better than 2 by over 3 log-likelihood
  units. The rest form one group near 2.
- Barrow Deeps bosses: Sonya Darkhallow, Del'lynar Songwood, Ravus and Darlissa and Umbrinoth read 4.1 to 4.8. The
  other five bosses read 2.0 to 2.4. The count does not tie these fights to the three subzones in AreaGroup 9326.
- Barrow Deeps trash: 3.35, between the two, so its fights take place both in and out of those subzones.
- Abilities: each reads 1.6 to 2.6 PPM on the main hand's speed. Cleave, Whirlwind and Swipe read about 2 with each
  target counted as a roll, so each target rolls.
- Stormstrike and Eviscerate: 1.27 [0.88, 1.82] and 1.58 [1.17, 2.11], below the white swings. Their samples are small.
- Shank: priced on the off hand it reads 2.02 PPM, on the main hand 1.44 (67 heals, 1,196 hits).
- Cooldown: 1,162 pairs of heals log in the same millisecond.
- Area fields: spells 23689 and 23682 carry none, and only the description names the doubling.
