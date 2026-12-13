# EV-0243: How much +healing a low priest heal rank keeps

- Claim: A priest heal rank takes its +healing at its coefficient times clamp((32 + MaxLevel − level) / 20, 0.1, 1),
  where MaxLevel is the rank's and level is the caster's; its base amount is the rank's own. A rank whose MaxLevel is
  48 or higher keeps its whole coefficient at level 60. Measured on Lesser Heal, Heal, Flash Heal, Greater Heal, Renew,
  Prayer of Healing, Penance and Holy Nova's heal; Desperate Prayer was not measured.
- Sources: Warcraft Logs (forever.warcraftlogs.com, zone 3000), every priest stream in the local report index from
  2026-11-11 to 2026-11-30. The 77 reports behind Heal 4 at level 60: 1BLCZMxRfyYmHXNn 1VpHn3kYq6B8JMWw 26AYbFNQzMZCmfkh
  26WkGHdCc8BJVQmY 2Z4G3r9pfqJtCM6W 2mXywBCLNJHRW1xc 2wPQmVqbdCcZW9gv 3WaHzx4pZ2vKjN9k 4WaMZJj7Tt3QBNf1 4ftqg8CMWzvdnHyA
  6DWp4tcFA7aMHkKJ 6DctnwkGNJmMVXhW 716VxmNbyKraWz3G 71aKdZW3xFHLCT8P 74PAn1mMkWwYGcDd 7bpkJAPWNM9vKFr2 7rNpD1XkdZCRK8Wb
  8HvfKkArXpmbhwTF 8VhQt4NWJ1mrMPRd 942taPqpmz8FgQdN B4QqHnGXwzpRfaYW DG1maZBV3kytwb6A FDc3Tt1JmndCY6rA JZLXKHRYna3QMND7
  JvFPcBTz9rZMmW7h LN2Vk4nMtBc8vWbT MqmRkWz6ZFwAfKxp NTJzVdMZBQDaqG83 PwKXDAqJ4T7t8R9v QFqKVZgc6vAJfbrW QZP19YRHa3hWqwmg
  Qh1TcwKgy7AzL6aV RBd2KvtXD3wykgPW RJXQC67jbzATWdx1 V9ZpFqnkLrbaT6zy VT4pwPGxKFZmnkfa W2d6nPMQ9tV1BjZx Wq3R6PJNajKzxfvb
  Wv4QYA6C7antxKXr X2BHzGg93h1vbdM7 XxnzVJ96KqtkvZ3m YFcHyxv1d2Zt9qVj YGR7VPK1CQgc2Dnm YmkgJrK4hj72Rp1M Z2qcmvGaQWDfHwNp
  ZhyVJcb2v1zaLx3j aYBjphvLn8xMK2TN b6PMNzGgRt1HwcVv bKJcjWDRzvHpVmwa bXFfR4rdL6ptZKwA c8faRh2FPHkCt46b dK7FnxNGvyDBwL3Y
  f2CmVRcTnthPW6aH fM4nQ2tKmpyWBLXj fjtT3JVxbGPz6RwX g7JdmafLXQZC1zW8 gBDMLv8J1K7nqkpd h4JXmPQDqWL61Cyc hMqNmFQ4t6ZkGaVn
  hfNjty7QRBrFCKm6 kJZaP7HqRvF3xyKY kdxv6Mf4NtFrAPWc m4fkcgFvj9zaAWBp n6zXvjmHDJML8RfF n8VK43MDGChq6rgv nGVxArJhwYQZF3KW
  pG8TNJwybLPYWmxF pYZL3QBH9a4vqjWb rvCft4Qwa9bW3AK2 tG4CqkJQvyPT2A1Y v637zq9CWKLxcpA1 wHM7GcnBJpt62aPY wR8KA9WTgHkD6n7q
  xvJWqXQh1nakDH36 yW82C7hYvDmZkbc4 zFXxNAn69HBGRaqg zP1a7CJ8L3XrjAyN
- Game build: 1.60.1.70888 to 1.60.1.71139 by report date (70938 from 2026-11-13 01:36 UTC, 70959 from 2026-11-17 15:19
  UTC, 71037 from 2026-11-20 18:23 UTC, 71091 from 2026-11-24 15:21 UTC in the US and 2026-11-25 02:19 UTC in the EU,
  71139 from 2026-11-25 19:14 UTC); the hotfix each player ran is not recorded. Level 60 reads the same before and
  after 2026-11-21 (below)
- Date: 2026-11-11 to 2026-11-30; the levels 47 to 59 from 2026-11-14 to 2026-11-28
- Pull request: #1335

One group is one priest in one report at one level and one talent set. Read a group's +healing off its top Flash Heal
and Greater Heal ranks. For each of the two ranks, take the median normal hit, less the rank's amount at that level,
over the rank's coefficient. Take the +healing as the average of the two. Keep a group only with 8 normal hits of a
reference rank and +healing of 150 or more. Take one point from each other rank with 8 normal hits. The point is its
median normal hit, less the rank's amount at the level, over the rank's coefficient times the group's +healing. That
ratio is the share of the coefficient the rank keeps. Count only normal hits on players, at their raw amount with
overhealing, and of Renew only its ticks. Divide Spiritual Healing (3, 7 or 10%) out of every heal. Divide Improved
Renew and Twin Disciplines out of Renew too. Penance takes Spiritual Healing and Twin Disciplines added together. Holy
Nova's heal takes Spiritual Healing and Twin Disciplines multiplied. With Twin Disciplines left out, its top ranks read
1.30 to 1.36 of the share the formula gives.

The count is 727 points over 28 ranks, at player levels 16 to 60. Crits read 1.501 times the normal hit (median over 54
groups of Heal 4 at level 60).

## Heal 4 at level 60

Heal 4 (MaxLevel 39) has 77 groups from 55 priests, +healing 200 to 695. The median ratio is 0.555, the median of the
per-priest medians has a 95% bootstrap interval of 0.549 to 0.573, and the formula gives 0.55. By report date the
median is 0.556 from 2026-11-11 to 2026-11-20 (40 groups) and 0.555 from 2026-11-21 on (37). By +healing: 0.607 below
350 (6 groups), 0.549 from 350 to 450 (21), 0.559 from 450 to 550 (36), 0.549 above 550 (14).

## Heal 4 by player level

| Level | Groups | Measured | Formula |
| ----: | -----: | -------: | ------: |
|    47 |      1 |    1.096 |    1.00 |
|    48 |      1 |    0.938 |    1.00 |
|    49 |      3 |    1.020 |    1.00 |
|    50 |      5 |    0.935 |    1.00 |
|    51 |      1 |    0.980 |    1.00 |
|    53 |      1 |    0.944 |    0.90 |
|    54 |      2 |    0.841 |    0.85 |
|    55 |      4 |    0.823 |    0.80 |
|    56 |      6 |    0.778 |    0.75 |
|    57 |      2 |    0.713 |    0.70 |
|    58 |      2 |    0.633 |    0.65 |
|    59 |      7 |    0.610 |    0.60 |
|    60 |     77 |    0.555 |    0.55 |

## Every rank at level 60

| Rank                | MaxLevel | Groups | Measured | Formula |
| ------------------- | -------: | -----: | -------: | ------: |
| Lesser Heal 3       |       15 |      4 |    0.090 |    0.10 |
| Heal 1              |       21 |      1 |    0.101 |    0.10 |
| Heal 2              |       27 |      5 |    0.104 |    0.10 |
| Heal 3              |       33 |      1 |    0.208 |    0.25 |
| Heal 4              |       39 |     77 |    0.555 |    0.55 |
| Flash Heal 1        |       25 |      6 |    0.104 |    0.10 |
| Flash Heal 2        |       31 |      1 |    0.155 |    0.15 |
| Flash Heal 3        |       37 |      1 |    0.451 |    0.45 |
| Flash Heal 4        |       43 |      8 |    0.763 |    0.75 |
| Flash Heal 5        |       49 |      5 |    1.059 |    1.00 |
| Greater Heal 1      |       45 |     14 |    0.874 |    0.85 |
| Greater Heal 2      |       51 |      3 |    1.042 |    1.00 |
| Renew 5             |       37 |      1 |    0.510 |    0.45 |
| Renew 6             |       43 |      3 |    0.737 |    0.75 |
| Renew 7             |       49 |      3 |    0.987 |    1.00 |
| Prayer of Healing 1 |       39 |      2 |    0.638 |    0.55 |
| Prayer of Healing 2 |       49 |      2 |    1.008 |    1.00 |
| Prayer of Healing 3 |       59 |     11 |    1.036 |    1.00 |
| Penance 3           |       59 |      5 |    0.954 |    1.00 |
| Holy Nova 1 (heal)  |       26 |      8 |    1.044 |    0.10 |
| Holy Nova 5 (heal)  |       58 |     12 |    1.008 |    1.00 |
| Holy Nova 6 (heal)  |       66 |     71 |    1.009 |    1.00 |

Holy Nova's heal reads its share against the formula's factor, so rank 1 is a ratio against the 0.1 floor. The +healing
ranges are:

- Rank 6: 160 to 668 (IQR 0.952 to 1.100, 95% bootstrap interval of the median 0.982 to 1.027).
- Rank 5: 403 to 529 (IQR 0.943 to 1.037).
- Rank 1: 380 to 550.

The multiplier is (1 + Spiritual Healing) × (1 + Twin Disciplines 5%). Every Holy Nova caster at level 60 has Twin
Disciplines 5/5. It reaches Holy Nova's heal through its class flags. So the 5% is read from the game files and not
separated in the logs.

A second run over the level 60 groups alone, with no floor on +healing, reads the top ranks whole. It gives Prayer of
Healing 4 1.017 (114 groups) and Renew 9 1.008 (177). Flash Heal 7 and Greater Heal 4 read 1.003 and 0.997 (64 groups
holding both). They are the two ranks +healing is read from, so they only check each other. In the same run a free fit
of Flash Heal 1 gives a base of 202.8 against the rank's 203.5. So a low rank keeps its own base amount.

## The formula against others

Residual in heal points over the 727 points, root mean square:

| Share of the coefficient                                                             | Residual |
| ------------------------------------------------------------------------------------ | -------: |
| clamp((32 + MaxLevel − level) / 20, 0.1, 1)                                          |     13.1 |
| clamp((31 + the next rank's SpellLevel − level) / 20, 0.1, 1)                        |     13.1 |
| clamp(1 − 0.05 × (level − SpellLevel − 17), 0.1, 1)                                  |     13.4 |
| below-level-20 penalty × min(1, (SpellLevel + 6) / level)                            |     28.0 |
| min(1, (the next rank's SpellLevel + 4) / level) × below-level-20 penalty            |     34.4 |
| below-level-20 penalty × min(1, (MaxLevel + 6) / level)                              |     36.4 |
| min(1, (SpellLevel + 11) / level)                                                    |     37.8 |
| below-level-20 penalty (1 − 0.0375 per level the rank's SpellLevel is under 20) only |     79.0 |
| clamp((22 + MaxLevel − level) / 20, 0, 1)                                            |     85.4 |

No penalty at all leaves 80 to 90. The next rank's SpellLevel is MaxLevel + 1 on every rank counted, so the two forms
read the same. MaxLevel and SpellLevel + 17 part on the ranks whose MaxLevel is not SpellLevel + 5. MaxLevel wins on all
seven such points:

- Prayer of Healing 1 at level 60 reads 0.628 and 0.647 (MaxLevel 0.55, SpellLevel 0.35).
- Prayer of Healing 2 at level 60 reads 1.042 and 0.974 (1 and 0.85).
- Prayer of Healing 1 at level 50 reads 1.259 (1 and 0.85).
- Prayer of Healing 1 at level 51 reads 0.962 (1 and 0.80).
- Penance 2 at level 59 reads 1.00 (1 and 0.90).

No below-level-20 penalty stacks on top: Lesser Heal 3 at level 40 reads 0.307, against 0.35 from the formula and 0.22
with that penalty.
