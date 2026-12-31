# EV-0062: Vindication 5 a minute on weapon speed, procs and damage under Seal of the Crusader

- Claim: Vindication procs 5 times a minute on the weapon's speed, and under Seal of the Crusader each white swing's
  damage and its chance to proc an equip effect, set bonus or talent rated per minute fall by the seal's 1.4, as does
  the 7 a minute of an Echo of Command it uses, while Holy Strike, chance-on-hit weapon procs and weapon enchants keep
  the full chance.
- Sources: Forever combat logs with Vindication 1/3, cancelling the buff after every proc so each one shows, at 1.6 and
  3.6 weapon speed; report codes not recorded
- Game build: not recorded
- Date: not recorded
- Pull request: #409
- Later count: procs under the seal, §Count of the 2026-11-25 to 2026-12-31 reports
- Later count: Echo of Command, §Count of the 2026-11-11 to 2026-12-31 reports

The talent's row (9452) carries two dummy effects and a ProcChance column of 100.

| Weapon    | Seal          | Procs / landed swings | Chance |
| --------- | ------------- | --------------------- | ------ |
| 1.6 speed | Righteousness | 104 / 819             | 12.7%  |
| 1.6 speed | Crusader      | 67 / 648              | 10.3%  |
| 3.6 speed | Righteousness | 66 / 205              | 32.2%  |
| 3.6 speed | Crusader      | 80 / 394              | 20.3%  |

- 5 procs a minute on the weapon's speed, cut by 1.4 under Seal of the Crusader, fits all four rows. The fit is 5.0,
  95% interval 4.5 to 5.5.
- Seal of Righteousness's damage never procs it. In every proc with the seal's damage nearby, the buff is logged before
  that damage.
- Under Seal of the Crusader, white hits deal 1/1.4 of their damage, attack power's share included. The 3.6 speed axe's
  spread of hits narrows from 22 to 16 (23/1.4 is 16.4). Its average hit before armor is 109 under the seal, against the
  111 that 1/1.4 predicts.
- The target's debuff (440667) is Magic in SpellCategories. The log shows `SPELL_MISSED ... MISS` for it: 10 misses in
  305 rolls, none dodged or parried. The paladin's buff comes with every proc.

Haste other than the seal is taken to leave Vindication's chance alone. That part is not measured.

## Procs under Seal of the Crusader

- Count: §Count of the 2026-11-25 to 2026-12-31 reports

- Procs per minute of an equip effect, a set bonus or a talent: a white swing under the seal has 1/1.4 of the chance.
- Chance-on-hit weapon procs and weapon enchants: a white swing under the seal has the full chance.
- Holy Strike: it has the full chance of both kinds under the seal.

## Count of the 2026-11-25 to 2026-12-31 reports

- Sources: Warcraft Logs (forever.warcraftlogs.com), 4,940 reports with 3,206 paladins who apply Seal of the Crusader
  Rank 6 (20308) 10 or more times in the report. For each proc counted, the 300 paladin reports with the most
  applications were taken. The reports with the most white swings under the seal are `XfqcPR8KL6V391A4`,
  `VB1wWnkazmC4qhp2` and `ZxQDnVYvJqR1jFb7` (Heart of Wyrmthalak), `19XPx7vkJGTbqVHN`, `rXvKyjDkNRFYZbda` and
  `CgawTvt7pVHqMyBP` (Vindication), and `j7ngaYyXzr2L4h91`, `36jYDybXBfdRrNMP` and `KrNPw6jbqHL2yG1f` (Crusader).
- Game build: 1.60.1.71091 to 1.60.1.71619, by each report's start against the time the CDN first listed each build in
  the report's region. The hotfix each player ran is not recorded.
- Date: 2026-11-25 04:45 to 2026-12-31 12:32 UTC
- Pull request: #1895

Count a landed white swing when the paladin logs no other melee hit within 150 ms of it. Leave out:

- killing blows
- swings within 300 ms of the seal going on or off
- swings between two gear snapshots that disagree on the weapon, its enchant or the trinket
- a character's play that a second report repeats

A swing procs when the proc logs from 20 ms before it to 110 ms after. Ancient Power, Frost Oil and Demonshear's bolt
travel. For them, take swings with no other melee hit within 800 ms and look 800 ms ahead. For Vindication, take the
swings on an enemy up to its first application.

Compare a paladin's swings under the seal with their swings under another seal or none, weapon by weapon
(Mantel-Haenszel ratio). Take the 95% interval from resampling characters. Then run the count again on lone Holy Strikes.
The seal's 1/1.4 is 0.71.

| Proc                                | White swings under the seal | Procs | Chance against other seals | Holy Strikes under the seal | Procs | Chance against other seals |
| ----------------------------------- | --------------------------: | ----: | -------------------------- | --------------------------: | ----: | -------------------------- |
| Heart of Wyrmthalak 27655           |                      76,023 | 5,888 | 0.73 [0.71, 0.75]          |                      19,740 | 2,203 | 1.00 [0.95, 1.04]          |
| Vindication 440667                  |                      51,685 | 6,687 | 0.75 [0.73, 0.78]          |                      11,456 | 2,072 | 1.06 [1.01, 1.11]          |
| Darkmoon Card: Maelstrom 23687      |                      13,734 |   581 | 0.77 [0.69, 0.83]          |                       3,798 |   204 | 1.01 [0.88, 1.14]          |
| Crusader's Wrath 27499              |                      11,529 |   450 | 0.75 [0.67, 0.85]          |                       2,977 |     1 | rolls nothing              |
| Highborne Research Tablet 1265634   |                       8,201 |   999 | 0.74 [0.69, 0.80]          |                         966 |   173 | 1.07 [0.96, 1.20]          |
| Crusader 20007                      |                     172,640 | 8,841 | 0.99 [0.96, 1.01]          |                      46,565 | 2,330 | 0.95 [0.90, 0.99]          |
| Fiery Weapon 13897                  |                      23,975 | 6,504 | 0.96 [0.93, 1.00]          |                       5,989 | 1,661 | 0.99 [0.94, 1.04]          |
| Frost Oil 350025                    |                      13,650 | 1,188 | 1.00 [0.90, 1.11]          |                         600 |    56 | 1.12 [0.82, 1.46]          |
| Icy Weapon 20005                    |                      12,019 |   401 | 0.97 [0.82, 1.11]          |                       3,666 |   121 | 0.99 [0.80, 1.24]          |
| Fiery Blaze 6297                    |                       4,427 |   659 | 1.00 [0.89, 1.11]          |                       1,094 |   159 | 1.02 [0.87, 1.13]          |
| Destiny 17152                       |                      28,124 | 1,556 | 0.93 [0.86, 0.99]          |                       7,251 |   426 | 1.03 [0.94, 1.14]          |
| Blackhand Doomsaw 16549             |                      19,322 | 1,083 | 1.00 [0.92, 1.07]          |                       5,063 |   271 | 0.93 [0.80, 1.07]          |
| Hexcalibur 1308843                  |                      18,076 | 2,091 | 0.99 [0.94, 1.04]          |                       4,714 |   533 | 0.95 [0.86, 1.03]          |
| Demonshear 17483                    |                      17,909 | 2,125 | 1.02 [0.96, 1.08]          |                       2,538 |   319 | 1.01 [0.90, 1.14]          |
| The Blackrock Slicer 17407          |                      15,515 | 1,870 | 0.94 [0.88, 1.00]          |                       4,565 |   561 | 0.91 [0.81, 1.01]          |
| Rotcleaver 1306622                  |                       9,591 | 1,124 | 0.96 [0.89, 1.04]          |                       2,702 |   331 | 0.98 [0.85, 1.09]          |
| Abysswalker Greathammer 1307940     |                       6,749 |   592 | 1.00 [0.91, 1.07]          |                       1,858 |   174 | 1.09 [0.94, 1.23]          |
| Bolt's Charged Eyeball 1315996, 15% |                       8,464 | 1,145 | 1.05 [0.94, 1.15]          |                       2,440 |   304 | 1.07 [0.93, 1.21]          |

Under the seal, a white swing's chance against the same paladin's Holy Strike:

| Proc                      | White swing / Holy Strike |
| ------------------------- | ------------------------- |
| Heart of Wyrmthalak       | 0.71 [0.68, 0.75]         |
| Vindication               | 0.71 [0.68, 0.74]         |
| Highborne Research Tablet | 0.71 [0.63, 0.80]         |
| Darkmoon Card: Maelstrom  | 0.76 [0.64, 0.87]         |
| Crusader                  | 1.05 [1.01, 1.11]         |
| Fiery Weapon              | 0.97 [0.91, 1.03]         |

- Vindication: both reads against other seals sit about 5% high. Its white swing against its Holy Strike under the same
  seal reads 0.71.
- Bolt's Charged Eyeball: a flat chance per hit keeps all of it, so the cut is on procs per minute.
- Shadow Oil and Hand of Justice: left out. An extra swing or strike beside a proc takes the swing out of the count under
  a seal that strikes. Against seals that do not strike they read 1.05 [0.98, 1.12] and 0.95 [0.76, 1.19].
- The Unstoppable Force: left out, since most enemies resist its stun and log nothing.

## Count of the 2026-11-11 to 2026-12-31 reports

- Sources: Warcraft Logs (forever.warcraftlogs.com), 4,471 reports in which a paladin gains Echo of Command (1311703)
  and applies Seal of the Crusader Rank 6 (20308) 30 or more times each
- Game build: 1.60.1.70888 to 1.60.1.71619, dated as above. The hotfix each player ran is not recorded.
- Date: 2026-11-11 19:51 to 2026-12-31 12:32 UTC
- Pull request: #1895

Take each landed white swing that uses up the Echo under a seal other than Seal of Command. Leave out killing blows,
releases with a second melee hit beside them and fights a second report repeats. Count the Seal of Command hits
(20424) from 60 ms before the Echo ends to 100 ms after. Count at most one a stack. Divide them by the stacks times
the main hand's base speed in minutes. Take the 95% interval from resampling characters.

| Seal at the swing    |  Swings |  Stacks |    Hits | Characters | Procs a minute    |
| -------------------- | ------: | ------: | ------: | ---------: | ----------------- |
| Seal of the Crusader |  63,223 | 153,993 |  45,005 |      2,098 | 4.96 (4.92, 5.00) |
| Any other seal       | 343,445 | 979,887 | 399,640 |      2,037 | 6.88 (6.87, 6.90) |

- 7 a minute cut by the seal's 1.4 is 5.0.
- One, two and three stacks give 4.81, 5.03 and 4.96 a minute under Seal of the Crusader. Under other seals they give
  7.00, 6.96 and 6.88.

## Not measured

- The Echoes of Light and Wisdom under Seal of the Crusader
- Melee specials other than Holy Strike, and Windfury Totem hits, under the seal
- Juju Flurry, whose aura is the seal's
