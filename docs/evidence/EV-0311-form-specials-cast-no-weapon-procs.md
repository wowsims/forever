# EV-0311: Specials in Cat and Bear Form cast no weapon procs

- Claim: If a druid is in Cat, Bear or Dire Bear Form, specials and Windfury Totem hits cast no weapon chance-on-hit
  effect or combat enchant, while Enchant Weapon - Recovery still fires off avoided specials.
- Sources: Warcraft Logs (forever.warcraftlogs.com, zone 3000), the wearer streams of 205 druids in 205 reports, listed
  under Reports
- Game build: 1.60.1.71309, 1.60.1.71346 from 2026-12-09 00:58 UTC and 1.60.1.71427 from 2026-12-14 18:41 UTC. The
  reports are other players', so the hotfix each player ran is not recorded
- Date: 2026-12-08 to 2026-12-16
- Pull request: #1640

## Method

Run `wf_rolls.py 2026-12-08` and `wf_rolls.py 2026-12-08 items` from the study folder
`forever-feral-specials-1215`.

1. Take each druid's own landed hits: white swings, form abilities and Windfury Totem hits. Leave out ticks.
2. Join hits less than 100 ms apart into one unit.
3. Keep a unit only if no other unit lands within 400 ms before or after it.
4. Give each unit the form of the last Cat Form (768), Bear Form (5487) or Dire Bear Form (9634) buff applied before
   it. If a druid's first form event is a removal, give the units before it that form. Leave out units with no form.
5. Credit a proc to a unit if it logs from 20 ms before the unit's first hit to 60 ms after its last.
6. Count a proc on an apply or refresh of its aura, or on its damage to an enemy. Fire Shield's damage to attackers is
   no proc.
7. Sort the units into four kinds:
    - a lone white swing
    - a white swing with a Windfury Totem hit beside it
    - a lone special
    - a special with a Windfury Totem hit beside it
8. Compare each kind with the lone white swings. "Expected" is the unit count times the lone white rate of the same
   form, summed over the forms. In the main-hand row, the lone specials' Expected also sums over the weapons.

The forms counted are Cat Form and Bear Form together. Dire Bear Form counts as Bear Form. Each source counts its own
wearers, so a druid with Crusader on one of the weapons counts in both rows.

| Source                       | Lone white swings     | White swing with a Windfury hit | Lone specials | Expected | Special with a Windfury hit | Expected |
| ---------------------------- | --------------------- | ------------------------------- | ------------- | -------- | --------------------------- | -------- |
| Crusader                     | 533 / 30,762 (1.73 %) | 65 / 4,423 (1.47 %)             | 0 / 18,132    | 392      | 0 / 3,489                   | 77       |
| Fiery Weapon                 | 176 / 3,458 (5.09 %)  | 30 / 342 (8.77 %)               | 0 / 436       | 21       | 0 / 44                      | 2.3      |
| Main-hand chance-on-hit, all | 400 / 78,501 (0.51 %) | 55 / 11,608 (0.47 %)            | 0 / 35,499    | 244      | 0 / 6,248                   | 43       |

| Main-hand weapon            | Form | Lone white swings | White swing with a Windfury hit | Lone specials | Expected |
| --------------------------- | ---- | ----------------- | ------------------------------- | ------------- | -------- |
| Dreampiercer 278202         | Bear | 47 / 12,875       | 4 / 1,734                       | 0 / 19,080    | 69.7     |
| Dreampiercer 278202         | Cat  | 87 / 48,494       | 11 / 7,066                      | 0 / 8,773     | 15.7     |
| Abysswalker Greathammer     | Bear | 40 / 1,714        | 6 / 273                         | 0 / 2,365     | 55.2     |
| Abysswalker Greathammer     | Cat  | 73 / 5,617        | 8 / 958                         | 0 / 1,024     | 13.3     |
| The Unstoppable Force 19323 | Bear | 28 / 1,404        | 14 / 233                        | 0 / 2,225     | 44.4     |
| The Unstoppable Force 19323 | Cat  | 87 / 5,976        | 11 / 952                        | 0 / 1,177     | 17.1     |
| Flame Wrath 11809           | Bear | 9 / 196           | none                            | 0 / 517       | 23.7     |
| Flame Wrath 11809           | Cat  | 12 / 1,174        | 0 / 216                         | 0 / 147       | 1.5      |
| Blackhand Doomsaw 12583     | Bear | 0 / 18            | none                            | 0 / 12        | 0        |
| Blackhand Doomsaw 12583     | Cat  | 17 / 1,033        | 1 / 176                         | 0 / 179       | 2.9      |

Abysswalker Greathammer is item 280206.

## Findings

- Form specials: no lone special in a form casts a weapon proc. Crusader reads 0 of 18,132 where 392 were expected,
  Fiery Weapon 0 of 436 where 21 were, and the five weapons 0 of 35,499 where 244 were.
- Windfury Totem hits: a special with a Windfury hit beside it casts no weapon proc either. Crusader reads 0 of 3,489
  where 77 were expected, the weapons 0 of 6,248 where 43 were. A lone special rolls nothing, so a proc there could
  only come from the Windfury hit.
- White swings with a Windfury hit: they read near the lone white rate (Crusader 1.47 % against 1.73 %, the weapons
  0.47 % against 0.51 %). Two sources read above it on few procs: Fiery Weapon (30 procs) and The Unstoppable Force in
  Bear Form (14 procs).
- Equip procs: the forms do not stop them. https://github.com/ClassicWoWCommunity/forever-bugs/issues/562 counts Heart
  of Wyrmthalak, Red Whelp Gloves and Swine Fists on form specials at about their white rate.
- Enchant Weapon - Recovery: it fires off a druid's dodged or parried form specials, as §Recovery shows.
- Not measured: Icy Chill, Lifestealing, Unholy Weapon, oils, and Fiery Weapon in Bear Form, which procced on no white
  swing either.

## Recovery

- Sources: the wearer streams of the 33 druids that cast Recovery 1248759, in the reports listed at the end of this
  section
- Date: 2026-11-30 to 2026-12-16

Run `recovery.py 2026-11-01` from the same study folder.

1. Take each druid's own dodged and parried attacks (hitType 7 and 8), white swings and specials apart.
2. Give each the form as the method above does.
3. Credit a Recovery heal to an avoided attack if it logs from 20 ms before it to 50 ms after it.
4. Count an avoided attack only if 10 s have passed since the last credited heal, the enchant's ICD.

| Form | Avoided white swings | Avoided specials       |
| ---- | -------------------- | ---------------------- |
| Cat  | 354 / 865 (40.9 %)   | 382 / 717 (53.3 %)     |
| Bear | 564 / 833 (67.7 %)   | 2,699 / 3,572 (75.6 %) |

- Recovery: it fires off avoided form specials at least as often as off avoided white swings. Its enchant applies an
  aura that hears melee swings and abilities, so it is no combat enchant.
- Heals with no avoided attack beside them: 11 of 6,695.
- The share stays under 100 % because step 4 sees only the credited heals. An ICD that a heal off another attack started
  is not seen.

Reports: 1aDTAnKBgHrM8ck7, 2YwZhavdn3716Ljz, 4KQA76LdRxTGhBjw, 6GaCPvcK1whHBjAx, 6fk2q8phCGJw1FvL, 8aFDYWLBz9PpGTrf,
K8d1VXMkDLCBzJQx, KdXZybcJ78Njk3D6, MxF2K9C3gNwPfjmh, PN8G39hwpzKgLFkZ, QwHhLBxq7gb4WNtF, R84MZHmLvpdGVPJX,
Ttjc9MV46kn2vr7J, V62WXrQhwjzKC9Px, VBqhc6Z2WaDHMNQv, WxvXmnFc4rqHACBh, XgjN3ykZYFVdJ7Kc, XkgNbTq1PVahmQ9H,
YQMd79ZbDxvNprR4, Yjx2wqK6mCPJTnNW, jrLJh16w3CDPT7Xa, kGFMpLTQfNHrj6D9, kp4RfygXTC36GwBj, mkrRQwb1XnBqvAMN,
nFvaHmWR2JfQxVPq, qXT3VBRhcPHYNdZC, qarmR9JQhXdHfCTt, rbL4fdAp3kcGyzNv, tPYh4ZXHWrqxyL6G, xWBKwTnF6arA7JRQ,
y4tD3jdRbpGMxQvc, yDbzTN9r4jhfZMp7, z3ACRHJPKc7bfMTX

## Reports

1GtT2mHKb7ZAzxn8, 1M4zBxfGjTrt7aWk, 1aDTAnKBgHrM8ck7, 1bR2Q63VYnczqhwy, 2pVaxGBkW76ymh3C, 2wqcGJt17AanHvKZ,
3G9H4JZPyvbX8gn6, 3RHFC6A4ZmjvWrzw, 46V7TAavY28LNGBp, 4HJXgTzFqKxbn89Y, 4KQA76LdRxTGhBjw, 61TtH8fkrXY9FcVC,
62fM9Vw3WCKnqhXd, 63JtnZXgwW9zCK8h, 6AtRqTg41aprkFQv, 6CRPrt7Q1yTpBnYq, 6GaCPvcK1whHBjAx, 6JRwrLHnTGKfPZkt,
6aHcdNzATQJqZvMB, 6fk2q8phCGJw1FvL, 6pNB2yWjanTMLmQw, 6v7XxZ4MLaT19Cjn, 78hKTm1XjFMDaWrH, 7CPynrbpMkFVQL3X,
8BHb6ghYXzVj2Zk7, 8J2KdwpHG47CFWD9, 8gt13ABQm6DaydCJ, 92xM1m64vJfZrnyW, 9YbkxzKwcdFaQD7y, 9jn1WXxFqPQ67CYz,
9qKkCafTwvYWDr73, AN4B23dTHKb7PDX6, AQknCaNbJwd31pgW, Aj1LWgN4RwkVc8qy, BAhQV2FngbYdXZ4k, BHVXzfDwP6p2WTCy,
BVtAkLNYDZwQCc48, BVx8LGTbPy6WhJFn, C6dYMyVN9vm7AH1g, CBnbLxKmJZ4T6NQw, CLRZcw7Thj4kD13b, CN3HBr6W8QwYZnaG,
CdzaT63qDh21KNcn, ChDZAatWzNfH1n3c, Cqy4D7Q2RpWgXwH6, DYH89GLn2FbzphMk, Dc1K3RbfTGPgjzAN, Dw61nxKFPkhpQbBH,
DxHT6BnAPZa1Lvy4, Dxcrz4ajGLN2g6Zn, DxhKA4Pa2cCJm3Mz, F897L4nrcgdABtPY, FbpQgdnY9NB3P8Hw, G8F7mxYwg9tdnkpK,
GJXjR3ZdfLyMcVCx, HNfZ4cMW8B9YdGLP, HfhwAK2Y71WgbJRP, Hr4Jwvg26ZdA1hWx, JDzgLPfbxt1hNAvk, JMydbKxtG6Wz7YC8,
JQMHCLvBjqh8PdXN, JhrygW12wjaP7KBX, K13GR8bLxNZXvCWJ, K3YphqRLWg8TjmPz, K8d1VXMkDLCBzJQx, KdXZybcJ78Njk3D6,
Km1PMBcrb6tWyG8z, Kw9JaMfc6PWhr3Bk, L21jmDcTZMf49vxp, L3HY2c4bzBtWpjVv, LPJCaZpBrVb7Mf2W, LVzmCa9G6R8wcJFD,
LaG8PXndVphKvNBq, LkNBFrfKW1VjhTwc, MaCF6y27XzgRdwcD, Maj7TP6WQ1g4Nd8J, Mmrd9FkJxAQvGyLw, Mrvf4nJcw3XzCx1G,
MxF2K9C3gNwPfjmh, NGxf1KZT9zdHcb3y, NcmM3rjPhtpBL46W, NhbrkJc87RLFXVDt, PN8G39hwpzKgLFkZ, PYwCLMcq8TgJr1D6,
PzCarcw3TDQ6p7YH, Q7fBFrntMCbN2YgW, Qc4hKYWamdCTMt81, Qpmf84kFgDTn9zwL, Qw7VaH4Y1nGPzBTM, QwHhLBxq7gb4WNtF,
QxLRgT3JMAKpkFrc, QzqDT917tKZnpFBN, R84MZHmLvpdGVPJX, RMbXZfcB6K3zFnVa, RPJ8BqwZmMQ7dx9A, TNBW7P9nvQJYK8Xm,
Ttjc9MV46kn2vr7J, V62WXrQhwjzKC9Px, VBqhc6Z2WaDHMNQv, Vr1TcHbXzRDMqYKn, W8DKZHzr1V7jCYNf, WAbT7fk19FRCt2vq,
WM4JQyYpmgAR39kL, WxvXmnFc4rqHACBh, XH3QwFVfjNMPAtvy, XkgNbTq1PVahmQ9H, XxPn1RqYDtFGAgcv, YJAncRxj1zpLX9qy,
YQMd79ZbDxvNprR4, Ya7m13Ah8yvMbVPk, Yjx2wqK6mCPJTnNW, YnFwDMAaqPBJZhrX, ZC1LYnmqVv9MPKNA, ZM96j3BY2cTgA8XJ,
ZMkr6JBCARH4hy1n, aCrnF2NjyQp1mvcH, aJYH8Rd4bnMjTV19, aLHtXQDCvxFzr4Zc, aTF3Aw4ztqy1gdkH, ajfr4vD8mARqxTwW,
avxhLmjdV9CJnYcW, ayzfvH13nKNPm8h7, bnzpW7rxHcmvMAN4, c1Xn4TDPBJAfWtGV, c39n6HjLPhTV1ytx, cvhkVYy7qPQaL6dz,
dDNybAB1xYjLnz2W, dqvxmWkXfHgFPtyD, f9jZCyhYQgMLkav2, fFR2pdqDVjakhmT4, fNvq7K8WwG1JjkLc, gy3dNHADV2FQ1waR,
hLak2mjrxFGp78Vv, hTByd2JbzGZax1Nf, hXLDdKNZa3JGAWH2, havLDy1bzkJR2CdQ, hfZLKVQYAv8FNj3J, ht3zwmNQMrqxvgbc,
j2myGCYHqwK6tgd9, j3PLYkmXTH6yfhz1, jDfTv1HZtYWcGn4y, jNpg9VLXhDPcm7Jy, jfgKCArmpQvH1wyT, jyK2wTktW4YZVG1X,
k6DBtW4TxP7Q2Z8H, kGFMpLTQfNHrj6D9, kJbvd7YVjQmDHBgA, kKr2tHCDmjWNQBVJ, kPQGtZgFRb8a6BLY, kjxf8R1JhY7XvnDL,
kp4RfygXTC36GwBj, krDZ7ABTxcw43Xmz, mJL23raqT6PFDKhb, mMgYy3HGJh248AqR, mkJWpXzfqa4vjtBH, mkrRQwb1XnBqvAMN,
n8ALZJtvFhzygrkR, n8VkhMaqGHP7XBRF, nFvaHmWR2JfQxVPq, nMXFjy1Wp3dkTCNh, nYNj7J1gTb4KAvyR, p2FPv7QDWx1q8gTM,
p6CYFt4cLj3wr1xq, pPKvyb7qa9xTNd2V, q4jnCtvbwpMaP6hK, qMJzkxhZ3A6Lg8rG, qXT3VBRhcPHYNdZC, qarmR9JQhXdHfCTt,
qy8arTmpRjHGwk7d, rbL4fdAp3kcGyzNv, rvVgCPnNJbcQm6K2, rxFKha9HVPXfCRG1, t1QCPZajwHArFgRD, tGYpkavVqKNgQLFh,
tPYh4ZXHWrqxyL6G, tmNJkQP941Kwhz3W, tmdv192AWMDrQ7Z8, txAw8cTH1qz29JQv, v6MdtzTrkc9GhaHK, vAga6VZ49mkr7X3n,
vqkaCRPNygz6GcF7, vwmCPNLYMpjxb9An, vxZnagYzPR91GhD8, vzqxZFTaN9p6tARf, w9GryfnTm4VvtQ28, wGAkq4T8MJVnL1Cx,
wKCtMh1nQv69yW3R, wQLC6myWHpGZjdRX, wR3Ah6prDfznx2Bc, wTAGQ8dk1mK7rCVa, wac1yxpnrmtbKCTv, wyBvt1afkzNKFrAG,
xNKjbvrWJV1nm637, xWBKwTnF6arA7JRQ, xy9671qXabtB8W3F, y4Gd6gAkmMRwfFLq, y4tD3jdRbpGMxQvc, yDbzTN9r4jhfZMp7,
yhgZTaV9fR6BpDNc, z3ACRHJPKc7bfMTX, zXphJfxdk1qnZabT, zbMrHcJjg8VLFCQ3, zbxF1VGyQB4wTfHj, zpHGbZ89KrQP3tMJ,
zqTr7XQ64MvH8tJc
