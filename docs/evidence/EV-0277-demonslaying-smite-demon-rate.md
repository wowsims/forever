# EV-0277: Demonslaying's Smite Demon rate

- Claim: Enchant Weapon - Demonslaying 912 casts Smite Demon 13907 about 1.2 times a minute on the enchanted weapon's
  landed melee hits against demons, read as procs per minute on the base speed of the weapon each rolling hit comes
  from, and specials roll it as well as white swings. The rate is observed: 60 procs from 6 players read 1.29 [0.99,
  1.67] PPM, and 1.19 [0.85, 1.63] PPM once the demons' selection by their procs is taken out, so the logs do not
  separate 1 PPM from 1.3 PPM. The weapons run from 1.8 s to 2.7 s, which fits a flat 5.5 % per hit nearly as well, so
  whether the rate is a PPM or a chance is open.
- Sources: Warcraft Logs (forever.warcraftlogs.com, zone 3000), every indexed report that shows Smite Demon 13907, with
  the full stream of every player whose Smite Demon landed on a demon and whose combatant info shows enchant 912 on a
  weapon: `gmXwaKBfrC7V3jFL`, `QAgrxLyh1CVwcf6k`, `wDGP2BrqpYvgQxRc`, `wNGvqLb1AVCpmZr2`, `6Ab23vqJ9z1pRmH8`,
  `m8GqNRa9DCgkbVKT` and `9Nn3zRw4YBa2gjGK`, all fights. `APf76npVbQzxydrq` lists Smite Demon but logs no event of it, and
  `JFD4pnt9GCTA7H1B` holds 2 procs of a player with no combatant info, so neither counts.
- Game build: 1.60.1.70938 for `gmXwaKBfrC7V3jFL` (2026-11-14 21:32 UTC), `QAgrxLyh1CVwcf6k` (2026-11-15 03:06 UTC) and
  `wDGP2BrqpYvgQxRc` (2026-11-17 05:44 UTC); 1.60.1.70959 for `wNGvqLb1AVCpmZr2` (2026-11-18 03:38 UTC),
  `6Ab23vqJ9z1pRmH8` (2026-11-19 03:49 UTC) and `m8GqNRa9DCgkbVKT` (2026-11-19 04:04 UTC); 1.60.1.71139 for
  `9Nn3zRw4YBa2gjGK` (2026-12-01 21:28 to 2026-12-02 01:46 UTC; the build is the same across the span, and the
  dungeon damage hotfix of about 22:00 UTC falls inside it). The US and the EU roll to a build before the other regions:
  70959 reached the US on 2026-11-17 15:19 UTC, the EU on 2026-11-18 02:04 UTC and the other regions on 2026-11-18 23:45
  UTC, so a player of `wNGvqLb1AVCpmZr2` on a region outside the US and the EU ran 70938. Six of the seven reports start
  before hotfix push 114313 (2026-11-20 23:47 UTC); the hotfix each player ran is not recorded
- Date: 2026-11-14 to 2026-12-01
- Pull request: not recorded

## Method

A proc is a damage event of Smite Demon 13907 from the wearer. A hand is enchanted where the wearer's combatant info
shows 912 as its permanent enchant; every run has one gear snapshot of its weapons. The rate is the procs over
Σ(weapon base speed ÷ 60) of the rolling hits on the enchanted hand, so a hit counts only on a demon, and the enchanted
hand's own hits count.

Demons are the NPCs a Smite Demon landed on in these reports, taken by game id: Legashi Slayer, Legashi Ritualist,
Legashi Subjugator, Legashi Rogue, Varrox Bleakhoof, Putridus Satyr, Putridus Trickster, Putridus Shadowstalker, Lord
Vyletongue, Poison Sprite, Felfire Imp, Imp, Bloodhound, Atal'ai Slave, Wildspawn Shadowstalker, Wildspawn Satyr,
Wildspawn Felsworn, Wildspawn Imp, Wildspawn Betrayer, Zevrim Thornhoof, Alzzin the Wildshaper, Immol'thar, Pusillin and
Doomguard Minion. NPCs of a demon-like name that no Smite Demon landed on (Impaan the Imprisoner, Legashi Summoner, Swarming Imp and
Wildspawn Hellcaller) hold 116 rolls and no proc, 6.4 expected at the rate below, so they are
not demons for this enchant and are left out. Taking them in reads 1.17 PPM. All 10,806 rolls of the enchanted hands
on the 300 NPCs outside the set, those four included, carry no proc, where 590 would follow if Smite Demon landed on
them at this rate.

Rolls, one each:

- landed white swings of the enchanted hand. Split a dual wielder's swings by hand on their damage before armor (Otsu
  on its logarithm, a crit's unmitigated amount equal to a normal hit's); the larger swings are the main hand's.
- main-hand melee-table hits: Raptor Strike, Revenge, Cleave, Heroic Strike, Victory Rush, Holy Strike, Seal of Command
  and Windfury Totem hits, and a hunter's Strider Kick proc strike.
- a dual wielder's Whirlwind, once per landed hand by spell id (1680 main hand, 462891 off hand).
- Sunder Armor casts on the main hand that log no miss, dodge or parry.

Shield Slam, Shield Bash, Thunder Clap, Shank (before 2026-11-20), Blade Flurry and every spell roll nothing. Leave out
killing blows, Execute, Mutilate, Judgement of Command and Mongoose Bite (EV-0153, EV-0155), and with them every proc on
their target from 20 ms before to 50 ms after: 6 procs. Take the intervals as the exact Poisson interval of the procs over a fixed expectation, and as a 4,000-draw
bootstrap over wearers (6 wearers, one of them in two reports).

The rate runs on all hits. The lone-swing rates of `wowsims-ppm` have too few procs to read. Of the 49 main-hand procs,
16 sit on a white swing alone, 26 on a special alone and 7 on a white swing beside a special.

## Rate

| Run (class, setup)                      | Hand | Weapon speed | Rolls on demons | Procs | PPM  |
| --------------------------------------- | ---- | ------------ | --------------- | ----- | ---- |
| Paladin, two-hander                     | MH   | 2.6          | 141             | 6     | 0.98 |
| Hunter, dual wield, main hand enchanted | MH   | 2.4          | 233             | 13    | 1.39 |
| Warrior, one hand and shield            | MH   | 2.7          | 181             | 8     | 0.98 |
| Warrior, one hand and shield            | MH   | 2.7          | 266             | 22    | 1.84 |
| Warrior, dual wield, off hand enchanted | OH   | 2.7          | 113             | 7     | 1.38 |
| Rogue, dual wield, off hand enchanted   | OH   | 2.3          | 105             | 4     | 0.99 |
| Rogue, dual wield, both hands enchanted | MH   | 1.8          | 36              | 0     | 0    |
| Rogue, dual wield, both hands enchanted | OH   | 1.9          | 20              | 0     | 0    |

The rogue with both hands enchanted lost both of its procs, which sit on Mutilates before push 114313.

| Setup                                  | Procs | Rolls | Expected at 1 PPM | PPM  | Poisson 95 % | Wearer bootstrap 95 % | Chance per hit |
| -------------------------------------- | ----- | ----- | ----------------- | ---- | ------------ | --------------------- | -------------- |
| Every run                              | 60    | 1,095 | 46.4              | 1.29 | 0.99 to 1.67 | 0.93 to 1.44          | 5.5 %          |
| Main hand only (4 runs, 3 wearers)     | 49    | 821   | 35.6              | 1.38 | 1.02 to 1.82 | 0.98 to 1.49          | 6.0 %          |
| Off hand only (2 runs, 2 wearers)      | 11    | 218   | 9.1               | 1.21 | 0.60 to 2.16 | 0.99 to 1.38          | 5.1 %          |
| No paladin                             | 54    | 954   | 40.3              | 1.34 | 1.01 to 1.75 | 0.91 to 1.46          | 5.7 %          |
| Without the two runs of eta under 0.85 | 49    | 877   | 37.3              | 1.32 | 0.97 to 1.74 | 0.77 to 1.46          | 5.6 %          |

A flat chance per hit fits at 5.5 % [4.2, 6.9], a PPM at 1.30 [1.00, 1.64] by likelihood ratio; the log likelihood
differs by 1.3 in favor of the PPM. By weapon speed, the 1.8 s to 2.3 s hands read 4 procs in 161 rolls (2.5 %, 0.70
PPM), 2.4 s to 2.6 s 19 in 374 (5.1 %, 1.23 PPM) and 2.7 s 37 in 560 (6.6 %, 1.47 PPM): the low end leans to a PPM, with
4 procs behind it. The two runs whose hand split has an eta under 0.85 (the warrior and the rogue with one enchanted off
hand) sit in the off-hand row; the warrior's off-hand Whirlwind hits are by spell id.

A demon NPC enters the set by its first proc, so a demon that drew none is missing, which raises the rate. Counting only
what follows the first proc on each of 21 demon NPCs takes that out and reads 39 procs in 762 rolls: 1.19 PPM [0.85,
1.63] and 5.1 % [3.6, 7.0]. Its interval holds 1 PPM.

## Findings

- Demonslaying: the rate reads 1.29 PPM [0.99, 1.67] on 60 procs from 6 wearers of 4 classes, and 5.5 % per landed
  hit [4.2, 6.9]; with the demons' selection by procs taken out it reads 1.19 PPM [0.85, 1.63].
- Demonslaying: it procs on both hands. The main hand reads 1.38 PPM (49 procs) and the off hand 1.21 PPM (11 procs).
- Demonslaying: specials roll it. Of the procs with one kind of hit behind them, 21 sit on a white swing alone, 6 on a
  Revenge, 6 on a Whirlwind's off-hand hit, 6 on a Sunder Armor landing, 4 on a Strider Kick, 3 on a Raptor Strike, 2 on
  a Cleave and 1 on a Seal of Command; 11 more have a white swing beside a special, or two specials.
- Demonslaying: it procs only on demons. 10,806 rolls on 300 NPCs that no Smite Demon landed on carry no proc, where
  about 590 would follow at this rate.
- Demonslaying: PPM or flat chance is open, since the weapons run from 1.8 s to 2.7 s and the low end carries 4 procs.
