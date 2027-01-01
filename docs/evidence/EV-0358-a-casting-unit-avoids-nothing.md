# EV-0358: A casting or stunned unit dodges, parries and blocks nothing

- Claim: A creature or a player that is stunned or in the middle of its own hardcast or channel dodges, parries and blocks
  no melee hit, while misses and glancing blows stay, and wanding does not count as a channel
- Sources: Warcraft Logs (forever.warcraftlogs.com, zones 3000 to 3006), every fight of the reports listed under
  §Reports. Hits on creatures: 387 reports, 294 of dungeons and 93 of raids. Swings at players: 597 reports for
  hardcasts, 285 for channels and 32 for wanding. Not listed: 2,810 reports with hits on stunned creatures and 923 with
  swings at stunned players
- Game build: 1.60.1.70938 to 1.60.1.71619 by report start. The reports are other players', so the hotfix each player ran
  is not recorded
- Date: 2026-11-14 to 2027-01-01
- Pull request: #1904

## Method

- Take every damage and miss event of the players and their pets on creatures, and every cast a creature starts and ends.
- Keep the abilities creatures dodge, white swings included.
- Count a hit as in a cast if it lands more than 20 ms after the cast's start and more than 20 ms before its end. Leave
  out a cast that never ends in the log.
- Count a hit as in a channel if it lands within the channel's stated duration, 20 s at most. Leave the same 20 ms off
  each end.
- A log does not show when a creature's channel breaks. So count a channel as whole only if the creature logs no swing and
  no other cast for its full duration.
- Take the expected count from the same attacker's rate on the same creature outside its casts and channels. Keep white
  swings and specials apart, and leave out a pair with fewer than 20 hits there.
- Leave out the two reports that log their events twice.

## Hits on a creature in a cast

Each cell reads observed / expected.

| Hits                               |    Hits |      Dodged |   Parried |   Blocked |          Missed |           Glanced |
| ---------------------------------- | ------: | ----------: | --------: | --------: | --------------: | ----------------: |
| White swings                       | 344,670 |  0 / 17,494 | 2 / 8,832 | 0 / 3,951 | 27,008 / 26,994 | 116,643 / 116,632 |
| Specials                           | 205,033 | 19 / 11,096 | 6 / 7,874 | 1 / 3,018 |   1,961 / 1,935 |             0 / 0 |
| By the player the cast is aimed at |  49,641 |   1 / 2,249 | 0 / 4,003 | 0 / 1,716 |   1,325 / 1,426 |     5,508 / 5,540 |
| On Onyxia                          |  20,470 |   0 / 1,214 |   0 / 603 |   0 / 209 |   1,090 / 1,081 |     5,448 / 5,381 |
| On Umbrinoth                       |   8,533 |     1 / 415 |   1 / 401 |   0 / 165 |       306 / 328 |     1,987 / 1,918 |

- The hits are on 463 kinds of creature. Bosses dodged 18 of an expected 23,850, other creatures 1 of 4,741.
- The 20 ms at each end hold 138 dodges, 100 parries and 94 blocks in 20,135 hits. A hit there can land before the cast
  starts or after it ends, in the same server tick.
- The full rate is back in the first 20 ms after a cast ends: 5.0% dodged of 5,235 hits.
- Ranged shots: none of 85,709 shots in a cast is blocked. Creatures block almost none outside one either, 21 of 895,209.

## Hits on a creature in a channel

| Channels                          |   Hits |        Dodged |     Parried |   Blocked |        Missed |         Glanced |
| --------------------------------- | -----: | ------------: | ----------: | --------: | ------------: | --------------: |
| Whole, of bosses                  | 56,602 |     2 / 2,780 |   1 / 1,744 |   0 / 639 | 2,797 / 2,823 | 13,172 / 13,162 |
| Whole, of other creatures         |  4,760 |      12 / 183 |     1 / 131 |    4 / 78 |     271 / 231 |       522 / 528 |
| Umbrinoth's Rain of Chaos 1295719 | 13,932 |       0 / 675 |     0 / 649 |   0 / 269 |     491 / 507 |   3,094 / 3,022 |
| The creature did something else   | 86,649 | 1,410 / 4,157 | 945 / 1,944 | 362 / 705 | 4,738 / 4,689 | 19,615 / 19,736 |

- Other creatures: the 12 dodges come mostly from Mind Flay and Drain Life, which players interrupt. An interrupted channel
  reads as whole if the creature does nothing until its stated end.
- The last row holds channels that broke. It also holds auras such as Fixate, which carry the channel attribute while the
  creature goes on swinging.

## Hits on a stunned creature

Take the 4,000 event streams of §Creature swings at a player. Count a player's hits on a creature from 20 ms after the
player's own stun lands to 20 ms before it ends. Expected is the same player's rate on the same creature outside it.

|    Hits |     Dodged |   Parried |   Blocked |          Missed |
| ------: | ---------: | --------: | --------: | --------------: |
| 144,350 | 16 / 4,431 | 4 / 2,505 | 0 / 1,863 | 12,301 / 11,495 |

## Creature swings at a player

Take the event streams of single players from reports after 2026-12-01. Pick 4,000 reports at random for the hardcasts and
stuns, and 2,500 for the channels and wanding. The windows come from the player's own casts. A channel ends with its buff
or debuff, less 500 ms. A stun runs from its debuff's landing to its end. §Reports lists the picked reports that held a
swing in a hardcast, a channel or while wanding.

| The player is                                                  | Swings |    Dodged |   Parried |   Blocked |        Missed |
| -------------------------------------------------------------- | -----: | --------: | --------: | --------: | ------------: |
| in a hardcast (paladin, warrior, rogue, druid)                 |  4,657 |   0 / 436 |   0 / 357 |   1 / 894 |     572 / 436 |
| in a channel (warlock, priest, mage, hunter, druid)            |  2,662 |   0 / 184 |    0 / 53 |    0 / 79 |     246 / 188 |
| wanding, two Shoots at most 2.6 s apart and no cast in between |    246 |    13 / 9 |     0 / 0 |     0 / 0 |       19 / 16 |
| stunned by a creature (paladin, warrior, rogue, druid)         | 25,127 | 2 / 2,725 | 2 / 2,409 | 3 / 6,538 | 3,233 / 3,114 |

- Diamond Flask 363881, a channel a tank can use: none of 228 swings is dodged, parried or blocked.
- Misses read above the expected count in the first two rows. Only casts that finish are counted, and a landed hit pushes a
  cast back, so the finished ones likely took fewer hits. That would raise the dodges too, and there are none.

## Reports

Hits on creatures:

12zHAPVjWKtQnGvk 14DCztJnPQhvXqm6 17q46dBzAwcaQtHM 1AX6ZfgJbjWr4KL8 1AtVKpX9qDcH2Y6g 1BRNMAamvD27x9PK 1PXtg8Qf4wnaKTDF
1QrkdAgPJB8XC2bH 1XBf6FZPG3jy28vk 1YDJVBzWPdnLNCm2 1bac34QPhNXHkG7j 1cqKhyN94LTRPHGj 1fa4LYZ6GyD39JV7 1nDfN7cVrW4mKRPA
1w6aJFZBhARKnMHQ 1ynRG27vZw3b6Wzd 28WjcDR4MCy9YqPf 2DB9jzHRThyZWYdJ 2DjWrTBHZQVpFmYA 2F7NxTHDtY6yfcKg 2GanLb1tZxfyQBNC
2Jk3cbTDhMW69QtP 2LDGkrWx8ZtmTz7w 2LQhtyFrPmnxM4aY 2Mp1ALtYqGgTyNmk 2PcTtVrAWk8xMwnv 2RQC8pGjVLBqYAv4 2Rv9kJDLMqTXjrYx
2TFqzKPtWMB9gLay 2VcHA1NMJX4ykPtq 2VtApRvnkaTx8NPb 2ZyTdWJvHB1rF6bY 2jN17pBdfTwxcCzn 2p6bFzBqwv9Rk8cW 2pMHFPnjdqz3GYtw
2pY7FfgAwJLPa1Qm 2rxN9hDfbKApwGTW 2vdZtqTGAfDcLMgV 2yJvPwgj1C3TGbkr 2yzfLZChJpArFHMj 31LdykZc2NRbXHgV 36JbyPFXHTfzwVdx
36fdw8Pm2Tr7hHcL 36v1ZVWq89NY2Mwm 37XbxKNw9ZjQAFGM 37gCwbDWK14Fkfmd 37p68r9xk1ZmWLYt 3F2dfDwpjPJAY8Mv 3PLNrtwX8FbHT6k4
3PnxrYfGRm26FQWk 3ZaBAg4dWHwXvVj8 3dWGLmajB8Mz1vq9 3dxAp7PtnvgF9NMQ 3fAz7QP6NXrKvjM1 3gGhpbqKzwXDj4CW 3m8NhLRbBXZGAK12
3nvRTGBLhz1P9W7Q 3pkgWvahX8FP6B7q 3vVtMWRcg9H4FTPw 4AxzdbNB8XcRZ6k7 4BhTgXmWC9pZ7A82 4Dvw1zMrVQWGTLAK 4G8Z27aKtf9cWpRF
4TwWCqDRjhHVkAZ7 4V6RNBL2YdxhvM9P 4c6Q8tPmwjM2KCp7 4chLq8XNV6dRyMwK 4jXfaFnP6vpHxGMz 4nKLcfxN6z8Vk7vG 4ntHaXbf8WB26pT1
62pj7awnxBKZmVfb 632QHf7RKTZcVB4b 69XQwBd1VyDvJ28Y 6DcAnfTBWLMG4mNp 6RkDzTK4aZFGVqH9 6TXrHKcvkwftdaYC 6TdygH7am8ZDKRQY
6XQvCWGgwxKJHAjd 6YdtPVwMD3GNmbj9 6a2p9hzj8AY3RKZ7 6aNWMJHhrcgtGdLz 6gJyapdz8VcHj9P3 6gayYwXJ8QC9q2zG 6h3Q4wmNpgyzbrHT
6hzDpJ1C8bFGrYqw 6kTVmnjbf2Yh9Wdr 6z9hqHARQr3vwLXd 72gbvmPQWVyHz3Ld 79BwcXKvHjxhQt2m 7B2PVRm4HFMgrZ8L 7Cz3WrVHyTNZ6amQ
7HY6FzywP2GmQcnZ 7Jga9fnMBjTm8WpR 7JvafpBDQgzt1dHc 7WARLqx62hkXNaH4 7XC3ZdKhYaLyzBtQ 7k8GJ3K2RLTadDBA 7m2CtJ6dqQHczjrg
7r2gKthG4BNV6Zdf 7rJ3mcBPd6Xb1WHM 7rvqMKaQj3X8NJ9Y 7vajrzPpgdwhyVKA 7vqcJzPQNrxwRkZp 7xPKbgYGCVNqyBat 8APYc6CR2fj3hwtk
8MhqXBFVPwpWmxZn 8N3bGZAL2TwXfKn9 8RJcNyF1HvXnLMCm 8RXQDBAakzN1fbL6 8ZnGxVFmbvRg7Lz4 8afK91ZFdhrkNRYw 8c2XZhFNq3pRQnvG
8ckWNdLaf3wbCRrx 8kwFtqC92fn4Pr6X 8mMDhw6tYzH7FTQf 926jqJth7DwFGYKz 92hzVHY6FBctj1w7 9Dwrp6LadC2ZVMGH 9Hv7CdPjkGFbhZR2
9JAYHLNBQvK6xVqM 9R43rGAbH7gyWVpw 9V2fyYd4zWbLxaGN 9ZfJ2v7z4FkPNqhp 9Zvxk6MC3Q4fBJaD 9d73XF4pK1DPqRwJ 9mwyKqxrLBDHv3AC
9xdV8LHNY2jnqtAW 9ypfqvHW6CnKQYzZ 9zG6dAyHKZJLchnj A69MWvkm8ZNqLDGx A84jtw1W3ZyGQMDz A8xPn4NY7pKF3jGQ AF4B9rQ1xJcKkjhZ
AFCdx23paVMtH9Nc AQFKTdyBGfM8tW1R AX3rgGaJZYxzpK9T ApPcfKtbNYh9HLXd ArRvHfJDMNY9apty AxbqGWR62PhyVMd9 B4fQzyga78RZpWhn
B4kW9QwjTbyH6zcL B6mjWnwyHxMRDAZ9 B7CwFqLA4mWY1GRb B7xmvD1kRadLhcny B8GkZtPQWfV7wqNh BDJZgYj86dpm4AyP BFQqx7zAtMmG2aCk
BRf4vz2AnHCbmMhV BXhprVyAkRFx7C1n BqxrRK3wkCXzHMhQ C3Ly6qtbAdaRKjYD C4GXB731gfHtMQNx C4Mxkqp6fzARW8J3 CDmk32bcarVf9zWL
CDpBXYzard74k1G2 CGfTgDML9qFvJVkH CJLP8cBm2RM7zjWk CKXk3NYpDvVjy6fm CNKg1kFmhv7x4qYb CQgbZDLt3WYkwa8x CVWrh2cLZQPdXzj4
CgYtz92d1ZRLDwpy Cgqb174PhzRNV8kd CmkgW9JDyGRv1ZMz Cv2fWxQZFGgc7RBN CvBJDYRMdkbfxTjW CxzG7rFQVK6LXDTg Czvpwxk7qf2TXbM6
D71TyG6pdJaZxWF4 D7HdXC3q1K6LbawQ DLjAJ7VfXna8YtgZ DWCj4r3ZnLPG7f6z DXhNC8wrWknRcTmL DYAvM2BGT1dC9KLm DbtQWnKAhXwyJmVp
DcLMrgYCxfdA4pV6 Dgr84LZMKkzxXj9b DtzpXf7bMWCVGB1y Dx9FM8cd3BQWzj2N Dxvp7BfWtgRAw1JG Dym29B34MqXrcPZa DzAhKLVCrp27FdkJ
F3hRtzT2XrNKfn16 F3jghXp9tqNBVMbz FCrPNvtXgWhR82ay FGJrCHxWvB2TZKnD FK2dLtDPwaMXkxc7 FPbG7Y4a2fNwKJcm FQNBfb7tpn8LKxw9
FTj7ZhXnLmMq24Nr FWjrv79HX8YpBMgG FYvfrx2VcBRaGZmy FZYnpr1Az3vjXy6K Ff34dGL7wD9YApTg Fj7NGbB8pChfDZcJ FjBYJ9mVWZg6zMvn
Fjv6hqXW3DfrxmRg FnxM81KX4PqtJAY3 FrKbjXpvW43PGfmh Ftcp73mGVJCdWPkY Fv6P2ZRABjMgrkh8 Fvb9A7XHKNcBYfxC G3vxjP8DRrwZfVmB
G7dAvBbf3QMTtK6a GCqagX74rRZJNjDy GH8gh7LnjyrtKCXP GLy6PfHqJDVjY1zn GRtf6r48CXgwZp9q GcDWJk4fqR1Xv62y Ghr1yjWMv2ZdgJFt
GkgCTBVYF1yLcqdx Gm2Pv1DV8gNpCHkd Gw9FhNMTpWAgdLRJ GwXCtNdkPx26YybQ H1FZaNBp2WGQzJ8y H1qjWBZCK36F9r8X H2pGBRFq7Md8zy13
HA4rTDZQxVXhnzbF HCNLRgb8DkQ6rzPw HGx4n3rVFRXMacfB HK4bRQ3WdqxmZnr6 HKz3tcBZDW96YyN2 HPgk8jZCdr2Bx3bY HQvCBVA97rkc24tR
HTA3DPGJtgmf4z71 HTJ2Fqp3BxLMR8hN HZGXV8v1BmrDjfYh HbD6tABVYqmjfwXM HbRjzhFYyMm94CVq HcamGN672jC1gqFX HdbMZhG4VB6rancq
Hj7GVxfMXkbqFyKL HkMDZLTy29BcFAX7 HtYmy4XKBqfxnQhR J2Q4C6yv17Y3gdfw J7gKDxa3G1zZcHdh JB84jvQR2AYt1TLG JFMjkYz3TwnRN7PX
JHw9nKxh4XmpPRk1 JTgWm96R4dqCMYtF JVAgv1rZqGhcQN7m JZfkybQYNgmwdvCq Jbgfv9pYjrQ2kPcB Jhk9fXGy8VncawZP Jnm7tBXWGxfYVdkr
JqZ1TAWHd6YVmbzt K4dTFgtDy21zBPJ7 K6wFza2gLqpd3CxH K6zVwNPJjQ9MxFXT K8Zn1CqcYWymFR32 KBnRyAWc2fM9dVQH KC1XjDFbBmMWQGh6
KC1bdjBpXavHr2FN KMAGw23ztRn1QHaB KMXQzdfLFamT8VZH KaFrb2x8pB9Tn1VG Kdj9BX1fFb6AJ78x L12Mnba7cCkyZphN LCtyzdwFVM1jDnqc
LFVjGDXTbz9dvCgt LKPbWVg4drTzcx96 LpkrZRf1a9nHA2tT LxYvzyanFT6kbr4D LzJZgkCN3pnyfqj2 MLnAvzaK1d2hC6RT MPZLYhTq7Gw2g14v
MkdHJpm9KTgxv47L MpTgJ8DPyzaHbvWV MzYQ4gpPABvhX2xH NDfCnTMLZxja2bK4 NKz6C9wYV1Mjgvdb NL2z7ctjhrTXvdF8 NpkjR6z3vZhCaXQ1
PVCnThYM17byXwFA PafAHLmznbyt2WCp PwZMW78fQRV9Ft4q QCKDyxrZtkH9wNc3 QX2xnHapd6ZPhVzb QfBwP6ZJbz28WHK3 QfgtGwLZF3n6ajhW
QvfDnMNYLxWwqGHb R7hBJqfc8btm94np RFtcfQ8jh2g96Cxw RH3g6LZKV7AaFkW1 RVA2vctBy4j8qXxC RbVghzqDQAJCBwHZ RkQJpN2gLn7hTKvZ
TP9jDZ1xXprkFJMR TcxGXQwjypkrLma4 TnRCBKMg7VbxNcAz TpfFAQPWg8hb7C9k Tq8xXvRMwGnkNdc6 TrwNPBYh82gDyZM9 VGha3mQbwxWp7MjX
VxWv1KP62CnZA9cM Wqk2HJQj1P9v8fxc XAy6nmYQDKhLdGzk XHhtYvRaBNb93g6J XrHZJ34aTVpgN6dq Yqw9XGCvzpLtNc6A YwxGcNgPv2X9zWKB
YyVjhcz81AHad3X4 YzhxtVf7dQgGvnJN Z6a7vD9PH4VRB8Yt ZafgDwtTzXWPxGpJ Zm82GfFLY1qJrbj9 ZnJGb2pKMRN14aCF ZwN8T9KPDg3BQYvA
adNt97cPgTfGRhFV afBwbH61Yd3XRm8P ajVzpXZQtT6kqLvP b186j7df4hKxNPkV b4FMw7XKgxWnvYN3 b4hzxLyCZXMHW8gP bAxRa1CWV74hXYqt
bVXavnWdRmfAgGrq bdYgfJk7Mh8GqZ4t cCWTjJaYtR3hAKv4 cPwgn6BKXdTLzN1h cbvqTtArkfHCRYW4 cvfBaDxQX7K2zFtk d19qYK7hZ8at3nmJ
dHATaNq6ntgjV9WL dXtxZykYbTQWFC3J dn8KWjGgcxZVLJf7 f4C1VnPHM2LDw38R f618qL4ZpYzCjQn7 f7WbZmwVCtvH3pa1 fJ7CbYqwj9xnvPk1
fThVNn2FxCjJb6HP g6VTpGbr9MhJdLf1 gDXRJbfdBKv87pPF gnNr9JHfBP7cWVFR gth4vp7rmxDHJ6Rq hNqwLzMQG8bfXDTY hZR1qbBNV9vJKLQH
hbNKvLn2wmDMtqHf htwzWp1ZbYKFV83M j2JLyQ9ZcFkGnBrC jFAHnJCycgtbXQYM jmW4ngVY1NTZtR3y jvtRHFJgaDncNCw4 kB1JVpDrg49Nvz3x
krHTFb7cNQnLfhGA kv32zprHjRfnZPh9 mBDRT21qYwgp7WC6 mKgFYQ7MZAz6GRBL mYAxzvTfRV2acW7t maJBnfLDZtXy2Kz9 mnMFwARhHQWB81a4
n96QxjYaMAd47wq2 nN8KvRxLf7XcTb96 nPLWN2VDTZMz7Qk6 ncr1K4YLRDzk6v7G nqGzHdpbJL8DY1Tx nrWFBYLQPH9ktZ3h p16mDW7GkQrvqRYj
p9cnvkNZT7yKbMdA paNFtP2wYMzg9vJZ pm4WAJPRLBdwbxnz q6npmWXda4PJwrZT qDKvApnrMB1bRYd4 qTMW3prZKHDJcXBg qfG6QWjd3wg1JVXv
qfay2cPntA6brzWg rphTJfG126X8HtZv t8MjPhAw1vbDVNBa tAB3g7vqL9axGKwY tRGzXY7QD6TPhnmq tfbCRnYA6kmpjWaq v9xrTX3gbmYMwaNk
vkTZdynzNGfFRPrx vwrkn82c4QzDAMbL wTaYjd4tpHq827cC wkqL2b49J3YrQVNv wmzCMfVX31YQH8bn wzpxA2gLkbCHnYVr x7tWAR3yz14XhVmp
x9f17ncMkRCFzQmT xGWF9nJ6NYqrZc1t xXhLTwqkvVmJzHMy xg9QAjBPbHWYfqyL ynGtWRk4cZX3TmYv yvX8xN2PjZC6BAKg z1APqCWaMYvxbkd7
zhRP7M8bTpf2FcZw zxdDTWtCfApkKPnJ

Players in a hardcast:

12fZvmrjB7M3PhdT 14VMchtz9dYaCBkg 19pzX8nMPj4m3QBJ 1JPwtC8G9gjvZyak 1M4zBxfGjTrt7aWk 1VDrXg43n6djRaqy 1ZWa4TKvw8PbxBFC
1axgyPCYRDjHtLpK 1cd4K6rpTXDNa32w 1hJxjtdnyaTPqV37 1tLKh2DNAYJj98Cz 1z2MxAWN4mVkaLdt 23avWMZJ9zQmPNHx 24ZcRDM17tgWJjLK
2F9qMy7HvfGd1zVn 2FJg4h7pKx6MwPHC 2M8NtHXhZpDzgxjC 2TyNhtpB6PFrCdRa 2WPjHxbXfg93Vcpz 2b1RKNMXH4nQckVz 2jR49m1qhKfFL8xW
2jpLn4a9BRKyzGt7 2r93zCbBtVfPhkyN 2yWxTHjXm9JPY4NL 2z1xbFgaBNJMmq6G 31Nw8p6rXq2QtAGP 37CRXnLVv4W8Q1xr 37nrQt6bKD4NVa2A
37wGtpY4qg6yVDPj 382Wx4Ytvgpd1nMD 38jQv6aLARwFNVXd 39T6YDAfcqyNCKwL 3BYQ8RbWgcfjXGTV 3Dn4azJgYHFP2TNC 3FNKraxgqQXHnybR
3Fja2cxJmRYBf4wA 3RN8LFvKjfVCr1Jc 3X91CGPAf8dpF6NV 3yQg8wAMvcRFjra4 3zg1KkHc9FfQVpLC 49dVCMFtqwbkGaxA 4Bdf9FkPWpm7zqQ6
4C8kQGD1abmRAdKY 4FcRgKTmP197AGfx 4H8XRtyhrpW9ZQdA 4KFrwC3pVNjamJx7 4LkZvnJGVg2maQRP 4NYZHX9jDKGfLr2M 4T83rKFRnAwjWPYV
4YpdDJbf1jaLhKxz 4Yzgm7NXP3vRpc6x 4aKjJNX3BC7WpP8Q 4c6Q8tPmwjM2KCp7 4dFQ9vc6RCy7HJtb 4dNZXGBRLQ1Prv7t 4g3caTHr9tLYJmKP
4gTk3vL2PYdwCqBr 4tGMHyfRFpYrK3da 4xFM6wprDkBzAn1T 4yVwmaLWqp2bZvJh 6BdMfx4rjZJpAXWK 6FnDYhRQ38X7HxLa 6GtVFMjYHxTv1Bcz
6GyxwhfmLz8bHXJV 6HqT1tCQ9KmRM3Pj 6PVqC3fjhFTHzyxG 6QPD18WhxV2R7TGH 6agqx9fNGXDYdQ8L 6d3QmHqRMDpxLa8g 6fk2q8phCGJw1FvL
6vBcDAn71FwPkxQZ 6yTkGb3RMm1PYxKD 6zLQFAYf1gJjqTtk 729mwqpxXnP3N4j1 74HNX8fYbtzpd6xc 7Cz3WrVHyTNZ6amQ 7HXnQxd3tVDfhY69
7NJ3wZcxzrVdFmg9 7Wx34nhtwMPz98CA 7YbTpkz4X8Vahvw9 7hg8MrY6zJFQdRLc 7jYa6WNmyKw9Bnhp 7kdMmHJn8Y14xrjy 7rRDJLM2KTjHWzPZ
7rtfnKWLX6AcZ1kQ 7vgT3DGHpXtyVmk9 7wZKDyHB8PvTzrA3 82NkrhAVn7jDdBzy 82jZVBRgkyCp6mQM 836GNP2XLfCmthJM 83CMKjDAaqpnWtQV
867Bw3jRHPNCWJtn 8DCNygzfL2tbPvRx 8PVWKvqNCHJ7ZdGX 8YAphNv3rWytxdDL 8YDFRzQ4cBZWMvXx 8Z7V6kgM9PJKycmw 8kJMghFHKnAQdwxt
8mpd1Cab9zWK2cMg 8vVHftBP4XyqhxJZ 93kf6D7LrmpRjgwJ 94WFJLPKYjMbwHRQ 96yKjtBPMbYgaZqV 97p4WFQc2btVd1f8 98dQaWyGzKpTVAXB
9Pw81GZkArv2WXT7 9Q3fgbCWn8dDwHGh 9QW74BHPwaKRAGTf 9gnvKL86aCF21wYG 9hmzFjH3ptKyQbY2 9pRXGhBkbLDnxFWw 9pq36DG2yjnMdHJh
9qxfHZ4kTvbJWaNC 9rM4bVg27zxHBWhy A2VGkmD3zxLhYdJg AFy7m4TtxcJGVqYR AH8hLRn7dJk4fYyp ANjvBQM6dT32WzHG AWGnK4ymfxLNj6c1
AXaRkNT3VYgZPKWJ Ab4DJcFjQxhawZv6 Ag7ZD1mGMJBTH8w4 Aj1LWgN4RwkVc8qy AjgtBpFxdhCLrDH1 AqGKgBhXzVpmaYCQ AqXZnjLRPrxQH7y3
ArGtYJ7amxVwQXqb AvwX736f91pq4hLa Aydk42FRG8g7LbvH B1yMqDQzxtGcn6Cf B6bCJ4nd72HjFK3f BCvWphM4NwkxmaDy BFDPXfnZkcwzLWpG
BMqyT3fHJ4n8QKzt BNHxGpqnRw629rLd BWMfy2qX8PvzKZV6 BZWcjn2PL6Fq9mCh BZwgrVT9HqcQW32F BywmTpWhLKrD4AGV C1DXpyH3A2b4PwxR
C2Kpa6XjHw8dgDZc CDgBmJXzvPwpKWb2 CDwRfpcZdTL8qaKn CM4XjhvqTr8WwxHy CNA8rwcHnVvKZM3W CWD8n63pAmZdJvX1 CcLkBvp6gJ2xbYRd
CdrWALmNTJjb4h96 CghdqL2cKftMbXyF CgtANaQPpjnfT7q4 CpfXGYTmAN2nH6J1 CqbjKYHgMdyzN1V3 CxMj7hcgdPnHBDbR Cxg9a6ZPXtcywYHW
CyQnK41RTg3m8Jf6 D6BzAM7aGPnrbYXp DBHkNaRnKqPbxmQy DGJvzc89FRHdfYh1 DGXA4Zbz6x8cg2Ym DJvZL6xyXjfRr7VW DKW7tAR2PThpzQ8k
DXLCjTfAtqYnrZMa DYPbNxGa4nMh2ycg DanCX9gw4MhtjTJv Dhym3TX6aAz89CKV DnGAPaCygmQFvpjH DnmQprvKqZGJTAMt DxnFp1fMbGA9ZLXW
DxrcCKV261dpayhf F1JWVzm6Z4XL9ARQ FAPtp1Wjbmvzq8KL FGJrCHxWvB2TZKnD FJ6qBaLDzWvY9Grd FKykQ6mJLcCz9ZdV FLrtC9dDNhYfyJ2b
FLyV6c4gZYxA8J3K FMdrhf2YcWCJKnL6 FN8nTY4JvtfA3Rpx FTbj2px1kDfV8mtc FTfGhWBjRmtvJg6n FTrcZQhWpyaRqAM9 FZXQYqah8cW6GyTw
FdVgBPctn7RkpGMW FfWHZaBnby1QdRMx FfmxcXyvrw6CGABk Fnx63hPALjMCkdQN Fp6PdJ8GxHbCLgT1 G3Q4vK1ZBgFxPhrz G4Bq81vFRDNc7Jwp
G8k7WvgfpDLABR6z GD2AKTXzjgbZChna GWzVBD98nMj6JL7g GXNjFwMYpzbrHa31 GZYHfWAzDNpLPnkB GbB3z8MqPK7jgCQn GfT8wM2BLAKhVHak
GmdDaTH9ZcnvK8jf Gpm1DYX9RPMTvQKZ GrfpWKvN8jxzBA34 HBmkKGrqnvc4ajyW HFhp8D4dXy3TKYAP HJrh7gqLpGmC98A3 HP8BbC4jhANX6dfV
Hft2DPyCQvJBYkp9 HjKaL83YF9p2AGq1 Hk2qn7P3DtVzfvmK HztPqWR9c4XNKjmk J8GWNVvd4ymCpYK2 JCLbQGRZm2cBHYKj JCdj6vpt9f2PhbR1
JCqr7mF9ARP1pTjD JGVM17N9ZX6KmqRf JGgCNTHMYxca2h4P JKayN3dx2GBCbW14 JMVD3LbHzmxP1hCf JVXjWFNqRL2h7TGY JWrhjQyZ3DX9FTbd
JcDWv6bGgqzKynFY JhVTdRv2QD6wcXPY JkKm8RnbCQDW67r3 JvfpqgkrW9Vx1Mb4 K2x86FLprA4acjMR K3QC7NJp8HTgyfzZ K78gxnypWqQ129rF
KD3pfyrPV6N4TaxQ KG1p32jtBqJcdPrz KZ78XWTbRkG6jxg9 KaWrFMmGnCJHQD3P KgPA9dz3hc4trZmn KhRvX9dMryYQ8T6c KjNMGCvATPhzR3W4
KxD4PtvJXhZbCnRH KxwvgcDa618YWbG3 L3HY2c4bzBtWpjVv L8DtxFmBP6ZJT7qG L9RbMpAcFK8aBW6P LD2qgZRnWAXwyGzT LGC84FyAZkJQn2wM
LH3zgJhNfcmW647T LJqaxDWcHbZfmrVh LMFP97Xvfm4Qjwzq LPDm8fvhY46dKpbN LXyvJcBDMWtKbzV1 Ldx4gX3JjZF2Dv78 LpnbvAMjYyFVaWDf
LvMRT6bj1F9tkGYH LwTPmXyHq4AtgnGC M1wWfhmNdbqVA8jp MHBFLyPAnw1KR2qr MHvakdBPRnQ8Ny3g MKYDjVGvarCTXNcq MNhQZacpK16Wjrqg
MQZgyqNVcJa9p3bh MkvgK3DdbpFXytjT Mnp1Dg36wXka7PcH MrCK7adxWypgFfRN MrpYvtC3BJyK6mcX Mrvf4nJcw3XzCx1G MtBFqCD62Vdk97xb
MzYQ4gpPABvhX2xH NDVWmY8AdPJtprvT NKRT3yMf7rCzn2Db NQt7mc9zYkphbDHT Nn6cD3BaWJ2QhZmw NwWxcH6J8FkgZbX3 Ny3LcwzBWaRV1QnZ
P3xWVtF2maZcDHrj P4gt9HVMw3BQxfLh P4xQ79T1ZYt6FJAH P6FrXkqMngvA7cVD PCk3tYXVMy4wFxTa PCrXDmzWTRdbkA18 PTg8fGXYr4NWhjKA
PbMCdXkpqQrWzBnt Pd4pRWmnc2yqXthj Pf8kYhxBXjKz1qLv PfjXBwcAqn3YkvCJ Pq6vwyK2N1t7xFzb PxWHdTCQKmj2YAJL QCKDyxrZtkH9wNc3
QGqFbmjxAnM47tWf QLHm8DPAfRbYtd7K QMngCdbtjwJxVfD8 QNwgMCVGbpPAxKY2 QZkHDWFMP2KL8r9g QbZGMCt4DKJnAa2p QfBwP6ZJbz28WHK3
QgbMzm61LfHXkhZa Qhgv8MyZPJRjaqrD Qhqk9bpnPfNavCAg QnytF9HjmN1A3wvJ QqvrTZbcYy2kWK4z QrKRPc2w7ZztAGhv QvfDnMNYLxWwqGHb
R7Py3DJ6cbQdwqnL RDNfjhJ1CcB4npKw RKNnWkgqAfLwxHmp RZkc8BY3qzxAjrD7 RdTwLr8M2WtyKxA6 RkLTaf8N7tmDQ4pF RkyHTWncAat8M6Zg
RpQb6t1m9LCVPzF8 RqMNvZkzWt73ra29 Rxbz8VJ6YKTkvQcX T1ZytJL6xC2mdbwf TNgF3GqZYL9mhBaj TNyB2rfWvVg1DFJZ TV4ZqND6kAvaYPph
Taf2ykwh7FKQx9pb Tcnx8Cbvj4RgP1yK TdNgH3KQXpzqBh2b TkHYGX9yBZfQLm8c TmLAxcdYZyGghrn6 TmYGgMfLvXhbZAVa Tv7Lfj94RJagbMYW
TxRqZaBHYdnrjV63 V62WXrQhwjzKC9Px V7NGzh4vgnRMZqB2 V7ptT9QMjxBdzc2m VD7gnfXQx9yWAdL4 VY1Lxv4wyfXAQR9F VYjCfHD6xg7LPNwQ
VZmfb9yLrd1hzXGB VbMdxTnZHzmgQ8yt VbwWHRYNDkMA4zaZ VjN1rzgTnRYLt2GF VkN2RJpADYHjcTyG VvrmgWCwzabZDRyp W38HRg1AFn2zh6GJ
WA2HTmQGNPxwhCLK WG9b6BMYT31yXJN7 WJP8yK4wkYTCaVqZ WQpFjc2m6G1takHq WXfYhbzDnqJyNCLM WdMRGmpT67qHnV4z Wkah8KTyNFjfJnmp
Wpm81MTFKPNvJhHQ WxvXmnFc4rqHACBh WzGKXZdnQfxCp72H WzTg2BqbvGaPHwJF X89cHyJ2p7TvBCmt X9M2Nx4ybQwAnJ13 XALkMnpF7crB2tJh
XDtVN2zp3k6HbFWY XHFCcxGNkhv8t4b2 XTw19PapAkxDBymH XcaJpVrdP9FnDZY6 Xjt9nqaF4QmbwPTY XrHZJ34aTVpgN6dq Y8fmtpQB3xGnyq2z
Y9hRfrnTmBLv1gwC YBKvxW7Z3pmnJaCL YCn2kWL7h8DrwqH4 YLMKhTFc3WkQj2pH YQMd79ZbDxvNprR4 YWzCTR4nhd8pcqyw Yb8wmMzfPgWDnQGx
YvhcZPG7py1QX3aV YytVhnpmCgX9fRkP ZA2rtfM14NBgD86W ZD3bmWnQVYx4gNP6 ZMxmRbHhw3VjWcpT ZYGwrHyJW69AxKT4 ZfdVwHApkYJThLKb
Zmh1rKgzVBwC8Hjd ZrbpTCVYnj6Mf7yk ZvYLrHc9pN3xwh8D ZxqgLTCbArK9w84h Zzbh2tCrpfVd8MTJ a7Hmntj2hZxkvLPA a9zB63tyvWM1qGAg
aF1fW3KBDqVrcxnM aXd1Cm79pJHbWZgw acZ2mnAgzG9BxTyb adFGpRK8Yz79VkwA ajVzpXZQtT6kqLvP aknBJfGz1yq7Mdtc apz9AJTcVLdbD2yq
arkQxV2qX4JFt6pv at7AcZqJQLvzxp2B at91AgQGvcxHWbRD awmL6ZFpT1z38WHN b2zngaMf7WPLX4Rj bDWJ1Y9fHPBXKmj4 bFrT8xCKvfc3R2Nm
bMnctp7QBhV46Ym3 bQ7c28TLpPR41aGk bTXpL94j6cJxdmKB bk2Yt3HGvRDjB1KN bm1qZVkjyv4adYxC bpYrJqQ2afT3ZPhn brKkw6LP2HdxMB14
btVWA762pRP4jBvL bwGV94v68AnHjDZm bwv6AJLWm4CYtH1f bzq6xGPLgmFfM7Ay bztgjG3x1fBZKWwN c8Q9b7hCATY6G4P2 cD3B7tLkyxXjCvJa
cFMRxLkYZWTBg9Nb cPHvhYGn92NxKwAT cV1M38YgxdWHPLmw cnXwm34WVgRNAZPT cqrzpw2yWVPLRjCY cyTj8ZLAQwtvDNaG cybvdQ2tP4zMgJH1
cztykRdwrAvLf79j dCT7vARVXDg68abM dDzPGWTKFvXghMw9 dFbcvGxWRgKCrD2y dGFMV2Wy4rc9ARDY dHr7T1B29bCntzNq dPJ83ARhk19aWf46
daCK4Wpx8VX7gFkT dmX3hNaJKrL9gA8p dvZHy17ztTMKgfBx dzBj61qtCJpMHRWn f347CKDhQBYPatJW f7AnXhTVxMzgdQLk fCtad468jDQKPzp2
fJVPkFZ3Da97dCT6 fWLGNyxnavmhQjpZ fWadnDBLk94xCg8T fqAMxwKcLnCBhg3H frz6cLmGdHJpZP81 g26rMaTRZcnH9K8X g4zhXpLrJaW9TQBA
g8rZkYptjQLbhBMq gB1vhkZ98rbPLDMt gGw8xq24KH31nj7Q gGx2hbY7nKrJ6TCB gKb41QZr9Fj8GqwX gLTpwyd67JRvrj3P gP8jBv1RKYDZdVAJ
gVLzXp7Ckaq9AYWZ gaRpYKw21FAnLNxk gbR24dLKJWzD7Twv gnQtdaCxWjKyAhLr gpMDydkfK23vGhx4 gpwrf7KTcMzDh19t gtayzrwYdMnHq194
hJQn4GVcvd39W6fB hPrnLNMwBc7Axp4Q hVaNf9Q4ZcMxBKtm hY7WGygk93HRVncb hYnc7Jb9QZr4dq2N hZD97tJ83mXfYpgT haAPjZJnx3q8fX4z
hdNvQT3pWYabHq1L hfpmYWZPd8FcBX1z hk49fm67KaA8H2MG hnpyTZ7qP3XwvFHk hxm2d7zBJMaq6RFH j3FTYZ9p2N76WRVt j4VrazNk6Gy2fFCw
jGtVa1YQzFcKWAJD jHzkxRMX8hcqFfQt jKc4fqtYdwXMZ3WV jLTg9tW4bAfrYwDc jVzZxH4CcpGvQLbF ja7NAbgQrh2ftWBK jkRghm61ny2HMqPK
jkRyBmgCpn41zcYq jx4HNZaRnt3XwLmd jx9c6BYMRb3p18Cy jyK2wTktW4YZVG1X jzFYqZVdcG14kKpX k3yRPYJ7Xv2zb4WV k8wLc3FA7nRrbYyz
kBY3bCJgMT19q2d6 kBpaGhtgKTQZzP3R kGFMpLTQfNHrj6D9 kJtnhmqL8rARvFHy kZdzAb9vyGwTn1L3 kfQ3GpH8bdywxTjv kyTYRC4bGpqxvL72
m2BtCWzkMqP8Qy3H m72GNw6vVdraJkp4 mBz1FTKvQfaPWGZH mGJR7QbDZPprawkV mJ4zgHXqLabpfvwx mKa3BGHPN7c1wMVR mKaxW4rqk6ZHQGc9
mRK8xY96HMpN2ynh mVjQvDcCX3AgNdtG mXNYzT3jVR2yQtxc maXGDgrhY4yL9RNt mcNdGWZhrzA1BM4V mdNFGxjXcb8pBMJT mgdA6M9DPnXvw3pB
mzaxc26tpfyhndKN n1za42jrghBbZyV8 n6hxFDvkHPWA8MYX n7vfmMqL4rZybpg2 n9YNPR6DgQ7Tv4xa n9zNtaBTXyLADdJF nAwazh48WRQmMN6B
nGLgZBYfwphm9Qx3 nHbCydx6fZmpBgGr nKaAkbfm3vYg2LtQ nPVMQDYmxGj7X14w nXF31HYKqD4ywA9Z nk2bJ4zWCd6NZh7F nqGzHdpbJL8DY1Tx
nqjdb1TNDmPA2tM6 nr8BMF7CgdGD36kc nr8RXLh1DjKQCPG9 nxK1Aj6czDhVqPfg nyNB1kDxpvJPMTfr p3hTzLW8qrPNbX9t p7P4TLWv9d3mNrwH
pAFX7yqxtH8jRmfG pAPXRKyw9zvYh1Za pAfjV8DLc4NvwhyP pCNMgAmfbak9zvjt pVgAWMkx9HwcdLR2 paDAF4vVRbrHknZK pamLk3rQ7B9XfxRZ
pcbRZDKaNdhwgMVA pdCfzWX3qQhmcN49 pj2HPV4cFnwCMaTG pjGdq7TYRwaMDygH q1ZDLydCMB2QP9jg q27t4gjMACc918aB q3hcAmpYC7LtyW6j
q6fF4BkW8tGzTYVc qGp8W3fHXVDcrY4y qK7VN1Fb3gcPC9DZ qZAfhwaCg2MB6THb qdw6Kga4nFNz3T1v qgHa7bRX2jJ8ncLv qrNTVHdQ1n9CyARY
qvJb9tWxMVNjwmkf rCtWwA2JPQZ3pfY8 rF7qx8gtby39Vp1L rQwLtaXC7bq36GHA rfJAamk3zXbh8jL1 rjbNLynwkWftQAg9 rncFQAPaDR9xk3gT
t8MjPhAw1vbDVNBa tBnwZ8mDc4K3ANW1 tZRmW36yKv4nJND8 tjFkC3Qd7hqcwY2P twhbrayF3HmfKqDY twz2Y6XKWZrA4yPc v1QTCxJtc6nZk9YN
vAtwHgbxLcWBf74P vX4V1Mprh39HFTtC vgRyXbV3pG718WqQ w2RN4fgKdQLbaAJn w3bkJQT896v7CzXA wBGpjMKxbDNF7dzt wDq4rP7XmWYKh8Ff
wJtyv72HKfYCzPRg wLZ3CJrNqTPhzVa8 wN49vKrcTaGzVyf3 wN4nKbm1HVdgJfWT wQ8dWBN4jx6mpk9V wXBv91LAF2tazmf8 wfJQC2hxaRnrYL7Z
wnxYRf6pH3dzBGT1 x4j6yL2kqKMbC1VQ x8GndFjP17kJZRDA x9QacnXjHVvr2RMq xCr4tfmb71AKXdk6 xGyAWHf47YJNphtw xGyMqhDW2dA837jZ
xQcNCh13KaTGwb2p xdt76fDmzkQPBwnZ xmY7k2WXafzMgJDH xnXf9WJZNAzyqgRQ xnXy1vYcbgC43GpD xv7c1t6CHKP8wFgM xyHtkgwpZ97YRrJF
y2FND9Cvdj1cZVBX y7vW8NqcTHjMZrQm yDg4YtZWwvAaRG6L yJxB87P1n24zjRYG yW1vthAzkPn7aY9q yWmvXHxL2b7zatgV yXz3vFkfAxd9qM2h
yaNHmnZzV8MjxLbq yn6bBRhAMaJkPmjG z1TP674Nn3LjfQxk z3gX18xLYJ4jRGqM z4TLPh1MRbk6Fcr7 z4q9P8YwXf6vnHkr zG3aLNyTCqXfHAB6
zPLxWptKNQ4hCd9G zWJPXLZhV4gq3vxC zWcDypMRbCZr3JqT zYDQcBnXVGWwbN2j zYrPhHV3NmMdva4D zjD62Bx3NgVQfHKb zrfNYcKFVpj2bqCZ
zrhbyAw7DVZQpt4J zvrqLAd7n16yYX28

Players in a channel:

12hVJw3dYyBWpxL7 1JykhnDp7d8KYB9F 1KyQxbadVc3JgRzp 1LZtgDmbCw6qGvWX 1LpMH8mrCNwx67AK 1LrqpTC2QXA6c73P 1Xd9BGaNk3TzrQY6
1Z3bQFDq62jchd9g 1aDTAnKBgHrM8ck7 1dGqKHw4ZNAJkrz3 1fAh6mvzCHTxwKP8 1hKaJcjTf6wzRDWp 2XNHjRfTyJFtPawD 2p6fqrwmMFkDJAYn
2q4NQVhY9MZt8z1d 324pTPJFCjVZycw7 3X1g6cPtRzBa9AxG 3YKtN9daXR1hycAZ 3tC4BQv9FRTZWjNP 3tYTFr7bgf1vxVzD 4LkZvnJGVg2maQRP
4NYZHX9jDKGfLr2M 4cxaqtdTBZPRY7gw 4ghqVZ61cYzr9jJk 4n2HCKAqwYBh8mc9 4r3bMLwHyp2Nk79T 4yqb7tZgz1x3MB2F 6289a7Wcz4GtkVL3
6JRwrLHnTGKfPZkt 6JqBfLVdgtCh3kP8 6Kn4aAz7f2DjRqbk 6WQm7jcxtK3yGrVT 6nYJ1cZVz3WCNBMA 76y4pac3C2dBMNAY 78DTNtHzdgLRVyfC
7A4JjvDcTpKGb2P1 7CrAZ1GtMcRKypHh 7FKfrB8p4bJdjg9T 7bA2dTDyBq6YL4Ft 7c3V1HXPBd2nkpTQ 7tGMzYa3HKvhVc4X 8B31jZxnfPkLpAdy
8TGYFAWcRj62Ldat 8q17jGRfgLtAX49c 8zA7bMBFRmGhYZ3x 9JzHkfnxy78FRvYc 9LRw8FCHMyj4Y7kW 9ZfFhYpC4NTqBLzx AGm2Q3BnJPdkf8TD
AKtaq137yBC2fMFL ARWHrnmp8wXaqGbg ARxYtC98qXMGmBKJ AWyfbn61YcVkPxvw AXaRkNT3VYgZPKWJ AY7wTvmk9FdrHjfp AdB7gjK42RPNarFQ
Ax7pCG2nZa9RmhrX B3cfM9LWkpNzZDbP BCTWd3HPLm4Z7h6N BLDXNCfGv7KxWjQk BWF4xpVL8RAjmY9Z BYcWkJxZ9Lq3zHmv BZhvfCFTn79YVXqM
Bfd79CjYhT4QgGra C68wDM7LmVz9jRfa Cp2AgfFqGPc3R8W7 CzrGKHF8T73mqBwh D2Hk8QT9r3mcBpMn DAHPgqT6L7x9NtFn Dg7W8M6nqxyGmJQ2
DrLxPngF8hT6qywN DzRKnxTfw7q4yQV9 F8XN3AgKzLTyqZfx FLyxWv3MkJ2hG1Kq FgrvZQf9b8VcYXHx Fw91xK2qg3LpGy4M Fzb8nYdpK4cDX6BQ
GABXHWJd63bvrnqM HCpLWcVqtRTnM2Qd HTA3DPGJtgmf4z71 J871DQdBrzTLYG4x JFQmL6WGXMnA7zKd JGpaX2TDqgK3CY7m JHLYb7DcyNPqFQmR
JHP6YaxbrAcQjX8p JLgPDpWk1YXm3R4N JW6BaxGdYN2kX1vg JhVTdRv2QD6wcXPY K78gxnypWqQ129rF KA6FGdjZC1pnvqRJ KhAcvV7Wt18x4XYR
KtVTCLZ6qJHFD9cw KvTWk47nrxFQPcBR LRhgqMW4w6Cjbdxf LWH7Cf89DVvnykBG LXNfdJP96rC8pKcA LfF76JGwyRzDZBT3 LtFV7H6d1nKhJWpD
LtPjwhNWYDHq2A3k Lv8dK31WfnB4mCbJ M2r1gNJHKpdxbtLC MCVBjGP64QtxKqhY MHvakdBPRnQ8Ny3g MYzLRNfvxwBgTh1t MarXG37HwLxFWdqb
MrBXWb2Rp3tNngfD MrXCVY94nmcWZFBy Mz8wXnydHJmFDrVp MzYQ4gpPABvhX2xH NGqP1ygtpkCYrXZV NJZRKGH7cgVpTWXQ NV2Azam8FkhBZXRP
NY7f4xjBrGTXyR2D Nf3vF486LYxpb2td NmTnJHA8YPKkZWFV NwcZThF2aGyY9tPk Nwg7bGmA84qnzKYk PLFfkNw9Vn8vCHdz Pa1Fzkr7CxvBgRtL
Ppr6DkXHCqaJdGRF Q1XV84zABMZHpLRN QTg4NWJtmKG3wbFf QjmxdGWcvK3Rfhyq QqvrTZbcYy2kWK4z QvfDnMNYLxWwqGHb R8wdvfBYCymLFPtX
RCxDJFwt3WBNg9hP RFtcfQ8jh2g96Cxw RVn4y9fHCZ7jJ2F3 RZkc8BY3qzxAjrD7 RmfHrPwq6DABxvzJ RvZzGCT4Ybng6V7x TF21QPyJfktpDvxX
TQWmjACzVHYFXayJ TWcyMPQh7H6nJpqB TbXH6ZY8WpMxwF71 TkXArtqpBRw7mvdz VAHwjCXTcpKLP793 VBqhc6Z2WaDHMNQv VgJ9ay8Mw6mX4qHF
VzkFATa9mqjXL7Cw W6jYZFymCQBV27Xt W7vHcYx43zQh6KRD WGPk4Dq7npTZtMCK WNXZgdTRtzA8vnMD WhdcPvF892TNg3Jt Wkah8KTyNFjfJnmp
WtVNv2KMwB1z6RgF XGDVZRCmjKpBhkz9 XZGnNACJkmBQW4bT Xm74GgBpJtbjd9vD XnfJL6PcHxz7KD9j XpwgAG8YPMhzbn41 Y42hyZvzr6qW9Hwf
Y9WV2BMra7cmgNp3 YHMvdBjnPqcGfCRp YHtnRkJMGpNqDzFh YMmPxrCBnJ6KtfgN YwxGcNgPv2X9zWKB Z1m9HQjxF4cq2akA ZGXgrFjdNA4mt1n3
ZqNzxt9BaW2V6rKP ZqVmbQAjMJCydxg1 ZvYLrHc9pN3xwh8D aGxzDjWAZ3f27kQn aZdqVrAjPKXxCgM2 agVy7TWq96M3JzHv apHAgFjGt1bZ4rXQ
awmL6ZFpT1z38WHN bKf9WJwdM6cX2P8C bKftjRc49a1GTJdF bgc61QLNVhJaFpBy byJjqtwXA1QrpkWL bzvV1YnyMAdCwKfX c8TXhdw9vNqVGQFY
cDJV18wZqTBGQPY2 cjCdqWZX8fpayMLY ck6H8WGZTBmP2f14 ctjHVYxQDhzN4Z7v cyaKmJXhnTqZW6rL dQmVDBa6yfZHKwPA dTAcZYFxbmXwgK89
dXQ9FWHAZqrvRPzD dqyzGBJhTpFvW9ak dr9gWmcQRyvYBq1n f8M3aJQxFcwVTB2A f8jTxrQHVNd7BAat fdwxN8VPmaZGHMT6 g29ZVTapbN8PK1mk
g4MZc1HmNbVkYaGz g8rZkYptjQLbhBMq gKJ4QjZNbthv1r26 gXYQWNjf2DV1ZPTH gtHrRv4BnFATqVxM gxbRaHYf6FmK1hAL h4WP9M6J1Gfn2wXZ
hAXTq9xrZPtY84vm hDYtZqndaBJ9xPbM hHZ6MADKc7x1Xd2z hL36CjzbZGQcr7MW hTwJYcpzgmGdFtPj hd87pHVF9MCx1jDT hmdWZN1J9Vp4wyPa
hnt6TBY7fR1Pz4mg j8t9FKXrhWkNT6p3 jJtzM97fCc4LYP8G jNpFW2qVBz7kKxaf jR7CngyA6DpBXM19 jTdbfhLnYcQgztwZ jhk8bWRdfHLTMCQr
jq6VXm8D7AP4tfTJ jvtRHFJgaDncNCw4 k3XLhwmPxfQGNFnJ kCXfYBTNzLVHhnPb knG1CaAK97bdcz8x m9VK2ajXtrzNpky7 mJLrVzh4j2tQMqdT
mL3P26cHxKZGF1fC mNr4kwjhP38Rxnc6 mT9yvVdKPRA6tbCh mTNQWqXPc1dx6MvV mVjQvDcCX3AgNdtG mdWKV8tk9rpD2JX1 mdkaMW21cywPFhGz
nAaJfRbGzrK8tZvq nFvaHmWR2JfQxVPq nLMtZyChz4TBNwFc nyH9z1br2fx46tLX nyWKzTaNYgwmrFBt p1n89qKBx2ydwbvg p2r9gDBTfH4Z3xdh
p9WgyaMH4d3GVk7h pALKyM41wfcv9RgC pMZjDVb4cr37qWhQ ptw9gVNmjxhzPyvY qDKvApnrMB1bRYd4 qGp8W3fHXVDcrY4y qHBTxXNKb4d1tynA
qHQVbLykXnGpmtga qQCHWAFwPym49frb qat2YG61KH4BcJNy qkvKA3aHY9b2ZdnR qravbfzpCP1d8BJG qtcJ7XpjGCRKmvbA qzC2xtXDFAJYjKk4
r8kdCj6PyhGbHWmN rA91YdnNbzpv2cWG rMYz4NxdWwL1mV3P rvRJnxmDBQNAcWbZ tBnzDd1HPJfbTX2p tJHQcRG7y8bXMwDx tNyY3XFa2zp61MvB
v1BMbDTyxPKp7RCz v4T3j21pH7Aayr6g vCyjh42RWDnAB6Qz vK8xCprB7TN92RXk vQCtLcPZTd4jAgDa vVCdFHN2TmAnYX6a vWcGjLrRYd9TzAqg
va8yNCWVbfpZcjgL w6N1QRm2DL7YGnPb wAkFN3Chn2J4gvQW wTRkDAZnm1BzMc83 wTr4j19dN8anqVRc wqFpBQxzhfj412mZ wqRX2hQWBTkZPmV3
xFkymKbftpX6RMNv xNWzrPv7G9LY4kwM xPzbaXmgTfFCML82 xQqvX71aPDzywFKb xWBKwTnF6arA7JRQ xaY8DbZycrtPGQdL y3jWmhKdMNQ7fpXR
yDg4YtZWwvAaRG6L yHLxCYz1cDMmB3fN yJmfLjtDpYhQRkzC yMgJxzX4w2FR7DVp yat2QcGXnFBKYmJr yzQbZKdjr2VD63pR z6fyG497MLKkVvQT
zBj8xRNwfTrdYDMq zRZJDCcjH2gnKhvr zgnKDYB19yZQPcq4 zpHGbZ89KrQP3tMJ zrHKLBaAZWGTvY67

Players wanding:

1AgCbhZt4q3T8a2n 1KyQxbadVc3JgRzp 2p6fqrwmMFkDJAYn 374rcxFbvy12jCMf 4yVwmaLWqp2bZvJh 6JqBfLVdgtCh3kP8 6WQm7jcxtK3yGrVT
AKtaq137yBC2fMFL AXDH7JPy8mCqftLN AXaRkNT3VYgZPKWJ AYtZxpP1ad6gjVny JANLTPHZnmRVFaWB KA6FGdjZC1pnvqRJ PB87nzmcpYkfq6ZM
Ppr6DkXHCqaJdGRF QTg4NWJtmKG3wbFf TbXH6ZY8WpMxwF71 W6cJvhwRGy7agCX1 Wkah8KTyNFjfJnmp YHtnRkJMGpNqDzFh ZGXgrFjdNA4mt1n3
a9G2fXTDkzmpjVBQ hmTAM6Q8qF7Nr2cg mVjQvDcCX3AgNdtG n18w9Rp7YW3AMJP4 qDKvApnrMB1bRYd4 qcrJjz9FPC7NQVwn r8kdCj6PyhGbHWmN
vK8xCprB7TN92RXk vfJAZBVzbyF3wtTh wqFpBQxzhfj412mZ wqhxRY6rb8z1CB4Q
