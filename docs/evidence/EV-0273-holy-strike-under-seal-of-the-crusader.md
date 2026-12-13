# EV-0273: Holy Strike under Seal of the Crusader

- Claim: Under Seal of the Crusader Rank 6 (20308), Holy Strike Rank 8 (10333) takes the seal's 1/1.4 on its weapon
  damage, attack power share included, and keeps its flat roll whole. Under the seal the strike deals 0.897 of what it
  deals under another seal with a two-hander and 0.974 with a one-hander, shield and Shieldsworn, although the seal
  adds its attack power. Under another seal it deals within 1% of what it deals under none.
- Sources: Warcraft Logs (forever.warcraftlogs.com, zone 3000), the 7,376 reports in which a paladin deals 30 or more
  Holy Strike Rank 8 hits and applies Seal of the Crusader Ranks 4 to 6 five or more times and another seal five or
  more times; 2,122 of them hold a counted hit under the seal. The reports with the most such hits are
  `9GNZahPMBXVYHzxL`, `YPNzBQXkvhFT6Z8p` and `QCDWX1nRvN46zdgZ` (two-handers) and `AkrGQJCPWvKZqynf`,
  `798RQdKzk34nYJyc` and `2Qxj6bAamZGMqX7z` (Shieldsworn).
- Game build: 1.60.1.70862 to 1.60.1.71309 by event time against the time the CDN first listed each build in the
  report's region: of the 4,645 hits under the seal, 3,977 ran on 1.60.1.71139 or 1.60.1.71309. The hotfix each player
  ran is not recorded. No hotfix export from the window that lists its changed spells names Holy Strike or the seal.
- Date: 2026-11-11 06:02 to 2026-12-06 14:38 UTC
- Pull request: #1442

## Method

Count a Holy Strike Rank 8 hit when it lands under Seal of the Crusader Rank 6. Leave it out on a crit, resist or
killing blow. Set it against the median of the same paladin's Holy Strike hits under any other seal. Take that median
over the hits from 60 seconds before the hit to 60 seconds after. In a second count, set the hit against the hits under
no seal. Leave out a hit on a target carrying any paladin's Judgement of the Crusader. Count a character's play logged
in two reports once. Group each paladin by the gear snapshot before the hit. The groups are a two-hander in the main
hand, and a one-hander with Shieldsworn.

| Group       | Hits / characters | Seal of the Crusader / other seal | Seal of the Crusader / no seal | Other seal / no seal |
| ----------- | ----------------- | --------------------------------- | ------------------------------ | -------------------- |
| Two-hander  | 2,866 / 1,165     | 0.897 [0.892, 0.902]              | 0.923 [0.904, 0.948]           | 1.010 [1.007, 1.014] |
| Shieldsworn | 1,755 / 521       | 0.974 [0.970, 0.979]              | 0.979 [0.964, 0.996]           | 1.002 [1.000, 1.003] |

The ratios are medians over hits, with a 95% interval from resampling characters.

## The cut on the weapon damage

Holy Strike deals 50% of a sum (EV-0101). The sum has three terms: the normalized weapon damage, the strike's flat roll
(81 to 105 at level 60) and 0.429 of the spell power. Each paladin's attack power and spell power are read off the gear
snapshot. Attack power is 160, twice the strength, and the attack power of the gear, its enchants and the auras on the
paladin. The seals are left out. Spell power is the gear's and enchants' spell damage and Holy damage, plus Champion of
the Light's 12% of Intellect a rank. The logged spell power leaves that part out (EV-0266). The seal's 325 attack power
is added under the seal and the flat roll is held whole. Each hit then fits a factor k on the weapon damage, which is 1
where the seal leaves the strike alone.

| Group       | Observed | No cut | 1/1.4 on the weapon damage | 1/1.4 on the whole strike | k                    | k, the gap read as attack power | k, spell power cut too |
| ----------- | -------: | -----: | -------------------------: | ------------------------: | -------------------- | ------------------------------- | ---------------------- |
| Two-hander  |    0.897 |  1.143 |                      0.907 |                     0.817 | 0.698 [0.692, 0.704] | 0.773 [0.768, 0.777]            | 0.743 [0.738, 0.749]   |
| Shieldsworn |    0.974 |  1.149 |                      0.970 |                     0.820 | 0.720 [0.713, 0.728] | 0.804 [0.798, 0.809]            | 0.783 [0.775, 0.788]   |

1/1.4 is 0.714. Under the other seal the strike reads 1.52 times the formula at the snapshot's values for two-handers
and 1.34 times for Shieldsworn. The k column reads that gap as damage multipliers, which leave k alone. The next column
reads all of it as attack power the snapshot misses, which raises the weapon term and k with it. Of the characters,
two-handers then Shieldsworn, these sit nearest each reading:

- The cut on the weapon damage: 758 and 439.
- The cut on the whole strike: 344 and 47.
- No cut: 63 and 35.

The last column fits k with the spell power share cut along with the weapon damage. It sits further from 1/1.4 than the
k column, but the gap leaves room for both. So whether the seal cuts the spell power share is not settled.
