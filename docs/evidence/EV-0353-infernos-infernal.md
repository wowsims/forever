# EV-0353: The Infernal that Inferno (1122) summons

- Claim: Inferno's Infernal (creature 89) has fixed stats that take nothing from the warlock, swings every 2.86 s, burns
  the enemies around it for 55 every 2 s, takes the place of the demon out, leaves Demonic Sacrifice's effect up, and
  stays 5 minutes unless Subjugate Demon (20882) breaks.
- Sources: Warcraft Logs (forever.warcraftlogs.com), 158 raid reports of 158 warlocks with an Infernal, all fights, under
  §Reports
- Game build: 1.60.1.71619 (124 reports), 1.60.1.71542 (33) and 1.60.1.71427 (1), by report start. The reports are other
  players', so the hotfix each ran on is not recorded
- Date: 2026-12-18 to 2026-12-30
- Pull request: #1875

## Method

1. Pick reports at random among those whose pets include creature 89, one for each warlock's name.
2. Fetch every event of the Infernal with `includeResources`, and the warlock's Inferno, Subjugate Demon and summon events.
3. Read health, armor and attack power from the Infernal's own swing casts.
4. Take damage before armor as `unmitigatedAmount`. Leave out the Council of Thorns and the swings
   above 430 on Elder Minderel. Both fights raise damage by 15%.
5. Give a missed swing or tick the level that the same target shows on the hits that landed.

## Stats and damage

| Reading               | Measured                                                                   | Sim                                             |
| --------------------- | -------------------------------------------------------------------------- | ----------------------------------------------- |
| Health and armor      | 8,730 and 5,099 on the Infernals of 144 of 155 warlocks                    | 2.0 and 1.43 times the level 60 creature values |
| Attack power          | 304 on the same 144, higher under a Blessing of Might or the like          | none, the swing holds it                        |
| Swing before armor    | 324 to 430, mean 376.4 over 7,203 hits and glancing blows on level 63      | 377.2 ± 14%, 2.6 times the level 60 creature's  |
| Attack power it gains | 119 more add 44 to a swing (241 hits)                                      | 2.6 / 14 for each second of the 2.0 s swing     |
| Swing timer           | 2.80 to 2.92 s on 10,619 of 11,620 gaps, 2.0 s once Subjugate Demon is off | 2.0 s, 43% longer under Subjugate Demon         |
| First swing           | from 1.7 s after the summon, most often at 2.0 to 2.25 s                   | 2 s                                             |
| Immolation (20153)    | 55, first 2.0 s after the summon, then every 2.0 s                         | the spells' amount and period                   |
| Landing hit (22703)   | 200 on each of 439 hits, 27 misses, no crit                                | the spell's amount                              |
| Inferno's hit (22699) | the warlock's, with crits, 200 plus the warlock's Fire spell power         | the spell's amount and coefficient of 1         |

- Health, armor and attack power: the Infernals of the other three warlocks logged no swing to read them from.
- Whole numbers: the game rounds damage down, so the sim's 377.2 reads about 376.7 in a log.
- Owner: over 112 warlocks with 30 hits or more, the mean swing varies no more than its own roll does. Five of the
  warlocks have Unholy Power, Soul Link, Master Demonologist and Demonic Knowledge, and their Infernals hit no harder.
- Haste: seven gaps inside the warlock's Berserking read 2.84 to 2.88 s.
- Trueshot Aura (20906): it lands on the Infernal, and neither its attack power nor its swing changes (376.5 on 3,369
  hits with it, 378.6 on 790 after it ended).

## Attack table

Per cent of swings and of Immolation's hits by the target's level.

| Target level | Swings |  Hit | Glancing | Miss | Dodge | Crit | Parry | Block | Immolation's hits | Missed |
| ------------ | -----: | ---: | -------: | ---: | ----: | ---: | ----: | ----: | ----------------: | -----: |
| 60           |    384 | 72.1 |      8.6 |  7.0 |   5.5 |  3.4 |   1.6 |   1.8 |             9,294 |    4.2 |
| 61           |  1,194 | 67.2 |     15.2 |  6.4 |   5.3 |  3.2 |   1.7 |   1.1 |             6,436 |    4.8 |
| 62           |    825 | 55.0 |     26.2 |  7.2 |   6.4 |  2.7 |   1.1 |   1.5 |             4,158 |    5.4 |
| 63           |  9,623 | 43.8 |     40.0 |  7.8 |   5.2 |  2.3 |   0.6 |   0.3 |            15,561 |   16.6 |

- Level 63 reads as the sim's table for a level 60 attacker with 5% crit and no hit: 8% miss, 40% glancing and 2% crit,
  and 17% of spells miss. A glancing blow deals 0.656 of a hit, where the sim's average is 0.65.
- Levels 61 and 62 show 15.2% and 26.2% glancing blows, where the sim's table gives 20% and 30%.
- The dodges at level 63 read 5.2%, where the sim's table gives 6.5%.
- Immolation never crit.

## The summon

- Demon out: in the 3 summons with a demon hitting in the 15 s before, it hits no more afterwards. Soul Link or Master
  Demonologist's effect ends at the moment of the summon in 6.
- Demonic Sacrifice: of 120 summons read from 5 minutes before to 5 minutes after, 29 show its effect up across the
  summon. None loses it at the summon.
- Inferno's hit: it still has the bonuses of the demon it replaces. One warlock's hit read 974 with the Imp, Soul Link and
  Touch of Fire up, and 748 with none of the three. Their 10%, 3% and 15% make 974.6 of 748. This is one pair of casts.
- Next demon: in 2 of 2 summons of another demon, Subjugate Demon ends at that moment.

Subjugate Demon went on 164 times over the 163 summons. How each of them ended:

| End                                             | Count |
| ----------------------------------------------- | ----: |
| Subjugate Demon ran its 5 minutes               |    24 |
| Subjugate Demon ended early and it fought on    |    33 |
| Subjugate Demon ended early and it was not seen |     1 |
| the warlock died                                |    27 |
| the Infernal died                               |    25 |
| another demon was summoned                      |     2 |
| no end logged within 5 minutes                  |    52 |

Subjugate Demon ended early with the Infernal fighting on 33 times in 343 minutes, about once every 10 minutes. The sim keeps the Infernal for all 5.

## Reports

1HN3LkngcVRwDp4A 1cn8wNqxHMYT7Ldb 1p4VMGy7atmf2kdw 2CVzjv87wd3NAFfx 2Pxd8Vk7gThw1NDf 2RrwpVLtm8JxzTXP
2TKrNPpGc1FXMfmC 2fwznWkZv1jym9Xp 3agQhZ64CfwM1cXk 3cL9HGKyPz2Y6m7h 42MNphqt3kW9YRd6 4Lt2kv6bQhpPVdBZ
4R7qnfgzKb29vYGD 61xrZczRd8nMGLtF 69ZY82qcC3vkFgHA 6BhRkafFqPdjw9QV 6cJVTFHmPb13CafL 6whXqB9vJ3jc2CVk
7CbWPYjAZKtRv1TB 7d4X8Chg2BnAKQLG 7vFCanZxArjQ9DkK 86kQvMPZWxbhapGn 8CjXDG4r2ZF7pBNz 8HrY1aXGKw7RACdV
8Z7BXxfF4ARaTcKW 8jq4PzdrFWL7MvHV 8rwkBRcZ6LVF3Thq 9XT2C4W7ZgQDGPm8 9bxmnydLMagwjcq4 9c86frpPQ1qFDk4h
9kAyJFQ7mNp38KWc 9y46MRdpTXwNBDVQ ABmw6ZqX4ay7rCkN AQ7JcvfagNr2PZjW AfMpRWYCLb7ymzNw BdN49aTmQzrqVHFy
C7Q8akz9L6qAvwyf CTJR2ByQ38bPrKYF CnK97aYrAg4TtHmv CvxGKwfMhYT4BzJZ CxbM6vKQ2GFyh3A8 D623k84qxQjfBL9M
FqrHmAyW7La31RXQ G3wbVKkzR7TH98rp G8zxHBnjaAbkDQyP H9vj2qW71yr8m6tG HTMt2V39kR4Dpa1r Jaw2TYZAvCNhyKVX
JmcB486NqGgPkRA2 K4akC1wj6WHAdgvb KPMNRXqZmLvYG1TV KpjhAw1M6CmTrYGk LbkmKN6hDVH2rcf7 LchkQyDqTfj4g6wX
M3hPn2tmFjrL9RQd M7aKWwchF8nDBACb MD2H8CdBrPNjTz6t MjArPVGqHZbK3h6k Mja6QWkc7vNh948B NGqHb7AFVJapmnrM
NQcKWRP6zZ4BmjJp NZYx4HMVF6n9zT2c NcYmV7agDqyXWrMA NtHmT364DvjYQdAa Px4qnNCpDKa2ktfr Q6JmqPNjz1wv7tdr
QGrK1n2j67bJVwvt QJWMKNtfn9aDvybj QfdFr1AXcH2Yh6tk RnmNaw6qy4JMfcV7 RrT4HzhtnDF8BpmM TBkYdtGwVN367Z2y
TLc9fxDd8nZCrMvg TNkVFMXQHRrPj4tq TVKzGNLdtbxcJqh1 TpfFAQPWg8hb7C9k TzNn8yXWZd6hMbwc WnH1Y2chZVJmp34T
WvcnmAwX9JqpYjRC XG3q7HhyCYKQBTkp Xn1F9hBHfdrZqNaQ Y249pxLyGZHawr7q Y7TqgyCaxkPWV3cj YZByFm4Xfrzbq9K6
Yr4DAhX6MPdFZ31t YxkwMCtL9mpNJGyV Z76GfW92vbR8JgNY ZNamh93qVkRPncyx aGWrTKwjAtxJygLH aYzXbQrWpL6FNxRf
b1j6gr8qyzftCpJQ bcfWRPBmZFzXJMA3 bhmJ7yfVQNLPj1Zx bj9dV3ahRZ1fP76T bmYBKx4XcGNz2f8J bnxvPYrmaGQgT7XN
cNdBJ2Yw6tR9P48Q cPwgn6BKXdTLzN1h cTk4KCYBt28LFWn3 czbJNdY8a7xDvg4w dtgMc23KbL1ZN48r dzykHQqBWX9YRjhn
fJR2bGnvV8QC37zd fNHT48ahrgZdyYCz fZTJFY7Mn8KVB36y gct9AXYBNrP8nCW2 gkwaHn4xYrJMq2VN gtTQpn6kxFaX8ABR
hmLj7xrTwDCKNQBd j7GAzCfM4QkFhtPK k4hxqnMdTYJBVbr3 kRQ7qm94yKPWT3fg m2FHP3NypnQG96dW m2FHXz6hV1MrgjQJ
m9apYLR2XAhcJNVq mNrh2yVdtf1kwKC3 mjrZ9PYb8gM4J2vG mkM9AVJTc2WBf1R6 nRp6qLk2vdKcTMWY nXp3x4tamfYCby2A
nZRBghMXAVCY7vxN naN2Q3YX6Z7CJLKr ntLdTzwQpZHYqfmR nv6Ry1Wp3dMVPrGX qH7rnWMkCRp6K3Vw qKg49djBtFapQxPT
qTcQvJz9baHXwrpA qYRgdKhF84Xp3cb9 qxRXkn21y6HQP4pt r8ZbnpXYGQ3twVF7 rGQtfABkqTFKH2Yd rLy679JqZAFGHk3C
rm2vfApWkNtC3V91 tFwrMBRjXh1CDmGc tYDFR46VN7rv18ah tjVyJBxh6kCc4wFQ v9kCKtWwm8Qr1XDM vBPxQgVj6L8r3KHz
vaMZWGCDXympLRFj w3RC9z4TcGX6KbjP w8TR2tj6YhL4xQyN wbBv7f1j4QqFAKpX wj6r2JdT731GXFBA x1z9pwkyCGbgQNKd
x7PWTgnaktbFQAMB xRWmAajnCKXkfH76 xT1cN8B6V9FLdXzk xaVzCtZLGjM7YJAc xmk2jqXthMFcdZDG xnNcKvjJ37BWGdDp
xrAdXfWPFkCZ3BTM y2PTrAnYf1VcCvLR yDJkhr3bY1B9cA48 yKTpYDhfrt8xvNgc ydMhkb6KRHNZT94P yrCkVRxQTfMwHPg9
yw71RhvLpBPHazKQ zZJ2gdTakKhjnpDF
