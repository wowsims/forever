# EV-0357: The hunter's base attributes at level 60

- Claim: before the race offset, a level 60 hunter has 122 Agility, 55 Strength, 62 Intellect, 70 Spirit and 92 Stamina.
- Sources: Warcraft Logs (forever.warcraftlogs.com), 45 hunters on two raid bosses and 128 hunters in other reports,
  listed with their fights under §Reports
- Game build: 1.60.1.71139 to 1.60.1.71619 by report date. The hotfix each player ran is not recorded
- Date: 2026-11-30 to 2026-12-31
- Pull request: #1892

## Method

1. Take a hunter's CombatantInfo at the pull: gear, enchants, talents, auras and the five attributes.
2. Build the same hunter in the sim, once per race, with and without the Strength of Earth and Grace of Air totems. No
   aura list shows those two.
3. Take the auras that were up before the pull from the raid's talents. Leader of the Pack is one of them.
4. If an attribute is short by a whole raid buff or a 30 Stamina flask, add that buff. The aura lists leave some out.
5. Use the hunter's race where the log gives it. Otherwise take the race and totems that fit the five attributes best.
6. Subtract the logged attributes from the sim's.
7. Take maximum health and maximum mana from the hunter's first own cast and compare them the same way. They check
   Stamina and Intellect a second time.

## Hunters on raid bosses

These are the hunters among the best parses on Tracker Stillwind, and their kills of Ancient of Decay in the same
reports. "All seven" counts the hunters whose five attributes, health and mana all equal the sim's to the point.

| Race                | Stillwind | All seven | Decay | All seven |
| ------------------- | --------: | --------: | ----: | --------: |
| Night Elf           |        18 |        14 |    16 |        10 |
| Orc                 |        16 |        15 |    15 |        15 |
| Windshaper Skyborne |         4 |         3 |     4 |         3 |
| Troll               |         3 |         2 |     3 |         2 |
| Human               |         1 |         1 |     1 |         1 |
| Dwarf               |         1 |         1 |     1 |         1 |
| High Order Skyborne |         1 |         1 |     1 |         1 |
| Tauren              |         1 |         1 |     1 |         0 |
| All                 |        45 |        38 |    42 |        33 |

- Health alone equals the sim's in 76 of the 87 pulls, and mana alone in 77.
- 53 of the 71 matching pulls need no buff from step 4. Of the other 18, 14 need the flask alone, 3 need Arcane
  Intellect alone and 1 needs several.
- 16 pulls miss. In five the sim lacks 22 Spirit, and in two of those 27 or 28 Agility as well. In six the sim has 5 or
  6 Stamina too much and 4 or 5 Intellect too little. The last five differ in three or more attributes at once, or by 15
  Stamina alone. Every race has hunters who match in all seven, so none of these gaps is in the base row.
- The class base health of 1,467 fits as it is.
- With 125 Agility, 65 Intellect and 90 Stamina no pull equals the log in the five attributes. All 71 matching pulls had
  Blessing of Kings. In them the sim has 3 or 4 Agility and 3 or 4 Intellect too much, and 2 or 3 Stamina too little.
  That is 45 or 60 mana too much and 30 to 48 health too little.

## Hunters in other reports

This count reaches the races the first one has few of. It takes hunters with no aura that the sim cannot build, 263 in
all. A hunter with the same name and gear in two reports counts once. Strength and Spirit alone pick the race here, and
both must equal the sim's to the point. In 135 hunters no race does, because the log's list lacks a buff or an item's
stats. In the other 128 exactly one race does. They give Agility, Stamina and Intellect:

| Race                | Hunters | All three equal |
| ------------------- | ------: | --------------: |
| Night Elf           |      41 |              32 |
| Orc                 |      31 |              26 |
| Human               |      13 |               9 |
| Troll               |      11 |               9 |
| Windshaper Skyborne |      10 |               7 |
| Dwarf               |       8 |               6 |
| Tauren              |       8 |               7 |
| High Order Skyborne |       6 |               6 |
| All                 |     128 |             102 |

## Reports

Stillwind and Decay kills:

4MTaFh3t12JyKmnW (26, 11), 4an3qCjQmJFwG2gX (44, 19), 89z4yNVTaMJ7hfvt (56, 27), 8NPWCLTYnHFprxX1 (30, 34),
8Z4FAgLvQMYcyn7b (57), 8k21bYJqchHnWDNv (26, 4), 9qZb2Tv8QRwNWKJa (19, 23), BVKQd4RCPLryXgAj (40, 7),
Br76vKwbNTJR9tGD (52, 26), BtMnJhLwNv6pD72F (40, 4), BwMyhDdtpNvcn2kC (32, 9), CrgwDnYNt2G3cZb9 (49, 25),
CzNBMDnpHj3c6Rxk (28, 31), DGBWNtkg2wpQcMaH (34), F2pHJ6nDXgzfMP7R (40, 5), Fz3vAd2C6QbrW9HG (44, 6),
G2tg8dYJjKrcp7Z3 (25, 28), GA2fXLv6hZdz1x4a (46, 24), HJ7ZFLq9BcvQgt3w (39, 5), HdaqD4AkGg7nwZmQ (20, 12),
KbqG3AT8cgPjvz4p (37, 16), MtCDN6Y4HRkQGyV9 (10, 5), PwLWZBaKr6Y31FNf (26, 5), QKdR7z9FJgBHyj2N (11, 6),
QxK6G3ngF2yL418c (37, 5), TaNP8Agmz3ZfLXcD (33, 7), WJkXmFx9hpPMZ6Ty (65, 27), X2rP9ZNFhQnx1RHw (39, 20),
X3JbQt8pABKVTyhf (50, 9), YH4RxZF67dWJAVwf (34, 18), YxJjm7HczTfpwAZ8 (46, 6), ZnkP8FGxfdv216pt (51, 26),
dzQXCt4cWh3pqmRG (30, 39), fPAYhjnpKmtbrkHJ (28, 14), kmYt9Ljzv2y4wbnp (42, 20), mf67YaBATbKCZcHh (21, 4),
n48K7rcxw21bG3j9 (35, 15), r947fkCVBpZq8aGH (37, 17), raRYhBQJnCNM6xG7 (33, 5), rgzNfdA6VRXGPQqC (48),
t6FYHfTxZrNykz9b (44, 7), vJH2XdQWhLPaRfkg (48, 7), wt3cMHzTy1PQbX87 (43, 17), xtGfC3drmAH4WvYQ (39, 8)

Other reports:

17JAMWGvqZL4DQx8 (1), 1C7PbvQXFYTVmhd4 (1), 1aDTAnKBgHrM8ck7 (48), 1p2wqRGx3tmyjMbQ (1), 1wrbzRJQ3LV6hcpx (72),
2WJH6fpNGdaZYTzc (61), 2hmZKczyftBwV9Ab (3), 2nP8QqJcjmKgrbx3 (2), 2wD4qzLkTmx3r1ZF (2), 3DmCBbvAQtNP2kHc (1),
3XgGyQwDpbMLBavc (1), 43afGjq2cTNRL9ZX (17), 4MtXDfYrHFxR7jbm (10), 68QzmVpadbvG7jgB (37), 6bnhKDYdzGv14Zg2 (45),
6f4x7JLnQpqvC83t (1), 6gdHqYQDnBz7fpA2 (61), 6xBMKwkrXgHjzLQc (2), 7qt3mJfkaWjBDNGw (3), 7tBaGVX32fvArgTk (1),
836GNP2XLfCmthJM (5), 91NPq6jyQCBtWhAr (2), 974MaCwzNn3Q8xyt (12), 9Q3fgbCWn8dDwHGh (1), A94jv1mMGg8fFbnz (58),
AK8FVhYNbpLnZjt3 (3), ATMX2HtfhP3JmKZp (2), AYm3qgwjPJvZtnMy (53), B3QzjGbh7t6HDTkM (1), BTxYDmaGKCwJrnP6 (58),
C4dw962QyxT8Kbqh (1), CQ81PbZTFdGfyLvm (77), CYa6jnJTZFm12vqt (27), Cc4AvQpBwKrL9Gbf (1), D3vkz9d1pMqYrwtF (23),
F8XN3AgKzLTyqZfx (138), FHjrdQ2nqVb7TzXR (1), Fa9HMwzVBARb6rQm (3), FdvQzTYAJgHr4Lb9 (1), GcZHtyBTaWrkPCvQ (3),
Gg9X4CZNHdPytwfv (66), H92vPJwZkbhxapRX (119), HBJ96wdWPQAaNkmL (43), HDWbKG2vFRxJNQg3 (1), JF6nTvfqaLbRBkHN (1),
K7kGjLZdBR3cWqyJ (5), KVqvzFJyPck6rAR2 (2), KWjFPcnGtf3LdZMh (4), L6nvw48dGqKDVZHT (67), LJgYhDtMRZzAKvBx (1),
LWV63Rfd4tv2FYaT (35), LfF76JGwyRzDZBT3 (1), MQ3fq6Lp9t2ATFd8 (5), MRDdNjbG3Tnm86tB (56), NWg6aAp8R7Ktcxvw (1),
NZ4KVkxAwgrMQzbB (1), Npwfg7QXLrPaxKHv (1), NzjPtY1HB38ACT9F (1), P1v4aLkAbNrDwBjX (3), PCcDhjkRA4FLKJgb (6),
Pt6NHT38fJDjcphL (1), Q91WyPqpmbdtCDGc (1), QVkLh62YMDrKZfxz (6), QwavryxDT4139p6Y (1), R2bfDq3NYWV4QLKt (27),
RvwkJfbgAxVZLt7d (1), TN1PBjpYvq7K9ZHC (46), TPRKvH2cbyWJfrGn (5), TxHj8tkfq2GzKpd6 (59), Vc1BCzhvXYq862JW (1),
Vh8Tt4MRk71zZNF6 (1), Vp7cy3fvTRztB8jM (4), X1kDcNQx7BtRwfmr (7), X9GaVzgpCAZRQJvm (31), XGWkv1AFbgKy7a4Q (1),
XHNCy4Kn3b8hYfrj (1), XN1LCQchtT7qbfBD (4), XPFqbpWBLvwMG4Rm (85), Xr4CJdTDpQfcjVGb (1), Y7qaFZWfjpLG8BDT (49),
YKwa6Z3vyVThPfrN (19), YZ3nP1RKbGdAXCQz (60), YkwZWQFPj9rAa7Tx (1), bWCztXnMqYDGc4pf (3), baKJWxpfdhVByTG8 (1),
bprfY6yLW4nCaBhw (1), c24NVCdQpMKFnZDa (104), c8CFzTW1jYaJmABQ (71), cqVtDJRj6dFTmCWA (52), czh83THrvXYCLZxg (79),
dLfycmMbDYJRNtHV (1), dmjBZqaQbhgDrXN4 (1), f6X4rcAqzpPtMdH3 (1), g8Qvz62WmRqThKt1 (3), gTJXjZYLxH3d1pFv (173),
gyHvTrMtdBZzJ6LC (42), j8t9FKXrhWkNT6p3 (8), jFR9VhPTC4mX3NAD (1), jQLxqZPmzhCRrTdk (41), k8Y4Pnv3JhBLbF7R (1),
kKD1d43LQ8qgrcft (2), kTZbtrqzd9KGYgXw (2), kzx7LpNjPFD6awJB (3), mKvj16ZqNR4nTGwD (2), mLMkgvnBV7DrJ8jR (22),
mQ6fWZGcwAbTpVKq (4), nXgwzBPdj7qF8y29 (45), npF6Wj8wcJhgCvzb (4), p16mDW7GkQrvqRYj (12), p9bdH8Cg6fZN3FGV (7),
pJnzryTwjAZvWCXM (1), pYDRM8PAadrXVTZb (5), qXT3VBRhcPHYNdZC (38), r7Fkd4DVxWLhK8Pc (1), r9J7cfdkCwTP4Vm2 (3),
ryzjMdmwPHhF6bpq (59), tBnzDd1HPJfbTX2p (2), tWcbfmzCwp2y47BG (64), tkrdHnjVBDLhJw8a (1), wqFpBQxzhfj412mZ (1),
xdmvpC39KYqk8Ma1 (1), yFMapCvWDkmdn7zA (38), ycMVFv4fCrdApnK6 (22), z9ty1pHPgLaQ8fK2 (4), zBgGFYqRJ6WXN2jy (4),
zPMvka1QgZ7xnwAJ (1), zvaB8NjyTX4fMY6p (1)
