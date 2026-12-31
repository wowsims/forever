# EV-0357: The hunter's base attributes at level 60

- Claim: a level 60 hunter's base attributes before the race offset are 122 Agility, 55 Strength, 62 Intellect, 70 Spirit
  and 92 Stamina, the same for every race.
- Sources: Warcraft Logs (forever.warcraftlogs.com), 45 hunters on two raid bosses and 67 hunters in other reports,
  listed under §Reports
- Game build: 1.60.1.71139 to 1.60.1.71619 by report date. The hotfix each player ran is not recorded
- Date: 2026-11-30 to 2026-12-31
- Pull request: #1892

## Method

1. Take a hunter's CombatantInfo at the pull: gear, enchants, talents, auras and the five attributes.
2. Build the same hunter in the sim, once per race, with and without the Strength of Earth and Grace of Air totems. No
   aura list shows those two.
3. Take the auras that were up before the pull from the raid's talents. Leader of the Pack is one of them.
4. Use the hunter's race where the log gives it. Otherwise take the race and totems that fit the five attributes best.
5. Subtract the logged attributes from the sim's.
6. Take maximum health and maximum mana from the hunter's first own cast and compare them the same way. They check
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
| Human               |         1 |         1 |     2 |         1 |
| High Order Skyborne |         1 |         1 |     1 |         1 |
| Tauren              |         1 |         1 |     1 |         0 |
| Dwarf               |         1 |         1 |     0 |         0 |
| All                 |        45 |        38 |    42 |        32 |

- Health alone equals the sim's in 75 of the 87 pulls, and mana alone in 76.
- The other 17 pulls miss by whole buffs or items. Five miss 22 Spirit, two of them 27 or 28 Agility with it. Six have
  5 or 6 Stamina too much and 4 or 5 Intellect too little. Every race has hunters who match in all seven, so none of
  these gaps is in the base row.
- The class base health of 1,467 fits as it is.
- With 125 Agility, 65 Intellect and 90 Stamina no pull equals the log in the five attributes. Most often the sim then
  has 3 Agility and 3 Intellect too much and 2 Stamina too little, or 4, 4 and 3 with Blessing of Kings. That is 45 or
  60 mana too much and 30 to 48 health too little.

## Hunters in other reports

This count reaches the races the first one has few of. It takes hunters with no aura that the sim cannot build, 271 in
all. Strength and Spirit pick the race here, and both must equal the sim's to the point. In 204 hunters no race does,
because a buff or a random suffix is missing from what the log lists. The other 67 give Agility, Stamina and Intellect:

| Race                | Hunters | All three equal |
| ------------------- | ------: | --------------: |
| Night Elf           |      21 |              16 |
| Orc                 |      14 |              11 |
| Human               |       9 |               5 |
| Troll               |       7 |               5 |
| Dwarf               |       4 |               1 |
| Tauren              |       4 |               4 |
| High Order Skyborne |       4 |               4 |
| Windshaper Skyborne |       4 |               3 |
| All                 |      67 |              49 |

## Reports

Stillwind and Decay kills, with their fights:

4MTaFh3t12JyKmnW (26, 11), 4an3qCjQmJFwG2gX (44, 19), 89z4yNVTaMJ7hfvt (56, 27), 8NPWCLTYnHFprxX1 (30, 34),
8Z4FAgLvQMYcyn7b (57), 8k21bYJqchHnWDNv (26, 4), 9qZb2Tv8QRwNWKJa (19, 23), BVKQd4RCPLryXgAj (40, 7), Br76vKwbNTJR9tGD
(52, 26), BtMnJhLwNv6pD72F (40, 4), BwMyhDdtpNvcn2kC (32, 9), CrgwDnYNt2G3cZb9 (49, 25), CzNBMDnpHj3c6Rxk (28, 31),
DGBWNtkg2wpQcMaH (34), F2pHJ6nDXgzfMP7R (40, 5), Fz3vAd2C6QbrW9HG (44, 6), G2tg8dYJjKrcp7Z3 (25, 28), GA2fXLv6hZdz1x4a
(46, 24), HJ7ZFLq9BcvQgt3w (39, 5), HdaqD4AkGg7nwZmQ (20, 12), KbqG3AT8cgPjvz4p (37, 16), MtCDN6Y4HRkQGyV9 (10, 5),
PwLWZBaKr6Y31FNf (26, 5), QKdR7z9FJgBHyj2N (11, 6), QxK6G3ngF2yL418c (37, 5), TaNP8Agmz3ZfLXcD (33, 7),
WJkXmFx9hpPMZ6Ty (65, 27), X2rP9ZNFhQnx1RHw (39, 20), X3JbQt8pABKVTyhf (50, 9), YH4RxZF67dWJAVwf (34, 18),
YxJjm7HczTfpwAZ8 (46, 6), ZnkP8FGxfdv216pt (51, 26), dzQXCt4cWh3pqmRG (30, 39), fPAYhjnpKmtbrkHJ (28, 14),
kmYt9Ljzv2y4wbnp (42, 20), mf67YaBATbKCZcHh (21, 4), n48K7rcxw21bG3j9 (35, 15), r947fkCVBpZq8aGH (37, 17),
raRYhBQJnCNM6xG7 (33, 5), rgzNfdA6VRXGPQqC (48), t6FYHfTxZrNykz9b (44, 7), vJH2XdQWhLPaRfkg (48, 7), wt3cMHzTy1PQbX87
(43, 17), xtGfC3drmAH4WvYQ (39, 8)

Other reports, at the pulls the index holds:

17JAMWGvqZL4DQx8, 1C7PbvQXFYTVmhd4, 1aDTAnKBgHrM8ck7, 2hmZKczyftBwV9Ab, 43afGjq2cTNRL9ZX, 4MtXDfYrHFxR7jbm,
68QzmVpadbvG7jgB, 6gdHqYQDnBz7fpA2, 6xBMKwkrXgHjzLQc, 7qt3mJfkaWjBDNGw, 836GNP2XLfCmthJM, 91NPq6jyQCBtWhAr,
ATMX2HtfhP3JmKZp, BTxYDmaGKCwJrnP6, CQ81PbZTFdGfyLvm, CYa6jnJTZFm12vqt, Cc4AvQpBwKrL9Gbf, D3vkz9d1pMqYrwtF,
F8XN3AgKzLTyqZfx, FHjrdQ2nqVb7TzXR, GcZHtyBTaWrkPCvQ, Gg9X4CZNHdPytwfv, H92vPJwZkbhxapRX, HBJ96wdWPQAaNkmL,
K7kGjLZdBR3cWqyJ, KVqvzFJyPck6rAR2, KWjFPcnGtf3LdZMh, L6nvw48dGqKDVZHT, LWV63Rfd4tv2FYaT, LfF76JGwyRzDZBT3,
NZ4KVkxAwgrMQzbB, PCcDhjkRA4FLKJgb, Pt6NHT38fJDjcphL, R2bfDq3NYWV4QLKt, TN1PBjpYvq7K9ZHC, TPRKvH2cbyWJfrGn,
TxHj8tkfq2GzKpd6, X1kDcNQx7BtRwfmr, XHNCy4Kn3b8hYfrj, XPFqbpWBLvwMG4Rm, Xr4CJdTDpQfcjVGb, YZ3nP1RKbGdAXCQz,
YkwZWQFPj9rAa7Tx, bWCztXnMqYDGc4pf, bprfY6yLW4nCaBhw, c8CFzTW1jYaJmABQ, c8TXhdw9vNqVGQFY, f6X4rcAqzpPtMdH3,
gTJXjZYLxH3d1pFv, gyHvTrMtdBZzJ6LC, j3dAbXkQP6cwRJ9q, j8t9FKXrhWkNT6p3, k8Y4Pnv3JhBLbF7R, kTZbtrqzd9KGYgXw,
mKvj16ZqNR4nTGwD, mLMkgvnBV7DrJ8jR, mQ6fWZGcwAbTpVKq, nXgwzBPdj7qF8y29, p16mDW7GkQrvqRYj, p9bdH8Cg6fZN3FGV,
qXT3VBRhcPHYNdZC, r7Fkd4DVxWLhK8Pc, tBnzDd1HPJfbTX2p, tWcbfmzCwp2y47BG, xdmvpC39KYqk8Ma1, zvaB8NjyTX4fMY6p
