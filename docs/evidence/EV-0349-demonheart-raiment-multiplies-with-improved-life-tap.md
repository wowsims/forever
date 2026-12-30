# EV-0349: Demonheart Raiment's 5pc multiplies with Improved Life Tap

- Claim: Demonheart Raiment's 5pc (1301715) and Improved Life Tap (18182) multiply, so with both at 20% Life
  Tap gains 1.44 times the health it takes as mana, and neither changes that health.
- Sources: Warcraft Logs (forever.warcraftlogs.com), one warlock in two reports: `W4XLaGxyFc8zdgwp` (fights 1, 4, 5, 6,
  10 and 12) and `kKP7hCLf8qWVTNRv` (fights 1 and 4). A screen recording of 2026-12-29 shows one more Life Tap
- Game build: 1.60.1.71619, by the reports' region and start time. The reports are another player's, so the hotfix they
  ran on is not recorded
- Date: 2026-12-29 to 2026-12-30
- Pull request: #1863

1. Fetch the warlock's Life Tap casts (11689) and mana gains (31818) with `includeResources`.
2. Pair each cast with the mana gain logged 0 to 3 ms before it.
3. Take the health paid as the drop in the warlock's hit points between the two events.
4. Take the mana as the gain's `resourceChange`. If some of the gain is wasted, it still states the whole.

| Bonuses        | Health paid | Mana gained | Ratio | Casts |
| -------------- | ----------: | ----------: | ----: | ----: |
| Set alone      |         575 |         690 |  1.20 |     5 |
| Talent alone   |         488 |         585 |  1.20 |     1 |
| Set and talent |         575 |         828 |  1.44 |    22 |
| Set and talent |         591 |         851 |  1.44 |     1 |
| Set and talent |         631 |  908 or 909 |  1.44 |    53 |
| Set and talent |         634 |         913 |  1.44 |     1 |
| Set and talent |         651 |  937 or 938 |  1.44 |   124 |

- Set and talent: a snapshot shows both for 193 of the 201 casts, and every one reads 1.44. The other 8, in fights 1 and
  4 of `W4XLaGxyFc8zdgwp`, come before the first snapshot and are placed here by their ratio.
- Sum: adding the two bonuses would give 1.40, which is 805 mana for 575 health and 911 for 651. No cast reads that.
- Rounding: 631 and 651 health give 908.64 and 937.44 mana by the product. The logs show the whole numbers on either side
  of each.
- Health: 575 and 651 are the spell's 424 plus the warlock's 151 and 227 Spirit, which the gear snapshots show.
- Set alone: no gear snapshot covers the 5 casts. The person who shared the report states that the warlock had the 5
  pieces and no Improved Life Tap. The next 6 casts of the fight read 1.44 at the same armor (820), spell power (641),
  maximum mana (6,228) and Spirit, so the gear stayed and the talent came.
- Talent alone: the warlock has 184 armor at this cast and 1,990 in the raid gear, so the set was off.
- Recording: health falls from 766 to 191 and mana rises from 3,912 to 4,741. That is 829 mana for 575 health, with a
  regeneration tick of a point or so.
- Demonic Energies: not measured. The logs hold no mana gain of the demon's.
