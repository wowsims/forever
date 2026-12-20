# EV-0326: Damage over time with no defense type rolls no hit

- Claim: a damage over time whose spell states no defense type lands with no hit roll and ticks with none, and a tick
  crits only where the spell states Periodic Can Crit, then at the caster's class base spell crit alone for 150%.
- Sources: Warcraft Logs (forever.warcraftlogs.com, zones 3000 to 3005), every event of Blood Siphon 1299943, Venomhide
  Poison 14795 and Radiation Poisoning 11638 in the event streams of the log parser's store on 2026-12-20, 239 reports.
  `extract.py` of `requests/forever-nodefense-1220` in the log parser's folder lists them again
- Game build: 1.60.1.70862 to 1.60.1.71542 by report start, the builds live from 2026-11-10 to 2026-12-19. The reports
  are other players', so the hotfix each player ran is not recorded
- Date: reports starting 2026-11-10 13:15 to 2026-12-19 20:13 UTC
- Pull request: not recorded

## Method

Take every stream in the store. Keep the stream owner's own events of the three spells. For the ticks, count a
cross-upload duplicate once: the same player, spell, amount, unmitigated amount, hit type and target within 5 s of
absolute time. Take each player's class from the report's actors.

1. For the hit table, count the debuff's `applydebuff` lines and the spell's damage lines that are not ticks. A miss, a
   full resist or an immune target logs such a line.
2. For the expected misses on the applications, pool the misses and full resists of the spell's owners with
   magic-type spells. Apply that rate to the applications. This is a lower bound, since the control includes spells
   that cannot miss.
3. For the expected misses on the ticks, apply each owner's rate on the same target, or on all targets where it has
   fewer than 20 events there. For a Physical spell, take the owner's misses, dodges and parries with melee-type
   spells. Leave out immune ticks and the ticks of owners with no control.
4. For the expected crits, take each class's base spell crit from `ExtraClassBaseStats` in
   `sim/core/base_stats_auto_gen.go`.

The scripts are `extract.py`, `analyze.py`, `control.py` and `extra.py` in the same folder. Their output is
`results.tsv`, `control.tsv` and `extra.out`.

None of the three spells states a defense type or Periodic Can Crit.

| Spell               | Players | Applications | Missed | Expected misses | Ticks | Missed | Expected misses | Crits | Expected crits, base |
| ------------------- | ------: | -----------: | -----: | --------------: | ----: | -----: | --------------: | ----: | -------------------: |
| Blood Siphon        |      73 |        2,308 |      0 |            79.6 | 7,570 |      0 |      no control |     0 |                 79.4 |
| Venomhide Poison    |     137 |        1,141 |      0 |            53.0 | 4,360 |      0 |           181.2 |     0 |                 40.6 |
| Radiation Poisoning |      16 |          121 |      0 |             6.8 |   842 |      0 |            57.4 |     0 |                  7.4 |

- Blood Siphon: Spire of Hakkar 10844 casts it. Its debuff takes no miss, resist or immune line.
- Venomhide Poison: 3,039 of its damage lines that are not ticks are immune lines. None is a miss or a resist.
- Radiation Poisoning: its debuff takes no miss, resist or immune line.
- Siphon Health 18652, a spell that states Periodic Can Crit: its debuff lands with no roll, and its ticks crit at the
  class base spell crit for 150%. Its counts are in EV-0179 §Count of the 2026-11-10 to 2026-12-19 reports.
- Cloud of Chained Essence 1300240, which states Periodic Can Crit too: its debuff and its ticks land with no roll, and
  its ticks crit at the class base spell crit for 150%. Its counts are in EV-0191 §Count of the 2026-11-09 to
  2026-12-19 reports.
