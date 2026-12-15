# EV-0303: Creature armor by class

- Claim: a creature with no mana has ExpectedStat's armor at its level, the armor mod of ExpectedStatMod row 4 (1.0).
  Most creatures with mana have that armor times row 2's armor mod (0.81), rounded down. A few have it times row 1's
  (0.51), rounded down. Rows 1, 2 and 4 are the creature mods of the Mage, Paladin and Warrior classes.
- Sources: Warcraft Logs (forever.warcraftlogs.com, zones 3001 to 3003), the 54 reports of the `levels` event store,
  listed under §Reports; 53 of them hold a reading
- Game build: 1.60.1.71346, which every region listed from 2026-12-09 00:58 UTC. The reports are other players', so the
  hotfix each player ran is not recorded
- Date: 2026-12-11 23:13 to 2026-12-12 07:28 UTC
- Pull request: #1610

The game files state the armor mods: ExpectedStatMod row 1 reads 0.51, row 2 reads 0.81, and rows 3 and 4 read 1.0.
Neither the game files nor the logs name the class a row serves. The logs show that the large group of mana creatures
takes row 2's mod and a small one takes row 1's. This file reads row 2 as the Paladin, the class of most mana creatures,
and row 1 as the Mage, the class with the least armor. A Rogue-class creature would have energy, and the logs show none.

## Method

A damage event fetched with `includeResources` carries the target's armor, its level (as `itemLevel`) and its power
type and pool (`classResources`) when `resourceActor` is 2. Read every such event on an NPC.

- Group the events by report, NPC and level.
- Take the highest armor in each group. Armor debuffs only lower it, so the highest is the armor before them.
- Call the group a mana creature when its power type is 0 with a pool above 0, and a rage creature when its power type
  is 1.
- Compare the armor with ExpectedStat's armor at the level times 1.0, 0.81 and 0.51, each rounded down.

## Results

| Creatures | Groups | Kinds | Fits 1.0 | Fits 0.81 | Fits 0.51 | Fits none |
| --------- | -----: | ----: | -------: | --------: | --------: | --------: |
| Rage      |  1,322 |   221 |    1,145 |         0 |         0 |       177 |
| Mana      |    478 |   109 |        0 |       408 |        27 |        43 |

A kind is one NPC id. One kind can fall in several columns, by level or by report. The claim leaves out the groups that
fit none:

- No reading fits: 173 rage and 27 mana groups. Most rage groups read a round multiple of the class value (0.5, 1.25,
  1.5, 2 or 3 times) all through, an armor of the creature's own. Bosses such as Onyxia and General Drakkisath are among
  them, and so is trash such as Anvilrage Guardsman and Risen Guard. Scarshield Acolyte and Seeping Wretch fit 0.81 in
  other reports and read higher all through one report each.
- Some readings fit and the highest is above them: 4 rage and 16 mana groups, such as Risen Priest and Skeletal
  Guardian. An armor buff raised the highest reading.

## Reports

13JPRr6tgADbh9fn, 1b3FvNhQcrHpBRj6, 1d6CMgGNvw3ZBLfP, 1qNd3Gx9tr8WhfpK, 1wXLchHzgNkR3jtZ, 2HWzvJKw7V9qQjY1,
2tWMcA8Ry7ZnfFam, 32f7FhKy4rZdVQxX, 3DHvFdKCAYaN6rQ1, 3Z2htzb7cVaR6LxQ, 3yfQ2KTrW8H47dYb, 4D69nak1WATgywHL,
4qdC3tyAaD2mBQGv, 6mvFNqAG8nk9aQzY, 8XxdMCAPpzw6JGcT, 8t3BznGVFH7mC2WM, 97Rhjt2McJ8mLb6p, AX9PvQM3LtmpzakG,
B3ZgKb4Fv2a9pfJT, DcBHnThr6M2b9ztK, FKcYr6CNzDmd4aBk, HvKBTzVM9RyQhnx6, Jqj9apT6cxBzXDdV, K6F7DA4fqYxp2gnQ,
KJAnN9TMWzwvVPGd, M8PjRdrv7DnmQpBC, N4VKndpxgwmCLy8M, NX1Z64ApcjYRgkax, PVgWAvzqjrkNxYFb, Pa9VNB4p1jJKHngM,
T7wJjNDVmdC3QpBz, TRwYL2Pk1DgMBq67, WYtLVPycG8bCZxa2, Y1Kfpq8MJW6DXgaT, YN12WfmQC9rP8jgt, ZnNFDBhGcgL68mT7,
ZryKXqNCRY8QBwfF, aTR4wV1xqBmAGWLD, bnYB4MWkLVDJRXp7, c8NKw67Vx2vfJ9TC, cQGLhTYyrdxW89Kq, chxA81q97XLNQYV6,
dxCtAfy4HQYpkmXK, jCkAf9GbXhVJmzy8, jfC1p7vqYxM8FdJa, m7FGWxjXC8T9qdkp, rFaGZWL6XJhNmk9b, rG84kmZxWKcYjwtV,
rb6a9h4FxB3pmcfj, tNX7VpRLbHJjTvKD, v8FWzRg6x3PM9q7G, wmxdGVJPrZ3zXDB6, wrhAqjXgQydxkPKc, yWkTf8XZ1aHLzAQq
