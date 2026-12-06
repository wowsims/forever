# EV-0191: Chained Essence of Eranikus's cloud and its ticks

- Claim: the cloud of Chained Essence of Eranikus (item 10455, use 12766) stays where it was made for 20 s and puts
  1300240 on every enemy inside it, 22 at once with no cap seen. Each enemy takes Nature damage every 2 s, 140 on level
  58 and 60 enemies, from 2 s after the debuff goes on, with no spell power added. A tick crits for 1.5 times at about
  the wearer's class base spell crit, up to 0.8 points over it; Intellect adds little and buffs nothing. The cloud's end
  takes the debuff just before the tenth tick, so an enemy inside from the start takes 9.
- Sources: combat log `WoWCombatLog-112426_191754`, recorded by a level 60 rogue from 2026-11-24 19:17 to 23:25 UTC-5
  (2026-11-25 00:17 to 04:25 UTC). The item's wearer is a level 60 Enhancement shaman in the second of three
  Scholomance runs; the enemies are levels 58 to 61.
- Game build: 1.60.1.71091; the hotfix push the session ran on is not recorded, and whether the players relogged is
  unknown
- Date: 2026-11-24
- Pull request: #1222
- Later count: the crit rate, §Count of the 2026-11-29 to 2026-12-06 reports

The shaman used the item 3 times. Each use logs 12766's cast and buff and a summon of creature 8506. Then it logs
1300240's cast, debuff and ticks on the enemies, all under the shaman. The creature logs nothing of its own. The
positions are the advanced log's x and y of each unit's nearest event. So a distance can be off by the distance the unit
moved in up to 2.5 s.

| Use | Enemies that took the debuff | Most holding it at once | Ticks | Shaman's spell power (log SP + 0.3 Int) |
| --- | ---------------------------- | ----------------------- | ----- | --------------------------------------- |
| 1   | 10                           | 4                       | 26    | 20 + 68 = 88                            |
| 2   | 29                           | 22                      | 93    | 88                                      |
| 3   | 2                            | 2                       | 9     | 88                                      |

- **The cloud stays at the spot of the use.** In use 2 the shaman was 35 yd from the spot by 16 s. Five enemies 2.7 to
  4.5 yd from the spot kept the debuff to the cloud's end. An enemy that walked out lost it. 27 enemies over the
  three uses lost it alive before the end. 25 of them stood 5.6 to 8.4 yd from the spot at their nearest position. One
  stood 4.7 yd and one 11.0 yd. Enemies that came in later took it then, up to 11.9 s after the use.
- **Every enemy inside takes it.** 16 enemies took it within 52 ms of use 2, and 22 held it at once.
- **The ticks start 2 s after the debuff goes on**, 2.00 to 2.02 s on all 35 enemies that ticked, and come every 2 s.
  The other 6 of the 41 took no tick. In use 1 five Spectral Projections took the debuff and lost it in the same
  instant at 18.155 s. In use 3 a Rat died 0.9 s after it went on. The Spectral Tutor of use 1 took 5 ticks from 8.68 s
  to 16.68 s, then logged no tick at 18.7 s and no removal.
- **The cloud's end takes the debuff.** 12766 leaves the shaman at 19.997 to 20.013 s. The debuff leaves the
  enemies still inside at 20.02 to 20.024 s. The debuff went on 37 to 64 ms after the use. So the tenth tick would fall
  at 20.04 to 20.07 s, after the debuff is gone. Darkmaster Gandling, the one enemy inside for the whole cloud (0.064 s
  to 20.02 s), took 9 ticks. The Risen Protector of use 1 also took 9 but died at 19.0 s, before its tenth was due.
- **No spell power.** With 88 spell power, the 59 ticks on level 58 and 60 enemies that did not crit deal exactly 140.
  So a spell power share is below 0.006.
- **Amount by target level**, as logged:

| Target level | Ticks that did not crit | Amount   | Logged base amount |
| ------------ | ----------------------- | -------- | ------------------ |
| 58           | 54                      | 140      | 140                |
| 59           | 58                      | 139      | 138                |
| 60           | 5                       | 140      | 140                |
| 61           | 9                       | 143, 144 | 143                |

- **Crits:** 2 of 128 ticks, each 210 on a 140 tick, 1.5 times.
    - Count: §Count of the 2026-11-29 to 2026-12-06 reports
- **No miss:** all 41 applications landed and none of the 128 ticks missed. That many on level 58 to 61 enemies cannot
  tell a spell hit roll from none. Resists: EV-0142.

Not measured:

- The cloud's radius from the game files (the area trigger 43368 is not in the spell store).
- The tooltip's damage against Trolls (no Troll was in the cloud).
- An enemy of level 62 or 63.

The counts come from `scripts/shaman_chained_essence.py` in the 2026-11-24 Scholomance research folder, which reads the
raw log around each use.

## Count of the 2026-11-29 to 2026-12-06 reports

- Sources: Warcraft Logs reports of the zone, the wearers' own events. After the tuning: 290 wearers with ticks in 263
  reports from 2026-12-05 05:15 to 2026-12-06 14:46 UTC, out of up to 35 wearers per class fetched on 2026-12-06. Before
  it: 190 wearers with ticks in 179 reports from 2026-11-29 to 2026-12-05 05:10 UTC, from the 200 newest reports whose
  wearer streams were already fetched; none of them is a priest or a warlock. A wearer is one character in one report,
  so the Characters columns add up to fewer. Also combat log `WoWCombatLog-120526_154628`, one level 60 rogue in five
  Upper Blackrock Spire runs, 2026-12-05 20:46 to 2026-12-06 01:06 UTC.
- Game build: 1.60.1.71309 for the reports after the 2026-12-05 05:10 UTC tuning hotfix and the rogue's log (hotfix
  push 114715); the earlier reports ran on 1.60.1.71139. Whether each player relogged is not known.
- Date: 2026-11-29 to 2026-12-06
- Pull request: #1443

A tick is a damage event of 1300240 that hit or crit, partial resists included; immune ticks are left out. Intellect is
each wearer's CombatantInfo at or before the tick. Base is the class's base spell crit at level 60; base + Intellect adds
about 1% per 60 Intellect for the classes that gain spell crit from it.

After the tuning:

| Class   | Characters | Ticks | Crits | Rate % [95%]      | Base % | Base + Intellect % |
| ------- | ---------- | ----- | ----- | ----------------- | ------ | ------------------ |
| Mage    | 27         | 1784  | 3     | 0.17 [0.00, 0.36] | 0.2    | 5.5                |
| Priest  | 31         | 3733  | 37    | 0.99 [0.67, 1.31] | 0.8    | 5.5                |
| Druid   | 33         | 2121  | 38    | 1.79 [1.23, 2.36] | 1.8    | 5.2                |
| Warlock | 28         | 2106  | 46    | 2.18 [1.56, 2.81] | 1.7    | 5.7                |
| Shaman  | 30         | 2835  | 82    | 2.89 [2.28, 3.51] | 2.3    | 5.9                |
| Hunter  | 23         | 2031  | 86    | 4.23 [3.36, 5.11] | 3.6    | 5.7                |
| Paladin | 32         | 3991  | 172   | 4.31 [3.68, 4.94] | 3.5    | 5.8                |
| Rogue   | 33         | 1982  | 5     | 0.25 [0.03, 0.47] | 0      | 0                  |
| Warrior | 30         | 2751  | 7     | 0.25 [0.07, 0.44] | 0      | 0                  |

Before it:

| Class   | Characters | Ticks | Crits | Rate % [95%]      | Base % | Base + Intellect % |
| ------- | ---------- | ----- | ----- | ----------------- | ------ | ------------------ |
| Mage    | 4          | 386   | 3     | 0.78 [0.00, 1.65] | 0.2    | 5.8                |
| Druid   | 18         | 3206  | 65    | 2.03 [1.54, 2.52] | 1.8    | 4.7                |
| Shaman  | 23         | 2976  | 86    | 2.89 [2.29, 3.49] | 2.3    | 5.6                |
| Hunter  | 6          | 373   | 19    | 5.09 [2.86, 7.33] | 3.6    | 5.1                |
| Paladin | 24         | 6073  | 314   | 5.17 [4.61, 5.73] | 3.5    | 6.5                |
| Rogue   | 62         | 7098  | 26    | 0.37 [0.23, 0.51] | 0      | 0                  |
| Warrior | 32         | 4213  | 15    | 0.36 [0.18, 0.54] | 0      | 0                  |

- **The rate follows the class base.** Mages, with the most Intellect, crit least; every caster class reads near its
  base and far under base + Intellect.
- **Intellect adds little inside a class.** Split at the median Intellect, after the tuning:

| Class   | Intellect, lower half | Rate % | Intellect, upper half | Rate % |
| ------- | --------------------- | ------ | --------------------- | ------ |
| Mage    | 222-324               | 0.22   | 324-387               | 0.11   |
| Priest  | 144-279               | 0.91   | 279-355               | 1.07   |
| Druid   | 112-166               | 1.60   | 166-407               | 1.98   |
| Warlock | 136-236               | 1.90   | 236-324               | 2.47   |
| Shaman  | 144-220               | 2.54   | 220-332               | 3.24   |
| Hunter  | 72-129                | 3.84   | 129-187               | 4.63   |
| Paladin | 64-146                | 4.16   | 146-308               | 4.46   |

The upper halves hold about 90 to 150 more Intellect, which at 1% per 60 would add 1.5 to 2.5 points; they read −0.1
to +0.8 points over the lower halves.

- **Buffs add nothing.** With each wearer's buff events at the tick, Leader of the Pack was up on 1,272 ticks and
  read 0.09 points over the base (a 3% crit would add about 38 crits), Moonkin Aura on 679 ticks 0.11 points over (3%
  would add about 20), Elixir of the Mongoose on 227 ticks 0.17 points under. CombatantInfo's aura list shows neither
  Leader of the Pack nor Moonkin Aura.
- **The rogue's log fits.** None of its 134 ticks crit, while the rogue's Instant Poison, Deadly Poison and Fiery Weapon
  crit 12.27% of 5,671 hits against a character sheet spell crit of 12% (counted for #1431).

Open: over all classes after the tuning the base predicts 385 crits and the reports show 476, about 0.4 points more.
Rogues and warriors read 0.25 to 0.37% against a base of 0. No CombatantInfo aura or talent explains it, and
CombatantInfo's `critSpell` cannot measure it, since it equals `critMelee` on every row. Paladins read 5.17% before the
tuning, carried by two characters at 6.8% and 7.6%.

The class and Intellect tables come from `analyze.py`, the buff counts from `ticks.py`, `fetch_buffs.mjs` and
`buffs.py`, in the 2026-12-06 Chained Essence crit research folder.
