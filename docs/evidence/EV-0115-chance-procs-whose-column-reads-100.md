# EV-0115: Draconic Infused Emblem, Zealot Plate and Moonshadow Stave proc rates

- Claim: Draconic Infused Emblem 22268 procs 8% (the count's 7.99% [7.93, 8.05]) on each landed harmful spell hit, and
  an area spell whose damage comes in pulses (Blizzard, Consecration, Hurricane, Rain of Fire) rolls it once for each
  enemy in its area at the cast and never on a pulse, and an Arcane Missiles channel rolls it at its start and on each
  missile, and two worn copies roll once each for the one buff; Zealot Plate 274651 procs 5% on each landed melee swing taken outside its 15 s cooldown, and Moonshadow Stave
  22458 procs 1.6 times a minute on the cast time of each landed harmful spell, at least 1.5 s, while a Hurricane cast
  rolls it once for each enemy its first tick hits at about 2.7 %, which 1.6 a minute priced on 1 s gives.
- Sources: Forever dungeon reports on Warcraft Logs, listed per item below with the fights each wearer had the item on
- Game build: 1.60.1.70862, 1.60.1.70888 and 1.60.1.70938, by report date (counts per item below); hotfix state not
  recorded. No hotfix changed 1318930, 1318931, 1294666, 1294668, 1300435, 1300437 or 1300438 on these builds.
- Date: 2026-11-09 to 2026-11-14
- Pull request: #1016
- Later count: Moonshadow Stave's rate, §Count of the 2026-11-11 to 2026-11-26 reports
- Later count: Draconic Infused Emblem, §Count of the 2026-11-11 to 2026-11-30 reports
- Later count: Moonshadow Stave on a Hurricane cast, §Count of the 2026-11-18 to 2026-11-30 logs
- Later count: Draconic Infused Emblem on an Arcane Missiles channel's start, §Count of the 2026-11-11 to 2026-12-01 reports
- Later count: Draconic Infused Emblem worn twice, §Count of the 2026-12-08 logs

Find the wearers by searching 3,226 zone 3000 reports for each proc's spell ids. Combatant info gives the gear, once per
dungeon run. A wearer's fights run from the first combatant info that shows the item to the first that does not. The
proc column of every trigger reads 100, a sentinel. The tooltips contradict it ("Chance on harmful spellcast", "When
struck in combat, has a chance", "Harmful spell casts have a chance").

## Draconic Infused Emblem

- Count: §Count of the 2026-11-11 to 2026-11-30 reports
- Count, an Arcane Missiles channel's start: §Count of the 2026-11-11 to 2026-12-01 reports
- Count, two copies worn: §Count of the 2026-12-08 logs

## Zealot Plate

Reports, 40 paladins: 2HMyR6kfbWKzBhtv/1, 2bdPF6mYxvJgZXK7/1-5, 369Yv2NcqrygTpwX/1-5, 3LwjMABn6RCd1Kz8/1-2,
4YzXaGtg81WdqM2N/1-15 (two wearers), 7vacy8gRZM9CHm16/1-11, 8vJjYft73m9Chzkc/14, CF7ztDwY8pJ9KZhn/1-12,
CGF4WpJPjbhvKg9y/1-2, JFqRThp6Z4HrnBwf/1, MC2GmHchpfVkNqwD/14-47, NXMZV9xjvWpB7GtP/10-99, NgRFKH1PWzykqC9Q/12-15,
PB6zGcVNtTZrMKXb/1-6, RPFnkAX7pH6qQ2Mm/7, VCaNv2TFXx6y1dYZ/1-9, VDCA7xJ8GyNfrtcW/1, VyXwH1Wfq2bc3xZ6/1-21,
WrBf9NpqGhTcm21x/1, XxqdrnVN9DCZcL8T/1-9, bP6qxJTBpdHf47MA/1-4, fAThJd7KGmX3Pkcg/1-2, fXyK8kCNdGxtQ67c/1-2,
g6JdFkQKfR7YyP9B/1-3, gBDMLv8J1K7nqkpd/10-70 (two wearers), gJtby1TP3nmA2DFp/1-29, hR6pzT1HkaLym2nd/1-2,
rBWb9Nyt4YpPFGH7/1-23, rDJL7nqX1VZHm9zk/1-8, rtQwP64YL7GqR1Hf/1-12, tY2jp7cVGaQx8nDw/1-9, wJtPdpxFGQCM9f3c/1-2,
wa9fNCxj8JZLMDcq/5-7, x378BTAPqhCJryVW/2-12, xWKHB8qbYAcgJVRn/1-6, xbfy4DQZ6PWCFXYr/1-10, ymcTt8vprBnJFC9H/1-23,
zptFCDJMLT7QGxvK/1-3. Builds: 70862 (5 reports), 70888 (8), 70938 (25).

Count each mana gain of 1294666 as a proc. Take as the denominator the landed auto swings taken (hit, crit, block,
glancing, crushing). Count only those at least 15 s after the wearer's last proc. Leave mob melee specials taken out of
the denominator, while their procs stay in. So the rate is a little high.

| Procs | Landed melee swings taken outside the cooldown | All landed melee swings taken | Rate        |
| ----: | ---------------------------------------------: | ----------------------------: | ----------- |
| 1,661 |                                         31,232 |                        51,802 | 5.3% ± 0.2% |

The shortest gap between two procs of one wearer is 14.97 s, so the row's 15 s cooldown holds.

## Moonshadow Stave

- Count: §Count of the 2026-11-11 to 2026-11-26 reports
- Count, a Hurricane cast: §Count of the 2026-11-18 to 2026-11-30 logs

Reports, 10 druids: 24kgnZAXbKTW89x6/1-2, 7cpTkjaFB3mz6VgM/272-492, VqZ38vXydB7gn1J9/1-5, WKgT9mPJHnYa14Zy/1,
cvRTFb1qhGBKNkCD/1-24, f36RaB12wyDcTCGY/1-3, hCfYgdqVk7QDRZGN/1-3, rPpHYfq3tNnwJRMd/5-19, x3njCmpkVYf7WDgh/1-39,
z1kHPnyGtX7g4QqC/3. Builds: 70888 (4 reports), 70938 (6).

Count each hit of 1300437 (Shadow) or 1300438 (Arcane) as a proc, 359 in all. Of them, 165 are Shadow and 194 Arcane, an
even split within chance (z = −1.5). Both are projectiles, so a proc lands one flight after the spell that rolled it.
Match each to its spell by target and Wrath's flight time to that target. The logs carry no positions. Cut the two
wearer windows that end in long stretches with no proc at their last proc. The stretches hold 959 and 487 casts.

The chance is procs per minute times the cast time of the launching cast, at least 1.5 s, divided by 60. It is rolled
when a harmful spell lands on a target. The rate is in §Count of the 2026-11-11 to 2026-11-26 reports.

Nothing else rolls it:

- Hurricane ticks: 0 of 16,615.
- Damage over time ticks: 0.7 of 10,625.
- Misses and resists: 0 of 159.
- Helpful casts: 0 of 3,103.
- Thorns and melee: 0 of 1,122.

A Hurricane cast rolls it once for each enemy until one procs,
at the chance §Count of the 2026-11-18 to 2026-11-30 logs gives. 18 procs stay unmatched.

## Count of the 2026-11-11 to 2026-11-26 reports

- Sources: Warcraft Logs (forever.warcraftlogs.com, zone 3000), every wearer stream of Moonshadow Stave, listed below
  with the fights each wearer had it on; 387 reports, 390 wearers, all druids
- Game build: 1.60.1.70888 to 1.60.1.71139 by report date (70938 from 2026-11-13 01:36 UTC, 70959 from 2026-11-17 15:19
  UTC, 71037 from 2026-11-20 18:23 UTC, 71091 from 2026-11-24 15:21 UTC in the US and 2026-11-25 02:19 UTC in the EU,
  71139 by 2026-11-25 22:38 UTC; its rollout time is not recorded). Reports per build: 70888 4, 70938 51, 70959 87,
  71037 160, 71091 68, 71091 or 71139 17; 235 start after hotfix push 114313 (2026-11-20 23:47 UTC). The hotfix each
  player ran is not recorded
- Date: 2026-11-11 to 2026-11-26
- Pull request: #1253

Run EV-0219's method (§Method there):

- Roll groups of the wearer's landings within the row's 10 ms cooldown.
- Leave killing blows and moved Devouring Plague applies out.
- Drop duplicate runs (11).
- Cut each wearer's last stretch with no proc where 8 or more were due (12,858 groups).

Both bolts fly at 20 yards a second. So a group procs when a bolt lands on one of its targets at most a travel window
after it. The window decides how many procs from other rolls (Hurricane casts) fall in by chance. Kindling Stave's druid
wearers, whose proc lands at once, put that share at 0.3 % of procs for a 1.6 s window. They put it at 1.5 % for 2 s.

172,929 groups, 167,374 of them single target. Hurricane's cast and ticks are no roll here.

| Window | Procs | Procs per minute on cast time | Flat chance, log-likelihood against it |
| -----: | ----: | ----------------------------- | -------------------------------------- |
|  1.6 s | 8,131 | 1.5827 (95 %: 1.550–1.615)    | 4.50 %, 254.4 lower                    |
|  2.0 s | 8,395 | 1.6340 (1.605–1.665)          | 4.65 %, 251.1 lower                    |

With the chance share taken out the rate is 1.58 to 1.62 a minute, which rounds to 1.6 at the nearest 0.05.

Reports: cvRTFb1qhGBKNkCD/1-24, p4R6gacHrbwtZPh1/1-4, hCfYgdqVk7QDRZGN/1-3, WKgT9mPJHnYa14Zy/1, f36RaB12wyDcTCGY/1-3,
rPpHYfq3tNnwJRMd/5-19, NXMZV9xjvWpB7GtP/103-123, 7cpTkjaFB3mz6VgM/272-492, 24kgnZAXbKTW89x6/1-2,
VqZ38vXydB7gn1J9/1-5, 7rGZbTJtpAqnBh2Y/1-11, z6LMfrpbwhyVCAJK/12-21, 8YR7TpW4qXbnMKfh/1-3, 2Z4G3r9pfqJtCM6W/7-17,
WrBH1KZxJvVP8hQk/1-2, Lpr76Vd3DbKWZqnh/3, bcp2G1PHy3KWNM9D/1-11, Wv4QYA6C7antxKXr/1, 7fy93LdcwQhvF2gP/1-9,
HKY8mdFptfNkDgwb/1-3, qcdyZAr2ganDtxNW/1-44, qVkdG2t67FhNgw3A/1-14, GRnMHmK69BXfWVTj/2-4, YwhQtdMbNARyqL6B/1-5,
4f2ygdYCzFAvqc6K/16-18, Hxy4dFY3qfXWZ9Bp/1-11, tW38cgRn6b2kr4dJ/1-11, fz2HQxXk96ywVYv7/1-8, aHKFrZvJgBypW24m/1,
cMx7Ny2q4RrFXJzg/1-7, 7cpmjq6DTBNLwFhG/2-7, HkfzanMQcVptAB19/1-3, kJ3WdhMLqv7K2Nyf/1-3, PYQf86cTrZ1GjdKx/1-3,
1z6PXMGdQBDvrCqx/1-2, rfg8k3Nw1P7TAHx6/1-3, P6GLNM3n27dtcYJD/1-38, Qr9PmCnptRWMjN7k/27-31, KCYXdTfNgGHczbLw/1-6,
zHWaxXt4jyCNnk6m/1-6, tkPZYqTRgCyWG3jM/22-23, VtkPTAqxCv1X8cJ3/1-5, j7xyJdLXHZNA6PQg/1-4, x9v27CNzhRgMkXG6/3-8,
ykz7Bdp9avqbAjRV/14-21, pqVHWtXCYvdc8y1B/1-2, ZcFKV7tLHbDR4qJB/1-13, JBxW16RqGXMPYH3d/10-13, C2xQXzmFg6P1Vaq7/1-4,
rDYW2wpQ4bBncAy1/1-12, XQNa9CdV317rygRt/1-5, zVAHZcQtTdbhMfLN/1-8, 4pynYMkBdVgRDvKH/1-10, ChNdrnFtXcqfvwBJ/1,
rfz4pR6mx1w9JWKA/6-7, H2Zg1jRm93PpTqK4/1-3, PLc9fmwZdkzRgYnT/1, HNtn34KXCMyDrQJj/1-2, LJzACmpf3F9cTrXN/1-2,
hHwbja8rcN6Lx4Qy/1-3, GFBCh3VZH7TmAkL4/2-3, bkm7pBz4N9JtC23L/1-4, P8YxXZwmqfzyCMtd/14-15, dK7tvz3P8qGaCN1H/1-13,
NjR4CYAZ1bcXtK38/1-29, fCB4wQt3NWm6k8M9/5-7, MqJFdTLDaVH9yWj7/34-37, G7X1CkT8z6PrfjWM/4-871, HRYM8C3jxmPGdbf2/20-64,
QNfaZ9MTnWpFrqb4/4-199, pMgWD6Yhm1Zvr8nw/1-10, vnKj7bWLgwJqm3dP/10, ZaPqVJn1bQ894pxT/5-52, dzgfcTtLA1v7jDZ9/15,
2kNtTqKPAf81CVx6/1, 9z4Xc8LHDWjtA2np/1-28, 8xMAnXgVpP9KbW4L/1, CA9rN6hjpPHFdMvB/4-5, pkQtTVjwCzv7H3AD/1-15,
tMxXdgvhQL8ZNP2b/1, 2tCNaTJf49KWyVLk/1-16, qa8wcv4jLYZpGARK/3-4, ZRhnvMANGJDy1kBj/1, 2CRfAV31QPXNw78G/1-4,
bVACzhMqpGfjPyY2/26-41, tj8NzJTyBFcH7kmq/1-2, vpq9gA6dfFB1CJjr/1-3, Tx7MPH9f8Ga6hdrF/4-20, 73xcRhZpPmNvC6fw/1-4,
rWcKvP3Y64tVDBxw/1-4, MPzHZF4RcJfrTahx/1-40, yfN361HMZk4vp2hm/8-11, GM97YvP1hdgx8akn/1-2, KdQtvTWfGpD97NMc/1,
J2ThDq8RCPKNZdrB/1-11, pt9DBx2nCKPMdvLz/4-6, vmyLhM9Pp6gQRrWK/4-6, rQ2bTtw8fHyRNGj4/1, DMdzh7YqFjg3BrV1/1-17,
rfvtaC13gNqRx4Az/1-3, mJxTr8d2FkKzNZB6/1-3, 6CbKfDBm78nhyLjJ/1, BdVWNAypw8kT1Rfn/1-2, t3g6TX91AGmz8yhr/1-3,
GXmjgzxb2hwqtW9J/1-2, D2nQcj6wFbmBgVyJ/1-40, mGc7gWtYbk6n2N4d/1-2, pnGKFx1vL82VWPy3/1, G9WjCtnrDK3hdZRf/1-8,
GXrPqfDM2ptbandg/1-10, Fc2YBt34nCHRr7Gd/1-32, 1Y2XNrVgGfKvpWMj/1, P3ZHAvVJTq8NBmFc/1, mW2TtC9YqHZz3vpn/1-2,
GcrpRyMfx7bqd3g2/1, 2TytDnRqwPXHa3gJ/1-3, h3ckbw9ZCRKnXL6g/1-3, bgVLFd2wKGTW9AP8/1, zPKMcn8JN9GkT7vh/1-7,
VRDxkwdmjzZrbCtQ/1-4, Ypx8qtdwyNfHam9z/1, 8FAmTNqRVLb7zgH3/1, vYjL3q712CyTGkQh/1-2, 71vkdgjap6CMJ2xL/1-3,
QrFmNx7k6DnwAHbj/1, 2JryaLXZKA9qGFcP/1, 6fXVrbgKR9P7DmaB/1-2, VW6NT73MXFw8r4CQ/8, LNbjwpJhRTZzGP3C/8,
Ajwk2cLmXKpt6Gfr/1, hBTn9D2CbwGNPfLq/1, r29YVtq7mkfNZBcF/1-2, ztyQjYFA8BT914fC/7-12, ZmCAR8bDny9kpKJ6/1,
63QrzvTALnZKgx7Y/1, DW4wrpGfc6Xzkt71/1-5, jJca4GYpvxmbWR13/1-7, hFmCtf4KAvdrP21X/1-8, GxgMyQYRHX7f1cFT/1-12,
W74wN6fJq2kybTjK/1-4, x1QpJTH2aDZLnq9h/1-6, 6CGNvtpXkVn3bxFT/1, 81MthAknL32HWKpq/6, 9QKHCPLay1fMvtpc/1-8,
39jqBFgQcwzJ6Z4K/1, aVA6R2pvy37rYZdt/1-2, mAwJybNRMq24VFBg/4, XLcKwVBC2DjfgrkP/2, QwCaA91PD3npqrFB/1-3,
ynmaFdBVKq8WXQAT/4-25, 68HNbmvFWk971wr2/1-8, PWzkYdMm9qxw3gaC/3-6, FwGCgx3YAcNnrjBL/3, hMKNVdYbX483ZvHw/1-19,
Bhm1dHcrJtR38MDL/1-2, By24Afp8wQZn3aTJ/1, K46NXazBqL2pMVcw/1-2, pBFcvGPyjmAXg41Q/4, FYKRbLxDcjVBa3WN/1-2,
TWH3vYBFCaAQND6p/2-3, Wc61XyHwnvRqZgJk/1-6, Vxj68RbmkJh9TcZX/1-8, FcxyC1BM7NKwf3DA/32-66, CH7XKxqGjwTbp4LJ/1,
14kfqVMz8TCpwmb7/2-3, Jc6AGf2bhLyqWRFj/1-4, n2HkhcYFrLK1tfZj/1-2, Z26yqvgBtjbHMPLQ/3, KA9GJXfvPqdZ7Btg/1-3,
AB9mrk6C8vathbVH/44-47, BqrLfbNgtGDTcAhk/1, aP6J2RH1jNfLZmA7/1-2, gWVp64hkqHdCP72b/1, VGzkZ8tdYFRwfX2n/1-6,
XtGMhqwAx9FanKLH/1-3, kcP9CaWv4p7KANFg/1-3, 89nh47QpfkMcRFa3/1, bFtqNmQg7wMLDA4W/1, DjLHGMgcNWY3ztCk/1-3,
HnC4whkxKqjL9mDy/1-2, q1X6Y3NrvTHRVa7Q/1-5, Y96q1TVjdmtDrL3a/1, APkrd31L79hQDjKb/9, DKhtLa2GqWFxfgnT/5-61,
vMgWz38rpDHmV9N1/1, JFZ1yXwVfNpPjvmg/1-2, pagXmwN7J96DF8hf/1-6, JP2vpcFz6bT8139k/1, NDXJYCGbQpqP9gVT/1-2,
tAqaDFBJ4HcLjdmk/1, qz21yTxvc4D7ZfAp/1, vCj4BFZmhx8dX1kA/1-2, tJP39ak7znBAYbwy/1, G18qvyXC9hgWKzTk/1-2,
rBbd4Q6qf3n19pYz/1-9, VjFXGq16923cYgAw/1-2, hxfCGZaDKvFyp72L/1, djc34BfAbG1rPgwv/1-9, aMJztGwK4rjvnPTN/8-43,
h63kRLJvgWztFfwX/1, T9Vjh2FWfNAxXb1J/1, QvW6VCHNcMrDFpXG/1-5, yVHK8nBdjZ6DxNMc/1, rW9hYmCpqXV4dA8B/1-2,
BDvPhzna6WN3Xgwr/1, PkVG6NDnLRFqhMzp/1-4, 3phFAzQPtmKgGYM7/1-2, NA7RJtkWGCFjXPYM/1, NVWhRCpkt9dP3JjH/1-9,
b6N4mkqYvLMdQBgD/1, ZVbRyxhG67kTYaPQ/1, vDmfBHPRT72y48CF/1, L78RzW6DBnqMJaC2/1-5, mbMkayH1FDqTQ3dr/1,
TM3ZzXkJ8qjCfYG4/1-6, yPLkwGYbDW37QXhK/6, hR7dDX6bPtwrWjf8/2-6, kYhH4d13pTFMLGBX/2-7, z2wZ3q9hpMnbxfWK/8-37,
Gd1bXFkygt2zwWaT/7-37, rvYCKmDXywQhfd1c/2-3, wHCkq6KnMDAL98mY/1-4, fpCPTBkQ4hJajzdM/11-49, ADxF6TNdhRb2amJZ/1,
Ztd2myTWRM8BYNQ1/1-7, bGgTqRaf2KY7hxLc/1-2, a7BgwJZv8VhRkYL1/1-3, wzayHVhr31LFQX7G/1, 9FAvgmy4fdCq2kMG/1-2,
dF3zbWfawRkZ2j6K/6-31, xrz2mpQYjDFL1yw8/1-6, wyA68kvKN7JqtgnX/1-2, jgvLQ34zd6mRkWaN/1-2, pcYnzMbDGkBTKgAW/2,
GtkKwPqHpBvXW7Rn/1-2, jm8GyZvRWAh3MQrK/1-3, 6prM1FBVKTgARmhL/1-4, Tk7cRZy6VQnD9hgd/1, 4gKrbypjJNta2Qzk/1,
fvAcGJ68rRPtmaZV/1-2, HM6cX2C4Kzh1frTk/1-4, vJAZWG1Cpahrmw9x/1-3, MyDhB6YA1VN4gTKz/1-4, 6yTMhGQPFN7mtLcV/1-3,
ZhyVJcb2v1zaLx3j/50, JbGTYWDxQyvFk9N6/4, vM6kRdNBmZYA3XrV/3, wTpN2bMCjdWyA4Jg/5-34, A2GQnyktwCM6xd8T/4,
X7APq6bphFMGT1Df/1-2, T3a8ZkW2dJ6jrMvN/1-6, gc3TvPVDFGYdkRNJ/15-52, PxKcfCHMgDZpbmqt/4-6, tZY2KRFTGfyh9WMV/1-2,
B1WXm7QGV4hdHLbK/4-31, 4v9LbMyPzRrtVdkW/1, haAMFPjKd3xvNpJr/1-3, YmTFGMK1dg7XBz32/1, Vvhkgc1rpfDFjLZX/1-9,
zy4ZAcxwaNPpkvgV/1-8, RWjNGhpVvJ36c74n/1-3, Tvyd137VtK8BrMQh/1-3, pwLcrnZ4FAYKRPq7/1-5, f6D78m2LpWv3bzgy/1-2,
AJZQMFgTGxnmkV1f/1, X7BT9Nph1tkdW4y6/35-41, Y7LzFwD98HmQNkBP/2, c48NByWfP2dMqmw3/3-4, 9WNwMp4QmchzHCk2/1,
hw42mCHpj7RAYXFa/1, tnxkwz6W8XKNfJB9/1-2, MfkWdwPAKVapznJ8/1, rdqgPfC7bwTyaWkp/8-78, z4Vm2hMCap9GNj8Q/8-78,
vFRJLdmpCQg3W49w/1-2, K1LZ6RcbPfztrdaY/1-4, PBV16XqGDnyvFYhp/1, hDjwH4fJPmNLpg72/2-3, RT1Nz9qP7b3LJdW6/2,
HavT3JbWpZQPgfLX/8, br4AMRdq1Wv7jpcB/3, vpmnQy1gjYD89JtB/1-12, YvZ3CGFnzPk4rJhV/1, gv9V6Ty1Qa3MBZW7/1-36,
TYA4L2zgKCtpq7cH/1, 2MvKXxZr8DjAmbqB/1-3, Pk2mFQLyAvxRXVcb/2-3, YTyBWAPjJVN9gmMF/1-13, pmM1KxRgVAd7XN2z/1-5,
KCvH3NFzqB6GdcWA/2, FrpBcP9M7mNYb2tf/1-3, PTzGK7Nma3DZ2W1q/1-2, 61ptfZJvWymL8QMT/1-24, 91NQzDJrYFGXy2Rm/4-14,
Tnpc1hvJZ84RybWC/1-2, qA8cmDH7P26J4QgY/1-2, mhMHaCzj1WvBtVw8/1-4, w6tWcJKGLqXrYgkx/1-2, HwgJBXfYM3L7VQtF/1-2,
n2FYaQD1gcMWfhNJ/1-5, 2qXQFf7pdaVvbJKN/1, Bt2mX4Gbk1rTvcDh/1-2, pWG3KqtARD7Jcdj8/4, AdncDbNmRQqKfFyP/1-15,
VC1fp3AbtknZ2w8K/1, kXtwmgzJ8hT4rK7d/5, mYT1dtFbhAMZBVW2/38-79, crbyqkzwnQCJRhDB/1-9, ZWdf9LAB3hc1RwQ4/1-2,
c9NXwA7mMbCL1ZJD/1-14, 4JFQAPcmTD1kfBR8/1-7, P1xTA3jMXHybdLNp/1-8, waN34KDtpkBgcX1h/1-8, nXN3vw2hyj6TLRPt/2-6,
8PWpYzaDMxwHN2QB/1-49, TCWgZG1HRthpncPY/2-5, h9txYKraHwfn26MB/2-6, N2vLpDafkjbmZzgq/2-5, fvbt6kJpyazFXK1n/1,
dLWzb32mAyh1TV6H/1-2, TRDHw9q17a3dPBmg/2, TyGawFf7MhLnB3Dv/2-7, 4ncxK1HmgCj63z8T/1-2, znBtTYGHyCgfWcQk/1-8,
wtGDFX91YWm8Q6KA/1-2, 7XRjxY6wkPbpBzrv/1, CkAWbp9gYdJwMQTn/1, kL1g29NH7MhXvBRQ/2-8, gZM2vjAfpdt3YwKk/1-4,
2ZK3wq1d7MWmvbhC/2-5, F8PLBprjC1xdztQG/2-3, cyWDrPwkJg8Y1bHv/2-7, pwkhWHQqRm8CGX6T/1-2, Kdw6P2fQYBnNcFaq/1-2,
v1qh7nCdNw8QH4Gp/1-6, vWd9mxRDpAcHZtwj/16, 9K8tJGrwBM3ZyVAC/2-3, xYvZt3LdKCwz8H7T/1-3, DV89ATQcFdKCMn1b/2-7,
yjQ4JrR9bXZ1aWPk/1, D8yCPRqt7XYmQjaA/2, HxJqMcGwYX29NArF/1-2, nzYCARkVHK7wM4P1/2-3, rVhy4TwgCX9jMQ7k/1-10,
xfQF29BkGTtjdRKh/1, 7ZwQdyLpNbRv6FDh/1, zFJDqtGyHZA9r7kj/2, TC7kgcFh1bvwPKYW/1-4, CcrfYL4k3pqnmy91/1-2,
k9VyMhnXLHBWdv4p/1-7, RjVpx4YM28XhWBm9/1, rNbmdgnBLkGqfVhW/2-4, z9nW86RpNLYZH2PC/1-2, LwNngyc6DQJKPt3G/2-3,
mM3Rt6wFcrBWxXkZ/1-16, tQ1ymLaFbAT8c6KV/1, 62rZKVMxLzk7aRyq/1, nmAGgfbYwTxcZ6B8/1, QkpdWYBFLyxbT8GM/1,
qGh6RTyPrtdZcvDX/8-23, v6bGnfAjX8DB9War/2, vpRD61MkQH2gPGJK/1-4, MTymYDhkzBbL1pnx/1, DypVQXYBwH6nfJah/1,
4hy92m31Jk7n6M8t/1, CbmhaRgpvDHNX4fA/1-11, 4rxZTmvWzyVaFYnw/2-3, wdp12RVFzXbD7yBA/1-6, cbxZvP84732hY6BL/1-13,
7NFWphAPYz3g9CJv/1, CT8QKw4ALXHRZmn3/1, VjXcwFDWzP9nQCJL/4, KH6hZQJz7YR4tNjm/11-12, kP7FWR6LpgVdJ1rB/1,
yHDbQJwLVzpqW1fn/1-5, Whwg8QmTVK1JNXac/1, 8naXPAcmwJMZzWYN/1-4, 3DjRbB6Z8w7kmghq/1, zbJQ28WLdkFt9D1G/2-7,
akbvGwcL21ZAhCjf/2, r2HNVk7QDGvXqKTn/1, ZcC6xT3QhDgrHdKL/1-2, MDmqgxJC689cwQdf/1, 9CgtkpAYqGjxP34Q/3,
H8hLvnkbazAcB16Y/1-2, yP8V12WGtDpjdcA4/1-5, BYaWg2t341pDvFTj/1-2

## Count of the 2026-11-11 to 2026-11-30 reports

- Sources: Warcraft Logs (forever.warcraftlogs.com, zone 3000), the streams of 3,163 wearers in 2,704 reports (1,097
  mages, 743 warlocks, 527 paladins, 309 priests, 273 druids, 214 shamans), too many to list; for Touch of the Grave the
  streams of the 1,562 paladins that show it in the 2026-11-11 to 2026-11-27 reports
- Game build: 1.60.1.70888 to 1.60.1.71139 by report date (70938 from 2026-11-13 01:36 UTC, 70959 from 2026-11-17 15:19
  UTC, 71037 from 2026-11-20 18:23, 71091 from 2026-11-24 15:21, 71139 from 2026-11-25 19:14). Reports per build: 70888
  2, 70938 53, 70959 205, 71037 502, 71091 222, 71139 1,720. The hotfix each player ran is not recorded; the 2,022
  reports from 2026-11-24 01:00 UTC on, after the 2026-11-23 hotfix, read inside every class's interval below
- Date: 2026-11-11 to 2026-11-30
- Pull request: #1268, #1318

Count only the fights whose combatant info shows the emblem, and a run logged in two reports once. A proc is an
apply or refresh of 1318930. A landing is a damage event that is no tick, or a debuff apply or refresh. It is of a spell
with the magic defense type on an enemy. Count one landing per spell and target within 5 ms. A landing is lone with no
other landing of the wearer within 60 ms. It has a proc when one logs from 20 ms before to 40 ms after it. Take the rate
on the lone landings of spells the wearer has a cast of. That leaves out item and talent procs (Fiery Weapon, Shadow
Weaving).

| Class   | Lone landings of cast spells | Rate [95%]         | Direct hits | Debuff applies | Debuff refreshes |
| ------- | ---------------------------: | ------------------ | ----------: | -------------: | ---------------: |
| Mage    |             27,616 / 331,263 | 8.34% [8.24, 8.43] |       8.20% |          9.03% |           10.99% |
| Druid   |               6,359 / 77,718 | 8.18% [7.99, 8.38] |       8.76% |          7.36% |            6.06% |
| Shaman  |               3,876 / 47,752 | 8.12% [7.88, 8.37] |       8.13% |          6.23% |                  |
| Paladin |                 966 / 12,739 | 7.58% [7.14, 8.06] |       7.80% |          7.30% |                  |
| Warlock |             17,922 / 237,144 | 7.56% [7.45, 7.66] |       9.56% |          7.31% |            7.02% |
| Priest  |               2,023 / 29,038 | 6.97% [6.68, 7.27] |       6.57% |          7.00% |            8.40% |
| All     |             58,762 / 735,654 | 7.99% [7.93, 8.05] |             |                |                  |

The classes read from 6.97% (priest) to 8.34% (mage). Debuff-only landings read about 7.3% in every class with enough
of them but the mage. The warlocks' 197,798 read 7.31% [7.19, 7.42], and the mage's 13,603 applies read 9.03% [8.56,
9.53]. Direct hits read from 6.57% (priest) to 9.56% (warlock). A few spells read well above 8% on lone hits:

- Frostbolt 10.8% (1,864 of 17,180).
- Starfire 11.2% (2,102 of 18,746).
- Arcane Wrath 13.8% (2,869 of 20,716).

Their crits read like their other hits (in `diag_1127.py`, whose lone window ignores the landings of the eight spells it
watches):

- Frostbolt crits, with no debuff apply beside them: 12.1% of 4,106 against 10.4% of 15,565 other hits.
- Frostbolt crits, with a debuff apply beside them: 11.1% of 3,854 against 11.9% of 13,205.
- Starfire 11.5% against 11.1%.
- Arcane Wrath 14.6% against 13.6%.

This count does not explain the three.

A spell fired as a proc never rolls it: Hellfire Effect 0 of 3,713 lone hits. Each Arcane Missiles missile rolls on its
own, 10,032 of 130,457 lone missiles (7.7%). The procs come after its landing, not its cast: 5 within 60 ms of 126,379
missile casts. Most hardcasts read like instants (Arcane Blast 7.3%, Wrath 6.9%, Shadow Bolt 9.4%, Lightning
Bolt 8.6%, against Fire Blast 7.3% and Earth Shock 7.5%).

Every harmful warlock spell rolls once where it lands, by its hit or by its debuff. A channel or damage over time rolls
at its apply and never on a tick. The applies read:

- Corruption 7.4% of 49,406 lone applies.
- Curse of Agony 7.3% of 46,740.
- Siphon Life 7.5% of 17,768.
- Immolate 7.2% of 9,679 (its direct hit lands with the apply and is one roll with it).
- Wrack 7.4% of 36,696.
- Drain Soul 7.6% of 3,523.
- Drain Life 7.7% of 1,924.
- Curse of the Elements 7.2% of 12,140.
- Curse of Recklessness 7.5% of 1,569.
- Curse of Tongues 8.3% of 1,169.
- Fear 8.8% of 137.
- Banish 6.7% of 119.

The direct hits read:

- Shadow Bolt 9.4% of 15,083.
- Incinerate 8.8% of 5,076.
- Soul Fire 11.6% of 2,290.
- Conflagrate 7.5% of 559.
- Death Coil 6.9% of 1,264.

Searing Pain logs its Demonic Brand apply or refresh within 20 ms of its hit, so the lone window above leaves it
out. Count it with that Brand landing as one landing (`sp_rate_1130.py`). It procs 6.92% [6.67, 7.18] of 38,757 lone
hits, one roll for the pair. Hellfire rolls nothing: its cast 0 of 13,378 and its Hellfire Effect hits, which are a
spell fired as a proc, 0 of 3,713. Shadowburn's debuff reads 3.9% of 1,917 applies, which this count does not explain.

An area spell whose damage comes in pulses rolls the emblem at its cast, once for each enemy in its area. The procs log
with the cast. The chance a cast procs rises with the enemies its first pulse hits as 1 − 0.92ⁿ. Its pulses never roll:
Blizzard 0 of 8,025 lone pulses, Hurricane 0 of 4,340, Rain of Fire 0 of 1,426 and Consecration 14 of 72,882.

| Enemies the first pulse hits | Blizzard casts, procced | Consecration | Hurricane    | Rain of Fire | 1 − 0.92ⁿ |
| ---------------------------: | ----------------------- | ------------ | ------------ | ------------ | --------: |
|                            1 | 2,113, 16.4%            | 3,842, 7.1%  | 459, 18.5%   | 811, 20.5%   |      8.0% |
|                            2 | 2,974, 17.0%            | 3,034, 14.0% | 573, 14.7%   | 667, 16.9%   |     15.4% |
|                            3 | 5,953, 21.6%            | 2,981, 20.1% | 1,190, 20.0% | 1,058, 21.3% |     22.1% |
|                            4 | 6,275, 27.1%            | 2,593, 24.6% | 1,397, 26.7% | 1,225, 25.2% |     28.4% |
|                            5 | 2,785, 32.4%            | 1,054, 30.6% | 687, 30.4%   | 673, 35.1%   |     34.1% |
|                    6 or more | 3,097, 42.4%            | 1,113, 42.7% | 999, 43.5%   | 1,220, 44.5% |     39.4% |

The first pulse lands up to 3.5 s after the cast. Take its enemies as those it hits within 300 ms. Count a cast only
with no other landing of the wearer from 60 ms before it to 1.2 s after. The channels read high on one enemy, which
enemies entering the area after the first pulse would give. Consecration reads a little under 1 − 0.92ⁿ at one to five
enemies (24.6% of 2,593 casts against 28.4% at four). Flamestrike, with a direct hit as well, reads above one roll for
each enemy (63.0% of 362 casts on 6 or more enemies).

Consecration's cast never sets off Touch of the Grave. There are 0 drains in the 50 ms after 49,856 lone casts on one to
six or more enemies. Against that, 74,887 drains come after 952,079 landed white swings (7.87%) of the same paladins.
Count a cast here only when the paladin has no other damage, heal or cast around it. The span runs from 60 ms before it
to 900 ms after.

Scripts and output, in `forever-draconic-emblem`:

- `emblem_1127.py` (`out_1130.txt`, and `out_1130_posthotfix.txt` with the reports from 2026-11-24 01:00 UTC on)
- `emblem_1130_all.py`, which lists every ability (`out_1130_all.txt`)
- `sp_rate_1130.py`
- `area_1127.py` (`area_out_1130.txt`)
- `diag_1127.py` (`diag_1130_out.txt`)
- `src_1127.py`, which names the event logged before each proc

In `forever-consecration-cast-1127`: `cast.py` (`cast_out.txt`).

## Count of the 2026-11-18 to 2026-11-30 logs

- Sources: combat log, druid, Balance, level 60, 2026-11-18 to 2026-11-21 (the first set); combat log, a second druid,
  Balance and Restoration, levels 57–60, 2026-11-24 to 2026-11-30 (the second set); the Hurricane casts of each with
  the bolts that follow them
- Game build: the first set 1.60.1.70959 (953 casts) and 1.60.1.71037 (144 casts); the second set 1.60.1.71037,
  1.60.1.71091 from the 2026-11-25 08:11 log on and 1.60.1.71139 from the 2026-11-26 08:49 log on (the logs' local
  time); hotfix state of the first set not recorded; in the second set no rule moved across the hotfix pushes in the
  window
- Date: 2026-11-18 to 2026-11-30
- Pull request: #1316

A Hurricane cast's enemies are the units its first tick hits. In the first set, match each bolt to the
latest landed cast of the wearer on its target within 3 s before it. 965 of 1,097 casts have first-tick enemies, and 108
of them a bolt. In the second set, count a cast as procced when a bolt lands on any enemy 0 to 1.5 s after it. 103
casts, 16 with a bolt. No cast of the first set procced it twice.

| Enemies the first tick hits | Casts | Procced     |
| --------------------------: | ----: | ----------- |
|                           1 |    15 | 2 (13 %)    |
|                           2 |    81 | 7 (8.6 %)   |
|                           3 |   277 | 21 (7.6 %)  |
|                      4 to 5 |   436 | 51 (11.7 %) |
|                   6 or more |   259 | 43 (16.6 %) |

The share rises with the enemies. It rises less than at one roll for each enemy at the chance of an instant on 1.5 s
(4.0 %). That model expects 72 procs at four or five enemies and 64 at six or more. One roll for each enemy fits:

| Count                                                                                 | Chance for each enemy, 95 %                         |
| ------------------------------------------------------------------------------------- | --------------------------------------------------- |
| First set, 965 casts                                                                  | 2.6 % [2.15, 3.1]                                   |
| Second set, 103 casts                                                                 | 2.9 % [1.8, 4.5]                                    |
| Second set, the 83 with no other landing of the wearer from 3 s before to 1.5 s after | 2.6 % [1.4, 4.3]                                    |
| Both sets                                                                             | about 2.75 %, misfit P 0.08 (one roll a cast: 0.02) |

1.6 a minute priced on 1 s is 2.67 % for each enemy.

## Count of the 2026-11-11 to 2026-12-01 reports

- Count: Draconic Infused Emblem on an Arcane Missiles channel's start
- Sources: Warcraft Logs (forever.warcraftlogs.com, zone 3000), the streams of the 849 mage wearers with a lone channel
  start, in 818 reports, too many to list
- Game build: 1.60.1.70938 to 1.60.1.71139 by report date, with the date each build went live in EV-0243; the hotfix
  each player ran is not recorded
- Date: 2026-11-15 to 2026-12-01
- Pull request: #1368

Run EV-0025's §Count of the 2026-11-11 to 2026-12-01 reports. A proc is an apply or refresh of 1318930 on the wearer.

| Roll          | Counted                                                      | Procs         | Rate             |
| ------------- | ------------------------------------------------------------ | ------------- | ---------------- |
| Channel start | 11,178 lone starts: 1,400 plain, 9,778 under Missile Barrage | 839: 114, 725 | 7.5%: 8.1%, 7.4% |

114 of the start procs log within 30 ms of a plain channel's start and 692 of a Missile Barrage channel's. The
reports before 2026-11-23 read 7.2% (113 of 1,568) and those after it 7.6% (726 of 9,610).

## Count of the 2026-12-08 logs

- Count: Draconic Infused Emblem worn once and worn twice
- Sources: combat log, paladin, Protection, level 60, 2026-12-08, two dungeon sessions: one with one emblem in its
  combatant info (5 of them), one with two (7 of them)
- Game build: 1.60.1 (the log header states no build number); hotfix state not recorded
- Date: 2026-12-08
- Pull request: #PRNUM

A proc is an apply or refresh of 1318930 on the wearer. Count each Consecration cast that applies its debuff to at least
one enemy within 60 ms, and take as its enemies those debuffs. A cast procced it when a proc logs from 20 ms before to
100 ms after it. Each enemy is one roll at 8% for each copy, so a cast with k enemies procs at 1 − 0.92^k with one copy
and 1 − 0.92^(2k) with two.

| Copies worn | Casts | Procced | Expected at 1 − 0.92^k | Expected at 1 − 0.92^(2k) |
| ----------: | ----: | ------: | ---------------------: | ------------------------: |
|           1 |   152 |      31 |                   32.0 |                      55.3 |
|           2 |   222 |      81 |                   44.0 |                      76.3 |

- Judgement casts proc it 5.5% of the time with one copy (9 of 165) and 11.8% with two (24 of 203).
- Buff 1318930: no apply logs while it is up in either session. When both copies proc on one hit, the second logs as a
  refresh, so two copies never stack it.
