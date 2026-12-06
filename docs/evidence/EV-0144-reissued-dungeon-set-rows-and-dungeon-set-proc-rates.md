# EV-0144: Reissued dungeon set 2 pieces take their own set's bonuses, and the rates of six dungeon set procs

- Claim: a reissued dungeon set 2 piece (226772 to 227023) counts toward its reissued set (1667 to 1681, 1778) and
  fires that row's bonuses, never the Classic set's (511 to 519); and the dungeon set procs whose rows state 100% and
  no rate fire at procs per minute, a white swing priced on its weapon's base speed and a spell cast on its cast time:
  Warrior's Resolve at 1, Rogue Armor Energize at 0.8, Crusader's Wrath and The Furious Storm at 1 and Nature's
  Bounty's mana at 1. Crusader's Wrath and The Furious Storm roll on a landed white swing and on a cast that costs
  mana, and never on a Windfury Totem hit, a melee or ranged ability or a cast that costs nothing; The Furious Storm
  never on a Windfury Weapon hit, and Crusader's Wrath never on a seal's strike or on Templar's Bulwark, which costs
  mana. Nature's Bounty restores its energy off a landed white swing at 1 a minute on the form's paw speed, and its
  rage off a landed melee swing taken at about 3.3%, which does not rise with the attacker's interval; a cast that deals
  no damage rolls it only when its spell costs mana, and none follows a free or rage-costing one. The energy it
  restores in a bear form comes back with Cat Form. Wild Heart fires at its row's 5% per landed hit taken, at most once
  a minute. The Feralheart reissue's pieces count toward its bonuses whichever of its four groups they come from.
- Sources: Warcraft Logs (forever.warcraftlogs.com, zone 3000), the reports and fights each table names
- Game build: 1.60.1.70938 by report date; the hotfix each player ran is not recorded
- Date: 2026-11-11 to 2026-11-17
- Pull request: #1086
- Later count: which hits roll Nature's Bounty's energy and rage and how the energy ticks, Wild Heart, §Count of the
  2026-11-21 combat logs
- Later count: the Feralheart reissue's groups, §Count of the 2026-11-22 combat log
- Later count: Nature's Bounty's energy in a bear form, §Count of the 2026-11-23 combat log
- Later count: Nature's Bounty's energy, rage and mana rates, §Count of the 2026-11-13 to 2026-11-30 Nature's Bounty reports
- Later count: The Furious Storm, §Count of the 2026-11-15 to 2026-11-30 reports
- Later count: Crusader's Wrath, §Count of the 2026-11-13 to 2026-11-30 reports

## Method

A wearer is a player whose gear snapshot in the log holds enough pieces of a set for the proc. That takes 5 pieces of a
dungeon set 1 and 4 of a reissued dungeon set 2. A fight is cut at each gear snapshot, and a stretch counts while the
latest snapshot holds enough pieces. Count a run that two reports hold, logged or uploaded twice, once. Where two
reports show one player over the same stretch of time, keep the report with more events. A proc is an event of the
proc's spell on the wearer, such as an aura applied or refreshed, a heal or a resource gain. Count one proc once when it
logs several events within 50 ms. Group the wearer's own damage, heal and cast events, and the hits the wearer takes,
where less than 40 ms apart. Credit a proc to the nearest group, from 300 ms before it to 60 ms after it.

A swing is a landed white swing or a landed Windfury Totem hit in a group with no spell cast. Price it on the base speed
of the main-hand weapon in the snapshot. A Windfury Totem hit rolls no Furious Storm (§Count of the 2026-11-15 to
2026-11-30 reports). For a dual wielder, price it on the harmonic mean of both hands' speeds, since the swings are not
split by hand. A druid swings a form's paw whatever the weapon, so the one druid in Shadowcraft Armor is left out of the
swing rates. A cast is a group holding exactly one cast of a spell with the magic defense type and no swing. Price it on
the time between its `begincast` and `cast` events, and at least 1.5 s. The rate is the procs over the sum of those
times over 60. An interval on a rate is 2,000 bootstrap draws of whole wearer-reports. One on a percentage is a Wilson
interval per roll. No stretch is dropped as swapped away. Dropping the gaps a wearer at 0.8 a minute would see less than
once in a thousand moves no rate by more than 0.02. Darkmantle's 0.74 to 0.81 is the exception.

The scripts are `extract.py`, `rates.py`, `stretch.py`, `hastesplit.py`, `set_rows.py` and `evtables.py`.

## Which set a reissued piece counts toward

Every player in the indexed reports who wears a dungeon set 2 piece wears a reissued one. There are 586 wearers of the
ids 226772 to 227023 across the 20,191 reports with gear snapshots. No wearer has a Classic id 21994 to 22113. None
wears one of the 72 pieces the reissued `ItemSet` rows list (226815 to 227040). The wearers of 4 or more pieces fire the
reissued row's bonuses at its piece counts:

| Set (reissued id)                | Report           | Fights                                  | Date  | Pieces | Events of the set proc spells                       |
| -------------------------------- | ---------------- | --------------------------------------- | ----- | ------ | --------------------------------------------------- |
| Battlegear of Heroism (1778)     | vYpj9gc1tk6zGFRX | 1, 4-8, 10                              | 11-14 | 4      | 89 of 450589                                        |
| Battlegear of Heroism (1778)     | 4Tc3yBNVYn7wW8RJ | 1, 8, 12, 14-16, 19-20, 22, 25, 28, 31  | 11-15 | 4      | 160 of 450589                                       |
| Battlegear of Heroism (1778)     | VtjvpP8bwcgCYTXF | 1                                       | 11-16 | 4      | 36 of 450589                                        |
| Battlegear of Heroism (1778)     | aDHTPGq6htJFx8Nw | 1                                       | 11-16 | 4      | 29 of 450589                                        |
| Battlegear of Heroism (1778)     | Wy6TdamAk4ZxJ8MC | 1, 5-6, 8, 10, 22-23, 25-30             | 11-17 | 6      | 143 of 450589                                       |
| Beastmaster Armor (1669)         | xRK37aCvtVfj26kL | 111, 130, 137, 143                      | 11-16 | 4      | 118 of 450554                                       |
| Beastmaster Armor (1669)         | mCYWgaFVAdrby9NX | 1, 5, 7                                 | 11-16 | 4      | 7 of 450554                                         |
| Beastmaster Armor (1669)         | F2vN8aVjBz1PJ4Q3 | 1                                       | 11-16 | 4      | 8 of 450554                                         |
| Darkmantle Armor (1676)          | gBDMLv8J1K7nqkpd | 159, 163                                | 11-11 | 6      | 44 of 27788                                         |
| Darkmantle Armor (1676)          | H2T7NDqBgm6LxGYK | 1                                       | 11-15 | 6      | 38 of 27788                                         |
| Darkmantle Armor (1676)          | 7fz9Kk8rY6jyQAbL | 3                                       | 11-16 | 6      | 11 of 27788                                         |
| Feralheart Raiment (1667)        | tQfhj2JbzZkYXFvx | 19, 22-23, 25, 28, 41, 44-45, 47-48, 52 | 11-13 | 6      | 3 of 27782, 98 of 27783, 34 of 27784, 51 of 1302707 |
| Sorcerer's Regalia (1671)        | JBxW16RqGXMPYH3d | 10, 12                                  | 11-17 | 6      | 3 of 27868, 39 of 450554                            |
| Soulforge Armor (1673)           | zmDY4LVX7N8vh9aR | 1                                       | 11-14 | 6      | 25 of 27499, 6 of 1302715                           |
| Soulforge Armor (1673)           | Bg7J4jxckP6pdvrZ | 1, 5                                    | 11-16 | 6      | 36 of 27499, 2 of 1302715                           |
| The Five Thunders (1679)         | 63pnYPtNJk1X7HFB | 1                                       | 11-16 | 5      | 25 of 27775, 2 of 1302717                           |
| The Five Thunders (1679)         | zM4Dd8QKwBATnJR9 | 1, 3, 5, 9, 14, 18, 29, 31, 33          | 11-17 | 6      | 83 of 27775, 3 of 1302717                           |
| Vestments of the Virtuous (1675) | 7tbWfYqJFd4vzL3p | 1, 3                                    | 11-17 | 4, 6   | 34 of 450554                                        |

450589 is Warrior's Resolve, as rows 189 and 1778 fire it. The Classic row 511 fires 27418, which no report holds.
450554 is Sudden Insight, the 4-piece of rows 1669, 1671 and 1675. The Classic Beastmaster row 515 fires 27786 at 4
pieces, which no report holds either. 1302715 Rebuked, 1302717 Electrocute and 1302707 Wild Heart are the 5-piece
bonuses of rows 1673, 1679 and 1667, and no Classic row has them. Rogue Armor Energize 27788 is the 4-piece of both
Darkmantle rows. So the three Darkmantle wearers do not tell the rows apart, and no Deathmist wearer has 4 pieces.

## Rates

| Proc                                           | Row    | Wearers | Swing procs | Swings | Per swing         | Swing PPM         | Cast procs | Casts | Per cast |
| ---------------------------------------------- | ------ | ------: | ----------: | -----: | ----------------- | ----------------- | ---------: | ----: | -------- |
| Warrior's Resolve (Valor, Heroism)             | 450587 |      16 |         720 | 21,667 | 3.32% (3.09–3.57) | 0.94 [0.87, 1.01] |          1 | 4,204 | 0.02%    |
| Rogue Armor Energize (Shadowcraft, Darkmantle) | 27787  |      26 |       1,900 | 70,840 | 2.68% (2.57–2.80) | 0.83 [0.80, 0.86] |          0 | 1,012 | 0%       |

The rows are procs per minute, with no flat chance. On swings the chance rises with the weapon's speed while the rate
holds. Rogue Armor Energize reads 0.84 a minute under 2.2 s and 0.81 from 2.2 to 2.9 s. On casts the chance rises with
the cast time. A cast that costs mana rolls a spell row whether or not it deals damage. A cast that costs nothing rolls
nothing. Melee and ranged abilities roll no spell row. Crusader's Wrath shows it in §Count of the 2026-11-13 to
2026-11-30 reports, and The Furious Storm in §Count of the 2026-11-15 to 2026-11-30 reports.

The rows that state a chance draw the same line. On the Magister's Regalia wearers, Sudden Insight follows 6.99% of
Counterspells (10 of 143), which cost mana off the global cooldown. It follows none of 160 Arcane Powers, 146 Presences
of Mind, 141 casts of Eureka! or 91 Evocations, which cost nothing. Evocation is on the global cooldown.

Haste leaves the chance alone, so the rate is priced on the weapon's base speed:

- Warrior's Resolve reads 0.93 a minute [0.84, 1.07] on swings under Flurry (331 of 10,777), and 0.95 [0.83, 1.05]
  without it (389 of 10,890).
- Rogue Armor Energize reads 0.84 [0.80, 0.88] under Slice and Dice (1,504 of 56,399), and 0.81 [0.73, 0.90] without it
  (396 of 14,441).

The sets whose rows state a chance fire at it. On the Beaststalker and Beastmaster wearers, whose row 450577 states 5%,
Sudden Insight follows:

- 5.00% of Auto Shots fired (610 of 12,208, 95% 4.62 to 5.40).
- 4.75% of landed white swings (245 of 5,163).

Vestments of the Devout's 450576 restores mana on 4.91% of Renews (188 of 3,832) and 4.73% of Flash Heals (47
of 994).

## Crusader's Wrath (sets 188 and 1673)

- Proc: 450625, logged as the buff 27499; Lightforge Armor's 5-piece and the Soulforge Armor reissue's 4-piece
- Sim rate: 1 PPM, measured
- Count: §Count of the 2026-11-13 to 2026-11-30 reports

## The Furious Storm (sets 187 and 1679)

- Proc: 450626, logged as the buff 27775; The Elements' 5-piece and The Five Thunders reissue's 4-piece
- Sim rate: 1 PPM, measured
- Count: §Count of the 2026-11-15 to 2026-11-30 reports

## Nature's Bounty (sets 185 and 1667)

- Proc: 450608; Wildheart Raiment's 5-piece and the Feralheart Raiment reissue's 4-piece. A spell cast restores
  27782's mana, a landed melee swing 27784's energy over 5 s, and a melee hit taken 27783's rage
- Sim rate: 1 PPM, measured, on spell casts priced on their cast time and on landed white swings priced on the form's
  speed. The rage is 3.33% per landed melee swing taken, the 1 PPM priced on a 2.0 s swing whatever the attacker's
  speed
- Count: §Count of the 2026-11-13 to 2026-11-30 Nature's Bounty reports, for the energy, the rage and the mana; §Count of the
  2026-11-21 combat logs, for which hits roll the energy and the rage and how the energy ticks; §Count of the
  2026-11-23 combat log, for the energy restored in a bear form

A cast that deals no damage rolls only when its spell costs mana. That is an owner ruling of 2026-11-25. It covers a
cast costing nothing or only rage or energy. The count in §Count of the 2026-11-13 to 2026-11-30 Nature's Bounty
reports backs it for rage and for free casts, on lone casts:

- In a bear form, no 27782 follows Demoralizing Roar (0 of 8,089), Growl (0 of 3,692) or Challenging Roar (0 of 419).
- No 27782 follows Barkskin (0 of 4,950 in any form).
- Faerie Fire costs mana in caster form and nothing in Cat Form or Dire Bear Form (3025 and 9635 take all of its
  cost). It rolls like any spell in a form. 27782 follows 530 of 21,914 lone casts in a bear form (2.42%) and 37 of
  1,673 in Cat Form (2.21%). An instant at 1 a minute on 1.5 s gives 2.5%.

Shapeshifts, Frenzied Regeneration and Shifting Power roll nothing. That is an owner ruling of 2026-11-25, which §Count
of the 2026-11-13 to 2026-11-30 Nature's Bounty reports backs. It holds though a shift and Shifting Power cost mana and
Frenzied Regeneration heals. No 27782 follows any of these lone casts, and no new 27784 follows any of them:

- 2,790 Cat Form casts.
- 7,221 Dire Bear Form casts.
- 517 Moonkin Form casts.
- 271 Travel Form casts.
- 1,178 Frenzied Regenerations.
- 371 Shifting Powers.

A cast's mana proc is one from 10 ms before it to 20 ms after it.

## Wild Heart (sets 185 and 1667)

- Proc: 1302708, logged as the buff 1302707; Wildheart Raiment's 4-piece and the Feralheart Raiment reissue's
  5-piece
- Sim rate: the row's 5% per landed hit taken, with the row's 60 s cooldown
- Count: §Count of the 2026-11-21 combat logs

## Warrior's Resolve on Battlegear of Heroism (set 1778)

- Proc: 450587, logged as 450589, the 4-piece of the reissue; EV-0136 measured it on Battlegear of Valor
- Sim rate: 1 PPM; measured 0.94 PPM [0.87, 1.01], 16 wearers, 720 procs on 21,667 swings. Of these, one Heroism
  wearer reads 0.94 PPM [0.87, 1.02], 399 procs on 13,019 swings

| Report           | Fights                                 | Date  | Class   | Set                   | Swing procs | Swings | Swing PPM | Speeds                 | Cast procs | Casts | Cast PPM |
| ---------------- | -------------------------------------- | ----- | ------- | --------------------- | ----------: | -----: | --------: | ---------------------- | ---------: | ----: | -------: |
| vYpj9gc1tk6zGFRX | 1, 4-8, 10                             | 11-14 | Warrior | Battlegear of Heroism |          82 |   2332 |      1.08 | 1.95 (both hands)      |          0 |    73 |     0.00 |
| 4Tc3yBNVYn7wW8RJ | 1, 8, 12, 14-16, 19-20, 22, 25, 28, 31 | 11-15 | Warrior | Battlegear of Heroism |         132 |   4468 |      0.91 | 1.95 (both hands)      |          0 |   170 |     0.00 |
| VtjvpP8bwcgCYTXF | 1                                      | 11-16 | Warrior | Battlegear of Heroism |          33 |   1014 |      1.00 | 1.95 (both hands)      |          0 |   201 |     0.00 |
| aDHTPGq6htJFx8Nw | 1                                      | 11-16 | Warrior | Battlegear of Heroism |          21 |    911 |      0.71 | 1.95 (both hands)      |          1 |    68 |     0.59 |
| Wy6TdamAk4ZxJ8MC | 1, 5-6, 8, 10, 22-23, 25-30            | 11-17 | Warrior | Battlegear of Heroism |         131 |   4294 |      0.94 | 1.95 (both hands)      |          0 |   225 |     0.00 |
| D463FZBX1C9maJ7b | 7                                      | 11-14 | Warrior | Battlegear of Valor   |           8 |    400 |      0.55 | 2.2                    |          0 |   175 |     0.00 |
| 2wMznDRvmkpbtHxA | 7                                      | 11-15 | Warrior | Battlegear of Valor   |          19 |    481 |      1.32 | 1.8                    |          0 |   180 |     0.00 |
| DGFd8KtQk19hXabN | 1                                      | 11-15 | Warrior | Battlegear of Valor   |          35 |    702 |      1.07 | 2.8                    |          0 |   357 |     0.00 |
| 7FBaHRhMVKjC1QbT | 1                                      | 11-15 | Warrior | Battlegear of Valor   |          21 |    437 |      1.31 | 2.2                    |          0 |   243 |     0.00 |
| dBNfgVDLMmnc8h4v | 10                                     | 11-15 | Warrior | Battlegear of Valor   |          11 |    535 |      0.59 | 2.1                    |          0 |   168 |     0.00 |
| FN8krKfCb3BXWmwV | 1, 4, 39                               | 11-15 | Warrior | Battlegear of Valor   |          16 |    800 |      0.54 | 2.2, 2.7               |          0 |   450 |     0.00 |
| rnfRqHt9Vk8g1JB7 | 1                                      | 11-16 | Warrior | Battlegear of Valor   |          16 |    312 |      1.10 | 2.8                    |          0 |   180 |     0.00 |
| 7fz9Kk8rY6jyQAbL | 1                                      | 11-16 | Warrior | Battlegear of Valor   |          24 |    720 |      0.92 | 2.16, 2.7 (both hands) |          0 |    30 |     0.00 |
| AfJ6DYbh9dmkgHZL | 1                                      | 11-16 | Warrior | Battlegear of Valor   |          44 |   1246 |      0.97 | 2.19 (both hands)      |          0 |    29 |     0.00 |
| rfg8k3Nw1P7TAHx6 | 1                                      | 11-16 | Warrior | Battlegear of Valor   |          24 |    558 |      0.96 | 2.7                    |          0 |   416 |     0.00 |
| wCHpdtBrqyFQJfLz | 1, 3                                   | 11-16 | Warrior | Battlegear of Valor   |          35 |    753 |      1.00 | 2.8                    |          0 |   473 |     0.00 |
| aDHTPGq6htJFx8Nw | 1                                      | 11-16 | Warrior | Battlegear of Valor   |           8 |    288 |      0.64 | 2.6                    |          0 |   178 |     0.00 |
| WTJGk6CmbMP1V8Hf | 1                                      | 11-17 | Warrior | Battlegear of Valor   |           6 |    376 |      0.53 | 1.8                    |          0 |   176 |     0.00 |
| KnYw8BkyhFdtHpVr | 1                                      | 11-17 | Warrior | Battlegear of Valor   |          28 |    577 |      1.21 | 2.4                    |          0 |   257 |     0.00 |
| 1GWa2FTw7BDnhA9v | 1                                      | 11-17 | Warrior | Battlegear of Valor   |          26 |    463 |      1.25 | 2.7                    |          0 |   155 |     0.00 |

EV-0148 reads this rate again from a sword-and-shield warrior's combat log.

## Rogue Armor Energize (sets 184 and 1676)

- Proc: 27787, logged as 27788; Shadowcraft Armor's 5-piece and the Darkmantle Armor reissue's 4-piece
- Sim rate: 0.8 PPM; measured 0.83 PPM [0.80, 0.86], 26 wearers, 1,900 procs on 70,840 swings

Every rogue here dual-wields, and the swings are priced on both hands' speeds together, with no split by hand. The
same pricing reads Warrior's Resolve at 0.94.

| Report           | Fights                                                         | Date  | Class | Set               | Swing procs | Swings | Swing PPM | Speeds                        | Cast procs | Casts | Cast PPM |
| ---------------- | -------------------------------------------------------------- | ----- | ----- | ----------------- | ----------: | -----: | --------: | ----------------------------- | ---------: | ----: | -------: |
| gBDMLv8J1K7nqkpd | 159, 163                                                       | 11-11 | Rogue | Darkmantle Armor  |          42 |   2381 |      0.72 | 1.47 (both hands)             |          0 |    51 |     0.00 |
| H2T7NDqBgm6LxGYK | 1                                                              | 11-15 | Rogue | Darkmantle Armor  |          34 |   1658 |      0.84 | 1.47 (both hands)             |          0 |    24 |     0.00 |
| 7fz9Kk8rY6jyQAbL | 3                                                              | 11-16 | Rogue | Darkmantle Armor  |           9 |    475 |      0.57 | 1.98 (both hands)             |          0 |    11 |     0.00 |
| NXMZV9xjvWpB7GtP | 10                                                             | 11-13 | Rogue | Shadowcraft Armor |          21 |   1270 |      0.67 | 1.47 (both hands)             |          0 |     3 |     0.00 |
| bg169rGdXTzDhLnj | 1, 3                                                           | 11-13 | Rogue | Shadowcraft Armor |          52 |   1324 |      0.95 | 2.48 (both hands)             |          0 |    22 |     0.00 |
| 1ZyhaVDdFtTYWMcC | 1, 4, 10                                                       | 11-13 | Rogue | Shadowcraft Armor |          48 |   1673 |      0.84 | 1.84, 2.16 (both hands)       |          0 |    45 |     0.00 |
| 123jYCvkVGrHfXWt | 1-2, 4, 6, 8, 10, 12, 14, 16, 18, 20, 23, 27, 29               | 11-14 | Rogue | Shadowcraft Armor |         152 |   5295 |      0.85 | 2.02 (both hands)             |          0 |    80 |     0.00 |
| z9XbfMRh21Fg7QjN | 1                                                              | 11-14 | Rogue | Shadowcraft Armor |          59 |   1808 |      0.84 | 2.34 (both hands)             |          0 |    17 |     0.00 |
| ZfbY6RgWjx9hmpGz | 1, 4, 9, 12-13                                                 | 11-14 | Rogue | Shadowcraft Armor |         147 |   4881 |      0.77 | 2.34 (both hands)             |          0 |    28 |     0.00 |
| pNW7aGKnzHP1MftT | 3                                                              | 11-14 | Rogue | Shadowcraft Armor |           4 |    314 |      0.31 | 2.46 (both hands)             |          0 |     1 |     0.00 |
| 1z4vRDqGdM2cVPXk | 1, 7-8                                                         | 11-14 | Rogue | Shadowcraft Armor |          45 |   1634 |      0.76 | 2.09, 2.34 (both hands)       |          0 |    17 |     0.00 |
| CfHvwytKJ6P4q7ag | 1, 3, 7, 17, 21                                                | 11-14 | Rogue | Shadowcraft Armor |         103 |   3929 |      0.78 | 2.02 (both hands)             |          0 |    41 |     0.00 |
| Z3nAqFVzTrmcHQWN | 1                                                              | 11-14 | Rogue | Shadowcraft Armor |           5 |    203 |      1.06 | 1.4 (both hands)              |          0 |     2 |     0.00 |
| wPtHK4F6BYd8GVNq | 1                                                              | 11-15 | Rogue | Shadowcraft Armor |          17 |    676 |      0.69 | 2.19 (both hands)             |          0 |     0 |     0.00 |
| 2Z4G3r9pfqJtCM6W | 7                                                              | 11-15 | Rogue | Shadowcraft Armor |          17 |    793 |      0.59 | 2.19 (both hands)             |          0 |     4 |     0.00 |
| VjBTMHXxFvbthkw2 | 1                                                              | 11-15 | Rogue | Shadowcraft Armor |          25 |   1174 |      0.81 | 1.58 (both hands)             |          0 |     0 |     0.00 |
| 2wMznDRvmkpbtHxA | 1, 5, 7                                                        | 11-15 | Rogue | Shadowcraft Armor |          64 |   2265 |      0.83 | 2.02, 2.09 (both hands)       |          0 |    29 |     0.00 |
| XLvj723CgZTJGy4h | 1                                                              | 11-15 | Rogue | Shadowcraft Armor |          29 |   1298 |      0.91 | 1.47 (both hands)             |          0 |     2 |     0.00 |
| 6YnFw7gxv4kJAKaC | 2, 6-7, 9, 12                                                  | 11-15 | Rogue | Shadowcraft Armor |          52 |   1916 |      0.81 | 2.02 (both hands)             |          0 |    26 |     0.00 |
| La43JRmZxb2fnWTM | 1                                                              | 11-15 | Rogue | Shadowcraft Armor |          50 |   1215 |      1.14 | 2.16 (both hands)             |          0 |    11 |     0.00 |
| dBNfgVDLMmnc8h4v | 10                                                             | 11-15 | Rogue | Shadowcraft Armor |          32 |    968 |      0.95 | 2.02, 2.16 (both hands)       |          0 |    15 |     0.00 |
| VwC7K3aq4YzmMjQR | 19                                                             | 11-15 | Rogue | Shadowcraft Armor |           3 |    179 |      0.50 | 2.02 (both hands)             |          0 |     2 |     0.00 |
| Daj7G8xFX3bA2CmW | 1, 5, 7, 11-13, 16, 22                                         | 11-15 | Rogue | Shadowcraft Armor |          77 |   2921 |      0.82 | 1.88, 1.95 (both hands)       |          0 |    26 |     0.00 |
| zp9yVrtfTNZJCv7g | 5                                                              | 11-15 | Rogue | Shadowcraft Armor |          39 |   1816 |      0.82 | 1.58 (both hands)             |          0 |     2 |     0.00 |
| APgTZrbzNvykx1JG | 1, 4, 7-8, 15-16, 18, 21, 26, 28, 34                           | 11-16 | Rogue | Shadowcraft Armor |         138 |   4747 |      0.86 | 2.02 (both hands)             |          0 |    36 |     0.00 |
| 7fz9Kk8rY6jyQAbL | 3                                                              | 11-16 | Rogue | Shadowcraft Armor |          19 |    569 |      0.91 | 2.19 (both hands)             |          0 |     1 |     0.00 |
| 7cpmjq6DTBNLwFhG | 5, 8, 48, 50, 63, 73, 76, 78, 82, 86, 89, 92, 94, 97, 100, 102 | 11-16 | Rogue | Shadowcraft Armor |          83 |   2460 |      0.96 | 2.06, 2.19, 2.46 (both hands) |          0 |    28 |     0.00 |
| rRnVJhQFa9zf7NqK | 1-2                                                            | 11-16 | Rogue | Shadowcraft Armor |          76 |   2490 |      0.85 | 2.16 (both hands)             |          0 |    25 |     0.00 |
| Fz2wJmfGKPnvTy9h | 3                                                              | 11-16 | Rogue | Shadowcraft Armor |           2 |     70 |      0.82 | 2.09 (both hands)             |          0 |     0 |     0.00 |
| dnDg7j9kRw6WtbML | 58, 61                                                         | 11-16 | Rogue | Shadowcraft Armor |          33 |   1035 |      1.08 | 1.75, 2.16 (both hands)       |          0 |    23 |     0.00 |
| ptvYCVPymJXH21kR | 9, 11, 14                                                      | 11-16 | Rogue | Shadowcraft Armor |          99 |   4338 |      0.87 | 1.54, 1.92 (both hands)       |          0 |   101 |     0.00 |
| R9fbLyJAW1tDQnFT | 2                                                              | 11-16 | Rogue | Shadowcraft Armor |          30 |   1158 |      0.77 | 2.02 (both hands)             |          0 |    19 |     0.00 |
| h8vCa2P43nbH7JwX | 1                                                              | 11-17 | Rogue | Shadowcraft Armor |          35 |   1080 |      0.83 | 2.35 (both hands)             |          0 |    35 |     0.00 |
| PayThRGFLKmbNcnp | 7, 11                                                          | 11-17 | Rogue | Shadowcraft Armor |          40 |   1508 |      0.80 | 1.77, 2.06 (both hands)       |          0 |     3 |     0.00 |
| NTJzVdMZBQDaqG83 | 2                                                              | 11-17 | Rogue | Shadowcraft Armor |          16 |    782 |      0.60 | 2.06 (both hands)             |          0 |     0 |     0.00 |
| 1bgXr3HRqG2cTnjQ | 29                                                             | 11-17 | Rogue | Shadowcraft Armor |          20 |    713 |      0.77 | 2.19 (both hands)             |          0 |     1 |     0.00 |
| GByQ7g9ZPkqxFJXh | 1, 7, 9, 11, 15-16, 18                                         | 11-17 | Rogue | Shadowcraft Armor |         183 |   7824 |      0.91 | 1.54 (both hands)             |          0 |   281 |     0.00 |

## Count of the 2026-11-21 combat logs

- Sources: combat logs. `WoWCombatLog-112126_112421`, Blackrock Spire: a level 62 druid in Cat Form in six Feralheart
  melee pieces and a level 60 to 61 druid in Dire Bear Form in six Feralheart tank pieces. `WoWCombatLog-112126_022007`,
  Felwood: a level 61 druid mostly in Cat Form and a level 58 druid in caster form, whose pieces the log does not snapshot
- Game build: 1.60.1.71037, on the US and EU realms from 2026-11-20 18:23 UTC; the hotfix each log ran on and whether
  the players relogged are not recorded
- Date: 2026-11-21
- Pull request: #1171

A proc is credited to the druid's own event or the hit the druid took that comes last before it, up to 150 ms before.
The Felwood log's procs trail their swing by up to 121 ms. The form is the druid's power type on its own swing or on
the swing it takes: energy is Cat Form, rage a bear form. A swing is a landed white swing. A hit taken is landed when
it deals damage. A dodge, a parry, a miss and a swing absorbed whole are avoided. A percentage's interval is a Wilson
interval per roll. Both Blackrock Spire druids wear six pieces of one group, and no log holds a druid mixing groups.

Nature's Bounty restores its energy off landed white swings alone. None of the 1,015 landed abilities in Cat Form and
4,461 in a bear form is the last event before a proc. A swing in caster form procs it as well (1 of 24), with no tick
logged.

A Cat Form proc ticks 4 energy a second, five times (33 of 35 procs). Two stop after one and two ticks. A proc
during the ticks starts five more. The bear in tank pieces logs no tick after any of its 25 procs. The Felwood
druid's one proc in Dire Bear Form logs five ticks of 4 energy.

A proc of the rage restores 10 rage, in a bear form, Cat Form and caster form alike. A melee ability taken rolls
nothing. In a bear form, the last hit before a proc is:

- 1 of 197 landed physical abilities taken (Strike, Cleave, Mortal Strike and the like).
- None of 270 other spells taken.

Wild Heart follows 4.52% of the landed melee swings taken off its cooldown (79 of 1,748, 95% 3.64 to 5.60). It follows
2.53% of the landed spells and melee abilities taken (9 of 356, 1.34 to 4.73), and none of 914 avoided swings. Across
the four druids, it follows 4.18% of all landed hits taken (88 of 2,104, 3.41 to 5.12). One proc follows no hit within
150 ms. No two procs on a druid are less than 60.0 s apart. The shortest gaps are 60.0, 60.3, 60.7, 61.2 and 64.7 s.

## Count of the 2026-11-22 combat log

- Sources: combat log `WoWCombatLog-112226_153709`, Winterspring: the Felwood log's druid in Cat Form, whose level field
  reads 49 here, in two Feralheart tank pieces and two Feralheart melee pieces by its player's word; the log holds no
  gear snapshot, and which pieces is not recorded
- Game build: 1.60.1.71037, the US and EU build from 2026-11-20 18:23 UTC to the log; the hotfix the log ran on and
  whether the player relogged are not recorded
- Date: 2026-11-22
- Pull request: #1171

Four Feralheart pieces, two from each of two groups, fire the 4-piece. A landed white swing in Cat Form is followed in
the same millisecond by 27784, which ticks 4 energy five times. No group holds four pieces, so pieces of different
groups count toward the set together. Wildheart Raiment's 5-piece, the other set that procs 27784, needs five pieces,
more than the four armor slots left.

## Count of the 2026-11-23 combat log

- Sources: combat log `WoWCombatLog-112326_164634`, Winterspring: the Felwood log's druid, level field 61, with Furor at
  5/5 by its player's word, testing whether energy restored in a bear form reaches Cat Form; which set pieces is not
  recorded
- Game build: 1.60.1.71037; a hotfix went out on 2026-11-23, and the one the log ran on and whether the player relogged
  are not recorded
- Date: 2026-11-23
- Pull request: #1190

The druid's last energy reading in Cat Form is 16, 0.70 s before it leaves. Its readings in Cat Form climb 9 to 10 a
second, so it leaves with about 22, the energy its player read. It stays 0.31 s in caster form and 324 s in Dire Bear
Form. Two procs of 27784 tick 4 energy ten times there, none of it over the bar. It shifts straight back into Cat Form.
It reads 69 energy 2.0 s later, 85 another 1.98 s on, then 100. Its player read about 62 on the way back.

Without the ticks, Furor's rule gives about 25 on the way back: 22 and 3 for the time in caster form. That would need 44
in the 2 s before the 69. With all the ticks, the rule gives about 65, which would leave 4 for those 2 s. The readings
climb 16 in the 1.98 s after the 69, and before the druid left Cat Form they climbed 9 to 10 a second. Read back at
those rates, it came back with 49 to 53. Either way, it came back with 24 to 40 more than the rule gives without the
ticks. Both bear forms' rows stop energy regeneration (effect 5, -100% energy regeneration) and leave the bar as it is.
So nothing but the ticks added energy in the form. The sim adds every tick.

## Count of the 2026-11-13 to 2026-11-30 Nature's Bounty reports

- Sources: Warcraft Logs (forever.warcraftlogs.com, zone 3000), every fight whose gear snapshot holds the set in 1,378
  reports, 952 druids, from 2026-11-13 14:59 to 2026-11-30 11:19 UTC; the report index lists 1,502 reports with a
  wearer, and the others are private or hold no fight the count kept. The report codes are in the scripts' inputs and
  are not listed here
- Game build: 1.60.1.70938 to 1.60.1.71139 by each report's region and start, against the times EV-0226 lists; the
  hotfix each player ran is not recorded
- Date: 2026-11-13 to 2026-11-30
- Pull request: #1311

A wearer is a druid whose gear snapshot in the report index holds either:

- 4 or more pieces of the Feralheart reissue (226772 to 226803).
- 5 or more pieces of Wildheart Raiment.

A fight counts when that snapshot holds the set. A run two reports hold counts once. A fight of a player whose name
matches a fight already counted is left out when it starts within 2 minutes of it. An event a report logs more than once
counts once. The form comes from the druid's own applications and removals of:

- Cat Form (768).
- Bear Form (5487).
- Dire Bear Form (9634).
- Moonkin Form (24858).
- Travel Form (783).
- Aquatic Form (1066).
- Tree Form (775).

The casts in the last three count in the All row alone.

The druid's own white swings and casts are grouped where less than 100 ms apart. A group is lone when no other group of
the druid's starts or ends within 600 ms of it. An energy proc is an application or refresh of 27784. It is credited to
a lone landed white swing from 10 ms before it to 60 ms after it. The swing is priced on the form's paw, 1 s in Cat Form
and 2.5 s in a bear form. The ticks of 27784 log as resource changes and are not procs. A mana proc is a resource change
of 27782, credited to a lone cast from 10 ms before it to 20 ms after it. A cast counts when its spell costs mana and is
no melee or ranged ability, no shapeshift and no Shifting Power. The cast is priced on its time from `begincast` to
`cast`. The price is at most the spell's base cast time plus 0.3 s and at least 1.5 s. A rage proc is a resource change
of 27783 from 30 ms before a landed melee swing taken (ability 1) to 60 ms after it. Count only swings taken with no
other damage taken within 600 ms. Each swing taken has its attacker instance's interval. It is the median gap between
its swings on the druid, over the gaps from 500 ms to 6 s. The median is clipped to 1 to 4 s. An attacker with fewer
than 3 such gaps is left out. A rate is the procs over the summed prices over 60, and an interval is 2,000 bootstrap
draws of whole players. The scripts are in `requests/forever-feralheart-1130` in the log parser's folder.

The energy reads 1 a minute on the paw in both forms. Its chance per swing is 2.3 times as high in a bear form as in Cat
Form, near the paws' 2.5. The window's end at 120 ms moves neither (1.04 and 0.97).

| Form        | Procs | Lone landed white swings | Per swing | PPM on the paw    | Players |
| ----------- | ----: | -----------------------: | --------: | ----------------- | ------: |
| Cat Form    |   781 |                   45,258 |     1.73% | 1.04 [0.97, 1.11] |     221 |
| A bear form | 2,288 |                   57,113 |     4.01% | 0.96 [0.92, 1.00] |     442 |

The mana reads 1 a minute on the cast time in every form. One rate on the casts fits them better than one chance per
cast, by 333 in log-likelihood (2.82% flat). By cast time it reads:

- 1.02 [0.99, 1.05] on instants.
- 1.04 [0.99, 1.10] from 1.6 to 2.2 s.
- 1.05 [0.98, 1.12] from 2.2 to 2.75 s.
- 0.99 [0.90, 1.08] above.

Revive, a 10 s cast, procs on 15.90% of 1,245 lone casts. By set it reads 1.01 [0.99, 1.03] for the Feralheart wearers
and 1.03 [0.98, 1.07] for the Wildheart Raiment wearers.

| Form         | Procs | Lone casts | Per cast | PPM on the cast time | Players |
| ------------ | ----: | ---------: | -------: | -------------------- | ------: |
| Caster form  | 6,644 |    233,451 |    2.85% | 1.02 [1.00, 1.05]    |     931 |
| Moonkin Form | 1,422 |     48,928 |    2.91% | 1.00 [0.95, 1.05]    |     103 |
| A bear form  |   541 |     22,390 |    2.42% | 0.96 [0.88, 1.05]    |     392 |
| Cat Form     |   107 |      4,371 |    2.45% | 0.93 [0.79, 1.12]    |     182 |
| All          | 8,714 |    309,141 |    2.82% | 1.01 [1.00, 1.03]    |     947 |

The rage's chance per landed swing taken stays near 3.0% to 3.8% across attacker intervals from 1 s to 4 s. It does not
rise with them. The chance is 3.26% of 160,288 lone swings taken (5,224 procs, 691 players). One chance per swing fits
them better than 1 a minute on the attacker's interval, by 91 in log-likelihood. The interval is the attacker's swing
timer with haste and slows in it, which the logs cannot part from its weapon's speed. 1 a minute on a 2.0 s swing is
3.33%.

| Attacker interval | Procs | Lone swings taken | Per swing | PPM on the interval |
| ----------------- | ----: | ----------------: | --------: | ------------------- |
| 1 to 1.6 s        | 1,036 |            34,215 |     3.03% | 1.41 [1.33, 1.50]   |
| 1.6 to 2.1 s      | 3,073 |            94,200 |     3.26% | 0.99 [0.96, 1.03]   |
| 2.1 to 2.6 s      |   848 |            24,393 |     3.48% | 0.88 [0.83, 0.93]   |
| 2.6 to 3.1 s      |   197 |             5,190 |     3.80% | 0.83 [0.71, 0.95]   |
| 3.1 to 4 s        |    70 |             2,290 |     3.06% | 0.52 [0.41, 0.64]   |

The reports read the same on each side of 1.60.1.71037 (2026-11-20 18:23 UTC) and push 114399. The readings are before
71037, to the push and after it:

- The energy in a bear form: 1.03, 0.96 and 0.96.
- The mana: 1.08, 0.99 and 1.02.
- Cat Form: 0.79 [0.00, 1.03] on 8 players before 71037, 0.88 to the push and 1.08 [1.01, 1.16] after it.

## Count of the 2026-11-15 to 2026-11-30 reports

- Sources: Warcraft Logs (forever.warcraftlogs.com, zone 3000), every fight whose gear snapshot holds the set in 938
  reports from 2026-11-15 23:21 to 2026-11-30 09:08 UTC; the report index lists 987 reports with a wearer, of which 8
  are private and the others hold no fight the count kept. The report codes are in the scripts' inputs and are not
  listed here
- Game build: 1.60.1.70938 to 1.60.1.71139 by each report's region and start, against the times EV-0226 lists; the
  hotfix each player ran is not recorded
- Date: 2026-11-15 to 2026-11-30
- Pull request: #1307

A wearer is a shaman whose gear snapshot in the report index holds either:

- 4 or more pieces of The Five Thunders reissue (227001 to 227024 and 227033 to 227040).
- 5 or more pieces of The Elements.

A fight counts when that snapshot holds the set. The one paladin in The Elements is left out. A run two reports hold
counts once. An event a report logs more than once counts once. Both rules are as in §Count of the 2026-11-13 to
2026-11-30 Nature's Bounty reports. A proc is an application or refresh of 27775 on the wearer, counted once when two
land within 50 ms.

The wearer's own events are grouped where less than 100 ms apart: white swings, Windfury Weapon (439440) and Windfury
Totem (10610) hits, and casts. A group is lone when no other group of the wearer's starts or ends within 600 ms of it. A
proc is credited to it when it lands from 10 ms before its first event to 60 ms after its last. A lone white swing is
priced on its main-hand weapon's base speed. No wearer dual-wields. A lone cast is priced on its time from `begincast`
to `cast`. The price is at most the spell's base cast time plus 0.3 s and at least 1.5 s. The cap covers a cancelled
hardcast, which leaves a `begincast` that the next instant cast of the spell would read as its own. A rate is the procs
over the summed prices over 60. An interval is 2,000 bootstrap draws of whole players. The scripts are in
`requests/forever-five-thunders-1130` in the log parser's folder.

| Wearers                   | Players | Swing procs | Lone swings | Swing PPM         | Cast procs | Lone mana casts | Cast PPM          |
| ------------------------- | ------: | ----------: | ----------: | ----------------- | ---------: | --------------: | ----------------- |
| The Five Thunders reissue |     588 |       4,026 |      75,377 | 0.99 [0.96, 1.02] |      7,398 |         265,608 | 0.99 [0.96, 1.01] |
| The Elements              |     117 |         499 |       8,775 | 1.07 [0.98, 1.17] |      1,167 |          41,205 | 0.99 [0.92, 1.06] |

On The Five Thunders wearers the swing rate holds across weapon speeds:

- 0.93 [0.81, 1.05] under 2.6 s.
- 0.96 [0.84, 1.08] from 2.6 to 3.3 s.
- 0.99 [0.95, 1.03] from 3.3 to 3.7 s.
- 1.01 [0.94, 1.07] above.

The chance per swing rises from 2.55% to 6.62%. The cast rate holds across cast times:

- 0.99 [0.96, 1.02] on instants (2.48% of 175,541).
- 1.01 [0.95, 1.07] from 1.6 to 2.2 s.
- 0.94 [0.90, 0.99] from 2.2 to 2.75 s (Chain Heal, Healing Wave), the one cell a little under 1.

Ancestral Spirit, a 10 s cast, procs on 16.34% of 557 lone casts against 16.1% at 1 a minute on its logged time. One
rate on the casts fits them better than one chance per cast, by 237 in log-likelihood (2.79% flat). The reports read
close to 1 in every period (swings and casts):

- 1.01 and 1.04 from push 114313 to the 2026-11-23 hotfix.
- 1.02 and 1.10 [1.03, 1.17] to push 114399.
- 0.98 and 0.96 [0.94, 0.99] after it.

The reports before push 114313 hold 5 to 12 players.

On every wearer, a cast that costs mana rolls whatever its defense type:

- Totemic Call 2.20% (270 of 12,255).
- Searing Totem 2.59% (140 of 5,410).
- Earth Shock 2.54% (1,122 of 44,099).
- Magma Totem 2.63% (346 of 13,140).
- Windfury Totem 2.47% (230 of 9,319).
- Ghost Wolf 2.52% (142 of 5,631).

A cast that costs nothing rolls nothing: Water Shield 0 of 15,326, Totemic Recall 0 of 5,068, Nature's Swiftness 0 of 306. Stormstrike, a melee ability, rolls nothing (0 of 26,520), and neither do avoided white swings (0 of 8,803). On The
Five Thunders wearers Windfury hits roll nothing. A lone white swing procs on:

- 5.34% (4,064 of 76,109).
- 5.55% (570 of 10,262) with one Windfury Totem hit beside it.
- 5.75% (593 of 10,316) with two Windfury Weapon hits beside it.

Each hit that rolled would add about 5%.

## Count of the 2026-11-13 to 2026-11-30 reports

- Sources: Warcraft Logs (forever.warcraftlogs.com, zone 3000), every fight whose gear snapshot holds the set in 1,523
  reports from 2026-11-13 17:56 to 2026-11-30 11:24 UTC; the report index lists 1,599 reports with a wearer, and the
  others are private or hold no fight the count kept. The report codes are in the scripts' inputs and are not listed
  here
- Game build: 1.60.1.70938 to 1.60.1.71139 by each report's region and start, against the times EV-0226 lists; the
  hotfix each player ran is not recorded
- Date: 2026-11-13 to 2026-11-30
- Pull request: #1308

The method is §Count of the 2026-11-15 to 2026-11-30 reports, with 27499 as the proc. Run it on the paladins whose gear
snapshot holds either:

- 4 or more pieces of the Soulforge Armor reissue.
- 5 or more pieces of Lightforge Armor.

A seal's strike (a damage event of a spell named "Seal of ...") is marked. So a white swing with a seal's strike beside
it is read apart from a lone white swing. A cast of a melee or ranged ability, or of a spell whose `Attributes[0]` marks
it an ability (0x10), is no cast. The scripts are in `requests/forever-crusaders-wrath-1130` in the log parser's folder.

| Wearers                     | Players | Swing procs | Lone swings | Swing PPM         | Cast procs | Lone mana casts | Cast PPM          |
| --------------------------- | ------: | ----------: | ----------: | ----------------- | ---------: | --------------: | ----------------- |
| Either set                  |   1,033 |       3,467 |      75,321 | 1.00 [0.96, 1.03] |     10,313 |         404,779 | 1.00 [0.98, 1.02] |
| The Soulforge Armor reissue |     748 |       2,300 |      51,748 | 1.00 [0.95, 1.04] |      7,788 |         306,731 | 0.99 [0.97, 1.01] |
| Lightforge Armor            |     314 |       1,167 |      23,573 | 1.00 [0.95, 1.05] |      2,525 |          98,048 | 1.01 [0.97, 1.05] |

The swing rate holds across weapon speeds:

- 0.98 [0.93, 1.03] under 2.6 s.
- 1.05 [0.86, 1.20] from 2.6 to 3.3 s.
- 1.01 [0.96, 1.06] from 3.3 to 3.7 s.
- 0.98 [0.89, 1.06] above.

The chance per swing rises from 3.37% to 6.22%. A seal's strike rolls nothing:

- A white swing with one beside it reads 1.00 a minute on the swing alone (6,632 of 182,387).
- Every lone white swing with or without seal strikes beside it reads 1.00 [0.98, 1.02] (10,611 of 266,445).

A Windfury Totem hit rolls nothing either. A swing with one beside it reads 0.89 a minute on the swing alone (176 of
4,405). A hit that rolled would double it. Avoided swings roll almost none (1 of 23,890). The cast rate holds across
cast times: 1.00 [0.98, 1.02] on instants and 0.97 [0.82, 1.13] from 2.2 to 2.75 s. One rate on the casts fits them
better than one chance per cast, by 150 in log-likelihood (2.55% flat). The reports read close to 1 in every period
(swings and casts):

- 0.93 and 0.99 to push 114281.
- 1.02 and 1.12 [0.97, 1.29] to push 114313.
- 0.97 and 0.98 to the 2026-11-23 hotfix.
- 0.96 and 0.94 to push 114399.
- 1.01 and 1.00 after it.

On every wearer, a cast that costs mana rolls whatever its defense type:

- Judgement 2.48% (1,712 of 69,079).
- Consecration 2.45% (1,922 of 78,379).
- Holy Shield 2.48% (1,184 of 47,792).
- Seal of Fury 2.56% (1,021 of 39,894).
- Flash of Light 2.44% (1,029 of 42,206).

Redemption, a 10 s cast, procs on 14.85% of 956 lone casts against 16.2% at 1 a
minute on its logged time. A cast that costs nothing rolls nothing: Swift Judgement 0 of 5,301, Retribution Aura 0 of
1,046. Holy Strike, a melee ability, rolls nothing (0 of 88,222), nor does Hammer of Wrath, a ranged one (0 of
20,945). Templar's Bulwark costs mana and rolls nothing (0 of 1,031, where 1 a minute gives about 26). It is the one
mana cast the wearers make whose spell's attributes mark it an ability.
