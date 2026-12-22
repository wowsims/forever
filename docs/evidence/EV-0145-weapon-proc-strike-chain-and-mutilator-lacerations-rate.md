# EV-0145: A weapon proc's strike and what it rolls, and Mutilator's Lacerations rate and hit roll

- Claim: Mutilator 12469 rolls Lacerations 10370 at 4.8 procs per minute on its 2.5 s speed, 20.4% of its lone main-hand
  white swings; Lacerations rolls the melee hit table itself, and 12.2% of them fail; a weapon proc's strike that a
  main-hand white swing of the weapon cast rolls the weapon once more at the same chance and never a third time, on 23
  weapons of the table, Mutilator among them; one cast by an ability, a seal's strike, a Windfury hit, an off-hand swing
  or a druid's swing in Cat, Bear or Dire Bear Form rolls nothing; Toofbreak 1320269, whose row states a 100 ms
  cooldown, brings no second; Judgement of Command rolls a weapon proc once a cast (EV-0155); Fiery Weapon 803 rolls on
  a weapon proc's strike under the same rule.
- Sources: Warcraft Logs reports `AnPHcV64wg8DThzZ` (fights 1, 11, 12), `q62VRcw1m8fyHN4T` (fight 1),
  `Xa2MfbLKQCPYH6nr` (fights 1, 3, 5), `t38h6AJQWzRCHwZy` (fights 1, 3 to 6, 8 to 14), `BXhNKykZL7MDat8c` (fight 8),
  `nPLWN2VDTZMz7Qk6` (fight 1) and `nP4N7AqTvChFQ2GY` (fights 1, 3 to 10): three paladins, two warriors and two
  hunters in dungeons. For Fiery Weapon, the combat log of EV-0130: a Retribution paladin, levels 46 and 47. For the
  chain on the other weapons, the 2,861 reports of forever.warcraftlogs.com zone 3000 from 2026-11-06 to 2026-11-18
  in which a player procs one of the weapons that section names; the section says how they are chosen and names
  example units
- Game build: 1.60.1.70888 for the four reports of 2026-11-11 and 2026-11-12, 1.60.1.70938 for the three of
  2026-11-14 and 2026-11-15; the hotfix each player ran is not recorded. The reports are dated against the build each
  region's version file named at the time: 70888 from 2026-11-10 15:11 UTC in the US and 2026-11-11 02:19 UTC in the
  EU, 70938 from 2026-11-13 01:36 UTC in both. No hotfix record of build 70938 up to push 114140 names a row of
  10370 (spell, name, effect, misc, categories, aura options, levels) or the item's effect entry. The combat log ran
  1.60.1.70938 after the hotfix pushes EV-0130 names. The 2,861 reports run from 1.60.1.70862 or older to
  1.60.1.70959, split by build in their section.
- Date: 2026-11-06 to 2026-11-18
- Pull request: #1088
- Later count: Mutilator's rate, §Second count of the 2026-11-05 to 2026-12-21 reports

## Method

One Lacerations attempt is one of these events:

- a debuff application
- a stack gained
- a refresh with no stack event at its millisecond (the debuff already at 5)
- a 0-amount damage event of 10370, which is a Lacerations that missed, was dodged or was parried

The seven wearers log 1,308 attempts.

Credit each attempt by time to what rolled it. A landed Lacerations logs within 2 ms of the hit that rolled it. A failed
Lacerations logs when that hit is cast. If a hit lands late (Judgement of Command, a seal's strike, a Windfury Totem
hit), its failed attempt sits 4 to 20 ms before it. Credit that failed attempt to the next hit or debuff within 30 ms.
All but one attempt has such an owner.

When all of these are true, count the hit:

- The hit is the wearer's only hit event on that target within 100 ms.
- No periodic tick falls in that window.
- The hit is not a killing blow.
- A gear snapshot shows the axe.

Count a white swing only with one more condition: no other debuff of the wearer at its millisecond. Count a strike that
never stands alone per millisecond. Take the landed hits of one ability at one millisecond, with no other ability's hit
or debuff there. One warrior's snapshots never show the axe. Count that report toward the attempts only.

## Mutilator (12469)

- Count: §Second count of the 2026-11-05 to 2026-12-21 reports
- Proc: weapon proc 10370
- Rate: 4.8 PPM, measured

1,671 procs on 8,108 rolling hits, 10 wearers, 12 runs, in the main hand: all hits 4.946 [4.670, 5.078].

- Rate: the sim keeps 4.8 PPM (owner ruling, 2026-12-22), which the all-hits, one-hand white and specials intervals
  hold.
- One-hand white swings: 4.885 [4.675, 5.160], 587 procs on 2,884 lone units, 10 wearers. That is 20.4% [18.9%, 21.9%]
  of them.
- Status: the sim keeps the rate as measured. Lacerations stacks, and the count's rule calls a stacking debuff's rate
  observed.
- Specials: 4.955 [4.162, 5.855], 217 procs on 1,051 lone units, 8 wearers.
- Two-roll abilities, priced as one roll and left out of the rate: 8.563, 71 procs on 199 lone units (Execute 66 on 183
  and Mongoose Bite 5 on 16).
- Direct: window [-11, 100] ms, median 0 ms, 98th percentile 1 ms, 884 isolated hits.
- Paladins: left out of the rate. Their one-hand white swings read 4.839 [4.460, 5.105], 726 procs on 3,601 lone units,
  12 wearers.
- Swapped stretches: none.
- Game build: 1.60.1.70938 in 1 report, 70959 in 3, 71139 in 3, 71309 in 4 and 71346 in 1.

| Class   | Wearers | Procs |  Hits |  PPM |
| ------- | ------: | ----: | ----: | ---: |
| Warrior |       5 | 1,551 | 7,437 | 5.01 |
| Hunter  |       5 |   120 |   671 | 4.29 |

12 reports from 2026-11-14 to 2026-12-11, with their fights: 6Y2mMtCzb7ZvQKWD 1-13; xCFcTg6Xh18qQtpA 1-7;
NhdVYTXK2cA9rDvk 16-24; nPLWN2VDTZMz7Qk6 1-3; pKkT4FLfM3c8Jy6D 1-13; CyH6XVnp8Gg9Axtv 1-14; QzL2hGgwrn3M7TFH 1-5;
Mjfak3CyBpbmGtAT 1-8; xmADgRC6q9tVY3fW 1-3; vrWTMnPmpBAQ7fj9 1-4; gjDxfW9TJBQydAh6 1-5; yFk9BpMYAfWnjrTK 1.

## Chance per roll

These chances are the base the chain below is read against. The rate is in §Mutilator (12469).

| Roll                                 | With an attempt | Rolls | Chance |
| ------------------------------------ | --------------: | ----: | -----: |
| White swing, landed                  |             259 | 1,299 |  19.9% |
| White swing, missed or avoided       |               0 |   305 |     0% |
| Holy Strike                          |              78 |   360 |  21.7% |
| Seal of Command's strike             |              47 |   220 |  21.4% |
| Seal of Righteousness, one strike    |              46 |   255 |  18.0% |
| Seal of Righteousness, three strikes |              22 |    48 |  45.8% |
| Windfury Totem hit                   |              21 |   109 |  19.3% |
| Cleave                               |              10 |    68 |  14.7% |

- White swing: the 95% interval is 17.9% to 22.2%. The three wearers with 300 swings or more read 19.8%, 18.4% and
  23.1%. The first ran build 70888, and the other two ran 70938. Every wearer has the same 2.5 s weapon, so the logs
  cannot tell a flat chance from procs per minute.
- The three seal strikes: three rolls at 19.9% give 48.6%.
- These roll nothing:
    - Auto Shot (546).
    - Volley (818).
    - Multi-Shot (180).
    - Arcane Shot (140).
    - Hammer of Wrath (107).
    - Thunder Clap (61).
    - Consecration (6,004 ticks).
    - Sweeping Strikes' copied hit (2 of 121).
- Overpower: reads above the white swing's chance (12 of 35).
- Rend's application: rolls with no damage event beside it. It reads above the white swing's chance (33 of 103).
- Raptor Strike: reads below that chance here (0 of 21, at most 15.5%), and it rolls on the other weapons.

## The hit roll of Lacerations

Of the 1,308 attempts, 160 fail: 67 miss, 63 are dodged, 28 are parried and 2 meet an immune target.

## Chain

Attempts credited to one landed hit:

| Hit that rolled the first attempt | First attempt | Second attempt | Third attempt |
| --------------------------------- | ------------: | -------------: | ------------: |
| White swing                       |           259 |             52 |             0 |
| Holy Strike, Cleave, Overpower    |           100 |              0 |             0 |
| Seal of Command's strike          |            47 |              0 |             0 |
| Seal of Righteousness, 1 strike   |            46 |              0 |             0 |
| Windfury Totem hit                |            21 |              0 |             0 |

A second attempt follows a white swing's first attempt 20.1% of the time (15.7% to 25.4%), which is the chance of the
first roll. If each swing made two independent rolls that leave 19.9% of swings with an attempt, 14 of the 1,299 would
have two. The logs show 52 with two.

Of the 52 pairs, 44 are two landed applications, 5 hold a failed attempt and 3 are two refreshes at 5 stacks. The 5
mixed pairs fit the first of these chains better:

- A chain that only a landed Lacerations continues: expects 6.
- A chain that a failed Lacerations continues too: expects 11.

## The chain on the other weapons

Take every zone 3000 report downloaded by 2026-11-18 with one of 27 weapons in a gear snapshot. The weapon may sit in
the main or off hand. Count a report in which a player sources one of the weapons' proc spells too. Of the 27, 25 are in
the table. Blood Talon 12795 and The Needler 13060 have no wearer. Killmaim 13016 and Boneslicer 273819 are not among
the 27. They carry the proc spells of Blood Talon and Ripsaw, and are in the table through those spells.

If the proc spell has a damage effect, an attempt of the proc is its damage event. Otherwise an attempt is what an
attempt of Lacerations is, and a damage event on an immune target counts as a failed attempt. A debuff or a hit of a
second spell with the proc's own name is part of the proc. An example is the stun beside Farraki Enforcement.

The wearer's hits and debuffs on one target form a unit while the gap between two of them stays within 100 ms. A lone
white swing is a unit whose only hit is one landed white swing, with no other debuff of the wearer. A lone ability is a
unit whose only hit is one landed melee ability, with no debuff of the wearer other than the ability's own. Take the
weapon and its hand from the latest gear snapshot. If two reports hold the same run, count the run once.

Count in the table units whose first attempt landed. For white swings, count lone main-hand white swings, with druids
left out. For abilities, count lone abilities other than Judgement of Command and Execute. The first column of numbers
is the share of lone white swings with an attempt, for wearers with no weapon in the off hand:

| Weapon                             | Proc    | First attempt, per swing | White swing, landed first | With a second | With a third | Ability, landed first | With a second |
| ---------------------------------- | ------- | -----------------------: | ------------------------: | ------------: | -----------: | --------------------: | ------------: |
| Bigger Rock on Bigger Stick 279480 | 1306816 |                    10.2% |                    17,079 | 1,829 (10.7%) |            0 |                 9,261 |             3 |
| Rock on Stick 279852               | 1309967 |                     8.4% |                     8,314 |    609 (7.3%) |            0 |                 8,037 |             0 |
| Toofbreaker 286430                 | 1320269 |                     6.0% |                     6,329 |             0 |            0 |                 3,684 |             0 |
| Ripsaw 9478                        | 1292573 |                     8.0% |                     4,888 |    378 (7.7%) |            0 |                 5,180 |             0 |
| Princess Theradras' Scepter 17766  | 21961   |                    10.6% |                     2,514 |   268 (10.7%) |            0 |                 1,597 |             0 |
| Stoneslayer 9418                   | 12731   |                    11.6% |                     2,488 |   293 (11.8%) |            0 |                 2,848 |             0 |
| Gatorbite Axe 17730                | 21949   |                     9.4% |                     1,553 |    122 (7.9%) |            0 |                   868 |             0 |
| The Chief's Enforcer 9477          | 1294339 |                     5.4% |                     1,335 |     62 (4.6%) |            0 |                   623 |             0 |
| Boneslicer 273819                  | 1292573 |                     8.6% |                       705 |     65 (9.2%) |            0 |                   310 |             0 |
| Killmaim 13016                     | 13318   |                     4.3% |                       457 |     14 (3.1%) |            0 |                   210 |             0 |
| Rivenspike 13286                   | 17315   |                          |                       356 |     31 (8.7%) |            0 |                   454 |             0 |
| Bashguuder 13204                   | 17315   |                     7.6% |                       353 |     26 (7.4%) |            0 |                   264 |             0 |
| Glutton's Cleaver 10772            | 18075   |                     6.3% |                       332 |     21 (6.3%) |            0 |                   154 |             0 |
| Pendulum of Doom 9425              | 10373   |                     6.3% |                       301 |     20 (6.6%) |            0 |                   286 |             0 |
| Hammer of Expertise 8708           | 1317432 |                     6.5% |                       272 |     23 (8.5%) |            0 |                   183 |             0 |
| Kang the Decapitator 2291          | 17153   |                     5.3% |                       271 |     19 (7.0%) |            0 |                   110 |             0 |
| The Blackrock Slicer 13285         | 17407   |                    12.9% |                       229 |    24 (10.5%) |            0 |                   145 |             0 |
| Gut Ripper 2164                    | 18107   |                          |                       225 |      9 (4.0%) |            0 |                   141 |             0 |
| Mutilator 12469                    | 10370   |                    19.1% |                       197 |    45 (22.8%) |            0 |                   105 |             0 |
| Axe of Inevitable Ruin 274484      | 1294226 |                     9.5% |                       182 |     16 (8.8%) |            0 |                    75 |             0 |
| Bloodrazor 809                     | 17504   |                     5.2% |                       165 |      9 (5.5%) |            0 |                   180 |             0 |
| Grim Reaper 13054                  | 14126   |                     5.0% |                       106 |      3 (2.8%) |            0 |                    60 |             0 |
| Drakefang Butcher 12463            | 14118   |                     8.1% |                        89 |      5 (5.6%) |            0 |                    49 |             0 |
| Brain Hacker 1263                  | 17148   |                     4.8% |                        61 |      4 (6.6%) |            0 |                    35 |             0 |
| Hanzo Sword 8190                   | 16405   |                     2.1% |                        16 |             0 |            0 |                     5 |             0 |
| Bloodfist 11744                    | 16433   |                          |                         8 |             0 |            0 |                    15 |             0 |
| Hameya's Slayer 15814              | 16406   |                          |                         1 |             0 |            0 |                     0 |             0 |

Hanzo Sword, Bloodfist and Hameya's Slayer are worn almost only in the off hand.

Example units, by report, fight and time into the fight:

| Unit                                                             | Report             | Fight | Time      |
| ---------------------------------------------------------------- | ------------------ | ----: | --------- |
| A white swing with two Strength of Stone                         | `2zXhygVYpkrMZGxT` |     1 | 5:26.266  |
| A druid's white swing in a form with one Bigger Rock to the Face | `1WHqx7bPa8mkGydJ` |     1 | 3:37.180  |
| A white swing with one Toofbreak                                 | `1BNXynxVbH4kGt8R` |     1 | 0:44.852  |
| One of the four off-hand white swings with two Rock to the Face  | `7xNZAm1c9gy4nVXB` |     1 | 90:30.259 |

### No third

With Toofbreaker left out, 42,497 landed first attempts bring 3,895 second attempts (9.2%) and no third. The 9.2% is
about each weapon's chance of a first attempt. If the chain went on at the same chance, about 378 third attempts would
show. Bigger Rock on Bigger Stick, Rock on Stick, Stoneslayer, Ripsaw, Princess Theradras' Scepter, Mutilator and
Gatorbite Axe would each have shown about 10 or more. The other weapons rest on the pooled count.

1,110 units hold three attempts or more. For each of these units, take one roll per attempt, with Judgement of Command
as two. 13 of these units hold one white swing, no ability and three attempts. Each of the 13 holds a third event that
the count takes as a roll:

- 11 units: the third event is a Judgement debuff the swing refreshes 26 to 39 ms later.
- One unit: the third event is a Rend application.
- One unit: the third event is a Cheap Shot.

By the build each region's version file named when the report started:

| Report started (UTC)                                            | White swing, landed first | With a second | Druid, landed first | With a second | Toofbreaker | With a second |
| --------------------------------------------------------------- | ------------------------: | ------------: | ------------------: | ------------: | ----------: | ------------: |
| before 2026-11-10 15:11, 1.60.1.70862 or older                  |                     1,737 |    158 (9.1%) |               2,164 |             1 |         122 |             0 |
| to 2026-11-13 01:36, 70888 (the EU from 2026-11-11 02:19)       |                     7,155 |    654 (9.1%) |               4,360 |             1 |         689 |             0 |
| to 2026-11-17 15:19, 70938                                      |                    29,459 |  2,701 (9.2%) |              11,424 |             1 |       4,885 |             0 |
| after it, 70959 in the US and, from 2026-11-18 02:04, in the EU |                     4,146 |    382 (9.2%) |               1,652 |             0 |         633 |             0 |

Count in the druid columns every lone white swing of a druid, in any form the tracking below assigns. The version file's
listing starts on 2026-11-07 with 1.60.1.70862.

### Abilities and triggered hits

- Lone abilities: with Toofbreaker left out as above, 31,195 landed first attempts bring a second attempt 3 times, over
  28 abilities. The largest by units with an attempt are Stormstrike (8,420), Holy Strike (6,729), Sinister Strike
  (6,073), Cleave (5,966) and Revenge (3,873).
- Raptor Strike: rolls. 409 of 5,306 lone hits have an attempt.

If a triggered hit lands after the swing that cast it, read the hit by millisecond. Take the landed attempts within 2 ms
of a landed triggered hit. Count a triggered hit only with no other hit or debuff of the wearer within 3 ms of it.

| Triggered hit                  | One landed attempt | Two |
| ------------------------------ | -----------------: | --: |
| Seal of Command's strike 20424 |              3,021 |   0 |
| Seal of Righteousness, strike  |              3,449 |   1 |
| Windfury Totem hit             |              8,058 |   1 |

Windfury Weapon's two swings land together. Read them from the units of one landed Stormstrike and two landed swings.
Units with one, two and three attempts:

- The logs: of the 3,147 with an attempt, 2,797 hold one, 339 two and 11 three.
- Three rolls with no chain: give 2,816, 318 and 12.
- A chain off the two swings: gives 2,655, 444 and 46, with 3 at four.

### A druid's form

A druid's lone white swing in a form brings no second attempt.

- Cat Form: shows 0 of 8,616 landed first attempts with a second. A lone swing has an attempt 3.3% of the time.
- Dire Bear Form: shows 0 of 8,364. A lone swing has an attempt 7.3% of the time.
- Bear Form: shows 0 of 1,256. A lone swing has an attempt 10.2% of the time.

If a second attempt rolled at those chances, about 1,000 would show.

The form is the druid's latest form buff in the log. Out of a form, the tracking is not reliable enough to read. The
tracking places 742 swings in Travel Form.

### The off hand

When a wearer holds the weapon only in the off hand, lone white swings bring a second attempt 4 times on 8,871
landed first attempts.

### Toofbreak

Toofbreaker's 6,329 landed first attempts bring no second attempt. In the game files, Toofbreak 1320269 states a
cooldown of 100 ms. No other proc in the table does. Two events in a row of one wearer, on any target, sit less than 100
ms apart:

- Toofbreak: 5 times in 36,381.
- Strength of Stone: 2,896 times in 27,242.
- Ripsaw's Wound: 1,962 times in 39,297.

Strength of Stone's and Ripsaw's Wound's close pairs come through the chain and through hits on two targets.

### Barman Shanker

Barman Shanker 12791 took its rate after the 27 weapons were chosen (EV-0146). Its Rend 1300787 follows the same rule in
the sim. Count Barman Shanker here on its own, the same way. It is in neither the table nor the totals above. The 11
reports downloaded by 2026-11-18 that show the weapon run from 2026-11-13 to 2026-11-17. Every wearer is a rogue with
the weapon in the main hand.

- Lone white swings: bring a second attempt 6 times on 125 landed first attempts, 4.8% (2.2% to 10.1%), and no third.
  EV-0146's rate gives 6.5% a landed hit.
- Lone abilities: bring no second attempt on 41 landed first attempts. If an ability chained, two or three would show.
  The abilities are too few to settle whether an ability chains on this weapon alone.

A white swing with two Rend is in `p6mVRBzvWMqnQZFc`, fight 2, at 21:44.354.

## Fiery Weapon on a weapon proc's strike

The combat log of EV-0130 has Fiery Weapon 803 on two weapons. One is a two-handed mace whose proc is the bleed 1306816.
The other is a two-handed sword whose proc is the strike 12731. Take units and rolls from EV-0130. Leave out a unit
where one of the paladin's Judgement debuffs is refreshed or Vindication goes on the target.

On units with no line of the weapon's proc, Fiery Weapon reads:

- The mace: 34.3% a roll (370 of 1,080).
- The sword: 36.8% (176 of 478).

170 units hold one landed weapon proc and no failed one:

| Unit                | Units | Fiery Weapon strikes | Expected, no further roll | Expected, one more roll at the base chance | More strikes than rolls |
| ------------------- | ----: | -------------------: | ------------------------: | -----------------------------------------: | ----------------------: |
| With a white swing  |   119 |                  133 |                     122.4 |                                      164.1 |                       3 |
| A white swing alone |    14 |                    7 |                       4.9 |                                        9.7 |                       1 |
| No white swing      |    51 |                   25 |                      30.4 |                                       48.3 |                       0 |

The 14 are among the 119. Each unit with no white swing is a Holy Strike or a Judgement of Command. Four of these units
have a seal's strike or a Windfury Totem hit beside the ability.

Assume that every roll has the same chance. Then in a unit with a white swing, the weapon proc belongs to the swing with
a probability of one over the unit's rolls. Fit by maximum likelihood on that split:

- A landed weapon proc that a white swing cast: brings one more Fiery Weapon roll at 30% (9% to 53%).
- A landed weapon proc that anything else cast: brings one at 0% (0% to 10%).

One more roll at the base chance on every landed weapon proc fits worse by 26.5, as twice the log-likelihood. One more
roll on a white swing's proc alone fits within 0.2 of the best. EV-0130's last table pools the same units over what cast
the proc.

Only 14 units are a white swing alone, so the 30% rests on the split of the mixed units. An oil's proc and Fiery Weapon
in the off hand were not counted.

## Second count of the 2026-11-05 to 2026-12-21 reports

- Sources: Warcraft Logs (forever.warcraftlogs.com, zones 3000 and 3001), the 12 reports §Mutilator (12469) lists
- Game build: 1.60.1.70938 to 1.60.1.71346 by report start; the section gives its reports' builds. The hotfix each
  player ran is not recorded
- Date: 2026-11-14 to 2026-12-11 for Mutilator's reports
- Pull request: #1765

The count is EV-0136 §Second count of the 2026-11-05 to 2026-12-21 reports, run on Mutilator.
