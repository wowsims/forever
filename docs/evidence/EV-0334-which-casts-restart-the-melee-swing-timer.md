# EV-0334: Which casts restart the melee swing timer

- Claim: a cast restarts the melee swing timer when its spell's `SpellInterrupts.InterruptFlags` hold 0x8, a cast that
  takes no time included, unless the spell states `Attributes[6]` 0x2000000 and the cast takes no time; the main hand
  then waits a full swing and the off hand half of one, before the pull too.
- Sources: Warcraft Logs (forever.warcraftlogs.com): for the Oil, the 1,111 reports under Reports of the Oil, 772
  characters; for every other row, the 838 raid reports under Reports of the casts, 4,053 characters; report
  hAdHQnmP12tzFWgD, fight 44, for the paladin the question came from
- Game build: 1.60.1.70888 to 1.60.1.71427 for the Oil and 1.60.1.71427 to 1.60.1.71619 for the casts, by event time
  against the time the CDN first listed each build. The reports are other players', so the hotfix each ran is not
  recorded
- Date: 2026-11-11 to 2026-12-19 for the Oil, 2026-12-17 to 2026-12-23 for the casts
- Pull request: #1801

## Method

Take the paladins, shamans, warriors and druids (and, for the Oil, hunters) who hold no off-hand weapon. For a cast
between two white swings, take the median of the swing gaps around it as the player's swing. Leave out a cast where:

- the gaps around it are uneven
- it comes within 0.4 s of the swing before it, where both readings agree
- another cast whose spell has the flag falls in the same gap

The timer kept running when the gap is one swing long, and restarted when the next swing lands one swing after the cast,
each within 0.08 s. Anything else is under Neither: a haste change, a stun, a target out of reach. A cast ran when it
began at least 0.25 s before it ended, and took no time when it began within 0.1 s of its end or logs no beginning.

## Casts by what their spell states

| Spell's row                                 | Cast    | Spells | Restarted | Kept running | Neither |
| ------------------------------------------- | ------- | -----: | --------: | -----------: | ------: |
| 0x8, no cast time                           | instant |     54 |     4,957 |           15 |   3,493 |
| 0x8, a cast time                            | ran     |     55 |     2,528 |            0 |     896 |
| 0x8, a cast time                            | instant |     21 |       413 |            2 |     594 |
| 0x8, a cast time, `Attributes[6]` 0x2000000 | ran     |     25 |     4,045 |           14 |   1,061 |
| 0x8, a cast time, `Attributes[6]` 0x2000000 | instant |     11 |       680 |       42,110 |  14,638 |
| no 0x8                                      | instant |    531 |    15,775 |    1,056,828 | 442,173 |
| no 0x8                                      | ran     |     19 |        29 |        4,693 |   1,586 |

No instant spell the logs hold states 0x8 beside `Attributes[6]` 0x2000000.

## Single spells

| Spell                                   | Cast    | Restarted | Kept running | Neither |
| --------------------------------------- | ------- | --------: | -----------: | ------: |
| Oil of Immolation 11350                 | instant |     2,993 |           12 |     552 |
| Healing Potion 17534                    | instant |       616 |            2 |     185 |
| Major Discolored Healing Potion 1231578 | instant |        55 |            0 |      21 |
| Barkskin 22812                          | instant |     1,196 |            3 |     172 |
| Totemic Call 437009                     | instant |     1,959 |            7 |   2,865 |
| Riptide 1239243                         | instant |       268 |            0 |      31 |
| Repentance 20066                        | instant |       136 |            0 |      44 |
| Lightning Bolt 15208                    | instant |       496 |       23,133 |   9,716 |
| Lightning Bolt 15208                    | ran     |     1,248 |           12 |     528 |
| Hammer of Wrath 24239                   | instant |       171 |       18,387 |   4,681 |
| Hammer of Wrath 24239                   | ran     |     2,303 |            1 |     343 |
| Restore Mana 17531                      | instant |        23 |          954 |     379 |
| Major Healthstone 11732                 | instant |         5 |          194 |     103 |
| Goblin Sapper Charge 13241              | instant |         9 |          284 |     122 |
| Dense Dynamite 23063                    | ran     |         2 |          168 |      54 |

In report hAdHQnmP12tzFWgD, fight 44, a paladin with a 3.92 s swing uses the Oil nine times. After eight of them the next
swing lands 3.89 to 3.97 s after the use. After the first it lands 5.45 s after.

## The off hand

Take the dual wielders of the same classes whose two weapons never change in the report. After a cast that
restarts the timer, divide the time to the first white swing by the time to the second. The weapon speeds give that share
for an off hand that waits half a swing and for one that waits a full swing. Leave out weapon pairs whose two shares are
within 0.15. A cast counts for one of them within 0.05.

| Cast                 | Half an off-hand swing | A full one | Neither |
| -------------------- | ---------------------: | ---------: | ------: |
| Healing Potion 17534 |                    207 |         22 |     191 |
| Healing Potion 4042  |                     30 |          3 |      19 |
| Oil of Immolation    |                     19 |          0 |      15 |
| Slam 11605           |                    114 |          2 |      54 |
| War Stomp 20549      |                    102 |          7 |     101 |

## Before a fight

Take the casts with no swing in the 10 s before them, and read the time to the first swing as a share of the player's
swing. Count those that swing within 1.6 swings.

| Instant cast |   Casts | First swing within a fifth of a swing | Within three fifths |
| ------------ | ------: | ------------------------------------: | ------------------: |
| States 0x8   |   6,838 |                                  0.1% |                2.8% |
| Does not     | 174,162 |                                 33.7% |               66.8% |

## Findings

- Explosives: the bombs, grenades, dynamite and sapper charges do not state 0x8, which is why a throw keeps the timer
  (EV-0088). Magic Candle 1399, Brimstone 1402, Scroll of Cryoblast 217495 and Scroll of Greater Cryoblast 277499 cast
  spells that do. Flash Bundle 1127 states 0x8 beside Do Not Reset Combat Timers.
- Hunters: 17 uses of the Oil between two Auto Shots fit neither reading, so what it does to Auto Shot is open.
- Throw 2764: its row states no cast time, but the logs show it begin and end. It restarted the timer in 16 casts, kept
  it running in none and fit neither in 21. The table leaves it out.
- Channels: not counted.

## Reports of the Oil

129QahMGWvYXctZN, 12CGTvLZdh9pNg3P, 12qv87P4KmGgdJNZ, 13JPRr6tgADbh9fn, 16qhwVxT8JzbcQ49, 17Wx8pjKLdMmy9wF,
17wCBNXKpRAnPzdb, 1AmLzHRhZKWCJVab, 1C2Wqrm3TjFky7Jv, 1FKVwRfC9ZrgLTPd, 1GcDpxPHNK8bv4MY, 1MFpng2NjHRBP6hJ,
1N6Zw4hKqBY9m8xk, 1QrkdAgPJB8XC2bH, 1Qykmvz6DnJMKZFc, 1XAZ2JqTwRFmGbk4, 1XL72BNMacQ8H9yj, 1Y7MrTv2wCgGLQxn,
1YdLK9vPhfm2xbc4, 1gdPxkD3BMQ7nWpt, 1mQD6jp7THhB9ZvV, 1n6p3CkMtGA7PYH2, 1nZqprCzVt4gmARD, 1pQytLWRGBANfmbg,
1vpjPLD9HtXQcq6f, 1zBMDLbwGXfPWjxr, 21fZpmGWtRAKhFQY, 24HP7cvfR1adJr8D, 24TbrPJNHRAZqaMz, 24VJTHmzhNZ7D8nR,
27qdfNjnPDKJT6W3, 28WLRFVkzpawKHTn, 29GRfZmJjNDwQF3c, 29KvfnDNgQx1bjaG, 2CtYBHnfxbAkNv6Q, 2JQnX6vWgFjBVhzZ,
2Mmnqr9aTpAKdBvH, 2PwDbCK4zjayRVg1, 2QYDrp93GynBV1vH, 2TrpnRWJMhkYxANK, 2Z3m19gVDr6LGFnx, 2cTCLWXRgQYv763w,
2kHKWrZxMtzCJBcg, 2kK7A19QRLqpMgJX, 2qf7nptxakzCvcwT, 2vqw9MtR3jXGnA6Y, 2vtrYaHQc3MzCxXF, 2wkPndZ9zVGqcCpf,
2yanHZdDhTFkr4Mf, 39xCbBAY7Q2HKzvV, 3Bm2QGkhqKtnAzvV, 3CYwmMpbWh681vRQ, 3FzyZw7KLtm4h9Mk, 3Hh7Gt98qRbNXdzW,
3HjYg9NhQLd6vzJ8, 3Jw7rk62Vb4YLtBd, 3KFGh9TQYDfx6Mdz, 3Pa7yg8ZHqA6V1fv, 3TnV41XDPxNtLvzg, 3VjTmK961znagrHG,
3bdmL1fQW2gkDCrw, 3chVfWTqN9RdG2FA, 3cnDFXkBPby1fw7G, 3cr6F7GgDwtVXjn8, 3f9tJkWYv4aLxMwT, 3gmhHCnxy682Q4DY,
3hyPma74NtfbVw8g, 3pnwFxfhAyR9JDVt, 3rnAYwLXV49tkvKq, 3t4QrBvL8XcaDmbK, 3vhQdcz7YBZtFLrN, 3wNM6YDyTckPLmKx,
3yNDqBGzarMVA6CK, 3zkgbvjKF2AXdwxR, 41kKrBTMapdw9DY2, 42BczrvkFRWDPhwQ, 48HPfBnLmq7yA9jF, 4DHvkKBaFCLxn6Pq,
4FMwfdGqvXLYJp81, 4GjYJ9HmWR2qyp3Q, 4J9TVdAWYX1aZGCr, 4JGRrLtdMNQ6nwDy, 4K3NqFfpLHzjtG76, 4K8rhmcWVG1Q2d7g,
4LbyWAmh3DGqfpgr, 4PVDcvF892CmZadn, 4TtjYLaCy73PnZ6M, 4YdCbvABkQrnyxT2, 4aLCQXjzbR3TGJmD, 4bpVgdrnckTvZzmG,
4cfTwjtDKBWCFQdP, 4jHvRArNY6V3Cgta, 4jpMZLHvtNRaBmxJ, 4myKzxfLbcBaqHtR, 4nhxy2JrmM1PYjFX, 4yCjA7HWYbwaqfG1,
64NQLGDK9XYw1kfg, 6DmFhM894WGnTapr, 6G1XpHQmLAKCk2gN, 6GTCFB3M8nHvLmjN, 6JXy9Ck41mbvAp7c, 6JhCBnDrxAkNwMTd,
6KRDdWTbVhMqXzF7, 6N8YcT2aF7xt1zhr, 6QgzVaCchb9GBkD2, 6VpKFdCYnyfXAP4c, 6WFPB3DfVxMcdZtT, 6Wpnq14fThQxG97C,
6a9zZWvx2CL3Dnqh, 6wy8vKY7AGxD32Ca, 6ydRwD9qa4YK1gz3, 6zMAJafFbPkpvmxT, 71QGh68HXjNkAvJV, 729mwqpxXnP3N4j1,
73Z1Mhq4CN2AwTHP, 78rmn2CftAcFB4gN, 7B6Fgrk8N1APdYZX, 7DHJ2CZmn6B8G1Vx, 7Dbfd1LXx6vT9aJt, 7Fdpnq8XTNygJvt9,
7J469G2DgkMF1mjA, 7LyA2GdxvkYVa6cC, 7NAZqvtGpyLcdWmM, 7RTtQrhbPyXWKMA6, 7RwKYQhjWBJmAGnX, 7WBXdYqPNJmn3aGr,
7YtWa2pACyj8bhdz, 7b4KZ2gzJQGWdDXf, 7bVcaGnxgH6WrtNB, 7bX9t6cz8YRyK4kM, 7bnwLg2hMCdvzYND, 7dhF3Hkpvr4ZfMxC,
7pfYq4BW6J1bLMRy, 7qQFZYRWKTy6X3pr, 7wBa3Q8gVRvAn2FJ, 81xqPazHGW42bhTJ, 8213p9aDBQFKfTPG, 86rhfTNnBgFGRJdv,
8AmHzZNcYnb9xkJa, 8NRyATMjdBh9VpYJ, 8Qnp7hfCFK13kGgY, 8W27A4fJxtKFkLXm, 8ZYN194pJ62acGFr, 8bTqwtL9kGdFV6Ba,
8bhaV2QLZvwDcxYT, 8dftKa9GWrvHR3Ty, 8hb7qvzZ92xXF1KH, 8jdMny1f3xHvmwhT, 8jf2ZJ1m7nVhXQvC, 8jkr3WDpG91fwqP2,
8whaBbp3xZ4qRW6H, 8yRJAgHZ136LGbCQ, 8zvxXqk9ZGVJP2K6, 91Lv7PfFwWZaDjTk, 92JKTN6w3WDzr8YC, 94tdJyQcFarjf1m2,
974dYGarFJtTBDym, 98F3bRaHAqmhLdQ1, 9ADVQzRbqyrPga2C, 9Bm6n7aKHybxACfX, 9DGVJ2dQLM1b678N, 9DW4qvxfbYkdcB2G,
9FHVJKmh4MxtYnAy, 9TxNLBQKJDybfPHX, 9YkbywzDvBpZQCa6, 9at63JNMZygVc1WQ, 9azTwdkJjHWVxrfq, 9fPjbpYLMCr24y31,
9j27v6GPTN8DFcxA, 9kM8NHfLjhtFdpQ7, 9m87v1qZtVarTAzB, 9mA8VaYdbhXc32KH, 9tn6mMC1P7arKVB8, 9wvRA3Wq7cj2xPNz,
9x7GcFmz3KTN4rjY, 9z3TWc8X4a7FYmrn, A1ZTayMfX8RHBdGC, A7gQNaLGWFf1MHzt, AFXQm7hVyw2tGZJ1, AG2KTBxVPb7FNvz4,
AGDtz7VYZK4mv32q, AH8w2x67CRW4Xgzt, AP8YjdvwGKgJHCyX, APG9TQbzWRpdXmfy, AY7kt8LZwpxaQF2z, AZBRFLknJ8WGgv9D,
AcQk83bRPrTwdGKC, AdG1vVckMCXjPLp9, Adf2FQJt46Tyw7Gr, Ag63r8jzfcmyQMwH, AgMmDbRqJwQp8h4P, AjDPTH2kXayGb6MY,
Ajka7Vn4hKFRfv28, AnxRkQ8pLYrBXN3J, AqGKgBhXzVpmaYCQ, AqcJjaGbn2wpWzKk, Atz8jdY3Zk7B1MDw, AxFTcP4hXfKZLMvG,
AyP8bTJYh2QCpL6X, AzD2XRTrBqJhLknV, AzmZgL97DqPkpV8M, B2hTfGKgx9ydpHz4, B9ND8v1WtQGRFmh7, B9y2JmgGw7F6PD4W,
BFZ6H8q3wCxhQJ7n, BFaXwKTHyzGPvLf3, BJvcP4RMCgAfmw9t, BKjCVabYzZLy6g4f, BR6KPpcrDLY2HN3k, BRMncCGTxba2QLYf,
BRdqKvkgnx783zX6, BT7GKnAk9Q8dPRx1, BfVKwNXqFR6H48z7, Bfbd8pcXL7kJD619, BgvZJpzPAam8McHj, BhDxk1XZYavJCz9P,
BmrkAn4zRfjLwZWV, BvmF8Vx4gLt2DWC9, C17kMD9NZx4fAwqp, C1w2zZdJW3jmDqPQ, C1xgqTrv9GYaFnmH, C298ktTyz3hQx14R,
C3nqDPWbmrvVRKx2, C6bW4Y1HxJFaNnAL, C7PdkcqY8D2jgvxR, CB4TPYDyH7vWhr9t, CBKtkL3pV9RyMPjN, CDVq7T82hFwfrLgK,
CDvYB3bjPJGHn6RQ, CDyRQjmW42NpxFBd, CFTqY4pQhxng89JB, CFVt39WnRKm2MN6X, CFf4H2ApPY8k3aZL, CLGaPf6wcnyDWmV3,
CPgk3QxA7T2nRvtN, CYRtz419LHXBPGn6, CZ6xDAXQ34RMdGg7, CbRP2KHXfTjmYxnL, Cbvh6KXfxQpNR8Ya, Cfh8BJkWHpY7PTZ9,
CgpkaXRzZnLx91T6, ChdZ8YpkbtfrcAv1, CpFJW4VP8QAGbHza, Ct7dGrMjfhypP3gw, CvK7baqDn8G94jAh, CvnJ7b82pLmQzP4k,
CxpRk3PwFanJZVXz, D1bCKANjcqyVfYT8, D4XZpP6AdR1zL3yc, D97gdr2mpqnFRWtJ, DHpQrJqwBbV7mxCz, DJNWyVzhgA4xv9fn,
DKZjxAdvtpLC7Gmk, DQv8Gzd7tb6pRW1L, DT6PtH4vqAFc1QJN, DTt9wPhAygZMJ1m7, DaK4fZ2qBp9rLgnd, Dah1gX2AbLT3kZ96,
DcmhBrtVQb3TzGZx, DdmgQ68vh1pzNPtj, DfJyzFcPnL1BC9wT, DfKa9vxrZh2L3bCj, DhQcTKFxdLqmt9ZG, Dhcmz13XYtHTfC7A,
Djwm3BafCPvk9VYh, DnpyCNzB3jxmQK7d, DpfZr3hTadGLgBHc, DpgY1P4qRJrvK6XN, DqdrhNnxC2T1Gb8Z, Dr9njAqhC48cXzYt,
DrLJC7wMhyvYZ41t, DwPMqYBmRjHz9ApG, Dz6ayKwFBcmA1hCg, DzNcTmRXQjt6rG3a, DzNgRhf9cKdLtqwF, F1Yxa3TkCgnHLmAM,
F1btcvad7hHKVnDz, F9LtG34AvHca7zPW, F9qVym2vr4QKAcLT, F9ydMvY47XGq2DCt, FBJrzC3g4hQLMqdw, FDJCfpkvZzj2Qwt1,
FMY4WvwrN36VPzh7, FPG3AQ71Wg4zd9Jb, FQ8yfzWAh7cYZGn2, FQLZDqmjc4P6VKt7, FRfwtDjq7MHB643v, FWAQPHNLjC78B6t3,
FZ9mqk3wNfQVC6yh, FaTkGNvnVZx172JB, FafMyz46wkCcQxpW, FcxyC1BM7NKwf3DA, FdytAz6b8TDmRjxG, Fhkwxgnp4BdRPGKC,
Fj8mgrvT4WQzk71H, FjcZqDv1K7PWtJp8, FjnDQVt7wMhTXpHL, Ftx61wQX3yJbHWhB, FxgtJrPYzvmN2pBL, FykhqjtZxmzbvAfn,
G4z8KfChvrWRacMm, G6PfWg9Hyw31TKjv, GDnwKd1tvVZLxqpA, GDxChVH68YLg2Md9, GQy8AFmfB3K7nwLW, GR14NTmnf6v3qjA7,
GdWXA3pmjFy8RLwz, Gg6kYJ2qx8HtAb1L, GqNDx6KmJyFh8dH9, Gqz3KDJrp47vmcFN, GzNY6VaDdmgZf8L2, H2pNafbzjXRDYCkd,
H8Dy1NJgPbC9RXqW, HFtNaRCBd7Qf1gvc, HJtfyaRYX8ThNFcr, HLCWrjPz642FfabM, HRFkxQLftWwcnzGq, HWqbMr6V4FY9R2Xt,
HYyPJcQVXt241BMk, HZAbdBYRtj6p4kKL, HdVPvhkfg4ZzNqnw, HhmCXQt23g6FnJjb, HjXzBRAGTNvMV3hC, HkcxaZfbVGRFmQrt,
Hr8dCkNA1KLRGPJ3, J7QKzNWcDyZgv12H, J7WyzVPY3FDRf9bq, J7cKqhZfXjwHgPdA, J8BfDRmkxy9agjXd, J9QGVvcgwKHzFCXA,
JCbzarvNDGZmAfgB, JGawc4XC6dk9YApt, JGfXj2VRmcpvna1M, JPN7bmBh9wG1AQCM, JQMHCLvBjqh8PdXN, JRgyBaFH2LWhXGbz,
JY1GRgz8T6d7vBMD, JYxQXLkWCqGdjg2c, JYxZhLTpvWfQ3y7H, Jf6yQ973ZBwnCXGp, JfVz9Tj7kGW4hNmX, JfmRqHY9GZXnb46g,
JgmzDw6VxNByQ4Mp, Jk9hpQbL2fcNWH1m, JkYg987Kd3WcDNFM, JkxRa7yTcb62N4PX, JmM9hf4a1ptnFL7X, JpPGCFD6V8xnT9tY,
JqHaKgyxC8hA6RYp, Jr9xvhf3PqBnTtNg, Jvry2kD64XjQWdnH, Jx3PZaf6wjc2HMYX, JxQR8L2qnH6DfCK1, Jya4MLzd3VpmPTNc,
K9BphzwQW2c1Mkgv, KBX4rCWAyFHz7Rg1, KJ3c7bhXzmY9tWxw, KLjFGH8B1XnA4ZDW, KTWyd94N1XBwMh83, KYfmAC3qaGrLHXFN,
KZWYG8MJP6txfcLb, KbnPh2T1yfHRL6wF, KcAvCTkfjgLd1tZD, KhXnd4gJZLcMaTj9, KjRcCmpGLdNQWDhZ, KkDxmtbMzwnCBWp6,
KkxLtJrnbVYw1czQ, KrzygfAPM2NCnQGa, KxaDXpmfdvA9BwVr, L1QH9dT6fnJCMjWc, L3YM7QRqTybDt2WH, LANrVch378yMRqTn,
LBzZwmTCh4WgHytx, LJ6qbBMrxwjhpF1G, LKkwXDPh97CAb36G, LNJpZXqYfjBHdm7F, LNWv19FaPZkn4zpA, LQ9zMDqpmknBgAX8,
LW39RyZtwgBpGMXQ, LW7QVkRKzvByPxGT, LYrC1zPFNndVWtgb, LdmRvBMTjzyta6hc, LgRKHkypcGbnC6r7, LhdzHRxQTqrMafj7,
LjmK3vJkRGXZzcHf, LmNcgKwdX9aDChZx, LmXcAt4vNF1qMJVW, LnmNvgV83yA12haH, LqZpCH4yvx972f1r, Lw87fhCAbNyzKkMP,
LzK6t2CX87YkvJNA, M1bZXVjBtYmQR7GK, M3Y1vqQRAaDKPgym, M7qf8dZ3Gk6Br2cV, M8hVmRaLyJwNXZvY, M9LjcFx7dYTfw2vb,
MA6Jw1gVGDdzm42x, MFXnBp8fZqcJ2Wyh, MHm1CKD7caVqPLZk, MLgQj6n72PWcYTCN, MPYZ87XA4JtL6QcK, MW1ax49jwv2qQ76c,
MYCZA3wRXzGtv4NB, MYTVq3KzpP2C4fHc, MZxGYbVKjW4pBLNf, Ma2Q97xcXyG3VbWL, MgFW1aZyA32BpzYG, Mhn6w9zCNd28QpBf,
Mj7RmwdcnApr3BqN, Mj7avyVJYgABLW2G, MjZCPdzRL4BfXkVp, MmPV7nxKTAGzQ3BX, MmajzPdnH3Y2cRwX, Mnd1FNDgxZK7hbfq,
MpHaA96WK4nqxLCd, MqdTHBJf4W3K82tw, MrYBnWx7FRHKDfAy, Mw31ZdRfyY7hvJmj, N4HnrvfVDgtCRyPL, NB28pFhJ3Lt4Q1zj,
NH3MQxDKTc96hv7j, NKM8fa9b3VQLmDzP, NPTfDt9ZG7vBW8L6, NZ7wJWfLcKrmMTV4, Nb9FLrdpAM3t4gxC, NgHfxrcqndMkYyZ4,
Ngx8HkATYKJmcW1Z, NhrC29DB6nqVYtj1, NpGnBH9zZ78kqdjJ, NqDMraPdjH6v1bmt, NtZcqnzVrA4LMTxP, NztGchag4RBXvCQY,
P2TGmwqt9HFKvZfB, P2XJAy9VZCgQRMHc, P3k2tFadNJvHwR1r, P4TnW8Vf3MxHRgpG, P4cVN16DbBzRKFLd, P4yKAzWHMc9atYnB,
PAKwV6MgLW2GaqT1, PC6x4GyLbHQaRY9W, PFWJxvtrKnkLCwQX, PK43wncLyYaV6hqz, PMxKp84Ba3D7YCFm, PVjhDYbQHTrRpa4X,
PW4YM7DTVcGnHwQj, PWcD2FLCKAjkxTBz, PX8fMbZK6391Nadr, PXYdKxpn9L1DH38w, PY2zyHcLJ6ktFjbQ, PYwCLMcq8TgJr1D6,
PZTN9jtpDwMvq2gd, PaXMyLw31bvWdD7x, PcHTp7RJ1mCjdMx3, PdHt7Z3G8TDx6gzw, PdWDZtncmR6Br2vJ, PgvmG38rQ7TVyLAc,
PmBLHTRQGDaAJ8h7, Pn8V4B9rYcdD7zv2, PndKfQ1BhGz3W7wZ, Pp2fBDyjRWMbT6Xr, PqfMjKcrbNg1xGy4, Py6MVgtXRQcjfCYp,
PyvJaVp2NRw1WtjA, QDKkaC73wZHfmMdg, QHYbMNGhc6z9VP1a, QKp1DqzwNxX37m8b, QL46kGyCwYhFrgZ1, QLPfyC6XdBFtJVW9,
QLWF8dNzJqA63GHg, QMWJY8CtFwz9Vayp, QR6pc2JNFmVBGx4z, QRgjNpxzbZv68krJ, QTDzhfGr21mtwBXY, QV1f6NAky8KMX9ZG,
QWh468JvwN3mjayB, QWykMtDZpxXTcK9R, Qcpg7rPvX9K4631z, QfVMbgqjtNKnCBX8, QfrKXmDhMycgGZ4z, QhVpJwB4bYXWd7RM,
QhbyxaFtmcYWp8CA, QmxfHjM2CArcvPNK, Qw4jX2WCgxdAZq8y, Qxk63RTznHqhVjbd, R2ZvWQyLmGfMFPn6, R7CcnFTLkmZ4A81V,
RCcrv71nNjkXmPw2, RDyc3MTfzNYxJkG6, RFktDahJyPTjKM24, RGtWjfBvTxVrpd4X, RGzPYTAgQpBh3rab, RJakxb3KNrj94mHM,
RL1Wjp8txQchTD7P, RL9TtBkzHb21MrZm, RMBdZYv6yF8X3Lpt, RPBgwh8QX23LkzTm, RPJ8BqwZmMQ7dx9A, RQ9Mc6xF7fw8aH2r,
Ra8z3mQhDZ7n4dYK, Rb6DvZmt9GwFpjLk, RhmBvXf7dtLHaCG3, RkLAKDTHcgJpQd94, RnZ8KpGV6HtdTM3A, Rp713xhAXmwDFZLQ,
Rr4p8MJXkjgzdvTY, RtFgdwY1vy2Kkz9B, RtbwvXCknfJxHmjW, RwQJ7PY8qc962Df1, RwrZ8XdMt7VJnyhp, RxAjK4HG9MYQPFrm,
RzdVPqxNQyg7WTcM, T2cGn1dKq9rgmRat, T2g3LKjmCGAXZyMr, T2kqWGCMND9L3g4X, T3cM87dfVyHtmwZP, T4kLMtBqFm7ZQHKb,
T8bQ6C9kqNZARXHJ, T8rb42qgMLPNCVaw, TCrk2YdHJQXn18Zj, TFDxKdZG21pCcRmg, TGbzqfhvNDxtg4ad, TKajQ9cgRNPk1DBZ,
TNLJBFzhPCkXZ1mK, TNapnCxrwAHtm6jb, TNrygKmQB4ACZcJH, TPhfvMNWnHtmQwBy, TQ7q8v2KX1gArMmn, TQb6YLKqvmXRp8N1,
TQwn8dFkN1YxhA3m, TXBwj7nP41mxWzhp, TYGm1DnAFf7WcHM2, TZhFJvdB28Anc7C3, Ta9p6nJX723rHdMY, TanRyZFmGXtrB182,
TcQ1pzJdZbALjr7M, Tfg3kRjyDPC7Hqvt, ThHWt6ADaFvmZ7r4, Tn39QZtdyWjC8zPg, TndajWC3c76QymF4, TqavCB48jPV6r7mJ,
TtvYakqXzHrb43xG, TvmHNhPawYCnj82M, Tx1jDyGbzPXcWrd9, Ty2mDkjfWRHBqNKA, V3JQbL7xWKgkCvT8, V6qHjd4YhLmP9pbg,
VAaDwcrtMpX3xHhd, VCRAaN3pw8GQTYHM, VFTCDmRXQW2GNtxP, VN8RADGmcJkbdCy3, VNaHD1tGTPLY9zvm, VPTYk9myCpDtb4NX,
VPd3WAG8RFf4ryDg, VQaA6KYRCkWn7NxL, VQrbgX92PJ13NL7z, VTHNfLYMFgX3W1aZ, VXHqpgNQbjG6WmzK, VbJCd2H7ZhBDaQ3m,
VcFaBfxk4zrmv28A, VdaGxpNYHZwby1g9, VkLX4CZnc68R2Gb1, VqK2thwrmLjT4DxB, VzkdCPA2G9vaQftW, W1pTjraFgN3mJ9f4,
W2FmcDhjX8J6CHMZ, W4382ZJxN1fkgzQr, W4JCBRAtKZbYPyrp, W6XxrM423g8NABwp, W731VTP9YhazZp8d, W9AXmk4haxPKgNT3,
WBvgFKH1TwkpVN7n, WCqa2zcbYQBPr78k, WFPapYc1Xyghqb7H, WHjAbQ3fhNzk1pdq, WHrzDqGTbALapPtB, WJCmpX2w7gqVdn13,
WLA9gGHxKXjbznYF, WMBGCcr8P9417QNg, WR1yZQM7xFA9cvw3, WRmyk6waQ7ncBTb3, WTFG49gAxrLJjYcv, WVaqGLkxw8HcMFBQ,
WYcH9aFv4nmNTJ36, WmRaGcvFp6ZbCYQd, WpAM6FyGwr41cQv3, WqD1LzCJQ2tFpXVd, X1MmBbCtnVv792Ry, X2AMQTmy97V83dPB,
X6aJFRYdc3BZmb8Q, X7kWKFf31JdZH9vP, X9JNKrAbkZLGVC2B, XC7djzVh2xkaq14G, XHb6hp3RJnALga9z, XLDvnkJKT3YZV6gR,
XNQvnMmb2adVCLjY, XNgHLfRCdWybmGqz, XQJC6xMRh1ftknA2, XTNGMVk1wAWQvKJR, XW2VjRnfwrcMqtgG, XWfw2PzpNcBhbayY,
XdJmM6GQhrLAcFH7, XhL2zAF6xQfZmnWY, Xk2aLwnBqAWZMQxm, XnpGjPm9yFL6vhdV, Xq8wrym2PW3pfadb, XrdDMKbytkPL7jWQ,
XtD4JGd81a2gbnCB, XwptVZhFgMWyjCrY, XxwtG8B27AvHPkqz, Xxz2FgpQJW6kY4BL, Xzx3BHjPtw8hVY4G, Y2JpRnLN7vq8QGDm,
Y2WzgyrXCwQZdAbN, Y42GJXQghzTHrBqk, Y4PxBHFGw2mK1qDM, Y6NFHhm9BfL3TnAz, Y7zLfMbgrRZ4PH9a, YAbBVCZfxk81RnKG,
YCDW7K8xk1Q4wtMr, YGZhvf1t7aFBgCkK, YGcKmzWbapPA26Mf, YH4PmFMG2CA7xtXk, YJCchbN28VavZzXD, YLtZT2dCWA7nMc6j,
YN9J6b8qQk1KZawj, YRWcxmVvy4jDLfAg, YWaHPLrdqTcmRAMF, YZaLkrCA9nvJXbcD, Ya4mjhL3XwrFz21t, YbVCXRrJAgtMFBnj,
YdDcJXNZ6bLtT7H4, YhXMwNr4f3TQ29Za, YhqgB2w3rQ6fyav4, YqBxJyW2tdK4baQZ, YrfRGz8v4LtQyVcH, Yv68nWkqmjF2R4Hg,
YzWVv3yKRftpBgDM, Z21BbkPJVAY3rg8L, Z3HGb4DChf9pcPzq, Z8WpcJ2ghkj6YQVM, Z9xBfn1gDamcRbFX, ZAzB1TP8fDw7jq9F,
ZGbXjPyMYJWV96n2, ZHpC8tXgnxhcBDK2, ZV2gBC61kfdHmrT4, Zb8FzrGRdLXPNa7w, ZbFRx7JavHK1GD2g, Zdg3zLqJCAx7jkP1,
Zdp9h3C1rc8zknat, ZhCdr4FnxGbm7kzJ, Zk9vKTta3mMFbjd6, ZkgJKzMc2X1WQqL6, ZmMpVWR1Az4cGfKX, ZmW3Qt1GwzCDRvPV,
Znv8jqrdHx7gT1bw, ZtvbBqndwQ7X1pDJ, Zv3bP2dtNQmDJYVM, Zy1z4LaC2RvjthfA, a1ZRpADd29PXf6w7, a1x9ZT6VpnqWJD2f,
a3PKj21VWDbvZk4R, a427kVXgHwJxFBy1, a4NZRw8b672ztVJj, a6Qxh2wDWLcMmZFH, a6mpAChd8PcBn2QH, a7V2CqW48bFKcnQd,
aH2ZQLVpbjzcqfvB, aH9CAJRFPMr6jdX4, aJhbjZV3frNT9HFm, aKDZNGX7txb1QwRL, aPDvthK98cCL7TFQ, aR6TGLHzjrbwNY7g,
aZ8hM1WJV3wgAmrY, abC7Jxfp6Y2HwvjV, abW9K36DFnLwBrCk, ac9JrQyBtk8L13zh, ahC9NnzqvQjdFWkg, ahxjXw3TMDJk9t7N,
an1CtZR3vrgDmKPQ, aw8nJ6CqR9zkmQpH, awk1RbWrM97JQmnh, awmL6ZFpT1z38WHN, ayAjHTKfNQhnCXwL, azKNCXGQMv4b3pRr,
b2WTPhKQ81vnJAcr, b41t6NPHM7DXjT3Y, b7Hdfwjk4FBCyK8X, bBZz3TF8j4VANrHv, bCp29HgXvMBAhrzJ, bDcrM72ZfhKwaAG1,
bDwa1JVXZz3pHtWC, bKJ1v9j3py7PFQCa, bLdkhBG3g6Wm8vaQ, bYgpAZmfzG3cyrJt, bfqAYhwDLPQxgWH4, bh4pdLGHTYZBqMAJ,
bh6x3j1DYaAWFQTJ, bjkcJD1AVWyxTzNh, bkM87AgjTwqytYJH, bm6c7QfCvPpKGwkJ, bnzpW7rxHcmvMAN4, bpdnTZAjHrmJF3w7,
bqw34LrcKdFxRnhX, brGkPDHMAF971af3, bvRQq7MLZw6tcB9f, bwYPALZj1gQV4N9T, bzpQL1Fq6DGkBa7H, c9DHXnyCd76bhv1M,
cAnGLf34hr2XBwRK, cDFfa9bJtzyR3NHT, cGXwbAzhQMkTaJyp, cGn2vgDwpxJhftz7, cGpC3ymwW6T2KJBb, cMzxAQWGCbwhjv7H,
cTgzFdHJBGP6yt7k, cXTqF7zRpjHhN4GQ, cXvmTpGZzJCfq7yD, cYRmVdTqAvZparbP, cfGN1MnXH8rWR4xa, chwYjJAWPQdDvx7X,
cjRq6ktQrPZF8hzN, cnvL1qj26M8DQ7gH, cqCZNrdBzkng8TAp, crMfNg4bAxQYJma3, ctjNW73ZdgXz19LK, cw6kBMG7Cpmqn9HK,
d1abHWM9gjc8PRmF, d2TpKBycQPgANjZz, d7jaYntFZ4qTPgfV, dDa6mkT7GzQh19YA, dFXpam9k7BcLHZ42, dGLyq3QPkp4B9fjH,
dHgJL2nP7tqA6Nh4, dHp82CbLy4hYZrzX, dHtXKz3QjL2PrNgy, dJ37qHAPgfvnpkCQ, dLGbQ9j2w87z1RWp, dQZWkMRqGr3tL6wx,
dWL4hAMFBcxfgRCT, dYKJT2kLRnNqM1fr, dZYvJ8QRjV4Mt6qg, dZvyLBnWKjVJ9frk, da8D9yMZCTJPvQr3, dbchzZWxYXmw293A,
dgbKcG6FXY2nWvjt, dnbGBhr4y1tzq3CV, dy8gJFpG4YtvRNMT, dzJ7kaYr9NHbM2Cn, f1mCX7y8GN2F6c9L, f1wbWALBz4PVjXD2,
f2T1PaN6FXrwVpB8, f4bmjPnWZQRaHzd7, f6XnDry1kNFdWwYH, f7cBmHJKFqy4PZh6, f8rncxa93PqFy4KG, f9pD4RPXCkJxdwF1,
fCYpZMncwJTX9qdV, fD8xq1kgTZtH4cnw, fDqW2BTgGLK7xZb9, fFR2pdqDVjakhmT4, fH7mZc86hBT1jN4J, fK7NdTDGmzbAaJtH,
fK8bzGwxPHkcWMrC, fMGc64QFwAgYLyJx, fPjqQ1DH7C6kbLM9, fRz1QaCHXFAZnV3r, fTqmpd8JkgtvGx7y, fWdXQPJrxnjbTy8G,
fWqBhN7r9PtHxdGL, fXJCV2FNytBqcghM, fXvzwtxk9HnmhRrJ, fYcphbwH27ZM4KzQ, fbJC6nVckyzLX74B, fmgtnVGH3wXj8Yzk,
fpgd1FGtK6bMCVWP, fq178HXhckdA23xr, ftkDF3RMgLH7VNaq, fyPXMkh74RzKa1jW, fydFK2G6mMAVRpka, fz2GrCaXMc79DwL6,
g2vBcHFyzxmjfwG9, g8jbZR6mVCnTpqhF, g9VwZkJjYpvnf3qm, gBRqZt1xQyn2f3GH, gCfWnL2RBTJdbpNY, gHLGPXQn4MzFJvRt,
gK4kvqZBPn7NxRmG, gKP7X6AxDrFRd2yZ, gLZpGDvRjfYWKFqr, gMKhTywx4nb2RfJV, gNbTVDKL3R12QYcF, gRKbV9cXz7C4wNhp,
gV9Ma1mKB6t84kAG, gVYF2vHGr3QNJZx4, gW9xqLv2pcBa8mQP, gWavBpdXtNM8JCG7, gYqRWGbcVd7Jmz8F, gZ89H6Bjx2mFN7pT,
gadY7Jx6k2FAcQPW, gamfYKL1BdPjHw7n, gf8kLGXrA3wyNaqx, ghGfDzLnQ8wH6PZF, gk3BTRZf62cYy8mJ, gkAvzjwy7nJZBNP4,
gkYDvz4f9PwmtTMX, gn1a8zM4GCmPptTq, gqBQfRbmLHJncjN1, gtFWKBa9xf6wZJp8, gxtDQK1ajXc6npCq, h26yvC9X1PcrbMwV,
h2g1KCQNywq7vXBG, h7bxkFCRzQYtvLnP, h82FjWaMvR9y4G6P, h9rpwmHRMCyzX6Qc, hFLCXJ9Q2qGm6g3K, hLNWFcaAkfZMw7T4,
hMxgkV6B4GmDwfr3, hQtPmJvqZcRK3drH, hV1L9Kfbv8Hr4Nzy, hVkH6Nb4pJG2TM7x, hXQcN4ZnmDHgVrWb, hXv7BV9c6aFtnRxr,
hcnFfVg1WdLQqkA7, hgyH7VYkCnftFwjz, hrBj8pT7LKaJfCNk, hrFmLGxz3MRbWvA4, hw8zrGakBWMAvJ1T, hwFMJVYA8g9GyLnf,
j18QhJ7krDzMGYa6, j4PHh61DvrfgNt2T, j7MTVhctKwJLQrCv, j9N8znYcHFmyTCD6, jAQ6KwVvaFfCpXrP, jBWL87t3HvXdcxNY,
jBbh36DtPMQYraAk, jBgLrnF8KP9f6TZb, jC6DB8HbZRxMYmvy, jLA1JfTRqBvPmNW6, jLW3zrY9yvfHFK1d, jLzpq8VPTZYrAwJX,
jQ8P4kJvHadp2ZKg, jW73JMw2LmDTzk1a, jWBQrKzwmn64Xqav, jWHmf8w7ypahbLXx, jXAdTB3GRyMZ2hr6, jYW19zC3drktXHgw,
jZkWrX81Jz9MTaBY, jaMbWnkAcvt7hQKp, jaf1TCdnA7tZQzw6, jb7fyRwJcCztDPmH, jd3azbTQ4vRcVNq8, jfZQP2w6NdTc791J,
jfwHyKPrLk8bcvN1, jnq7frKDX6BxJzgR, jxPWDtA3Ggf7p6rz, jzJhpG7LdXBM2fk6, k12z7AdtHvrNga4K, k1PK2XDNxRGrhQf9,
k1gxQG4mcJt7WdAb, k1wQRL2jfAbFXqKN, k7XFMBAZqWdLchjp, kCtfnvVxXdA32GZp, kHcB9hMrd1mCfJxZ, kJ2bHDcT7yrhxw1Z,
kKmRyfGDAFtgcxC3, kLaJgm3bFdV12AZh, kLhp1dcPvQt3qMXw, kMjHFRc9t8Y12xGq, kPh67qWZK2jFbGBg, kQzaZ7DvAHqB3TXp,
kRdnTQHVh9Af7vtb, kTLv2cQRh4gYfrHF, kYczAVnRh3xWfJCm, kYywP2RjpCKHhXWc, ka1mt7h6jTnWKGyB, ka4wY8fRXKZJz1DQ,
kaMyKwn8h2rXW9JP, kc6CLbAzP23tKmXx, kfbyLc3aCtxKDP9g, kg7wyRqD9Vb1KBTx, kgzC1PbcFrMQRynh, kmfH6yWr2ACgpNQZ,
kp1ZwFdjx7WBAXy6, kpJw2F8jVW7tKdR4, kpZ3yCnrgGcvDax8, krDZ7ABTxcw43Xmz, kvfjBHzbwXGrdWnx, kwxT3nzdvMhADfBg,
kxRmArdXQFLCfMGB, m4wkt9pNd2QDMhvg, m6jtbDrwYBRGc48L, m9Xb13Aja8ydrzPK, mF9yTpQjfcwxBDZK, mFtVqNjpR1KMQc6y,
mQNqYd23PjZW6nMt, mVF2zTqYghGnyBja, mgY9QTqAxGVtCM2b, mpbxvZn8cLVC64tq, mr9gLNRAh7n2vGVx, n2RV4vgYhHj8wKt6,
n4dFQZmpcHkL1rxw, n4gVTbNcFaM6DYHJ, n7cWdTHXNmtvg3J2, n8GYKxVLw4f29Xyv, n9HK1hXLVRdQwNWm, nDKxrvLW24gbBHd1,
nF2NxmQfPkKrpd6H, nHQrZdaCyvBGp6gJ, nHc2K3hVxYXkA4yr, nLk7GAQZt1RFVz2y, nLyP8VARCtQkzDJH, nMYajg9v8mb4dtp2,
nN1RDqkYVdFCv73j, nQkYH4bxgC3Rm6PX, nTCJaHY6MrzjcpmX, nYaK1wfcGRbZ7BjW, nZPQBaFvkqC9btAJ, naFAbTmZx71H62Rh,
nctMmQWVzYXF4CDp, ncx4zJq6LYV3HbkP, ndTVHgDPBNwrfA6b, ndf7BWTCDYmyR84P, nvCVgNBGch6RQwmL, nwpLKmR3vTW6ahkZ,
nyFvwYQj8dPpN4Tr, p1G3LdXQJbyMmjNk, p6AhqWnv2FtLPTX3, p8DN93YVLxAfzrKv, p8cdCbTvyzj3qHL7, pCw1mW8rAbY6PXRJ,
pFXWmaczRt1bQLTw, pFmqKyhwXd3v2JQZ, pHMCLnhQjf63zZky, pJBQamfjwgZ3KcCR, pLAkyh2qWdtgDJfB, pT8NHt1WYh9kD2cy,
pdGfbLQXw1cJVkax, pjdBVZnQLJzF7yfG, pkPK1vjc2t7rTgZH, pvVWybMx8mR7ZqAP, q2yHmKFhgr3aw1Tk, qCrfmYg1p6twGjnv,
qDf8a3LXpTJPcnk7, qF2r6Ldva9ZxNKjW, qKW4bj3thmTxQdkD, qPZY8rQCVDcnXAGx, qQ4BrAY1Xjh8Hfvy, qQ7dPDG3mJZ6aHXA,
qQN1zTnvdLfGDw3F, qTag7Dpt8ZBxzMHA, qVdL7gxDfJ98pFtQ, qWx9fzyRdY26KHhN, qXYB71dQbCf84LGg, qawYMgkmTf839AdV,
qdkNfwzQtJcr3na9, qhrWz4BFpgKm1ARy, qmY7BtLrQZ48Dgkw, qnPyRBvj8WbYgkVc, qpRrg3FTZd7KWmbf, qr3Hjm4Gv6gKxy9M,
qvPB6T713FYxdbLN, qvTm7f4HMkwW2dCc, qy2nDBVT7zArRfg9, r6KTLdhcAPHMYGaw, r8kdCj6PyhGbHWmN, rA3kXcgfxDR687Kq,
rAKgHM1NRxWqwTyd, rDnzwq43CjcRh9LV, rHKm6tTVz1dvB49C, rLq2nKFXWT6yhbmH, rM7Y9JmQGjXP2AqW, rMARB37hYcGtgJzQ,
rNXZqpgnbx8wHCvK, rPLF7GczjR8D32TH, rR6MN9wzkb4YypGh, rRGpmCHDKPg7j6xw, rRqch4WQ6YgjPvGK, raMyfmCNYvcZKFjA,
rbBVzqGTZXF2MN6D, rcC831ANPzvqHd2m, rfQnL3x8wPdjvgHy, rg27tPcf8BvFQwjp, rh1TAJRPj6bqmyQx, rhtKJCWLFX2kgH1y,
rkLQYNjx8t9AznBw, rmDw9f6BNXhFCZzL, t13JK8Nw6HnhGQdc, t2cG1B7WrDmXwZjR, t4CQ9ramPV21TMJb, t6GJHnPfCrZ9QB8X,
t71aPWfJ26gZmbXH, t8fhGnJDgyYWZ9rL, t8gdhDXHfaRGpWVZ, tACYhL9c4GdPMTpD, tAXbJyLdfQ8BPvZY, tB1GM3fY7jhNbxmF,
tCzbPZg8XncWR9p2, tFmzJdPfkNYWZX96, tJ4jczfD1Y2dLQRb, tJcw3ZYfjvaxCR7k, tJn28gVmCNbKWx3w, tLBHz6hwvD1Q8N4W,
tM1QL26A9D7kRmXv, tNRY3aVfr2wKXmzP, tQKxVYX1j8WwLyhZ, tTMgGvYp4bnmcAwP, tYR1F8aypA6qXNbB, tbmhF9pW2TNX8aVQ,
tc32ZTJyDGzCHQVK, tcCfZ1K3qm6B2WY7, tgwQNF7n9kp2A16R, tm8GLNYBrvdgDkqC, txDzGFW1Mkg38fdp, tzw1WT3RpqCabPFG,
v1BnzRyFjZmqGJxL, v64Kcwk9bfXhQHRL, v9Mkcq86JtafzBAd, vFwNDALZnfWXg9MB, vHgmy9hqaPZCTKDQ, vK3Yx1hcXDAR6dzL,
vNG8ypDRThJP1dtq, vQCtLcPZTd4jAgDa, vQwbdmnZTGcj9zHg, vRqmrVWKCaw3BntA, vW9VHYJm4CygN2TL, vnYh79CTjNRa1tmc,
vrtPQJLAhkbxy6n7, vtDBTm7b98zwM3nj, vtJfH23QpRgFV1jy, vw2kXAVCaMYWjfbD, w1b4ZkqVF28PDHKv, w4a9Y8Ly3dqgkZnp,
wHjW14p3Lfk2PFqA, wJmN7BQMWHn8TL3r, wNpkgaP3RYcnf62T, wQCNGbg6apBnhyq9, wV416myxZT9vAftd, wXFqk8T9d7ahKcB1,
wYZ6CgAkvxmKNy8b, wYq69JGHTNWLrdRk, wfnzrpmvQF3MVKha, whCYTV7gxb6z8GKt, wjLckQ3GxK6bDvmT, wjfZPGx2CcdQHW7a,
wnMJKytZGPa2mQvV, wpqt3FGZfY8Xr6BM, x1qLvt4HbcQjDNWC, x1qWkRpwf9nTvMVm, x4YTwD7dBmVF8vyk, x9bq2ZHnt4N8JRr1,
xBnd36h4Yct7GaTR, xDwFaXG9nCqjmKHQ, xFWhK4PDz2B31AJL, xHp1N2dvX6BcTJFb, xMgNdYtWk2LCqZzr, xMkrB6WGnwzmdAja,
xTcL4HGfqzCb1K2n, xVTrGqW2wtzMvQYP, xatc6kR9nChgrYd7, xbKDzZgqdYBW18Mw, xcbnVDRKkGBYMfLH, xd4v2qgVBXjaZtAp,
xhtLrB9MjHqWvVY7, xjtfLNdknTwgRZ4D, xk9BCLWbP8wMpKzg, xmYypTM2tVWhHLJc, xrQCqFKVNg781Tj3, xwX19nQ2taJbZF7r,
xwY6GThtCL4PQ3z2, y2k9JALqwjcRP3Zt, y9j2KNztDAY6QTZc, yA4XLT1bP7cHKNRY, yAPQ7kr4xWacm3Fv, yBWD1297nrY8TdXM,
yC273j4AfFbRV1Zq, yDFdKBrtAnxcHLq4, yDrAmCkthjBHcdq2, yFwJ7mQxZtvzG23d, yJj3FN4CcxnkgLX8, yKjad6DFnmzGCWHT,
yNRjLcWFChVafMp3, yNYDQxdF16qfkCbT, yNxP1B96FqkCZMw2, yRzTGjqWK3xNDJLd, yT7VGDjhmbWQHkrL, yX3Vrmc1DzWJ4TwZ,
ynhA4gwjqXHcMBaR, yqaZGbRxQKMkvjWp, ytK9fd1rLwk7YNQb, yvngwRGM3tY7HbjD, ywkTV378zMftqrj4, yxK4TGqNgfHBVchn,
yxhvYqzbWJPgjrcL, yxzqPtKb7c9B4FpJ, z3pkfWyBagA9dTLr, z4YwfGMmC8FbZqP9, zGvtpYKj3FV2RANy, zLrwf6Gbt2P38WvY,
zQ34K9ZPrTYj17XF, zRqMAtQh4xfVaTZL, zVtXWhRB12PbcKna, zXFrRAP2jamNZ7WY, zaZtgkNdF9pR4HfA, zc3NFpCVZwb6HnJT,
zf1BpqX9Wm87rAwN, zk13QYNAhtdrRCGD, zqDZF1raYfbp8m47, ztby6Z2W3nJmT1NA, zv6x7pjRVCdWZqYJ, zv8g7VcHnY2Fxk6P,
zvwjfgJyGpLZQH9A

## Reports of the casts

123bnAtRvLmP8MGX, 123qRLy46GNKgWnb, 127Pwy8YZQgjRTkx, 128CNDnVRkdPGrpX, 129gmvdq8JkjzXfN, 12BDtkqmxL8YwjnZ,
12DRyFL4c8KpqbB6, 12DXa8fKHkqZCVtG, 12GkNxBYwy47QDg6, 12HGAgXWLqJnCfkd, 12L3rM9pRQtPXCyH, 12LbgQcH39aqXZYN,
12MD8FZBnLVYCzhv, 12QMfFgKmBrVPRJc, 12Wf9r6pYAvzGKL4, 12ch47nPgRAQ6GY8, 12fWyt87J94rGnFR, 12gHhAGaPr8WkyJb,
12ghYWaZDHyvqJkT, 12gjhLpwBDbKY8A4, 12n34mWyNgfw6XvZ, 12nGZzatLHRwvWCX, 12p9fktXyNBa6bMH, 12qzaTbgL8ZyKhVW,
12rZy8RwPXxCmGqD, 12tLjJdfXFDyb9Ag, 12vN9CzHXWf7JGjP, 12yqFLVA6xpkGzPm, 12zVrxJBdbFkwhgv, 132TZyX89GPxHdfb,
132qDmpgVyk6HjKC, 134Frwyn2KCtQXDJ, 134QFqVDXk2AN87C, 13CwGf9p2tMzRyrh, 13HhjGPaqY9vLgVx, 13KYgDpHk9wBnQJt,
13KcV4QaBwZAMPJN, 13KmCxcgPHjhQbYk, 13LNKxWVyX6qJPRv, 13PbdkCFn76hqW89, 13RxTwJA9gbL7rGC, 13TRg8Md4Y7WLJXK,
13TZ8BQADN42YvVz, 13VcZzpTHbMKQ6w7, 13W49HkJPcxZBQMf, 13XZkvTALVncRDpw, 13bYXqhKBaA827pJ, 13c2ZjvBHzrqCVF8,
13dBxKwPH4MNRc7T, 13fFxHTpQ2qYwkJD, 13gjZKqCBQzF7px4, 13hWHkxnyt2jGpDR, 13kAxgJdQ24qNbzy, 13mxQtaABf8dNWLh,
13vYp9mxWnDCc6VA, 13wAhKmv7NBbpx62, 13zQCgjTfqkZrDYA, 13zfDWVjgX798J4K, 142zML6XwAVRCdPt, 146tfdQZrMqNKBF8,
147ARdXvpxM8wQV3, 1498XxhGF2zrvHyj, 14D29YBqHyQNcLKm, 14GAJmQxqjNrh7z9, 14MJn2TFfpv7kyQZ, 14NpxjLQkhvcrtBM,
14PD7cNfQJAKznhH, 14QtVYyDpZAb6fh2, 14VMCRrwY6gDdJqA, 14X7xVGb3LFaPjvB, 14b8pBPJZjvWhDkV, 14jZgF7A3pHd6BGR,
14kRQ7xpBPNwnrFf, 14rbyfn9DCkNt86h, 14wvxtZ3A26a9mgR, 163vWGh49gqfCZKF, 163xqRzYmfwaPFhb, 16AW3kDdjcfgNxp9,
16AtDxJ2vw3dMk74, 16BGtvMVjrmq28wZ, 16BwVx4vWRgZmXpF, 16CvxFVanDdhbKB3, 16DBtNh7K9dvcQFz, 16DNMXjfgrT2tP89,
16FH9Xw274WmCMza, 16Fy2vACjrWcq7fH, 16JQzMADrWNkFHnG, 16K3M9VXcJNDQhkg, 16KHvbT8BPkJ4mLg, 16LqaVg3Bb8dNkQ7,
16RAYvtqNgpxzDf2, 16XBT9YHc3rnFyMV, 16ZTYdBv2LyNmCM4, 16Zrbk4RLFT9mMqa, 16aHgqDbWZN7fLhQ, 16cBbTmG7tXNChZg,
16gF9NQVtK4fkP8x, 16nfBQmrjC8Ky7ZA, 16pymvaLqDAnKWQ9, 16q7VmCPcgfdhX3H, 16t2TarpQ9kMDvNy, 16tDLBdHKrWJ3RGn,
16xD7WTc8b43QtBV, 16yHKrkXaFWwgGAz, 176ywQvbCxPzpqnB, 179NarvGKmH2kjch, 179XHtrZCanx8WBp, 17BxNfPhFbGQk9cv,
17DZwWPVNdYC2MxQ, 17DjArCGM9v4mf3y, 17FPwXgqZ9QtkxTN, 17Fj9hAwCmc2WgJq, 17G2R6vCMryx4jqY, 17HYrJhyqMARBtG6,
17HdD63mNVTAWz8B, 17K6VQcAqXa48Jpd, 17Qq2caCh4wvKpHt, 17TrJnmqg8bPjDNK, 17YMTCP3JBQAXF8c, 17ZQaPVJN3cArbDH,
17fh9MCNTLcDR3mK, 17ntjDqPVkWGKTbd, 17q46dBzAwcaQtHM, 17qmXY3A4cJZzB68, 17xJa6mgHGpMqXVv, 17yvT9bJ3DzPtgxh,
17zJq492WMwCGc3N, 184KQCgARTpcGrtx, 186YykZmgX43GzQb, 189VMjn4P2dJZaRL, 18F2AYhNV93RHCTd, 18FtkG3zR2jZnwbm,
18JnWH2rwd4CpqFf, 18LgkV7vp64qd9C3, 18MRFKxyNVpHBTja, 18NYGJtPnAKZaQr3, 18NpF9zxvHmfCRyq, 18RdA9YTmgWQCxk4,
18RnTCBPbxhfgcV4, 18aFxpdPzG2cWhvn, 18aWN32xgbJnGqfh, 18cp79xzGQKLk6H2, 18dGt6QyzkcjTZCA, 18dJyDGqTmwvt7xH,
18hMjXq2HKRc6VAb, 18jyG3vAxcHQanB2, 18kthgX2cR6WdaGK, 18m47ZKHLWDfp23G, 18qTvctVQ3XdgRPp, 18t3Hb96RNYMLF2d,
18t7nhdRwf4LXMmC, 18tb4rRmCPDAgMyn, 18tq6jv3FgNnMaYr, 18trqw9TbHRWckfQ, 18w6yvVzD9RmnTBh, 18xynZzr4wg6MaDF,
18yHQPc9G6Lhfz7w, 192DLa7v3ZdAX6TC, 193Jxz4NRdntq26f, 196qAnpQH4rRGc8f, 197GKPBNZHmvRx8a, 197gFtkRCmGcd4Zz,
197m64cthbJLjpMX, 198rXhNjvd2cBQMm, 19BrCNR4ALkg2Ddt, 19DBQdHKvzACXhqk, 19FnR6Jtg2cXBZjb, 19HKGN47MZxtYrA3,
19HXZkVCKz2Gx4Mc, 19HydwrFP6D3tRTL, 19KDGcyZWqXHazdF, 19L6WAdPDZxQ4qTy, 19Lc3DKrRhtjv8GH, 19MTbjWg6aHR8wp4,
19MY7AvKxXrwTbqH, 19NmrCPZ3ckMaQJY, 19NrMHnKbQLzAmjZ, 19RawnVm73hZ4Q6P, 19WAyD4bVTLcXnR3, 19XPx7vkJGTbqVHN,
19Xjw4fa6GRrt2JW, 19Z7YQDyvFcfKhjR, 19ZMmjRL4q8HADaT, 19f8TP4gxvj7pR62, 19hQg7FwMNvJ3Rq6, 19k8zdVhmL47NaGQ,
19kA3nTRBWbVCy8Y, 19kbRCzrXwQg2Lca, 19mAWvR2qx7TwD6f, 19mBykfhvMVR6AqC, 19n7AzdRKTfX8Ymh, 19qXcdxVhHQBTRZJ,
19t7VmjnGTRxhXrM, 19v3VxkBnzLDmMGf, 19yDk6nQwXWF3fch, 19ywHrTMpV6LQvX7, 1A4MjvgyRGhna8XV, 1A4rBMhn6DLP27cF,
1A6twxqBLcHMG2KY, 1A76D3tPpxvyrzZC, 1A82JbHNvftDrgBR, 1A8MPajkVZWtJwyG, 1AHW6rgnfQwRvV4M, 1AHhT8w24XYaJRGM,
1ALDK4Tw3Ph6yFzJ, 1AQHYyJxjBwbPWDF, 1AWMBCRjqJgc4kKr, 1AfvgRh74W2VyD6w, 1AfvmFRdVW63wY7X, 1Ah9Gp4RqTnWJvMt,
1AhPj3zyb7TaK8XR, 1Aj4cLvtgzJG3nmD, 1AmTRZtKCv6kFW3a, 1Anc7RfYdQJGNkxH, 1Aq6RGKBgWwt8jvf, 1At3Cc6mHBPKfjTR,
1Atw97YCMWh2G8XF, 1AxtmhBLrRfCTQ4y, 1AyzXFW2NgM3PnVx, 1B3kV2yvjrMnwq7z, 1B4W8vAtqrhg3dNm, 1B6gXZGrh2RTpMFq,
1B9LJf6jNHWk7yQK, 1B9PDb2hAaZFtG3C, 1BARN9Q3TmVGfYwD, 1BFRcnKJ4hXd7rCy, 1BFYqt46jJyKwn37, 1BGpY7QfmPN4nXDz,
1BMKrhdWVPtmHzv8, 1BMqQFjCbcPk8Wy7, 1BNmvGVzA2FhPdHW, 1BPFHphDZKzv8t2A, 1BPrKnWNftZhx8JD, 1BVcy6RxJmKnLQCG,
1BdHwb3jmCrVM9Tc, 1BdbcAyPnT4x2ZgH, 1Bf8AcXvztrn4CR9, 1Bgrmyzkb9pa7AFZ, 1BhbWLpTPZDw9afz, 1BjZpq8Xa9CFGyfb,
1BkwHMXCD2Q3YLna, 1Bpz8XnRwhFZtx4Q, 1BqxATV3KRbC6YQh, 1Bqxc3Lf2ryFz8C9, 1BtNRWwJLzAvKg2h, 1BtW6xmLzkJyar4K,
1BtZLdMhnFHq7Xvr, 1BwgaLnZhH6pDF3v, 1C2ZtFM6LKDjgAbd, 1C9V28MqhJvkKrDN, 1CAb9MgnNd4VL6JH, 1CBqJAhGmw49ND73,
1CD9cTfnGLRxwqhQ, 1CFrkH3V2jRy8NAn, 1CJRBDkVcPx7vq8T, 1CKHBTDFVfynMN82, 1CKfRp6GwDWanHJk, 1CLZzQdFvK9DqbmP,
1CMfTyr2ZgW8XRAJ, 1CNLcTWtdXaHQB7M, 1CNdLk6BRKJPqjfF, 1CQNfg9LknpYzmyx, 1CRG6ckATHWY9VbD, 1CRJLB4yKVAWFjxM,
1CVcQvy2Gf7j3wgd, 1CWrXQqn4hL78cvk, 1CcLmyvDkVK3bfzN, 1CcPK32RQHXvDAaN, 1Cg7mLAY8yTrPxvf, 1Cgfj8A6v7wzW4x9,
1CkpBtaKq2jW63rc, 1CmV6PNhjBry4dkF, 1CmhgPXMn9QFd8HR, 1CpmtrkdHKG2f439, 1CrbA2cnZvYT6Bxj, 1CrcVQmhZ9k76TGR,
1CvfY49aH2pAtJGz, 1Cw4VpHh2JDWjTkZ, 1Cwg2hYmarv8KW9T, 1Cx3PqvhKVnBpDHL, 1CxNhJbXH7gDayfG, 1D3QPZ6GhMAvYgBx,
1D6WaLwphCG8Yg4P, 1D6bVcPpvWgHdrX9, 1D78nCqyLMg3xPhk, 1DBAnQGWa6kXzyxJ, 1DFYPNpHwxV6btd2, 1DFgYfJpkq2HvjGZ,
1DK2VZ9takqTXjgf, 1DMFcgP8XfjNxnLZ, 1DVcCrHytNpMag9J, 1DWBbFa4fVRmdy8A, 1DWK6r48mhnj79Rf, 1DabdqJM79gXmpVk,
1Dadrqh2W8zx9QKH, 1Dc9fMGpaWQ2Vk6z, 1DgfRkLvKG2MCW43, 1DkFMRw4P7JCnjf3, 1Dp6JnaV7M8xdZA9, 1DprYFdVbXCPHK6W,
1DtpqmbdrJMkZ8zK, 1Dwq2dYVLtv7Jbhp, 1DxjrMvK2T9A3NQL, 1DyGYQChkfHdpBbL, 1F27PanDNh8bfL9G, 1F2cHjd98nm4NR7W,
1F2jKGhJmQLCDkVY, 1F2nYvq7m8tL3DJ4, 1F3pz9QtmWPVxyLh, 1F68KhwC4A3XfPqM, 1F6TH3dRWj9tXGgP, 1F6rcKtJZgzkqfPH,
1F7QJ9C8GaHArMgp, 1F7cxfD4MGp2zXL6, 1F8MQPjw9tC4ybBk, 1F9HDdYXKCRgMrJV, 1F9QrxmdKVLY8Wfk, 1FDV9rHcR6GZKLjB,
1FGVpXbMd8Cn9qaN, 1FGhvP42rdgQDxKH, 1FNqvjXD96w2hbVQ, 1FPxnNvfgTZwHaXy, 1FR3Dc9MB82vbgdp, 1FRnwZHjx3Wqy8fM,
1FTpzd76g4JPX3vH, 1FVfdGnxykWNjJYb, 1FbJ7jHDnk4WwBCZ, 1Fd3AqWLxHjQ8aVv, 1FmYb6WDaHcKg28j, 1Fr83pRxGaH4BzKq,
1FrKfpZHhkWxd73z, 1FrgbZzV9y2CLYcG, 1FwQJ8yhNarHtpZ6, 1G2Zb6dMN3HzBcFA, 1G7VP2xkQTjAFnX4, 1G8KcBrDfxT9X7nL,
1GFnvCPrRk96VM7N, 1GPDk3nHgx6Wz2wc, 1GPbCTv8DxYQ96BJ, 1GRCFHvDZQPAmJXL, 1GTyWZBxgD2Mkz9R, 1GV9KfzCvmaTxNcB,
1GVMFh4PRZ7kt2bJ, 1GbJzckXBrHCVvxR, 1Gd28BaqVvyxNrWh, 1Gm6aMxfHNrRFPDL, 1Gm9vKQR6YjxCd3T, 1GmV83FXZL6nWCAY,
1GmnrwVgLtCpkc67, 1Gn8KLmHMwC9bvtX, 1GnkxCFL9yzwthQZ, 1GqQTbckwDmRyHxX, 1GrNbzm34Txwd97M, 1GtXbK8MzBLYFPCN,
1GtxFz4AbyfWQwY6, 1GyZ9Rgdhrm6pjzY, 1H2GnxNTgWJ4bFVC, 1H2QMm63fA4P7vdV, 1H2mk3b4jY8Qa76g, 1H38AwNR9BcPZgm7,
1H4BA3Gvw2pkxZRY, 1H4KWvAYQDd2ga6P, 1H4vYr2QA6aRKNFX, 1H8QhCNL6ywjtK9k, 1H9daNX3qMtPD6JC, 1HDwqNy4WXMa7fjr,
1HFBgvPKq68DdjYJ, 1HFZcbqjJ7VATW3L, 1HGLYjZQc7qyMz42, 1HNthFvQXLzpZdny, 1HQnqFYvP4hgANdz, 1HQtwv3FZNpRYh47,
1HQydDRZaPJW8xN9, 1HRBZnyY9CdwjPzV, 1HWjQzk48JZyAtMD, 1HWtRTmaKdvCDwxp, 1HX7YQWj9PR6rpCb, 1HY6Wad7MCA9Nzyp,
1HZYmTXkaRrxyVD4, 1HaKc9DZJ6gz2WXn, 1HaLCWFhKY4bjgtf, 1HagfFA6JpMtNPBk, 1HdtqpgQ8XLRcyT3, 1Hr2wXFVMTyjkvCc,
1HrYG4tCPcdnAka8, 1HvxYLZBwq8bmcdK, 1Hw2vxGYhDtP8rqk, 1HwL83nRyWNQ9Am7, 1HyXq982nbxYkLRa, 1HydqZ98M3hQzGfp,
1J2RZfcqFCVT63LH, 1J3F9NDj2r4tmXnM, 1JBdy2nbMAPvpwLN, 1JBfr8jt2Vdg6ynT, 1JHLZTnrRGYwkBDK, 1JVDKraZNGp4Wwny,
1JXP2YKn97yQhwC4, 1JZqDMFRmh9tQjLf, 1Jf2DvXqdbnKwVWh, 1JgRyBTzn64WVKA9, 1JghZ7qfD92xkzQn, 1JgqM29dk8Wyr4mf,
1Jgyp7cQAHr6zDBx, 1JjQBhFAgtdKbM4f, 1Jq4vKQxZwgdhacH, 1Jrb4zY7QPtgL8qR, 1Jv6KtbZMDR8af3C, 1Jw6Yf2yz4MvbkrF,
1JwVHAhtPXmLkj9d, 1JwgNym6XTbfKPzF, 1JxHZCwtcF7VkGy6, 1JyDqFrQgAKRfCmM, 1JyRrqNMhmWTvbwX, 1JykhnDp7d8KYB9F,
1K2QwFhRZqTf9z4M, 1K6mTWFvBGpYRL3q, 1K9kQa3YXd8J2ghL, 1KBVf4Wz8ghHRtrA, 1KC9cWg48XYPqtFD, 1KCxdXPmDFG94RkJ,
1KHnmVX8Lx6wRzkC, 1KJGyPMNb9ztgZLq, 1KLBxvM6t73Xraqk, 1KN7CwqH8zxcT4gt, 1KRaphGytzM3jZbf, 1KTM7hBy4Y9Ganzm,
1KVtCgGDF2PaYA7H, 1KX8fQCzYjnHdRML, 1KXtcY7JNyvq8BmQ, 1KYvPXB2RD4aQACy, 1KZMmz7DHL9P2kTV, 1KbdVTWDwa7qQpxM,
1Kcq8VpN4Qvwgk3X, 1Kcr6ymMNkLjhYQC, 1Kg3yVFhGYkxB7Cw, 1Kmj6nZdWXfBcFVM, 1Kny4HRkYJzhW7ZB, 1Kp3fNZCXDyVm6Ww,
1KtvrqARDGHagZJj, 1KwA6932TQtxRfNV, 1Kxb2Pj3zTyQ7d8t, 1KyAFjckXRCPwt8r, 1Kz9FQmNyxfbj3Yw, 1L2wk3faKHgdN8cD,
1L4pGbf9t2NmDFrJ, 1L9fyKF62GTApnzd, 1LABtrca89bKJwGf, 1LB7ynR9btpkqP8Y, 1LBKzZp9rC2cj6RA, 1LC6bAhBGYm8D97X,
1LCfxjcAqvkdwgNY, 1LCgAjn4pZqm6JHz, 1LFxbyTQtmZrk2YX, 1LGtMw4T8PNcJzQY, 1LH7QJtAaBRrMCwc, 1LHw9TPjtNRzx7WF,
1LKq62kmGjpvbJw4, 1LMBYzTw8XtVKNfa, 1LNGrfQ3mJzaWPhD, 1LRnYmXBb7TDM3aN, 1LWg6DKZGABr8Fdw, 1LXjZkGKrfqwAxbg,
1LZwvk4Xy7pmYWAK, 1LcjgFwGRJzvr7WT, 1LfQqFBry4THdAJX, 1LgwB38xHyFVQMb7, 1LgwZn9Pah3pcXVY, 1LhV2aJYxFkd7Njm,
1LhjkyvmQ8P3gxWt, 1LjtRnAH2VWcX3Pk, 1LmXcH4qtwMpNgAP, 1LpDRWN6ZGbqmAPx, 1LrbAvtNZfnC3JzW, 1M28RbpZyTg6D3aN,
1M3qmjR4PrXC29kz, 1M4PA6cN29zqbQwB, 1M86jhyaLHnTb7gq, 1M8qPcnXagAhkyf7, 1M9nf7bWzJPjHAXh, 1MDdm7LCVGWwxFvz,
1MDzA7By3pHqVjQX, 1MFDr9NgXL2zYnWJ, 1MFxtz4kaPDV9Hhm, 1MGAWk9HZwxfVjb3, 1MHvRZPcaN8Kqpjr, 1MKkRdJWp9GVHCPn,
1MLJjy96nQ8VP4aX, 1MPDcWmVCJNpqkYg, 1MR2JBDjVw8QFHn4, 1MTnNhVJx6rBC4fL, 1MWZwJbGBRxcqygn, 1MWwbgxAcL9mRXGT,
1MXcdyC2KwbD398R, 1MbyjFBk8PdRfDTc, 1MdVkKp6N4wAFtDq, 1MfhQp4H6zjwrkRc, 1MgR8DaTm2xtZQCz, 1MhKy9m4zWvLntAf,
1Mj6P8hZyxmvqcwW, 1Mj7GcXhzTBQmkJg, 1MjTa7W89GJHyRmc, 1MnAWd4LBT9fxazV, 1MpdgK8LRm3qaY4t, 1MwZ3FBkRjXcYv6f,
1MwbKv3dnNxHAL8Z, 1Mx98gYF2DAaTjzy, 1MxDdVmGBvkFHLJ6, 1MxdZTpyGHgDcF23, 1N2AjbXmt7FKGfv9, 1N2GwQyBcktxvhMD,
1N2TvaXrABHCL3x9, 1N8AhBkc2K9QpHwz, 1NBzLqtkD6J7VAdx, 1NJKrtcx2pj4RgbY, 1NLvRMaHVqAB7yXb, 1NPpycXxqQdv28TL,
1NQ8mZhfgMyHTJDr, 1NW6DQcRwtBFKXng, 1NaDTX48jxHKn3Ab, 1NambpKcxyDzr9JA, 1NfKcpFj4zBhAqDT, 1NrbMLqj4nRZz8GV,
1NtQmfLVyWY6BJj2, 1Nv8mHWtadbGZPhk, 1NydqaVRtKHJZGWD, 1P3a4YJc2fAMyWG9, 1P68wFCYjDx2BTAm, 1P8ZLYcA6H7xaGdt,
1PDhtT2RC3dywqfW, 1PFanf48WrmLZRhN, 1PHMKQkAc2vLqbXJ, 1PHyJn28mXxcrKqp, 1PJKQYxk2Cm47y6F, 1PMAzCpDBWn763LQ,
1PMdxwajZ9TDBqnX, 1PWJ4LBHDXVFhCwx, 1PX6vAR7fB3aGTkN, 1PaBJkmRMdQxptrq, 1PcRN9QvnFyahbmw, 1PcaA7TCxWJL6gQY,
1PdRG3qzcvjWVgNC, 1PgX6ah2cAm39Ydv, 1Ph3v2dcXW8VqxZr, 1PktBHf97KTCw8V3, 1PmKzZMGRcrH8pg9, 1Pngt3daycQLMCWf,
1Pqr4fFm2yDK6wvM, 1PzNWqKVCnJhHxGw, 1Q4h69drFfcMV3G8, 1Q4jngzBG2CYT6MN, 1Q6wYFGbdZArqHgP, 1Q7KMrgknVtbhN8a,
1Q7PDxtjRgYXLqkC, 1QDtxap4T9PMWVfk, 1QFKxcTJW8G2Ngqj, 1QFvLPHVjJ9mwz87, 1QGKjm7RJYq9CwkB, 1QHvcAfnzmRqM23F,
1QPJAzkxwWfCGHBF, 1QPZJR9jzFGWkgNB, 1QaGjz7HfXqKknZp, 1QfPyJA9BbDnkTdv, 1QfvjD3qL9chbCk6, 1Qg8T4y6MLnvBqkz,
1Qh8npaYJcMFvLZH, 1QkKbayxG9qWdXt2, 1QnVygHBztfTXLZ2, 1QpVTxCZyrzthcd3, 1Qq7hD6BVWkHandp, 1QqgL4JdAP3WcNx2,
1R4tjmZ29KQMpFdy, 1R6ZvbaPhf389AJc, 1R8gPm2FZ7VBWTrM, 1R9cvHg7kB8G6Cra, 1RBZTrKAWb8cyGtj, 1RF62p7DvaNgYjTb,
1RGDcbv8dWH3Vy7g, 1RJVMWZLArzbf9cq, 1RKWrL4fab3HwhBJ, 1RKmCFP9ZbqgfW2X, 1RKzANqM7bcnaHmF, 1RL2mvJnrZd8cNFT,
1RLK6kmTj2hn3vVx, 1RLhKf9QqZNwrFM2, 1RMnkp8x7bYcd2BL, 1RPVjKbgpCxytvFX, 1RQknybAM3qv8KZz, 1RWvhQ3Z8tdrcF9G,
1RXpmQCTafqx9Z7W, 1Ra8HB9bvnMgCjP2, 1RfK2ZtXjvLkBxHd, 1RfgyY37AamHPcQb, 1RhMdcwP2ATCQfjz, 1RjNAJgtfhmyxnGq,
1RjkBbgvc9mAPC4G, 1Rn4h7aQwK3XjZHC, 1Rp8fmaZGV7rAcPd, 1RvayBmLP7J2NTAg, 1Ry3m98fJvCFQWaK, 1Rz4QYbjd3hpZ7Mk,
1T3q6GwgyMXWvPBZ, 1T4rXGtKzAWhd3cH, 1TA73QWGzFkdtNxM, 1TD3mnV2KpZL9P7v, 1TFAdRrVN2DzXnct, 1TFDKPvZAmpz3QcL,
1TFXtHAvYhK8q27c, 1TGqWBQ9mNvp6Rw3, 1TK2whYat4Rng76D, 1TNtf7VyM3WZDAdp, 1TPYVFxfMaJ43kKm, 1TVztRkxvc7wjg2q,
1TW4mfZNvdBPJ8kh, 1TWgqGb3vC4HDLFB, 1TWhfnGLzdVQHvbq, 1TaKw4P7xGfqr8pR, 1TbgPdpCvGwNRtLX, 1TdGnvFgmjQJzRNL,
1TnxKDQC9azqH3My, 1Tp7L4MBf2GWnk6N, 1TqMBVhnPZ2rWDKG, 1TqX9gFmVjWK3pHR, 1TvXFCaJAWtmzkqK, 1TwFKnxyYNpJ3vW4,
1TxhAP93VjJ2Kcvb, 1V29bCxtJNZmKvcY, 1V8r3mhdy2jAkG6J, 1V9TW4tM3YpLhXCr, 1VCXNvq9hMYnt4Tx, 1VCxtj9hz6vAMBaP,
1VGhCmHkrtwRxpTP, 1VHXLWAfdm4KZwNF, 1VLxpB4H8ZAPFGnC, 1VMNty87dH3LfqWx, 1VNKxn3QaD6PCg8y, 1VNZGmvjtW8hDB3F,
1VTgajfQ8kz9MrWn, 1VW9ZGzMkrTgFdj2, 1VXj36YNdaKyQP8k, 1VYadRCzQyw2D84T, 1VYmMknZcdwabCfP, 1VaGbBYmqRCrAy4Q,
1VbXaKCrGF34mTM8, 1VbdmgfnFJYBHCN7, 1VcbA47Cj3QTKFpk, 1Vf8RhzHaBY64qbv, 1VjRPwdTyJkfab8H, 1VkHK9R42vxXtTCb,
1VkprXhWK6nQyBjt, 1Vkx6CTFvGgXdfZQ, 1VrZgt9fm8RP6H3k, 1VrkJRqmAx48DcMp, 1VwDy4f3MqHbzhFJ, 1VxMd7pzcRyDrZ3J,
1VxywGPW7r2Dnd39, 1VyGmafTRxbQZAWX, 1Vz9gN4BqRMQXLZW, 1VzATZvmjWrqYaCJ, 1W6RBhjcDtGydAFn, 1W7HmdyqwNaGMACP,
1W7yzqhQaHNkfrjc, 1W8VadXjTrgzYRtC, 1W8g6LDCXnAyZkc3, 1WCMfdnFbqwz3Hx2, 1WFkwyLm6Q9fPTNZ, 1WGRbH2LTM7DdZJC,
1WHQwNzRMJf2aXb6, 1WKM2THwjmxF6g9p, 1WKdPpVhHZJvrMG7, 1WKgcCzLhNTAFw6t, 1WNazmjRbG6Bp8HF, 1WQGD6jC9fcm8VHn,
1WRv8JPg6wFkXaVx, 1WRzhAHZ69vngkPd, 1WYGgy2nPcmRQaqz, 1WZ9mCLbgKTd24YR, 1Wcjkq3w7YNhFa2d, 1WdQy9jwJ6Vt3mNB,
1WdXpg73yPYrVMt6, 1Wf9bpJBVRA4DQNC, 1WfXm9HKZwT3qyd4, 1WfrqxBnZ43bDXM8, 1WhAvjqXBYn8V9mp, 1WjKyxh3ZawJGcVq,
1WjRb7DQHV2cnh4P, 1Wjx8DK2G7QbZXT3, 1WkHYvyAZ7wm2t8G, 1Wr4XPnQ2dTj7A9F, 1WvV7JxQNMrpD2ha, 1WvhNQ6PBqdwRZFC,
1WynNxw8kpHatLcT, 1X2td6GpPaYw7RVB, 1X4WQLdqMcyjZzYH, 1X6H98htBFVvMwbR, 1X6Rg7JxjrBZ2Wqp, 1X6Z4gnF3AQ8fT9p,
1X6xf4J3ZKtANn8v, 1X7CcjNaZt3n4K9h, 1X7D3btj2mPkwxna, 1X7VRMDFw2K8zJjH, 1X86zbBdJADq7kvt, 1X9cpNkfM243KVHm,
1XCPJWAm3rdB4T6y, 1XGW8zdtJ7VTvxa2, 1XHq3PyC6VrApkzK, 1XT6wa9Zvx7QchFm, 1XV7Q92Cf3FHmWha, 1Xafv9rYzMVhqD4x,
1XcDgmhZRq7KBPH9, 1XcR8bPnrm2Bdh7x, 1XcvWZFh4tDBL9kV, 1XdmCtyFGwpQM89R, 1Xhva8HQnm4TVzcP, 1XjNWxwZKFVfq6yQ,
1Xp3cdqjatMwhYGf, 1XqKc73CAywgt9bj, 1Xr3p7L9GhtmMPc8, 1Xr8KJBNCjYyTwGz, 1XzLjpTHrm4vd3Mw, 1XzvVWCRD2L7fYMc,
1XzyKbQdjYt7Pvqr, 1Y9PLZRgznhMyAqr, 1YBWqZkQHcJrh6Nv, 1YCJVaMrxRmT7LDX, 1YHzc3djNT98k4MJ, 1YKT9ncLDjWBZJav,
1YNQHGWgcdr9mjwf, 1YNRtWqbgJMxz7pm, 1YRP87LfFcxGCKmh, 1YRdmJTpFhQbaqtD, 1YTRXWM7HaL8fk29, 1YVbPrnaykdJxAZc,
1YWVQ3rfynmpd9tP, 1YWjcaQKvTHGJkAr, 1YZTBCJmk7rnzG6p, 1YZwRAqjy9H8zrPN, 1YbGVXwk8nCrq4Mz, 1YfQBncV2gwjtpm4,
1Yj7adJnLCGy2Mbv, 1YmDwRagZ47bfPLG, 1YmrVdRWbfanPZKH, 1YnjJHaLgMfXPKvG, 1Yt9zPfhTn7RkgZL, 1YtpfqNLzgWRkjx8,
1YwDAapWj6TR4yJ2, 1Yxt8dagBX9J2fR3, 1Yy3xWqBZAQ9HRbN, 1YzHCKjqhr9dbvL6, 1YzdFjB2mJkMctrV, 1Z3Jpd4mBXAkjHNn,
1Z3KNrLwFzPMCjhW, 1Z3pATdg7xCLmJzf, 1Z6LqcdznJDCYGNB, 1Z6kT3DrPx4mcfgn, 1Z9MQdHjgAGhRm8k, 1Z9RXmhJAk3gyLza,
1ZBDcWfACh67jtxH, 1ZCMDyGP62nRpA8b, 1ZDRGh4tVxdjMprP, 1ZHG6ywCpMNcVRQP, 1ZJF6dNhGYf9mQjg, 1ZKtpCrmPAv6Tkw4,
1ZM9QX7dgryJNx2G, 1ZNvRJdmcC9MKWtj, 1ZPMnfmq6dNBRhrC, 1ZQT9tyFJhr7dmVn, 1ZTjxN9AnqKBVRav, 1ZVFx9pvJTCq7QNX,
1ZVyMN3KbgXaQJmG, 1ZWF6mLATanXbhKJ, 1ZWR4pzKLyXcJf6P, 1ZhxaDfB7myb4YWF, 1ZrDYMP8Hqytzvm4, 1ZthfvLPjRxw6TgA,
1Ztk6PmTDAy4vJQc, 1ZvdApxFRGhXQN47, 1ZyLDfbtQvg9jG74, 1ZyXMrfNRgvmT8Pw, 1Zyh2HafxLFJtN4c, 1Zzqt6bVgA7MDd9C,
1a2N3D6GVWmFzYBA, 1a2dgFGQLP3knT96, 1a3f7dWtQ64rZbjR, 1a3hgxQ7RzLKyZkB, 1aAGJhTPV4qC2LYX, 1aAM4fJ3rwHpxPqm,
1aAkc9HhTXLfym3j, 1aFhydBPG6KtfMQJ, 1aFmx4npW7cC6wQf, 1aG6nprKjPDBYdVH, 1aMARCWp6ZwQg7kj, 1aMQNH9bXjVwy3Yk,
1aRg9n2BfN6jZ73x, 1aRh87dmHxXyqMbB, 1aRqz9VZ7ymvcxFd, 1aTt3f2QhNZb6vrn, 1aTvZnWKXgkRC9AD, 1aX39FqML7xQygCW,
1aY8wVAjX9hbTMQG, 1aZrKPdAfbm9jB2z, 1abjtzPVfyhp2wYR, 1acgZjBvMN8w2XtD, 1acwFTCqtvgxMnkR, 1ad4prW9zPXNFgmj,
1akL9Kfr3QCT8Gtz, 1amZ8fbCN2WMpR6X, 1aqTdRJfn2L8CzPm, 1atH6fqvn3LPRYmg, 1av7TkLnQhrdcgXD, 1awXrjhLBmbCA84d,
1ax2JA4XyQRKtDhH, 1ayNjZxLMXVTg72t, 1az3GmKNRyTQtHYd, 1b7tW93cAxFCmTLg, 1b8wdXRqYMj3rkmB, 1bAv6VQ9pKHG3k2f,
1bCWM9pkq6ztxLYB, 1bF2tgaQVKTkhcB7, 1bGdWFK9VYNtMLqf, 1bHRf6yWgtcQKVFJ, 1bL4YCFBXNJaf9xV, 1bM4HwcxF6ktq8Bp,
1bM8dNZkPm7DKV4Q, 1bMax29yQHCvLwdt, 1bN8GvYKLxqRTZy4, 1bQnWAcCvKfZVTdX, 1bQqG6rFp2KhCAj9, 1bRYTw8tCDJQmFZq,
1bXGg2HWhtQdVpwZ, 1bXJvaWcD4VhkgGz, 1bfjTXpkPQMGRcaB, 1bgjVzQTpMkRJYKH, 1bktdgDWKQFTwMyY, 1bkvp7KxHm6qR23M,
1bmpykG7wvZ32xnB, 1bn4cWRvjfZG8N9k, 1brjazCJLKpxDYn7, 1bwhM8vLDQGyzVfA
