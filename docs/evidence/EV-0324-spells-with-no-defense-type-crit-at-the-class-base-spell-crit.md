# EV-0324: Spells with no defense type crit at the class base spell crit

- Claim: an item or consumable spell with no defense type that deals direct damage, to an enemy or to its own caster
  as the Runes do, rolls no miss and crits at its caster's class base spell crit, which Intellect does not raise, for
  200%.
- Sources: Warcraft Logs (forever.warcraftlogs.com, zones 3000 to 3006), every damage event the stream owner deals with
  Stratholme Holy Water 17291, Demonic Rune 16666 or Dark Rune 27869 in the 1,009 reports listed in `dt0_reports.txt`
  of `requests/forever-featherstorm-1220` in the log parser's folder
- Game build: 1.60.1.70938 to 1.60.1.71542, the builds live from 2026-11-14 to 2026-12-19. The reports are other
  players', so the hotfix each player ran is not recorded
- Date: reports starting 2026-11-14 06:33 to 2026-12-19 03:41 UTC
- Pull request: #1728

## Method

Take every stream in the store. Keep the stream owner's own damage events of the three spells. Count a cross-upload
duplicate once: the same player, spell, amount, unmitigated amount and hit type within 5 s of absolute time. Take each
player's class from the report's actors and the player's Intellect from the CombatantInfo of the same stream. Count
partial resists as landed hits.

For each class, compare the crits with two models:

- the class base spell crit alone, from `ExtraClassBaseStats` in `sim/core/base_stats_auto_gen.go`
- that base plus the player's Intellect times the class's spell crit per Intellect

For the crit size, divide each crit's amount plus its absorbed and resisted damage by its unmitigated amount. Take the
median per spell and class.

The scripts are `dt0_all.py`, `dt0_class_dedup.py` and `dt0_crit_size.py` in the same folder.

## Counts

| Spell        | Class   | Players | Landed | Crits | Rate  | Wilson 95%   | Miss or full resist | Expected, base | Expected, base and Intellect |
| ------------ | ------- | ------: | -----: | ----: | ----- | ------------ | ------------------: | -------------: | ---------------------------: |
| Holy Water   | Druid   |      16 |    144 |     2 | 1.39% | [0.38, 4.92] |                   0 |            2.6 |                          9.5 |
| Holy Water   | Hunter  |      27 |    259 |     5 | 1.93% | [0.83, 4.44] |                   0 |            9.3 |                         16.3 |
| Holy Water   | Mage    |       5 |     45 |     0 | 0.00% | [0.00, 7.87] |                   0 |            0.1 |                          3.2 |
| Holy Water   | Paladin |      30 |    454 |    19 | 4.19% | [2.70, 6.44] |                   0 |           15.9 |                         32.4 |
| Holy Water   | Priest  |      11 |    251 |     4 | 1.59% | [0.62, 4.03] |                   0 |            2.0 |                         15.6 |
| Holy Water   | Rogue   |      57 |    804 |     0 | 0.00% | [0.00, 0.48] |                   0 |            0.0 |                          0.0 |
| Holy Water   | Shaman  |      28 |    196 |     7 | 3.57% | [1.74, 7.19] |                   0 |            4.5 |                         13.9 |
| Holy Water   | Warrior |      68 |  1,217 |     3 | 0.25% | [0.08, 0.72] |                   0 |            0.0 |                          0.0 |
| Demonic Rune | Druid   |      48 |    173 |     2 | 1.16% | [0.32, 4.12] |                   0 |            3.1 |                         11.3 |
| Demonic Rune | Hunter  |     151 |  1,010 |    37 | 3.66% | [2.67, 5.01] |                   0 |           36.4 |                         67.6 |
| Demonic Rune | Mage    |      27 |     68 |     0 | 0.00% | [0.00, 5.35] |                   0 |            0.1 |                          4.6 |
| Demonic Rune | Paladin |      61 |    279 |     7 | 2.51% | [1.22, 5.09] |                   0 |            9.8 |                         22.3 |
| Demonic Rune | Priest  |      52 |    268 |     3 | 1.12% | [0.38, 3.24] |                   0 |            2.1 |                         17.4 |
| Demonic Rune | Shaman  |     143 |    691 |    11 | 1.59% | [0.89, 2.83] |                   0 |           15.9 |                         49.9 |
| Demonic Rune | Warlock |      19 |    127 |     2 | 1.57% | [0.43, 5.56] |                   0 |            2.2 |                          8.4 |
| Dark Rune    | Druid   |      36 |    167 |     4 | 2.40% | [0.94, 6.00] |                   0 |            3.0 |                         12.0 |
| Dark Rune    | Hunter  |      89 |    715 |    17 | 2.38% | [1.49, 3.77] |                   0 |           25.7 |                         48.6 |
| Dark Rune    | Mage    |      14 |     43 |     0 | 0.00% | [0.00, 8.20] |                   0 |            0.1 |                          3.2 |
| Dark Rune    | Paladin |      35 |    118 |     5 | 4.24% | [1.82, 9.54] |                   0 |            4.1 |                          9.2 |
| Dark Rune    | Priest  |      43 |    278 |     4 | 1.44% | [0.56, 3.64] |                   0 |            2.2 |                         18.8 |
| Dark Rune    | Shaman  |      80 |    432 |     6 | 1.39% | [0.64, 3.00] |                   0 |            9.9 |                         32.1 |
| Dark Rune    | Warlock |       9 |    176 |     0 | 0.00% | [0.00, 2.14] |                   0 |            3.0 |                         11.2 |

- Hit table: the table's 7,915 landed hits come with no miss and no full resist.
- Holy Water: 40 crits against 34.4 at the base alone and 90.9 with Intellect.
- Demonic Rune: 62 crits against 69.6 at the base alone and 181.5 with Intellect.
- Dark Rune: 36 crits against 48.0 at the base alone and 135.1 with Intellect.
- Warriors and rogues have no base spell crit. Rogues show no crit in 804 Holy Water hits.
- Warriors show 3 crits in 1,217 Holy Water hits. These are left unexplained against a base of 0.
- Storm Shot 1306765, a proc with no defense type, rolls the same way. Its counts are in EV-0289 §Count of the
  2026-12-09 to 2026-12-19 reports.
- Crit size: the median crit of every spell and class reads 2.00 times its unmitigated amount, the casters included.

| Spell        | Class   | Crits | Median crit size |
| ------------ | ------- | ----: | ---------------: |
| Holy Water   | Druid   |     2 |            2.003 |
| Holy Water   | Hunter  |     5 |            2.000 |
| Holy Water   | Paladin |    19 |            2.000 |
| Holy Water   | Priest  |     4 |            2.001 |
| Holy Water   | Shaman  |     7 |            2.000 |
| Holy Water   | Warrior |     3 |            2.004 |
| Demonic Rune | Druid   |     2 |            2.002 |
| Demonic Rune | Hunter  |    37 |            2.001 |
| Demonic Rune | Paladin |     7 |            2.000 |
| Demonic Rune | Priest  |     3 |            2.000 |
| Demonic Rune | Shaman  |    11 |            2.000 |
| Demonic Rune | Warlock |     2 |            2.002 |
| Dark Rune    | Druid   |     4 |            2.000 |
| Dark Rune    | Hunter  |    17 |            2.001 |
| Dark Rune    | Paladin |     5 |            2.000 |
| Dark Rune    | Priest  |     4 |            2.000 |
| Dark Rune    | Shaman  |     6 |            2.000 |
