# EV-0358: A casting or stunned unit dodges, parries and blocks nothing

- Claim: A creature or a player that is stunned or in the middle of its own hardcast or channel dodges, parries and blocks
  no melee hit, while misses and glancing blows stay, and wanding does not count as a channel
- Sources: Warcraft Logs (forever.warcraftlogs.com, zones 3000 to 3006), every fight of the reports listed under
  §Reports. Hits on creatures: 387 reports, 294 of dungeons and 93 of raids. Hits on players: 781 reports for hardcasts,
  237 for channels, 927 for stuns and 76 for wanding. Not listed: 2,810 reports with hits on stunned creatures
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

Pick 4,000 reports at random from those after 2026-12-01 with a stored event stream of a paladin, warrior, rogue or druid.
Count a player's hits on a creature from 20 ms after the player's own stun lands to 20 ms before it ends. Expected is the
same player's rate on the same creature outside it.

|    Hits |     Dodged |   Parried |   Blocked |          Missed |
| ------: | ---------: | --------: | --------: | --------------: |
| 144,350 | 16 / 4,431 | 4 / 2,505 | 0 / 1,863 | 12,301 / 11,495 |

## Creature hits on a player

- Take the event streams of single players from reports after 2026-12-01. Pick 5,000 reports at random. For wanding, take
  all 3,244 with a priest's, mage's or warlock's stream and a Shoot.
- Count white swings and the creature specials players dodge.
- Run a hardcast from its start to its end, and a stun from its debuff's landing to its end.
- Run a channel from its buff or debuff to 500 ms before that ends.
- Count a player as wanding between two Shoots at most 2.6 s apart with no cast in between.
- Leave 20 ms off each end. Expected is the same creature's rate on the same player outside all four, white swings and
  specials apart.

| The player is |   Hits |    Dodged |   Parried |   Blocked |        Missed |
| ------------- | -----: | --------: | --------: | --------: | ------------: |
| in a hardcast |  5,979 |   1 / 549 |   0 / 410 |   2 / 990 |     612 / 521 |
| in a channel  |  2,144 |   2 / 160 |    2 / 40 |    0 / 32 |     192 / 142 |
| stunned       | 22,021 | 0 / 2,658 | 0 / 1,637 | 0 / 5,032 | 2,442 / 2,419 |
| wanding       |    458 |   29 / 19 |     0 / 0 |     0 / 0 |       41 / 35 |

The classes that tank, in a hardcast:

| Class   |  Hits |  Dodged | Parried | Blocked |
| ------- | ----: | ------: | ------: | ------: |
| Paladin | 2,307 | 0 / 199 | 0 / 253 | 2 / 622 |
| Warrior | 1,525 | 0 / 153 | 0 / 134 | 0 / 363 |
| Druid   |   991 | 0 / 120 |   0 / 0 |   0 / 0 |
| Shaman  |   732 |  1 / 54 |  0 / 20 |   0 / 5 |

- Creature specials follow the same rule. Of 1,335 on a casting, channelling or stunned player none is dodged, parried or
  blocked, where 159, 95 and 218 were expected.
- Diamond Flask 363881, a channel a tank can use: none of 122 swings is dodged, parried or blocked.
- All 4 hits avoided in a channel fell in a hunter's Volley, whose buff can outlast the channel.
- Wanding takes no avoidance away: 29 dodges where a casting player would have none.
- Misses read above the expected count in hardcasts and channels. Only casts that finish are counted, and a landed hit
  pushes a cast back, so the finished ones likely took fewer hits. That would raise the dodges too, and there are almost
  none.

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

18N9ZA3KynT7mLYF 197GKPBNZHmvRx8a 1BG3RTZ7HdjxWwNk 1M4n3h6HCXTkRLDt 1MznThPmx7cZp9N3 1Vk6vYBKn8QptMJc 1X6Z4gnF3AQ8fT9p
1cxR42GTLMfptBKD 1rYb4GWtg3PAvzZc 1tLKh2DNAYJj98Cz 24bFZcV68KNQHBWP 2BT8vYdpCabQrVPA 2Hj3F7wnKkqtxC1g 2YFbj9rGAmLa4f8Z
2YwZhavdn3716Ljz 2ZaA3C4jQtVfqz8x 2b1RKNMXH4nQckVz 2jR49m1qhKfFL8xW 2jpLn4a9BRKyzGt7 2mJMTfvQ9YjRdkqt 2ncTb1m9KztGZRyQ
2nqd7pwxRtaZVrmb 2pP4qFHjAykzfY6C 2pvAcZh37wtyWnJH 2q4NQVhY9MZt8z1d 2q7XdBJ6kwV9ZtTN 2vdZtqTGAfDcLMgV 2z1xbFgaBNJMmq6G
32PD1qWgkRFh9BjX 374rcxFbvy12jCMf 39Px17vwVKnABbNf 3BdJn9ftpyHxAZkW 3PK18L24NdgHcDmB 3Ppw9NatJWnYfhkv 3PqGf2tWDcma1pJ6
3TQHj6FbpaDvYqWg 3X1g6cPtRzBa9AxG 3X91CGPAf8dpF6NV 3XnFaKfNhAGbk9QT 3YKtN9daXR1hycAZ 3kfn2AvhJNwdxHXB 3nwzaHfrXjqDdChV
3pvnWzZFtMT7mfYg 3qxyQFY2BX1P6r9K 3yQg8wAMvcRFjra4 43AbhrVz128CfqyR 46JabwNZHyzd1jmp 47LtpdPcC2xfRKjq 48GMArWxcdKwJ2aN
4AdHWQLRvrPYawGz 4Bdf9FkPWpm7zqQ6 4BfvRHVxb9Ga83jT 4DGZQhzfvP7VJc9b 4Kmt1nCHpNqjAYQM 4MqjvN3PZYGwaKxh 4T83rKFRnAwjWPYV
4Vcb9kB2vLrZPxzM 4aFQCtYjfBcpNWhg 4aKjJNX3BC7WpP8Q 4bR3PytvwAYTZWHN 4c6Q8tPmwjM2KCp7 4g3caTHr9tLYJmKP 4gTk3vL2PYdwCqBr
4mQ7Bvjab2pP38KT 4mhBKgRkH61CPpJA 4ntHaXbf8WB26pT1 4vMZngqRwHVQAjY8 4wY9aGXTdZpjBhyK 4xpP9RfQbhAYkVzr 4yVwmaLWqp2bZvJh
4zm7jA93wWyLKkGc 63KfZjxaWXbmcNT4 67P9HmzTBRQFtaZp 68bvCmkfMrcW9Q3R 693ZdQRzcJ1A4FXB 6A1LwbTDCNk9RjFf 6D74Vd2aXG1vQrPk
6FcMav9D38jpPLZH 6GCF8BVWvzkHLMr4 6GVrTAXaPjCKDFZ9 6HYPR4AgbBZhGxDr 6K41NhWARrCnpz3F 6MPY2nVNw9m38xkJ 6PWX1wAZbxM3NR7m
6ftHXR1yFqnP9dMG 6fzXyknKJ8mGTcYx 6m2ADnYBzQ4gpy1j 6qVDCtkrfdRXx4NJ 6qr1mALc3tvkTX9Y 71ZbWtvqHT2A3dwx 7AawF2rJhkztBq4m
7BZX9JdtgPhCWbp6 7CrAZ1GtMcRKypHh 7G2zg6tw8ZKfcA9B 7JNZVdRfawc3hFMK 7N3WzpdFJLMwG9BT 7PRrwVbT43HnJjha 7QTnMNFcyAVGbRYf
7azHtchRnwYPpFXM 7c3V1HXPBd2nkpTQ 7dvHWZmXx94yBTtC 7kdMmHJn8Y14xrjy 7pmNAxJ1zMtCWBwh 7t6azg4pjkwDfmnd 7vgT3DGHpXtyVmk9
7vqcJzPQNrxwRkZp 7yfAgRKxhVw268qv 836GNP2XLfCmthJM 86gHNbLMkJa71T9h 87nHFYBgjRTJPtqm 8DCNygzfL2tbPvRx 8MHmWKkA62zafJtj
8N3bGZAL2TwXfKn9 8PVWKvqNCHJ7ZdGX 8QTavAkhz13yPFJw 8TYCybJwdzcBarRn 8TfKyQYAwXNtcgRv 8WZymTAGdzqBPj2f 8ZYv39hQrp4gwJm1
8fK3g4kJbZDhpw1P 8m6wGNf2c9b3FDM1 8mpd1Cab9zWK2cMg 8nrtdNZRmzWfCx1X 921bzHJcQNBm4Ka3 92Pmy1J7Qa6fdjvR 97p4WFQc2btVd1f8
9JAcqPr4bkZgD1NH 9NC6ZYQfXPK1R7MT 9Q3fgbCWn8dDwHGh 9ZfFhYpC4NTqBLzx 9gbGMZWLkrKPt2vY 9gnvKL86aCF21wYG 9khXnAv7Pz3rmCB8
9pjGtgqB3MK7JCnF 9pq36DG2yjnMdHJh 9qCFAZcyPRaMLzpr 9qRMKrLD72bQhkTf 9rW17gxkfyQtFq84 AGnxyWaLTHVdJfq7 AJ3CDjan4YRN1zBk
AXaRkNT3VYgZPKWJ AY7wTvmk9FdrHjfp AgtjCQGzcvLRJmWr Aj1LWgN4RwkVc8qy AnBNT7ry1mXFzxhk ApwD2XNCzvW8VG3J Aydk42FRG8g7LbvH
B1GmJg4Avfrc9NQ3 B1nfZCXaw3D98Nbr B6bCJ4nd72HjFK3f BCT8yq39HcZb6LAN BG9FCrkZtNhmHL8Q BHvZC1Q9q8hfJxdF BYcWkJxZ9Lq3zHmv
BckVaYZHP2Rr96wy BdarNxv6ZYc4mWRk Bfd79CjYhT4QgGra Bjy1mgVGL3FAPNcx BmAFZg2tnjLVNzwh BvnJP4H7z1Z8KTXh BywmTpWhLKrD4AGV
Bz6R8JwxhmXvd92M C2JgdNfTwXL6WYGh CPjvnLA83htxF7y6 CQBtv49VYqF1ZNAn Ca3PbArfcHKXtp1J Cd7GcPHqpwvby2m6 CdrWALmNTJjb4h96
CgtANaQPpjnfT7q4 ChZGqBDRbHMg4KXk CkbNFqLGzXT6Krn9 CnWNLzBFGpfm6hHw D2Hk8QT9r3mcBpMn D3jHBTVFqRr8mYNP D6BzAM7aGPnrbYXp
D872dTq91VFYCynL DBHTqN73vXf4rxKm DF8K9fpc7CMBLgda DHfGPWt8pNrTwV1Q DJvZL6xyXjfRr7VW DJyLHa6AvdNGWRxK DN7fRWzLKMPqkV3G
DPCJ3t6vgTcaw8FG DTMWZ9YmgQray7hz DXLCjTfAtqYnrZMa DXbfcjK7YwCpQ1mH DdMwVBjyLbNZ4afz Dg98WcQMtVPxZj6T DgM16WnKVZxmXpRL
DnGAPaCygmQFvpjH DndNKwMWb1FxYqpr DnmQprvKqZGJTAMt DpCTYJar6bWKm7HP DqxwPF6KnJvpjh48 Dy8npcPtbkvg3HNK F6WMd8RmjBX1Ag9c
FB1vtAm8y2RX6zVP FGJrCHxWvB2TZKnD FHgwxC8PpyMTn7DX FJx9tznB3ayvgNkL FKxkC6WwDAbjmqXc FL7wPngt2dRAXjGT FLrtC9dDNhYfyJ2b
FMdrhf2YcWCJKnL6 FN8nTY4JvtfA3Rpx FNR4xbcX8fgTGDzw FPZXNVJdw6xW2RCv FRz7MTnNfmw86J3h FTGV8AgMWXxpk1ZH FTrcZQhWpyaRqAM9
Fk13PBNHbfdhwXy8 Fk2nmGPAqBzr1Dwh FkZaLNvrwWRD1q6M Fnx63hPALjMCkdQN G3Q4vK1ZBgFxPhrz G3vxjP8DRrwZfVmB G4PNt9Y7v1TDwzfF
G6ZF1AN7hJX3kRcz GBPbxtH7rDvAVzqL GCNQXKmwy9jdPxBV GLrRgJ9nd3FtVMqb GWchnL1zxywH2rJv GZYHfWAzDNpLPnkB GcVDtWQprfCz9RaH
GjkAThZv4XVPf6qH Gjwk79CFPr6AcpQT GrfpWKvN8jxzBA34 GvL3p2wg8964YyaV GwAkg84DK1a7J3qx GwrcFTJHm4VXPvx2 H4zXMRpLWnYGhyCv
HA1XnMkwBChcym87 HAqf7xpzNyWV8FJa HBmkKGrqnvc4ajyW HV3JDKYqGz2rvxc9 HjK7q1bfFNYTvx3p HjKaL83YF9p2AGq1 Hk2qn7P3DtVzfvmK
Hpq8Wk4CR2YrBX9D J1hzHcrZTAmgB8Dw J2hbxj19frMdZczk J6rfYDFgW17GqQw4 J8GWNVvd4ymCpYK2 JCb9YW3KxHnL6dX4 JCqr7mF9ARP1pTjD
JF6nTvfqaLbRBkHN JFBT6dHcGVXkb8vZ JFQmL6WGXMnA7zKd JGpaX2TDqgK3CY7m JLgPDpWk1YXm3R4N JMVD3LbHzmxP1hCf JNnRhYDmf369kQTH
JhVTdRv2QD6wcXPY JpVM1h4jTWdmYNbB JrNyf72Vhk8CY9tG Jwxa8DAyPHKZY97F K2aHVxN1fB4PnwQ9 K3acXR6D1MLQBpG2 K7rtycAnZRhHMXqD
K9ymrwXB1GcLATaf KG1p32jtBqJcdPrz KZ78XWTbRkG6jxg9 KZD7tv8pJhGFXPMb KcY4DgXndAC2ZLmb KgPA9dz3hc4trZmn KmL6pt78FYZ9aTDX
KpxqAk3DQzFHgPVZ KwyPN2cQzTkD6W9r KxVfj8gPdkYWB3ZR KxwvgcDa618YWbG3 L6nvw48dGqKDVZHT L8DtxFmBP6ZJT7qG L8XxaWyJhjPp6RHt
L9YKG8TCAfJ7DPB3 LC7KkJ8NxHc1QVmB LFJtRCNAgDzjaX1n LGC84FyAZkJQn2wM LH3zgJhNfcmW647T LJqaxDWcHbZfmrVh LKChvDGwZTBb7J1W
LMFP97Xvfm4Qjwzq LPG93DRhmrWvnCHq LV4DHF1p2kPNMh3x LWjwrdaHqmVh71KB LXNfdJP96rC8pKcA LYgHkJNdCj9BfqAp LdGkF1b26jhKpJqR
LgdM8QTkftRc7Nz6 LhPYGVbXx1JHRfcn Lhmtc7HFPvWRbf9y LpnbvAMjYyFVaWDf LqQcdt7FyR6pkMm9 Lx8kvt97T4FwHmbj M1wWfhmNdbqVA8jp
M3XxVp2R9QvYrqZF MBn7aqgPKmHczdxX MCVBjGP64QtxKqhY MFKAGt3JY8dyZDP1 MHvakdBPRnQ8Ny3g MQZgyqNVcJa9p3bh McX648LJ9FArKnVH
MgdPwmLpK2yjG98t MhBjzq3vfKnmQHD9 MhQD8zg1pHAPt2Cy MrBXWb2Rp3tNngfD Mrvf4nJcw3XzCx1G MvdqH97r2PZtT1Ly MzXBtq6jhL9WTCw2
N2zbPWj1dqAhMKfT N4X76MDnjcB2kv8p NCF2gXwYZGPDh1VH NDVWmY8AdPJtprvT NFpw1c3HJYnKRhtA NQXyW429mZhvMYzT NXGzHcAbxFvPqp28
NY7f4xjBrGTXyR2D NZFHbwhRMkV2TKfA NgHfxrcqndMkYyZ4 NhZkvAjdMKgyYRQ2 Npwfg7QXLrPaxKHv NrgfXc7jHzYVtZ6L NtQ2hYjZkHgBvX4A
NwWxcH6J8FkgZbX3 NwdgGyBZ3pKaFWfR Ny7AfJ1MnTgVhXG2 P4gt9HVMw3BQxfLh P4xQ79T1ZYt6FJAH PTg8fGXYr4NWhjKA PXcnf68jgmGMtvHY
PXgmkzt8d9fCFncZ PZvmxC9MVfTKJYBg PbMCdXkpqQrWzBnt PkN2j4pKB9YMvnzR PkcqK4MHBA9mTGb1 PmApxyQWh9M2gHnj Ppr6DkXHCqaJdGRF
PpxGhDnwva2CBRW4 Pq6vwyK2N1t7xFzb PvhNn7W1qTLQYjpa PzLvR6M9Cp7kd2KF Q3hnpyMG91ma4Jxb Q9MTYRJyXjAqW4v1 QCKDyxrZtkH9wNc3
QFWbvZtJcB7jKzVr QHkYPMJCfpwztGyr QKaXAC6xZMdfDRBh QP4Yjwa7Gv3m69bH QR6pc2JNFmVBGx4z QTZ7LYR9326gdPzV QVpCFvrGK3yDmdxT
QYD3kGfHCLJ24xcK QZLNxydM4fPzC7Tb QZfjq42nATY1hD3x QZkHDWFMP2KL8r9g QbZGMCt4DKJnAa2p QgbMzm61LfHXkhZa Qjp3CLGybTJdYvH9
QqDFc4PCfgnHRT3B QtfMx7XDzCYLV9jb R1ynGzAvLXd6Pxhg R6Hpjx4WYQq3zL9k R8wdvfBYCymLFPtX RBjgGkMa97P186tz RCxDJFwt3WBNg9hP
RFQqDT3L7ZMGjbmJ RGV2WatZcPC8yzbF RGyZ1ka62r7nzbTN RHDBf9Tp3728Pk4w RKNnWkgqAfLwxHmp RayWJ1ATwj6QCXxc Rc3Nf8kVqbHp7MXg
RdTwLr8M2WtyKxA6 Rg8CGJ1LdAnfW9r2 RmFYdGTkt1Aa6p43 RmMfybv1Br8GNTtn RqMNvZkzWt73ra29 RyYXjw3q7CPcAVNb Ryj7tgnDH3qxBbf1
T1ZytJL6xC2mdbwf TF1p3QZYx4zBVyGh THFVKjg9yAzPNQah TVRhMZXdBPGAqpKz TW7DhLcz61aYH2px TcRzCgyt6q1HbPr4 TgxHWDPA3GbrZ1CN
Tk7bQjRG9vnFrJN4 TkHYGX9yBZfQLm8c TmLAxcdYZyGghrn6 TqDhbnFCG6xNz4fM TtF7h1398R2fYwdg TyF3z1cWZ4PjLhfp V7X4z3kvwLF8a9KN
V9tgJ4pmQ32jw1dP VCHZwLdtDqM6vkmx VHcK8Y9DLNzfypnh VKWZzGna3Np2YjP9 VY1Lxv4wyfXAQR9F VZmfb9yLrd1hzXGB Vc9DMN1xgWJnKLGQ
VjWMDgcBt9XpaQYf VqMaJFvjYN9t71g6 VqN4HyJWrhK7CYPQ VrcgpGQFhWYPKCZw VrkCzp7aZWw1vtGR Vrpw9czXJ4ZbFH3G VzrPNRZ1TJCnHmYp
W1KLv2CdX6paQ4Hj W3ABnHFdG42LY9mg W9t6gXbMKwCHBR4z WBjtPFqM1zAwfm2N WC1bTYDpq487Kcmf WCzAKa7nrZ48bDBp WDwkTQhZjnRH9pPA
WL71TBzKCrh6PNYQ WM6k1Xyf3bLJpY7w WZMXK2brn3RDgkxj WawHTfqvQDFXr3Cm Wh7yLRQ8rJzax9Tw Wya3B86m7QvYZVht X89cHyJ2p7TvBCmt
X9M2Nx4ybQwAnJ13 XAftaRTYKVd8QcHW XD8GBRn3jMVC2q4g XDtVN2zp3k6HbFWY XFPMGVDBQ3WjJ2c6 XJFgxfLPm2MZYKyG XP7pf9zWwYqnghQr
XQjazqWFL182ZykP XR6yn1GTHMqjwLKN XTPWnZ1BjbKYDAgr XTw19PapAkxDBymH XV9ywjqftgCkPLRx XYBhcg6vPWHr4CTJ XYnJRH6vc3LDVpbg
XZwtfHrQnjhKdcDG XaTR96fHJYq7jVxQ Xjt9nqaF4QmbwPTY Xm4Yp8yZVALctdWT XmjCGAFWLqydz8w6 XnfKTcF7qLAbyW1B XpmW4kcTxDbCtM3B
Xzn3a7NGmWP4jwDR Y1agbXcVZC34wJDQ Y7LAaRqpdN6kDB31 YAhj4D7tRwBvfPqm YJ7jRPGhKvVZ1LTa YK1t8MvAapyBN3F7 YLMKhTFc3WkQj2pH
YM2WhnzGPmKtaRC8 YMW4VrQXwF3RTjap YPpd2X9gJAG1Zr8b YQ4mcqWXVCJMt3dr YQMd79ZbDxvNprR4 YWzCTR4nhd8pcqyw YXx9qd73V1GbT6jN
Ybf7rx4t2T6wBFmX YhFaBwnGMXVckHpx Yj7vaPq6LdMhyHGV YmrDkTGQ7hz9NbyP Yx4tKVzaj1GdLg9A YytVhnpmCgX9fRkP YzhxtVf7dQgGvnJN
Z1m9HQjxF4cq2akA Z1pH3hv6wgdmQxq8 Z39wVmTNJKFdQnhM Z4DbQqxvVpwAGnBa Z7A2LWNYJ6mbV8jc ZA2rtfM14NBgD86W Zd7tKJA9mpWXVPyg
ZfbCn1RQm4DAL2kx ZfdVwHApkYJThLKb ZgmpWadr2FxCNnT3 ZnDypG3XwBaFR8WH ZvbhwzC3LxdjQ7q2 a1jBHRZYgMnNd8Tq a2R6kTpAGjVqzXLd
a9wCJHDQMB473WGy aBXMPyx37brQtz84 aF1fW3KBDqVrcxnM aMtbwkKC8TcqyD3Z aNFc9zr7jvRmTVPq aPjh4xwB2cDgTLCb aYB1cKCyzDxbHLrV
aZKn23zwDA9QLrBY adFGpRK8Yz79VkwA afvQMLrXynHA4T78 aj8YpHVG7fMyAth3 akFZRJQKHNzf9c4y akhgGywzCPYv92KX ampN1BJLXj7Gk8wZ
arkQxV2qX4JFt6pv at7AcZqJQLvzxp2B awmL6ZFpT1z38WHN b32nG9CZhRxKjYB4 b3AVHmWyjpJcv6dT b6wrhdLjcv7xTzn4 b8M2gytCzfXd769N
b8qLwtRCBXZxph7W bAvZ9Gk2Fgdt76RK bDWJ1Y9fHPBXKmj4 bGPdanqCHkBvTyfr bJ6yZVWAPgvF3Cf9 bKAfnv8mhtPVW3Yp bKf9WJwdM6cX2P8C
bKftjRc49a1GTJdF bLtjZ6pBQmxafJYW bNABhTc7Pp16xg2C bRGMcgvY4q32P9hK bTXpL94j6cJxdmKB bdN39Kf4gC1vmW62 bgc61QLNVhJaFpBy
bh7nHNBpcL3tqjCw bm1qZVkjyv4adYxC bnzpW7rxHcmvMAN4 bpvQWraw4zcJfdXm brj34aXzfJcwmMHg btQMwV4pr1nzxP9R cB4wkmazgfjZDrdY
cBWLfMPXvkT3FDzJ cD3B7tLkyxXjCvJa cDJK47Y1Pmtk68rN cFMRxLkYZWTBg9Nb cPHvhYGn92NxKwAT cTftwQa28Kgm6jPv chZQjJRrDCqAGMwd
cm2fjvMtbDLwAnCp cqrzpw2yWVPLRjCY ctRZ6gPpwjzTv3GC d1W7RBkTG4vwHP6y dFPyT76t9QwncGL4 dFbcvGxWRgKCrD2y dNWFpAGhvwDgxXP7
dTABK2n9PrVxm764 dTvfjQHZw9ykzGam dkPLQwNx4f32mFgt dmJa8VpMGTktw37q dn8KWjGgcxZVLJf7 dnVQGC7BLh49tpKy dvmw91Xj6fDxF2qL
dzBj61qtCJpMHRWn f3XrwK6cnGVgv1N8 f6Tw3HhFXnCW21LK f8vAZaBDXqCP7Rwh fDGj8K9pw6Fv2QVm fLhgGnyK3J7kMTt2 fLtXHqhgP2K8AWCd
fWkyYFN3tV47RwGA fkrwyKLQgVFNDcRJ fmGpMCZL1KkVWD3A fmXBxh6jCMbYJG2d frz6cLmGdHJpZP81 fvYGPBrMyWx6nQNg g4yvVnHjJL6bm8tP
g6Jk7qHhpFrGtCf3 gAcYQ3pfGrkbRV8n gCLfA1p7rk2Zj9cF gJzjqpYMGFA4kmC2 gV1GvLFb4dRKaYqn gbx6Z2BncNzRrKj8 gcYzjWCDxKkrph1H
gcfnPrxXaM1N6jzw h1XwtyGY3kQn46bq h3AjgayZFfPRtWHM hJHMqwB2yztrWjkV hJQn4GVcvd39W6fB hLGM8pHayjFCtrbf hYnc7Jb9QZr4dq2N
haAPjZJnx3q8fX4z haRBt7JDdKzZN2CH hbMAyZPxmKpTdz1c hnYRwcbx9KzNkyGZ hnpyTZ7qP3XwvFHk hrm87B3aXypkGJzC ht3zwmNQMrqxvgbc
hwTJ8R2C97BatXGk hzf742w81FWPZ9an j2JLyQ9ZcFkGnBrC j4VrazNk6Gy2fFCw jAqF6Hgh7NJLxtKf jDfTv1HZtYWcGn4y jKc4fqtYdwXMZ3WV
jLTg9tW4bAfrYwDc jRKhVk76wZt1gz3b jXTGJ9FyvkC4NghR jYk4239FdgGmNtqr jdhzAqv3cFDKfabk jfa9nzkhdB2Lv37W jhPzgLFcZKrwDC2k
jkRghm61ny2HMqPK jrtqFAM7Ba6f32DY jx9c6BYMRb3p18Cy k3yRPYJ7Xv2zb4WV kB1JVpDrg49Nvz3x kBY1zx3M29RN4Zhr kKhYGpJ67Wq4rcZb
kMGXd67HNJpwLthA kR6J1GZXb9B4PfmY kXG9jWJmnKyh2DQa kdgZLHTjybGntPaB kfWmtQcGNav6w7Fx knjmAf839a4BwNgK krmztAvyCMKaxTP1
m72GNw6vVdraJkp4 m9r7MFyGdfc3xTtj mDcC61dgqbTYvyfN mHaGVL2v1CK3ZQtB mJ4zgHXqLabpfvwx mKGyqpR6J3cXNnDg mKaxW4rqk6ZHQGc9
mMgYy3HGJh248AqR mRXG3QZpJzfVvwP6 mZ8vcp6YWHngXF7T mar8RQ62f1bgDvCT mcNdGWZhrzA1BM4V mdNFGxjXcb8pBMJT mdtTH3MWJCLarkfq
mx4QJYTt92ZPVw1X n2b1BrcZK7JTxLAz n87vzZd4R3D6QAVq n8djGDRphY3k4ac2 nBNpyrfkaRvj39DM nFwk49vJXCWhqHRT nGAYwfch8BqKL4M7
nGLgZBYfwphm9Qx3 nPYd3GXJjHTA7wzB nXF31HYKqD4ywA9Z nZVy2ghcmzp4jMLT nhPdHwZDpzV3bLrT nqjdb1TNDmPA2tM6 p2JHrKXGWNvBVCDq
p3hTzLW8qrPNbX9t p7P4TLWv9d3mNrwH p7TfzxH8na2WMtBb p89BZDC3NrLVKQqW pA19jchTQgrVPWHw pAPXRKyw9zvYh1Za pG6qFdbgAB3w4cjm
pKFP6tDQxyHG4RvW pXZKm1nqgj8V7BMr pXtVcjK9xbDhGBgy pYAM4N8b1dHh9XKB pamLk3rQ7B9XfxRZ pfYXxVn8CqB6HQwc pjBR6gnPT3f4ac8F
pvZwATMB6Yd7njrN pxrctnJdKm9L1wPM pz4XVnfwq6yQ3ABH q3bWrawDH1ztBFL7 qAFL1ZNgxzJGhBcj qDKvApnrMB1bRYd4 qGPwkVCDQB46tyLN
qK14wRhP76jVFYyJ qM73JkDBGnLPvR4j qNkPTdfKW6yhQJRB qRQXDNTBYk1JP24W qW78LMTzXpmdYwkv qd6Yx91fyAkaXtJv qfjQmPpAr1MNbzJV
qgHa7bRX2jJ8ncLv qgXjkP8mYRGKNBbW qybAf9DVXTN8ZhjF qywKaRZgrjY9XNnA r2yJK8MxBZqCkwzc rA91YdnNbzpv2cWG rCwX7nHvjbBFKRYG
rDdJtbjH4CGwB7an rJm2MdFKQhn1LbxB rK9RfxwXjFcHy182 rMVLhXfzQpD7y3Jj rTnfXKv8R12haQm3 rVXdCYhqG81tPbD7 rXCv1PdAjZGTJcM9
rXak6mZ9CpVMybP1 rXg68HfRWJkLKP1n rXzVyYag9DhZcd4C raWXz2wVT18mR4AM raYGK6zP8XWtyfvD rcmtKTgMPy7d8CHx rdCQ1RHzqtnb4yX7
rgAGm6CFDp3afnjq rjF8Lq1n6RpMk9Vy t2MDr83bWCPGh9Hp t2PRJZa7g4jdXBkT t3QYwDCpXaF4v1AR t6YVDmkC7anPWvXT tCBwX73bcqJ4dfNv
tM2kbxhRYPDcy8FJ tMv2zYjf4gcbq9ka tN9FHpqPmJb6YX3K tPYh4ZXHWrqxyL6G tRgZfn7yCxXw3QM1 tbxAzw2YdKmrJQM8 tcxND39H6LzBKAQb
tf7qRPgKdJ6xFjC1 tjRTBH6JPAb1LMYX tmdv192AWMDrQ7Z8 tv1RpZdwMzxQqLfK tvBJ2xMQTgWq6P4F tx4p8B7WvM9w1kqR txcFDyBdwMRWZkLn
v1QTCxJtc6nZk9YN v6TaGWXLNMHkcQpn v8bckNmCx3Vnd2LJ v9zJHgM6Ac7KX4rP v9zZh4QbnWX3YBKf vHFX4Mn2pdx3V1kr vMJ6zHpw2KgXnCLF
vQCtLcPZTd4jAgDa vVzLqXkaCn7d6cwN vX4V1Mprh39HFTtC vYK2QhFHjAbPc4pZ vgRyXbV3pG718WqQ vhbqgHX4WdJaVN2A vxKhAWGqrPM9bm63
vyt31QYLaTWpRzDj w1L2vMfBbAhH9kjy w3bkJQT896v7CzXA w87JmAtnV6dgj3KQ wFh4VBkdp3WA6Gbq wJbjmn6pgzAkRGV4 wJtyv72HKfYCzPRg
wKZkGnWpYgRJBdLc wLMy6PTJCgVdXF3K wN4nKbm1HVdgJfWT wTr4j19dN8anqVRc wYvmK4hZdpPrH9Dj wbhyHDtxF2CzqVQ3 wfJQC2hxaRnrYL7Z
wqTn9MdbH74zNhcC wvJ7xyFrRNjZ4zaC x2FG6bAHnm4dQP7M x6LHkCzqdJvpR7bN x6hgrPqXTjQzDtLJ x7QkWtfNZTnjvVDA x8GndFjP17kJZRDA
xGTnYK8DgBaRtMHV xGkz3D67KphYvaXg xGyMqhDW2dA837jZ xM8cjYKtvyf9wQn6 xQcNCh13KaTGwb2p xVT2MP6DCHXkyjFa xbMY4LpqG27JH61N
xbN23q1D8TtzLnWm xdgyZB7HaFqJX3LY xh6LQWFpCPdH3Rr1 xhJrfQM1Z8Tn9Wvc xkQv39PbMDc2YGFT xpnMLFvW7fRPrkVN xz9KAVMY2yC7DPav
y73DzW2Jg4Fn6YN1 yCabJDhpjAMgR3Zw yGNA982fdZKqnRaT yJaxznmRfkDtvr4H yJfQbFrY4p7ZK16k yL4ZQAwxjmVtz7Rk yRwZqGcH74g6Xx2m
yTBG8ntfDdQYNWM3 yWfH6zkN4wKZ9YgA yWmvXHxL2b7zatgV yXM9cWqzV13a7dBK yn6bBRhAMaJkPmjG yrfxGqLwCHbJYvn6 yrzHwqNZvYJcdBfV
ywJZARC7j4tzkFMn yx2rLaH8MKD7QnNT z4TLPh1MRbk6Fcr7 z7vn3M1paPF4TJxk z9P38LwV26HZgMaA zJMaQbYvPTXZfyhc zRCbP2gx96LF1tp7
zVMCWkpBJGyPY6m8 zWJPXLZhV4gq3vxC zYrPhHV3NmMdva4D zZxD87HbXT6R2fBK zbPYQ7F3RLWV48jd zcV2TDHxRKn43Fh9 zfgVthJ2Zrb3Cq4Q
zjfGygL1x6wc8Zkd zqRW6j8dm2aBTxHX zwdbGQnvMpK3RFaZ zyna8LFBTb2vNwhH

Players in a channel:

12ghYWaZDHyvqJkT 1Vk6vYBKn8QptMJc 1Xd9BGaNk3TzrQY6 1dGqKHw4ZNAJkrz3 1mtJwCfLhH79X3pa 1tLKh2DNAYJj98Cz 1ztgBVvd4Gj2RP3X
24bFZcV68KNQHBWP 2HFz7q9gQNPVDtb8 2MczmH4pRBYGZ1aN 2TFqzKPtWMB9gLay 2pVaxGBkW76ymh3C 2q4NQVhY9MZt8z1d 3X1g6cPtRzBa9AxG
3YKtN9daXR1hycAZ 3tC4BQv9FRTZWjNP 4MqjvN3PZYGwaKxh 4THzQc9hpZLyFxBa 4ZKLzNTgYdPMxq6y 4aFQCtYjfBcpNWhg 4rqTwCLvH3KZ26N9
6fzXyknKJ8mGTcYx 6xBMKwkrXgHjzLQc 721MGwd9F8nDfBRX 76y4pac3C2dBMNAY 7CrAZ1GtMcRKypHh 7JNZVdRfawc3hFMK 7N3WzpdFJLMwG9BT
7c3V1HXPBd2nkpTQ 7hCHpRwKLvny6gWt 7tbNyDLHnmVjpfRP 8B31jZxnfPkLpAdy 8N3bGZAL2TwXfKn9 8Zx9VYDn4Cr7WJ3P 8dbH4QJFjKcVLfXZ
8nrtdNZRmzWfCx1X 8q17jGRfgLtAX49c 93VGRKfgbTPhdJFC 9FxH1g7QTAbz8qw6 9JzHkfnxy78FRvYc 9YRGmHxBcryv4DTC 9Z4KtPT3YwN2rWAx
9ZfFhYpC4NTqBLzx 9mTC1vwjF3kxr8fp 9mb1YWTXJn4H7PB6 AGm2Q3BnJPdkf8TD AXaRkNT3VYgZPKWJ AY7wTvmk9FdrHjfp ApwD2XNCzvW8VG3J
Ax7pCG2nZa9RmhrX B8GkZtPQWfV7wqNh BVL9XwvmdNHtzgxj BVx8LGTbPy6WhJFn BYcWkJxZ9Lq3zHmv Bfd79CjYhT4QgGra BywmTpWhLKrD4AGV
CDKRNyJbx4tBzXHc CVMkwhQtYcGAPn1y ChZGqBDRbHMg4KXk D2Hk8QT9r3mcBpMn DtMXGrgCv3Z6YNfR FGJrCHxWvB2TZKnD FJx9tznB3ayvgNkL
FNkQRBajxCp4rTL6 FWvhxMBqLT9pRZaD FZ3p7zhMaGxRvYyj Fw91xK2qg3LpGy4M G3vxjP8DRrwZfVmB GWchnL1zxywH2rJv J871DQdBrzTLYG4x
JF6nTvfqaLbRBkHN JFQmL6WGXMnA7zKd JGpaX2TDqgK3CY7m JLgPDpWk1YXm3R4N JW6BaxGdYN2kX1vg JhVTdRv2QD6wcXPY Jx1wKZ8BYhdkHrTL
K8WxyQZFfwtRAdJ3 KH71akchy6Wrb82V KpxqAk3DQzFHgPVZ L6nvw48dGqKDVZHT LYgHkJNdCj9BfqAp LhG47C9R2nZqAKfQ Ln8VPBtc1RjrYmZy
LqQcdt7FyR6pkMm9 LtPjwhNWYDHq2A3k MBn7aqgPKmHczdxX MCVBjGP64QtxKqhY MHvakdBPRnQ8Ny3g MhBjzq3vfKnmQHD9 MrBXWb2Rp3tNngfD
Mrvf4nJcw3XzCx1G MwZcfaRyHb7PJhCW N4X76MDnjcB2kv8p NL7M21Xjxt9rYq6z NTrdqgHKLDaMx3VQ NV2Azam8FkhBZXRP NY7f4xjBrGTXyR2D
NdpRBnk3TGc1y9xf Nf3vF486LYxpb2td NtQ2hYjZkHgBvX4A Ny7AfJ1MnTgVhXG2 NzjPtY1HB38ACT9F PFhapHT7JNQtgmr9 Pa1Fzkr7CxvBgRtL
PjF1zbWga9DAX4NZ Ppr6DkXHCqaJdGRF Pt6NHT38fJDjcphL Q1XV84zABMZHpLRN QzwMynxhka84KbRV R8wdvfBYCymLFPtX RCxDJFwt3WBNg9hP
RHDBf9Tp3728Pk4w RKAyXhF3rvmna681 RV2bT4KhNCAMJr1Q RmFYdGTkt1Aa6p43 RmvGXfZNz7jLVhF6 RyYXjw3q7CPcAVNb T3knAPGrZdDt4LxM
TGPafQ4ktYbBAhXn TkpYnVbwCgaLXzN3 TqDhbnFCG6xNz4fM Vrpw9czXJ4ZbFH3G Wya3B86m7QvYZVht XGDVZRCmjKpBhkz9 XTPWnZ1BjbKYDAgr
XVBnM2rvGCWHhdJk XkgNbTq1PVahmQ9H XnfJL6PcHxz7KD9j XnfKTcF7qLAbyW1B Y2vW4nAfF8brD7R9 Yf41mP8rb3VnCFwc YmzCVWkZ1j3aqRnN
Z1m9HQjxF4cq2akA Z39wVmTNJKFdQnhM ZD38t7LyV4JkNbTf ZHCMK7bY4WG1Pvtj ZfbCn1RQm4DAL2kx a2R6kTpAGjVqzXLd a9wCJHDQMB473WGy
abvZnKfwAMT762Lh apHAgFjGt1bZ4rXQ arkQxV2qX4JFt6pv awmL6ZFpT1z38WHN axkR86BDKJM4Z3Hz b3AVHmWyjpJcv6dT bKf9WJwdM6cX2P8C
bKftjRc49a1GTJdF bVThpW4KDnkcGdXw bdN39Kf4gC1vmW62 bgc61QLNVhJaFpBy cHdVxLCGMtmYWz6g ck31F2jX8KfN97Td dB1qmL9z7bVCAYWw
f4C1VnPHM2LDw38R fWkyYFN3tV47RwGA fwaXhtjAcJZ1C9bq g4MZc1HmNbVkYaGz gC4h7vfz3QVGFNj6 gKJ4QjZNbthv1r26 gN34CvjWDLTnYGtf
gm3GzAvVJRLtc4fk hVvbfXgK1kQpHYDr hZVMQ7AJaL4fTYz8 haAPjZJnx3q8fX4z htBLDNMd2W9p1jy8 hvxm4Nk6zAjpPXZb j3tBkKxvp8zZnhD4
j6arL9PCNZkpTcfm jJtzM97fCc4LYP8G jNpFW2qVBz7kKxaf jR7CngyA6DpBXM19 jcfpLrKDyMwChk1b kR6J1GZXb9B4PfmY kXgHxrawh761c4fm
kZXj842bqpNx6nLR m2NkLYAqagJhwr7n m72GNw6vVdraJkp4 mHaGVL2v1CK3ZQtB mLMkgvnBV7DrJ8jR mNr4kwjhP38Rxnc6 mRXG3QZpJzfVvwP6
mT9yvVdKPRA6tbCh mkJWpXzfqa4vjtBH mx4QJYTt92ZPVw1X n87vzZd4R3D6QAVq n9pAhma3PyBG1czk nLxJZVjr1KCzMcb3 nV8TZtqJdDP1acyN
p3hTzLW8qrPNbX9t p89BZDC3NrLVKQqW pKjcM12dLTnbgZFQ pwc3QBGXjVDq1dv8 qDKvApnrMB1bRYd4 qNkPTdfKW6yhQJRB qyVmtC3QTjMwRr7W
qybAf9DVXTN8ZhjF rA91YdnNbzpv2cWG rALPycT71nMHCj2a rJm2MdFKQhn1LbxB rJw6TLdPbQF97aHk rdCQ1RHzqtnb4yX7 rkfnyjdVJtNZ9FYH
rmaXtDHqdVGgTQkn t7ApRqL18GTvY6Da tN9FHpqPmJb6YX3K tPYh4ZXHWrqxyL6G tXwPgGmHb7ACvVQW tpy6DJYH9dcb4GRB tva9XnBGdYmzbJWk
v9zJHgM6Ac7KX4rP vK8xCprB7TN92RXk vQCtLcPZTd4jAgDa vVCdFHN2TmAnYX6a wTRkDAZnm1BzMc83 wTr4j19dN8anqVRc wqFpBQxzhfj412mZ
wyLVrXDpJ4KqavtA x6LHkCzqdJvpR7bN x7QkWtfNZTnjvVDA xGyMqhDW2dA837jZ xPzbaXmgTfFCML82 xQqvX71aPDzywFKb xaY8DbZycrtPGQdL
xpnMLFvW7fRPrkVN y3jWmhKdMNQ7fpXR yBnDgrk3wZtLjM6C yJmfLjtDpYhQRkzC yJx2WpNkaXGTP9jg yhMVJH8gpPCQbAqN yrfxGqLwCHbJYvn6
yx2rLaH8MKD7QnNT zBj8xRNwfTrdYDMq zPLxWptKNQ4hCd9G znAZgFKrC89LHDxG zpHGbZ89KrQP3tMJ zrHKLBaAZWGTvY67

Stunned players:

18N9ZA3KynT7mLYF 1BdxV3jMLaJ2vrh8 1HMrYjZBdT6QJm2a 1JGvNMztXgwLRxPY 1MkFPT8pAcHwtJDj 1Yxt8dagBX9J2fR3 1b8jGhN4ALrD7wat
1cxR42GTLMfptBKD 1dgCqZFcKjJYmTkn 1mtJwCfLhH79X3pa 1rYb4GWtg3PAvzZc 1rkYxCQtbcFGwDhm 1tLKh2DNAYJj98Cz 1xnrVcP394kNBwLQ
24bFZcV68KNQHBWP 26MPK47RgrVNwBYd 291XYrR3VNATnZy4 2A4V8J1MQfFxRa9v 2Hj3F7wnKkqtxC1g 2KXWcNn4vLxkBmfy 2Lk4rq3Kc8gRTaNY
2Mh8BW6KT4naJdfG 2MkKQhZVdanbp6PB 2VdxDbMTrH1Q9Zty 2Y3whZFt8xMdg6Q9 2YwZhavdn3716Ljz 2ZaA3C4jQtVfqz8x 2abFmVnwWjZfhPDG
2b1RKNMXH4nQckVz 2jR49m1qhKfFL8xW 2pmdDF9kRNLAZfBG 2pvAcZh37wtyWnJH 2vdZtqTGAfDcLMgV 2vwd4QnJmT8BA3h6 2yanHZdDhTFkr4Mf
2z1xbFgaBNJMmq6G 328WNHkC1tLqPYZa 38FfhHA1w4y9DmZr 39Px17vwVKnABbNf 3HyLD6VNJ4p9WG1w 3M8GFLZ746BTgvpw 3PK18L24NdgHcDmB
3PqGf2tWDcma1pJ6 3RM6KPfVybqvpAtB 3TQHj6FbpaDvYqWg 3X91CGPAf8dpF6NV 3YqrhZwyxKc4AnPC 3ZGCaBYg8VjNyvr1 3jkhLyPacWBJT8dG
3nwzaHfrXjqDdChV 3pjWqfFX6YmnPAK2 3pvnWzZFtMT7mfYg 3q4XLvwh1V2KWTPJ 3qxyQFY2BX1P6r9K 3vBCjcHzdD24Wh1Z 3wFr6cPTLQpC1ymn
3wb9gzyRJafrCGD1 3yQg8wAMvcRFjra4 41TxvWJLtDHzXBpK 41nRXtr8g3GZzdVx 42bfQ19qDJztYdGW 43kbXYDBgF2JPztc 47DQkTR826gjMaAd
47LtpdPcC2xfRKjq 4AdHWQLRvrPYawGz 4BfvRHVxb9Ga83jT 4FTYKQ97LdWq8yMB 4GJfd91nzWgZRHY7 4KFjm9XrkzQvtMby 4Kmt1nCHpNqjAYQM
4T83rKFRnAwjWPYV 4XBDyKfd1pxQ6kPw 4YRzaPBTfqJMQNt1 4Yzgm7NXP3vRpc6x 4ZhPK3JGMCz8BXFw 4aKjJNX3BC7WpP8Q 4bkc83hfyndawtWC
4c6Q8tPmwjM2KCp7 4g3caTHr9tLYJmKP 4gTk3vL2PYdwCqBr 4nb3RJAHM2jFyrL9 4ntHaXbf8WB26pT1 4vMZngqRwHVQAjY8 4wxgzatvJkcGCH1B
4y3WKCZmrbndav8A 4zm7jA93wWyLKkGc 62pj7awnxBKZmVfb 63KfZjxaWXbmcNT4 63dmJkBrT2f8VXz4 67P9HmzTBRQFtaZp 693ZdQRzcJ1A4FXB
6A1LwbTDCNk9RjFf 6D74Vd2aXG1vQrPk 6HYPR4AgbBZhGxDr 6HcWzdr93QpZT2Pa 6MPY2nVNw9m38xkJ 6NxhXFLZPcvjzyfA 6RXL7QtGM3aPBZnx
6RdJtV41q7cjbQZY 6VtzYpamLfFjxhQ8 6jAFfr2dgPMpH7qK 6m2ADnYBzQ4gpy1j 6qVDCtkrfdRXx4NJ 6qr1mALc3tvkTX9Y 6rp8gm2vAcGMqhXd
6ry1XcjYHGVqP4kT 71ZbWtvqHT2A3dwx 721MGwd9F8nDfBRX 7AFw1GNPWJvVb2cX 7Bh6D9LxaT2HCfzW 7HtjQ3ba1TGWwdxK 7MWhXCmdzcHG4xP1
7N3WzpdFJLMwG9BT 7NXFRj2BcArtPdkJ 7PRrwVbT43HnJjha 7YXv3wMBznPtDjrd 7Yahd2xDPGLjCXtT 7YwvVKyQcbh92x46 7ZCmrxM1whYyTB32
7ZhakyAvbfgtL8TR 7azHtchRnwYPpFXM 7dFqWgtAHjnZy3cN 7dvHWZmXx94yBTtC 7kdMmHJn8Y14xrjy 7nZAbHw4TfyL1rD9 7qLTkJh6pyRXYP9K
7tqyagnFBRGXkZPD 7vajrzPpgdwhyVKA 7vgT3DGHpXtyVmk9 7vqcJzPQNrxwRkZp 7wRLCqFcgQTApy2X 83AYQRmFrbB6Gdkp 879cPNGpLDhvXmYR
87nHFYBgjRTJPtqm 8AhZ2mt3frzQRbCJ 8DCNygzfL2tbPvRx 8JFHVPzcxQ49qaRG 8QTavAkhz13yPFJw 8WZymTAGdzqBPj2f 8XKTpB2VPzWajJY3
8XWGhR7Am3vLTDHB 8YCXJx3HdRQNFZk7 8kFJGfy1wj4rbDWH 8kLj6TfhqMxW31QJ 8mhtrBYqRJcbZWKA 8mpd1Cab9zWK2cMg 8qKHWg6RcrCNLytB
8rCTcxpkaRBq7APg 8xNKBaFDwnyAjWGm 8yH1CxcF62tRfXbY 921bzHJcQNBm4Ka3 96m2FaAfwJtQPdHg 97PathMnzrxbLQTc 97p4WFQc2btVd1f8
98jXdvCYb3RpmVkh 9AjMkYQV8dHKtzZG 9Ccy3pXPH8gVdfW4 9DGkmdVJpQ8xR7rP 9JAcqPr4bkZgD1NH 9KqACb6knxdTZMBm 9Lbwg7z3YXZdKcCP
9PrBXMhNtd3YKR1z 9Q3fgbCWn8dDwHGh 9R8v3karhjZTnPMH 9ZfFhYpC4NTqBLzx 9ZfJ2v7z4FkPNqhp 9czTW6Ytq34M8hVn 9gnvKL86aCF21wYG
9jZF7yvfk3pnC1Nh 9khXnAv7Pz3rmCB8 9nNbay1kRdtZBGjf 9pjGtgqB3MK7JCnF 9pq36DG2yjnMdHJh 9qRMKrLD72bQhkTf 9qc7hjMXfJ2WHVDb
9wP7fkqbLW4AHNnv A2MHyhC3v1bnYFtD A6dHRFXrP7W39Q4Y A8Q1JyqpLhDwfrzC AavtkCjKqxz2f71J Aj1LWgN4RwkVc8qy AnBNT7ry1mXFzxhk
AyV4DRrWvhZj6NFm Aydk42FRG8g7LbvH B1nfZCXaw3D98Nbr B7qNDbHGYz86hdW9 BCT8yq39HcZb6LAN BCzHZQfhaJnwxRPg BDfzb2vAdKhCjTcg
BLd2vmAWTjxtMkcw BMAYZQvKL3h7HPwx BTgq2JKaMHyCRk4v BckVaYZHP2Rr96wy BfDM4Wy9xwX2v8Qn BkMW3VmyJQ1j786A BkRCmNyFjfXtgV9J
BywmTpWhLKrD4AGV Bz6R8JwxhmXvd92M BzwQJXZ4xjRvgCpn C1tbkpThZVqRvcDL CPjvnLA83htxF7y6 CQBtv49VYqF1ZNAn CQRtV7mNF3grLHhJ
CWA2NBkfHJvdMb8j CatThWxXbfywAqkR Cc1NjFBp8964XVMy Cd7GcPHqpwvby2m6 CdrWALmNTJjb4h96 Cf1BtR4Ah9PQmFDd CgnfAkqhdBVt1Y7v
CgtANaQPpjnfT7q4 CmkgW9JDyGRv1ZMz CxmdwpcWKA2Dh1ga D3jHBTVFqRr8mYNP D7pcL3CVzKWrqjTn D872dTq91VFYCynL DJvZL6xyXjfRr7VW
DRmHFntbh8TkpVgq DTMWZ9YmgQray7hz DYcLgpQRKnvk2Jr6 DaP2kYgrqJvB1Wp4 DnGAPaCygmQFvpjH DnpyCNzB3jxmQK7d Dp9aMvxGQ342qrH6
DpCTYJar6bWKm7HP DqxwPF6KnJvpjh48 FBVtCR36yxKLgZPH FGJrCHxWvB2TZKnD FJx9tznB3ayvgNkL FKc2CabA7Q1tfNgZ FKxkC6WwDAbjmqXc
FL7wPngt2dRAXjGT FNR4xbcX8fgTGDzw FNkQRBajxCp4rTL6 FPWbZQJpMjRrDNB3 FTGV8AgMWXxpk1ZH FTrcZQhWpyaRqAM9 FV6LwZD9a8KMvNBf
FbpQgdnY9NB3P8Hw Fjr9ZMLHq2nmVw7Q Fk13PBNHbfdhwXy8 FkZaLNvrwWRD1q6M Fnx63hPALjMCkdQN FxXjvg9bBwadCTcq G3vxjP8DRrwZfVmB
G4PNt9Y7v1TDwzfF GBPbxtH7rDvAVzqL GCNQXKmwy9jdPxBV GLrRgJ9nd3FtVMqb GWmBJ3L9ADYMcvZp GXMC8LD7aYJyz46R GZr1BybNnDCvA9Ta
GfymQFTNAx92D7WV GhHPV6MvckTdQgf7 GjvDhB16NHKT8wPJ Gjwk79CFPr6AcpQT GmZ9DtcvgVdCxkpn Gn6BQJzjfV2FCpyW GvL3p2wg8964YyaV
GwAkg84DK1a7J3qx Gyjt9AvmYn8bZ4KN HBmkKGrqnvc4ajyW HQVXfLAjNB18GkpC HRpJQVz8Lw2qdXym HacPf8jZXrFCkgbh Hcq6dv1Bx3ahLNGT
Hd2Q18bqNpnhAPmM Hk2qn7P3DtVzfvmK HvDk7MPJ9AzBtcd6 J1hzHcrZTAmgB8Dw J2hbxj19frMdZczk J8GWNVvd4ymCpYK2 JBLgRQ4NKzPxWpyv
JBXrFK1wtpcTZ3z6 JCqr7mF9ARP1pTjD JFQmL6WGXMnA7zKd JK4GCYHdbzrRjXyh JM9ZwAVDCKak7f3F JMXLd6D4CV9T1Agh JTCgbfR2kw3DZKWq
JTtyGqLfa8QrbDHh JXZ7xVh8vYkcjKWF JfZGDXC81MKr3tk4 JrNyf72Vhk8CY9tG Jwxa8DAyPHKZY97F K2aHVxN1fB4PnwQ9 K6fAYTDy8LQkWR2X
K7PtjbzaR86NWwv3 K7rtycAnZRhHMXqD K8WxyQZFfwtRAdJ3 K9ymrwXB1GcLATaf KC2bRpDkLThWJ6MV KG1p32jtBqJcdPrz KRm8vtj12MVZghJ9
KTFc7ZJRzkN1gQCM KZJyYkXCzf2Dqn6B KanbcR9QZ7gyHMBx Kcj3mLDChVYHkQv9 KgBhxz3Njn78L1a9 KjcbDfJx6MLTaPyN KmL6pt78FYZ9aTDX
KpzkqHhYMmWrbFgJ KqnxMwVvZa8PQC14 KwvJZF1CH96fVQqa KxVfj8gPdkYWB3ZR L26K7J8DFvjB1NTr L84naKz2brBXgYvp L8XxaWyJhjPp6RHt
LC4x981QVF2bRMKk LC7KkJ8NxHc1QVmB LCjmcw4VTN1PpQ2f LFJtRCNAgDzjaX1n LH3zgJhNfcmW647T LHR3DvXMwGFfaKzr LHh7DN2B3gWpm1Xz
LKChvDGwZTBb7J1W LMFP97Xvfm4Qjwzq LTp4k7VFxctj6y3R LTtKGpRkga9jw2yv LWNxtDgAhBdPcVj7 LWjwrdaHqmVh71KB LdGkF1b26jhKpJqR
LjnPY2Rv6HZ7fhmc LjxVa19DMnQAJFCT Lng27mqaCWAjxkd9 LqQcdt7FyR6pkMm9 Lyr8YRpn7XH4JxjV Lz3F6Nf49Dakt2xq LznHkKGJ43MZDPgV
M2Card4TQfApqtkB M3XxVp2R9QvYrqZF M4B68Ra2fGLZJrpj M4qGktCPX9FLdHmW M9N1nWXraCA6zcBP MBn7aqgPKmHczdxX MCNg3vQpqHYcyGf7
MG9jTnh2CcZBKqxw MJjqctBbQCWkzdxZ MPHvYZQ7JN42aLDq MQZgyqNVcJa9p3bh MhQD8zg1pHAPt2Cy MhZYCHPGRNprkvb2 Mqg3KyG7k8jrWLNt
Mx7qpgHzTnwA6yRC N1gcVrLwKaHbkA2d N2k7Vza6ApmgMdty N2pjW7XkfgGP16zJ N9zTMn8LKW6btHpa NA3hQqRxGvfrKCPz NBHFb6waPX2m4Dfy
NBJbpWa9hxVTgmkw NCF2gXwYZGPDh1VH NDFTVwyAmbMK12jk NDVWmY8AdPJtprvT NDfCnTMLZxja2bK4 NFpw1c3HJYnKRhtA NG6QZcnj4kpHzd9W
NKyZkjGcpAM8JY2F NP2XrHZJnfaVM8WA NQXyW429mZhvMYzT NTrdqgHKLDaMx3VQ NZFHbwhRMkV2TKfA NbLxr23qVAR7ZjQX NbYrFzpmGPZntyc1
NdpRBnk3TGc1y9xf Npv8zkYC1MZJwDVq NrfczdA8gGy6LvYJ NwWxcH6J8FkgZbX3 NxP4vtgDhZwcG7fJ P3ZLtjDaqh2gVwRx P6JF4t8vpqkyrXDh
PB6KJxG3vH7jYNXC PFhapHT7JNQtgmr9 PMf2K3Zgtqmd7T1G PRV9vd6nNK7bW2fM PTg8fGXYr4NWhjKA PXgmkzt8d9fCFncZ PbMCdXkpqQrWzBnt
PbYMBAtQ2Ga6gyVw PkcqK4MHBA9mTGb1 PmApxyQWh9M2gHnj PnC7azNDG9vgVHfT Ppr6DkXHCqaJdGRF PpxGhDnwva2CBRW4 PrcFtp3myQaAXhTf
Q3hnpyMG91ma4Jxb Q8LA4dngrYfNvXJ3 Q9GjDHWdfF1twrVN Q9MTYRJyXjAqW4v1 Q9cgRfxzwrGpayWA QAjcWFPDT6pM2kYa QFzWR39DT4YaBGb6
QKaXAC6xZMdfDRBh QR6pc2JNFmVBGx4z QTZ7LYR9326gdPzV QXMqAbz1YLhxdZfG QYD3kGfHCLJ24xcK QbKjJhyqGwztD2FP QbZGMCt4DKJnAa2p
QgXDqmP13wG9fth7 Qpmf84kFgDTn9zwL QtfMx7XDzCYLV9jb QwJbZLDGH748VR6K R1ynGzAvLXd6Pxhg RBY8ynhxa1Hmr2Qp RCnAbNTMh9rfH7Xv
RDYqycvpTb49N78A RFQqDT3L7ZMGjbmJ RKAyXhF3rvmna681 RKNnWkgqAfLwxHmp RTvc6ypGkqt1DbFY RaHhLCn1pgwY4v9W RayWJ1ATwj6QCXxc
RbhMp2zcAaCF1fNj Rc3HkJrxdWT7F4Cz Rcabr41yfAJBHk6p Rg8CGJ1LdAnfW9r2 Rgd7Xy8hbDKzAJnk RhVaW7k6LyK8AQvr Rhd2bCG8vA6FMHkn
RmMfybv1Br8GNTtn RqMNvZkzWt73ra29 RwY8JGMKxz6tgkry Ryj7tgnDH3qxBbf1 RykAtVCpD2Hmf89J RypTQM6rxA4VJbcg T4hwnR9rMpBx687Y
T6q9ChXwZQnGMxAW T7Y31gGWcnZNL94Q T8xR7Kb4FWGNcr1y TAGHX2CjhLbgzcfn TDNkwt3cd7zjQymM TGXnjmd8yfcZBx1N THFVKjg9yAzPNQah
TP14F8CjLMVWhv3J TPX6mpqQHAyKjtcR TVN7rnqy3cKCLx2h TW7DhLcz61aYH2px TcGCgF6z1Aqk8KQN TcRzCgyt6q1HbPr4 TdGFLx8npvJ6fZKM
ThdJKNnGkL3vBt9V TmLAxcdYZyGghrn6 TnRCBKMg7VbxNcAz TqQvKPNa9BLz4ZCn V4m3ykTgDR8dw2rK V8yx9QhaYjgJnGXp VAQ1ZL9BdTpKRYcg
VBmvNhRDFpWjfPtM VCHZwLdtDqM6vkmx VHcK8Y9DLNzfypnh VRDYXFQm6g4a8chd VWhvpKtxjDf1nmBd VWt2JYNMwyCALPqh VZmfb9yLrd1hzXGB
Vftrbq4YmxTZFaBk VgxMRN1Qcr2vdz4a VjWMDgcBt9XpaQYf Vpt4A6yMjbCmaRLv VqMaJFvjYN9t71g6 VrkCzp7aZWw1vtGR VvKNhPxg2wFkrLap
VyvdnYhJB2F7WPpg W1KLv2CdX6paQ4Hj W1Yc3vVMPjqGABaZ W6BAPNLXm8xfqcgw WBDhtL1AJPkVYNq3 WBjtPFqM1zAwfm2N WC1bTYDpq487Kcmf
WCzAKa7nrZ48bDBp WDnyjgdR4Jv28wZV WJ2wmzgCRZyD8VFM WM6k1Xyf3bLJpY7w WMfb9raKXAkhg2mt WZMXK2brn3RDgkxj WdxVg3XJ9KZFjPRL
Wh7yLRQ8rJzax9Tw WpLgnz6hNtKMwXAB X4hcmGRDQB61Hdnb XD8GBRn3jMVC2q4g XDtVN2zp3k6HbFWY XHwd4gTJ7hKRDf1Q XJCVanA9tFWKjhDb
XKWGfhBH4LaFCAbq XL4bkaBKMjQJcqWV XQjazqWFL182ZykP XTtQr3LzHd7PpFkY XTw19PapAkxDBymH XV9ywjqftgCkPLRx XWYyNQrxwH7AgaTM
XYBhcg6vPWHr4CTJ XYnJRH6vc3LDVpbg XZnqCVypmrzfTaH7 XaY3RZhgDQpAN7P6 Xg6dWyKNBA21b9FC XhtDb9pn1dWAPGHm XmjCGAFWLqydz8w6
XpmW4kcTxDbCtM3B XvFBkCQGc8hP6Zr7 XvbdnDMTHYjzt7q9 Xzn3a7NGmWP4jwDR Y2vW4nAfF8brD7R9 Y8c4MaJfyXdZN3KD YADm4LZvyt7kK31q
YAhj4D7tRwBvfPqm YFqcpCR7zL4XwPjd YJ7jRPGhKvVZ1LTa YK1t8MvAapyBN3F7 YQMd79ZbDxvNprR4 YV4MAWXn37FKHmCq YWcvAfdPK3X4hHJV
YWzCTR4nhd8pcqyw YXx9qd73V1GbT6jN Yd6R4LzqAnv9McWD Yf41mP8rb3VnCFwc Yfq6zKvcG4PkpCn7 YqFa9yx1BD2vRAZw Yv7JxwZA8LkMhcpD
YwcrmDnZTC6Mh2vp YytVhnpmCgX9fRkP YznC3XacN6ygv2DK Z39wVmTNJKFdQnhM Z4DbQqxvVpwAGnBa Z6FpVWg9Bn1CJdzw Z7A2LWNYJ6mbV8jc
Z7TRJ1gPKVdL2mqD ZA2rtfM14NBgD86W ZBtzp7KvDdNb69ra ZD38t7LyV4JkNbTf ZFfh1cr8qgdB9W3D ZNBgpfFxQ9kmMt8X ZWTK9NtrR83aycPD
Zf9FJYMQ68D2tLrV ZfbCn1RQm4DAL2kx ZnDypG3XwBaFR8WH ZpyJN7HT98a3QXPt Zq61bkXCP3jFrKfm ZvGd7R2QVA1XPDkT a39djZKcGHx7FpND
a3bAV1FPtqT6NMQn a4NZRw8b672ztVJj aBXMPyx37brQtz84 aCK23FjVW8c1zxRJ aPrbJAfXm7GCKFYL aQbyfRFxmnCjpH4Z adFGpRK8Yz79VkwA
akFZRJQKHNzf9c4y apAyP47jWvwZGr2g arFQWbgPctjKfGzN at1vwLzHBDCxGN6W at7AcZqJQLvzxp2B avxhLmjdV9CJnYcW awmL6ZFpT1z38WHN
axmPDGwLZpcqWbMK b32nG9CZhRxKjYB4 b3AmGaCc4pJyB6QX b4FN1jMXcJQyH9Vw b6aLRtKZQCxnyAmr b8M2gytCzfXd769N bBMntLNPvYFgr3xk
bBWAgThXLdGQf1VC bDWJ1Y9fHPBXKmj4 bJCRkqBjpxwAhTvd bKDgQfd98wVY2qXM bLtjZ6pBQmxafJYW bRGMcgvY4q32P9hK bXdwfMH27QvRgcA8
bZWkLpF4yzj98xam baZNRcf9n324At6V bh7nHNBpcL3tqjCw bm1qZVkjyv4adYxC bnzpW7rxHcmvMAN4 brj34aXzfJcwmMHg btQMwV4pr1nzxP9R
btcQDVZJd13FTfY2 c2tgaxFzBPA1qjRX c7FDQtq39xPRYMJ1 cBWLfMPXvkT3FDzJ cD3B7tLkyxXjCvJa cDJK47Y1Pmtk68rN cFMRxLkYZWTBg9Nb
cGnm7NwhvKWa8Ab4 cHKVdx6PRQ14fW2p cNMCHt412zK9VpGv cPHvhYGn92NxKwAT cQNDh4bzxKkTv7am cZH16t2fgpmL8zhF caNMprxBThb8LC61
ck31F2jX8KfN97Td cm2fjvMtbDLwAnCp cmAD2Rpjdb7Gx4XZ cxkF6gZrwydARpmf d9BKrN1FP4RQ7bZH dBT9RQ7qKHGXcVP8 dFbcvGxWRgKCrD2y
dNWFpAGhvwDgxXP7 dPZXrkwn6MK1Wxzq dTABK2n9PrVxm764 dXkbxV3t2m4ahcFQ dYzXVcmvHPA2ghjZ dZaQCBmn79VrXb38 dZyqCrXNzRHMJxYg
dar1vTqjY3yPcDhK dhMRG9L6mHBbAN8F dkpQAa9wNVPnF3rf dn8KWjGgcxZVLJf7 dnVQGC7BLh49tpKy dvL3T7bcwBHD1nxy dvmw91Xj6fDxF2qL
dyCAKqQr4hm9NpZt dyWJ2cnKBxkPAmHj dyhMTCZrXYRBnavG dzBj61qtCJpMHRWn f2mBc7rRkNQ8xb6G f3XrwK6cnGVgv1N8 f3v8PR7ag9d62Jcw
f9yWTCjvGK8Ntx6d fKkQ3BvVyRaPMqjJ fLtXHqhgP2K8AWCd fPHF8gCh4NkD7Wqy fWbB6n7wYR3QHN9D fXwactRkCJ9FmxLp fkrwyKLQgVFNDcRJ
fmXBxh6jCMbYJG2d fpXdBjbrvZtMa2Yh frz6cLmGdHJpZP81 ftFPmYpnJNqadxy2 fvYGPBrMyWx6nQNg fvtJkGL8bjRVq21Z fwM47ZbahYxWrj1J
g4PRrz8CXNavVj21 g9RwZAd3Nhy2fXxJ gCLfA1p7rk2Zj9cF gHwDPrY4KnbNqRAM gJzjqpYMGFA4kmC2 gNwJv7Pxa2cV64Cp gPRrMwfFpz2mdXqD
gQRmrT1nKtfCBJAW gRzdqwLY6NB97GHk gV1GvLFb4dRKaYqn gcfnPrxXaM1N6jzw gdJn96xZLPNvWDMG gfpTG4ZBj9qFRPkM ghcK3rMw7YDxaQPm
ghtA2YQFTDvjZf4q gm3GzAvVJRLtc4fk gz3k1jDHGrfcn2Lw h3AjgayZFfPRtWHM hJHMqwB2yztrWjkV hJQn4GVcvd39W6fB hLGM8pHayjFCtrbf
hM8Cx3R2p76mqHbV hMPmrD2t4xgGQH3b hPCpGTYjrKzL4gbk hYnc7Jb9QZr4dq2N hZLxD8MbFwrp4BCy hZVMQ7AJaL4fTYz8 ha7HAkygvRZP36tw
hn2Bw93HCjWyZNX1 hnAYck3ptDgb8Cav htQC7KA4G1YBjbXM hvxm4Nk6zAjpPXZb hxw9A1zyXNDdbmMG hxwjnAtcm6THC42Y hzf742w81FWPZ9an
j3tBkKxvp8zZnhD4 j4VrazNk6Gy2fFCw j4bqaTw1JNkFn7Gm j78wvrFAnCKXGZ6k j9CL13JY4wgGBvnD jAtaVryKJXgz2vc6 jRKhVk76wZt1gz3b
jRfWb2qM6prCTDPy jWNyYbFRxakKGqTP jXTGJ9FyvkC4NghR jXtvJdPnkR9Gh4wF jdhzAqv3cFDKfabk jhPzgLFcZKrwDC2k jkA4cf8YdHNPwGbL
jnLMJwxWZN2mYkqV jrtqFAM7Ba6f32DY jxGT6rcL1RJPq7k2 jyc42dzkJDxgNqaB k3yRPYJ7Xv2zb4WV k7JBjCYPwGWAQpZt kFtPaG1jQny7Bghv
kFzPNRLDXTwm9Y27 kKQp7TYMgd8RmLG6 kKhYGpJ67Wq4rcZb kMGXd67HNJpwLthA kNVjCtAf921DYy6g kdgZLHTjybGntPaB kmhFn9vy6aQNfX1K
knjmAf839a4BwNgK krHTFb7cNQnLfhGA kxVMJqnmjHt4dzYB kzT6rYFtLNmKQfR7 mA9HhxC3VyKpXtkn mKaxW4rqk6ZHQGc9 mKj3cL2BvtTkDW4g
mMgYy3HGJh248AqR mNdbnczvF8DVaT7Z mRXG3QZpJzfVvwP6 mZ8vcp6YWHngXF7T map4jV12htvJyfqL mgRa4QpT6fjAqnD2 mwPg19MY2Wktrdyh
mx4QJYTt92ZPVw1X mxTQHYqMtcBF7NJR my4DbNpCrgz8a6jT n2b1BrcZK7JTxLAz n2fH6KkcBNG9MmLw n7BRPqAJxwc4mk8g n87vzZd4R3D6QAVq
n8jFwWGNafb9LgJH nBz2aFMycwZpKmLj nGAYwfch8BqKL4M7 nGLgZBYfwphm9Qx3 nHJtLVXMxaP1Wp8m nRpWQVzdxkChGBY2 nVTaCPxm3dhAqFMw
nXF31HYKqD4ywA9Z nXZTVyhPfwm2GNM9 npJa6ZBGx7qfdDKt nqxZ4abw8vYJd71R nxN1wR2Zqf6LXYKm nzajYgQk3FLZM9w4 nzparC7htYGBVDfg
p2JHrKXGWNvBVCDq p3vzjxYyB6PXtWT4 p7TfzxH8na2WMtBb p82QnHmqDzLFVd64 pA14jdtzm9xZPhvy pAMwXgJ3xW1Fdv4q pAPXRKyw9zvYh1Za
pF1qvPJyDLxZ6cnz pFXLacY6DBk4AfKb pKFP6tDQxyHG4RvW pKjcM12dLTnbgZFQ pM7bLNPtdYnCf3jw pMfrn69DP2GNag8R pRa81k6gPFtVbB9d
pYtBfaXVdnzKMFjk phwbaXx2H3FDgtJz pjBR6gnPT3f4ac8F pjWARn96YzxyTwvk pvCyz8n1R9YAtFkM pz4XVnfwq6yQ3ABH q2TB3CQv1LxVmNnM
q3bWrawDH1ztBFL7 q3yzZrpYG1vVWQmX q89XjwWtTfncv3LY q8Y4G7fApx9wX2ra q9KZyrQHpfj6G4B8 qAFL1ZNgxzJGhBcj qCNZkAaWrwPtTbvV
qKVHdp6ZMmzg4j8T qL6842zwcDPk9yrb qNCbK1TYwRrXQzDG qNkPTdfKW6yhQJRB qRQXDNTBYk1JP24W qZjgT7ANK8CFMdpw qbKF8vCdThAZ1pL4
qd6Yx91fyAkaXtJv qgHa7bRX2jJ8ncLv qgXjkP8mYRGKNBbW qgcHr3pLVmA8MnTd qk7cX3zvZ1BDGyLr qkXYVpFW4vJrjxCz qnzbQXNKMFcj9wBJ
qvMYTVgcJ7Q1btDW qvkb8hKmTzwfRxy4 qywKaRZgrjY9XNnA r8f9gcN6djFCmbvR rA91YdnNbzpv2cWG rBCjLamFbQfWR1kt rCwX7nHvjbBFKRYG
rGn9wRJLbHMfvakA rJm2MdFKQhn1LbxB rK9RfxwXjFcHy182 rQmNL9zMjGwHybtx rW3Y2q1QCz4RNZnf rXg68HfRWJkLKP1n rXzVyYag9DhZcd4C
raWXz2wVT18mR4AM rcmtKTgMPy7d8CHx rdCQ1RHzqtnb4yX7 rgAGm6CFDp3afnjq rjF8Lq1n6RpMk9Vy rnCybX87wF3NRWxa rpMnzVH3JaDqdfPx
rqJxZy728VhKPF4g rwLm9Cg1PbXARFkn t1DNHXYBWyp4zxhv t2PRJZa7g4jdXBkT t2nKBCVAvgyrbQ8p t3QYwDCpXaF4v1AR t7xpz1kqKBvwHPVa
tPYh4ZXHWrqxyL6G tPbAgkh9L3qT1YD6 tXDbhfBHk1Qx6JGK tXwPgGmHb7ACvVQW tbxAzw2YdKmrJQM8 tf7qRPgKdJ6xFjC1 tgRY7rHw8aL3bvd4
tjRTBH6JPAb1LMYX tmNJkQP941Kwhz3W tq3rPZcBQ9WfGhRb trCaF1Wz4npQmPwx tv1RpZdwMzxQqLfK tvBJ2xMQTgWq6P4F txcFDyBdwMRWZkLn
v1QTCxJtc6nZk9YN v4LafA1dG7wcKmRQ v6BZfAnz9Xc3r7J8 v6TaGWXLNMHkcQpn v9ZykNDXMGxh8nCF v9zJHgM6Ac7KX4rP v9zZh4QbnWX3YBKf
vHKL4MPFXxAftwcN vLax3RH9YzrBKmFg vQCtLcPZTd4jAgDa vTKbr76hCAJa82pn vVPT1HKDb4p9G3m7 vVzLqXkaCn7d6cwN vWJC1MGLD7tYwbH4
vaPW9xFMctZ6AK7D vbDTfdGtM2FQ3Hk4 vdKGPLBATFbRpVDZ vdNKmVh8x3aRJkyT vg4FWQBZrzA2MJyL vgRyXbV3pG718WqQ vhbqgHX4WdJaVN2A
vnfQjb3mVyJLBaNz vyt31QYLaTWpRzDj vz987x6bmFfJ4RWg w2Fpcym1d4G6Yrvb w3bkJQT896v7CzXA w4RYmx6g3FzLNjhJ w9QMrm4vNgXyAFj2
wCVavrGfjkWAb1Ld wHYf1h7qba8C6PVK wJtyv72HKfYCzPRg wKZkGnWpYgRJBdLc wKvZ9MgLr48xc7HQ wLMy6PTJCgVdXF3K wN4nKbm1HVdgJfWT
wQjZ73H9B4F8xqfb wVFPjCp4d9cbW1Ja wW714kgr3tBpfC6X wYkMbn4xX7CKGgJR wYvmK4hZdpPrH9Dj wbhyHDtxF2CzqVQ3 whAY4KcmNBf2DJ69
wqTn9MdbH74zNhcC wrzHVLj1kWGPKNBv wvJ7xyFrRNjZ4zaC x3LwdANfazh98JZ6 x3dcZJAbKhkRQt1Y x3znBfpvDj1ZHF9t x8GndFjP17kJZRDA
xGTnYK8DgBaRtMHV xKkVGdbLCpjBQ4Nz xM8cjYKtvyf9wQn6 xNFThLgX2CJybZAw xNZrAbWCDkK8nByv xQBZXVHTYL8b2w3h xQcNCh13KaTGwb2p
xRFjWZqyVHJ64aGD xVT2MP6DCHXkyjFa xW7JpvHFnVTX8fZM xYKRcpJ2Vv7jkAGM xYTvBVL1Z8PWbwhd xZ1P2DJm8g9rcCRy xbMY4LpqG27JH61N
xczvHjDPCY1NBbQK xdgyZB7HaFqJX3LY xfWQ37L4BM8pjVHA xkQv39PbMDc2YGFT xz9KAVMY2yC7DPav y1f8VvK7rkXwWHhm y2PTrAnYf1VcCvLR
y3g7hMfJbqH8cxR9 y4Gd6gAkmMRwfFLq y7wmGYXHCcbnB9Q8 yAXJqKH7jQGx8azd yCfJZ8Pr73waWFzc yGNA982fdZKqnRaT yHBcWARht4PwQL8M
yJaxznmRfkDtvr4H yJfQbFrY4p7ZK16k yL4ZQAwxjmVtz7Rk yRwZqGcH74g6Xx2m yTpMCcYzxHXJKDPj yVP2wAFcGZmB6pCH yd6PGwbYmxB8nrzX
ymWzxT1dkjHFYLAG yn6bBRhAMaJkPmjG yr6b8fgqKjLWGJ2D yrfxGqLwCHbJYvn6 yrzHwqNZvYJcdBfV yxzqPtKb7c9B4FpJ z4F92Yv8AwqPZ1hT
z4TLPh1MRbk6Fcr7 z4Z7MrjbVy8LGcCp z4vJ3qKw2Tx9bkf6 z7pfMFNPrnyaghqw zFfx7cTRNabG2hAQ zJMaQbYvPTXZfyhc zKwThnX9cQMr4LZv
zLTNA1kCZFfDX9c4 zN1vhnrJ8AyqZgTW zPLxWptKNQ4hCd9G zWJPXLZhV4gq3vxC zXTy1WdFYkRJxPc3 zYrPhHV3NmMdva4D zZxD87HbXT6R2fBK
zaNWt3q2HxbC1dkM zbPYQ7F3RLWV48jd zcV2TDHxRKn43Fh9 zh6KH7NbYnjyAm2d zkt36Kbx1amqjTgy zpHGbZ89KrQP3tMJ zqmKVPBR1dNAgYnJ
zwPJHXDBdCRjbv2T zwdbGQnvMpK3RFaZ zyna8LFBTb2vNwhH

Players wanding:

1AgCbhZt4q3T8a2n 1KyQxbadVc3JgRzp 1NFQAKLDfxBv3Jk6 1Vk6vYBKn8QptMJc 2p6fqrwmMFkDJAYn 2w9z1JN38kxTPGyW 374rcxFbvy12jCMf
3CgVjryA6RkzTnmb 6JqBfLVdgtCh3kP8 6WQm7jcxtK3yGrVT 8RmD46cqAFayN2Qf AKtaq137yBC2fMFL ANjvBQM6dT32WzHG AXDH7JPy8mCqftLN
AXaRkNT3VYgZPKWJ AYtZxpP1ad6gjVny ApwD2XNCzvW8VG3J Cb96aJnYkxgGAwK7 CwB8pjGbM4DKFXat FGJrCHxWvB2TZKnD Ff7wamhVdp1Krbz9
FfLvwndbjBDarhgk FkWvCpaDtXMzJNH7 Gt1dJBzkXr7hHPQ8 HBWdPCamZR872NbX J6rfYDFgW17GqQw4 JANLTPHZnmRVFaWB K1JphNvbFzMTGfd8
KA6FGdjZC1pnvqRJ KpxqAk3DQzFHgPVZ Ljcz2yqXB1NKGM4d Lmqf1cNtQKZjVHrb MwGDLdAPmqc1QnB6 N4X76MDnjcB2kv8p PB87nzmcpYkfq6ZM
PnNLmHdVGXhC7AB9 Ppr6DkXHCqaJdGRF R4PjqWYzw36pmLyg TbXH6ZY8WpMxwF71 V4qGnycR9JQvF6Pk Vrpw9czXJ4ZbFH3G Vz9AMgKkaYThdG7W
W2CdFb3DxP9pLBTR W6cJvhwRGy7agCX1 Wkah8KTyNFjfJnmp Y4J7KmCR6P1zMxfk Y7dQ8fJbt2yTzNpP YHtnRkJMGpNqDzFh ZGXgrFjdNA4mt1n3
a9G2fXTDkzmpjVBQ c24NVCdQpMKFnZDa dvZHy17ztTMKgfBx fAVrMYz1m4gxCQwj fPzpLJy78612HxWw g2jkWDqB1T6H7V4n hmTAM6Q8qF7Nr2cg
kR6J1GZXb9B4PfmY mCTbdP6rVNjpF4fk mPT7LjD2vkFzaXNZ mVjQvDcCX3AgNdtG n18w9Rp7YW3AMJP4 pQKh32PxALfmqrGF prky8xTdRQDfPCMW
q8Ctg3KGwad9J1bY qA36JYxWH8wM9rKb qcrJjz9FPC7NQVwn r8kdCj6PyhGbHWmN vK8xCprB7TN92RXk vfJAZBVzbyF3wtTh vgWdmXL1NCpHzDQx
vn3zxrpVT6XR1mDM wKv4AkXP7WjYCnhm wn16ap3XJAdmkHRc wqFpBQxzhfj412mZ xJNTDAWkLZnraw46 z4q9P8YwXf6vnHkr
