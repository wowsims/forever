# EV-0094: A harmful-spell-only proc mask procs at the spell's landing

- Claim: Libram of Divinity 23201's trigger 28853, whose proc mask is the harmful-spell bit alone (0x10000), procs when
  the Judgement lands, never when the Judgement itself is immune or evaded, and never off a Swift Judgement. Other items
  with that mask roll once on either Judgement, under every seal counted, unless they need damage.
- Sources: Warcraft Logs (forever.warcraftlogs.com), the wearer streams on disk of 198 paladins who wear the libram, in
  206 reports listed with their fights under §Reports
- Game build: 1.60.1.70938 to 1.60.1.71542 by report start, as EV-0136 §Count of the 2026-11-05 to 2026-12-19 reports
  dates them: 70938 in 3 reports, 71139 in 78, 71309 in 16, 71346 in 55, 71427 in 16 and 71542 in 38. The reports are
  other players', so the hotfix each player ran is not recorded
- Date: 2026-11-17 to 2026-12-19
- Pull request: #1737
- Later count: Swift Judgement and the heal's targets and amount, §Count of the 2026-12-09 to 2026-12-24 reports
- Later count: the roll on a Judgement by seal, §Count of the 2026-12-01 to 2026-12-29 reports

## Method

Count each wearer's Judgement casts, Judgement 20271 and Swift Judgement 1310994. Leave out a cast when the wearer's
last combatantinfo before it does not list the libram. Read the cast's outcome from the wearer's Judgement events on the
cast's target from 0 to 50 ms after the cast:

- Landed with damage: a Judgement damage event that landed.
- Landed as a debuff alone: a Judgement debuff applied or refreshed, with no damage.
- Judgement avoided: a damage event of Judgement 20271 itself that was immune or evaded.
- Seal's judgement avoided: the seal's judgement spell missed, was immune or was evaded, while Judgement 20271 landed.
- No outcome logged: none of these events.

Count a proc when the libram's heal 1302540 logs from 20 ms before to 100 ms after the cast. Give each share with a
95% interval that resamples the wearers. Give a row of no procs the Wilson 95% upper bound. Split the casts at the
2026-12-08 21:00 UTC hotfix. Both halves read alike, so the table pools them.

| Outcome of the Judgement cast                                         |   Procs / casts | Share [95%]        | Wearers |
| --------------------------------------------------------------------- | --------------: | ------------------ | ------: |
| Landed with damage                                                    | 44,669 / 48,333 | 92.4% [91.0, 93.6] |     190 |
| Landed as a debuff alone (Wisdom, the Crusader, Light, Justice, Fury) |   7,627 / 8,214 | 92.9% [90.9, 94.7] |     188 |
| Judgement 20271 immune                                                |          0 / 42 | under 8.4%         |      17 |
| Judgement 20271 evaded                                                |          0 / 10 | under 27.8%        |       6 |
| Seal's judgement missed, Judgement 20271 landed                       |       174 / 179 | 97.2% [94.0, 99.4] |      56 |
| Seal's judgement immune, Judgement 20271 landed                       |       126 / 128 | 98.4% [90.0, 100]  |      14 |
| Seal's judgement evaded, Judgement 20271 landed                       |           0 / 1 |                    |       1 |
| No outcome logged                                                     |       385 / 427 | 90.2% [83.8, 95.7] |      80 |

The landed shares and the last one count Swift Judgement casts too, which never proc it (§Count of the 2026-12-09 to
2026-12-24 reports). So they read low for Judgement 20271.

## Findings

- Libram of Divinity: a Judgement that is immune or evaded never procs it, 0 of 52 (under 6.9%).
- Libram of Divinity: a Judgement that lands procs it even when the seal's judgement spell does not land, 300 of 308.
- Libram of Divinity: a Judgement that lands as a debuff alone, with no damage, procs it as often as one that deals
  damage.
- Libram of Divinity: the heal logs in the same millisecond as the Judgement's first landing event or 1 ms after it in
  33,151 of the 52,598 heals that log within 100 ms of one. Judgement has no travel time, so the timing alone does not tell the landing
  from the cast.
- Searing Dagger carries the same mask. It procs at the spell's landing and almost never off a missed or resisted cast
  (EV-0328).
- Soulrip Staff and Prism of Duality carry the same mask and roll for each enemy a harmful spell lands on (EV-0297).
- A missed or resisted spell almost never procs this mask (EV-0297, EV-0328).

## Reports

6jKThgnYda3NW1p2 54-56; GRYX7qpgh84fkwar 3-17,19-22,24-25,27; ZaJPCDqQYvt37TAr 3-8,10-11; qab9ZtVfnGh7FkcL 36-37,39-44; 8Tn671aFXJrjhdvL 2-3; dFNXc791mxnpMjfy 1-9; nKaAkbfm3vYg2LtQ 1-4; kTqZMVcnDKtm7YFC 2,4-5,7-9; 4T83rKFRnAwjWPYV 1; WZgxQqKcMmh9vYAw 1-5; MKRk1zqvXh6LbarC 1-2; aZ43PAtzGnycKqwN 3-4; CXWKTDAnBJr6PacM 1-14; NwPBL3nM9gcHfyF7 1-7; BpXVaAnDPryJKfL2 2-13; QrVFzLApyMbWjcnX 7-9; VqmQjrhvNZknWGdR 11-17; z4TLPh1MRbk6Fcr7 10; 8XmBgPjAGcN69rdq 1-6; JDY9vR13h7QPGbKF 3-27,29-47; nMkhgjFmb3fNVtG7 1,3; AvwX736f91pq4hLa 2-7; XaG6nW9FfZj8wxB4 2-4; YhdHNnRr6jtpQvJx 1-2,4; NG6QZcnj4kpHzd9W 2-3; Gq4JvwR6HKMrBVNY 2-3; Wh8GLxqgMm4HC7ZJ 1-4,6-11; gPRrMwfFpz2mdXqD 2-4; q1ZDLydCMB2QP9jg 2; KyawgJ8TmkxRhbZc 2; 6h3Q4wmNpgyzbrHT 4-9; v9zZh4QbnWX3YBKf 3-4; tNcW2mL3GXdFpw8q 1-4; A2VGkmD3zxLhYdJg 1-2; McPJtT2gBm6pxDjn 2-3; AgLywHThGrNKY7Qq 2-16; kYPyw9Z4qAJvL27T 1-17; cbtAqnC398PrFmRX 1-2; 2AnrHJRTBh1vVqgQ 1-7; VdXfv18Qhx46tzrY 1-6; RFD26JnpGfmYrbMN 43-46; fLtXHqhgP2K8AWCd 1-18; LqMNwPYJhtHAG2z4 1-18; YLMWaXG7A3984g6f 2-5; HngLjdvbQ1pRJ3Za 1-7,9-10; 3rN1kBmx9hMdtCXz 1-9; QqRFNBYT3KV7akPA 21-22; BkQaqA8hbJ1nDXrN 9-15; gpwrf7KTcMzDh19t 1-3,5-25; RtVa6GnBdTvJmhy1 1-5; pMxyL26aDR4G9Q1g 7-19; ZVTtbhfyA8jnw41q 6-8; pAYfky2cn6wW9bHV 1-3; Qa7xpg4zH9tJ2qYn 1-7; 9JAcqPr4bkZgD1NH 3-6; KhRvX9dMryYQ8T6c 1-6; CVD2j7bcGKaFzh4n 1-9,11,13-24; FPgxQMnWKzLYXfm1 1-3,5,7-11; r8f9gcN6djFCmbvR 2-3; ATL4GkPbj1JWQgZB 1-13; k8wLc3FA7nRrbYyz 31-34; VjN1rzgTnRYLt2GF 1-4,6-9,11; M2YBV1fZFTtm9nx7 2-8; wRTQnJf4hBWc3qPm 7-8; cRKwW4vp7FT9dH6f 1-42; cDWbq487zTgf1m6K 4-10; dZaQCBmn79VrXb38 7-10; rcmtKTgMPy7d8CHx 2-5; PqH3DVXbxztJ1dah 5-6,8-11,13-19,21,23; AbPpnmNfRxhtYDq7 2-3; PhdV7Fbj4vXAy9p8 1,3-10; Kbv3xajTLZwyd9k4 1; AavtkCjKqxz2f71J 5-12; Mq7TN8Rtc6BjrnQD 1-3; Y9Jk2Mta8K6rym4z 2-5,8; Wc6Zd1nbBAXMkzaF 9; ZbTYx9cp4LqjnQvK 1-2; KJ2ctjmgYvLxWTMA 3-6; RtMfzPmDHCpLABG3 1; 4F3PkYBwRWndC8am 6-7; r7NgdJB8tRc6zV2L 2-18; BFDPXfnZkcwzLWpG 1-36; g2tb1nw94Yca8zhX 2-8; WJP8yK4wkYTCaVqZ 1-6; cq8RpXDxwhtTW2PF 1-2; 3PK18L24NdgHcDmB 1-2; kqBQrzwgph3RKfdX 6; LaQ7Pv91pjgktF63 1-3; pW7Z4qra2LyDPtz1 1-5; g4yvVnHjJL6bm8tP 1-19; TNgF3GqZYL9mhBaj 3-38; vG6hx3ZVzAD7wabT 4-5,7; Y81kjgBDaw2X3GLm 3-4; t8MjPhAw1vbDVNBa 1-17,19-50; FWVZn4fGPm9DLcTR 7-10; hdr9pWf6jGxYDP3V 5-9,11-13; cyLrkYRWfxC7P1Z9 5-6,8; Vnr28GM6KXHz7LaN 14-86,90-91; nzparC7htYGBVDfg 138-187,189-215,217-219; PNaVHZfq8WQyx7nF 59-63; vQCtLcPZTd4jAgDa 3-12,14-15,17,19-63,65-69,71-87,89-224; KC4nG1vJkZPhp2y7 1; X3xBGD2ZY9M6rVjQ 19-68,70-84,86-89,91,93-98,100-147,149-162; anJw8pkZRrXFTz6L 2-9,11-13,15-43,45-48; 6rzDFxhRfCY4y7Gt 2-23,25-39; L29V4Q7A8DGYxjTJ 1-2,4-14,16-37,39-52; rvRJnxmDBQNAcWbZ 151,153-156,158-188,190-217,219-243,245-249,251-362,364-365,367-377,379-413,415-424,426-427,429-430; ZdTAmcKBayvQ2Yw7 1-3,6-18; jhk8bWRdfHLTMCQr 22-27,30-35,37-127,129-164,166-205,207-261,263-270,272-284,286-312,314-353; 2z1xbFgaBNJMmq6G 3-7; DN7WzfHthRQJFkZ4 1-9,11-27,29-47,49-71; fcFCrAaPHWkx8vGD 16-27,29-45,47-65,67-89; yMjkGQBY1aKr4ngw 1-8,10-15,17-21,23-25,27,29-36,38-90,92-93,95-122; KnzwRBGQjFAPZahg 36-56; PYwCLMcq8TgJr1D6 11-60,62-73; 1pj2HF87TfzQBayc 1-2; 1BY7HkRDbmgwK6FN 8-56; LjZQJDBtaK713fN4 1; 6dzxnVX8bFaqhjGZ 1,3-9,11-15; CWdQt7DJfYzAmv2a 1-2; G8rTYFVD2Z7PQKnh 1-27; WxvXmnFc4rqHACBh 7-44; Dj1Yr6ApcGtyWxVR 10-31; DLdRJMV6PTAwQpkv 3-29,31-41; abB74g23MD9NFhkW 12-13,15-35,37-51; MmyC89Th6LJzWYtr 1-2,4-36; rKbzcpZgYV2P3FvA 8-59; xRFjWZqyVHJ64aGD 8-28; DkAj2CJbB8N7at4Q 7-12,14-32; ZC1LYnmqVv9MPKNA 7-50,52-63; TPpJ9mrMcHGzb4Qj 8-27,29-35,37-41; pKDAmkXzZhfa6jLN 1; CBPQjxNfVWHTh7nD 2-8; YVA4xBXhrc2JMpka 9-13,16-29; rPGHQb6wDpz7g2cv 1-35,37-50; hxVKWr2Cnmk9DYj6 15; bX3PQMDZNAqc72ap 11-15; DWKtAMjGmw1xfJk6 5,7-19; BtHm381R9hkqMgTx 5-8; XqckprH4fGnmaNwM 11-65,67-69,71-77; dwYQqx3nJyMCgXzr 3-47,49-71,73-82,84-119,121-127,129-143,145-174,176-247,249-261,263-265; dvL3T7bcwBHD1nxy 1-41,43-45,47-52; HrKvzRLncbdGQk19 2-23; VbMdxTnZHzmgQ8yt 2-10,108-199; FmzYyd7A2BMWk18N 18-39,41-44,46-77; GPJHtjFbpX9rxDKC 123-126,128-131; QThVAnNdRyf2tYkB 5-12,14-54; G4Bq81vFRDNc7Jwp 8-12; Lwa9QrKxTJG2vB6C 5-37; fqBHxLT9M6rGZnjh 9; aZTr4Qf1tByPMcGg 2-35,37-45,47-54,56-61; V6yWG2PJXFjtfN1v 1-72; hRDLJntcH6YT1z9a 4-40,42-44,47-55,58,60-61,63-66; DjnHCbNvTZahAMPp 7-57; D1Rb3LYWzK6Z9prV 1-2,4-52; dXnrcMRmAfCV7J8w 1-13,15-32; bvB9pDzy3XrtA1Vg 3-7,9-33,35-39; 29qgLtp7Bk4MrXbH 31-40,42-56; 8q3Z2w4rvRDWc6Hx 5,7-22; Hft2DPyCQvJBYkp9 1-37,39-42,44-60,62-63; PpdnMLWGx18CqtjB 7-47; k2vdrFjTpaMYnW7K 1-25,27-53; bVfg17cNKDWpRdqH 9-27; czJ2nXwYHWGqZj7P 1-9,11-49; cMBWq21JPnZ9p8mf 1-38; WCHL62kNDj4mMcFR 1-2; HAqf7xpzNyWV8FJa 1; 4vd1fWAzBFCxDKrj 14-57; 9ZVF2mbfnKDhTHxy 3-4; 9R8v3karhjZTnPMH 1-8,10-29,31-50; QaWN1yJBpMCwqRZV 9-27; wLZ3CJrNqTPhzVa8 1-11,13-52,54-56,58-67; wbhyHDtxF2CzqVQ3 60-70; f1HVd2bQ8JLMRYtF 7-37; 1ZFY6bcp2mLt7PAz 1,3-11,13-28,30-36,38-44; NBJbpWa9hxVTgmkw 1-21,23-51; Bd1XchaN3qVM9wn2 7-36; DYPbNxGa4nMh2ycg 6-15,17-45; 9cFgZq86Rka2DJAX 3-4; FxWRqnC6wbtDyK8g 4-69; frz6cLmGdHJpZP81 1-61; anPH8DCMJpV7BZwh 1-9; J3TCn9YqmHZcWFX6 36-61; RvKkh7QPanmCGLHV 24-39,41-93; 1mcvM9DZHz7dL2Xn 5-54; gAYq9VTM3mNLFX8Q 1-8,10-19,21-23; mzbncyFx7B4wR1Vf 1-8,10-19,21-23; KgBhxz3Njn78L1a9 1-24; gFPW6n7yKT3HJaBf 1-7; L12kGNcCJhnPxTf3 1-2; YF2tqKbfABxChwNg 3-17,20-21,23-38,40-110,112-113,115-116; tvVqgrZCQNyM9wd4 1-2; mZ8vcp6YWHngXF7T 9-25,27-88,90-106; L1dg9vTxYF4kmfXt 12-20; AHydJQaMh4grFnZK 3,5-12; txcFDyBdwMRWZkLn 55-59,61-84,86-90; CNA8rwcHnVvKZM3W 1,3-57; 17HYrJhyqMARBtG6 4,6-8; 16tcfRBnFLXhjaMx 1-3; MyjpDFP9LmACf8vT 1,3-11,14-40,42-61; kXG9jWJmnKyh2DQa 1-6; qjcr39FaH1BA2gNP 8,10-51,53-66; McynPFpHZqjLCfXg 72-77; DNHAmf2raTGFhCQp 5-6; M9Bk3ctKY7NVPdh8 2,4-38; 2VHzNQRKt7n6JA1T 4,6-8

## Count of the 2026-12-09 to 2026-12-24 reports

- Sources: Warcraft Logs (forever.warcraftlogs.com), the reports in the table, boss fights only
- Game build: 1.60.1.71346 to 1.60.1.71619 by report start. The reports are other players', so the hotfix each player ran
  is not recorded
- Date: 2026-12-09 to 2026-12-24
- Pull request: #1854

Find the wearers in each fight's combatant info. Pair each Judgement cast (20271) and each Swift Judgement cast (1310994)
with the heals of 1302540 in the 300 ms after it.

| Report           | Fights                        | Judgements | Healed |
| ---------------- | ----------------------------- | ---------: | -----: |
| QtRyTH71xB4nZ6CG | 1 to 6, 12, 13                |         61 |     61 |
| 9kVPfLt7jyBmhGMZ | 70, 72, 73, 81 to 85          |         95 |     95 |
| 9kVPfLt7jyBmhGMZ | 70, 72, 73, 81 to 83          |         67 |     67 |
| YCLTrzxQ9nZPg3Hm | 23, 44                        |          3 |      3 |
| LZa72J6GrXwhyVxz | 3, 7, 15, 20, 30              |         81 |     81 |
| rBZCztYaVDf3Kd8A | 6, 13, 19, 28, 36, 37, 43, 44 |        158 |    158 |
| MVJqN4pCaL1YT26w | 1, 9, 10, 11, 15, 16          |         88 |     87 |

- Judgement: 552 of 553 casts healed. The row 9kVPfLt7jyBmhGMZ stands twice for its two wearers.
- Swift Judgement: 27 casts by 4 of the wearers, and none healed.
- Targets: a proc healed 1 to 6 units, 5 of them on 373 of 554 procs. The party's pets are among them. Two of the 554 are
  not in the table. They healed 14 and 25 ms into a fight, too early for a Judgement cast after the pull.
- Amount: 2,583 heals, of which 452 crit. The normal heals run evenly from 23 to 27, and 34 are lower. The wearer's
  spell power adds nothing.

## Count of the 2026-12-01 to 2026-12-29 reports

- Sources: Warcraft Logs (forever.warcraftlogs.com, zones 3000 to 3006), the wearer streams on disk of 123 paladins who
  wear Draconic Infused Emblem 22268, in the 169 reports listed below, of 12 who wear Prism of Duality
  278304, in 18, and of 8 who wear Energetic Rod 18321, in 8
- Game build: 1.60.1.71139 to 1.60.1.71619 by report start, as EV-0136 dates them. The reports are other players', so the
  hotfix each player ran is not recorded
- Date: 2026-12-01 to 2026-12-29
- Pull request: #1864

The emblem's trigger 1318931 carries the same mask, takes every harmful spell and states 8% (EV-0115).

1. Take the Judgement 20271 and Swift Judgement 1310994 casts in the fights whose gear snapshot lists the emblem. Leave
   out a cast with another Judgement or another harmful spell of the paladin within 160 ms of it.
2. Name each cast by the seal's judgement logged from 20 ms before to 60 ms after it.
3. Count a proc when 1318930 is applied or refreshed on the paladin from 20 ms before to 160 ms after the cast.
4. Take each interval from 1,000 draws that resample the wearers.

| Seal's judgement      |  Procs / casts | Share [95%]       | Wearers |
| --------------------- | -------------: | ----------------- | ------: |
| Fury                  |   843 / 11,244 | 7.5% [6.7, 8.1]   |      63 |
| Righteousness         |   680 / 10,194 | 6.7% [6.0, 7.2]   |      99 |
| Command               |    543 / 7,540 | 7.2% [6.6, 7.8]   |      61 |
| Wisdom                |     90 / 1,216 | 7.4% [5.8, 9.3]   |      87 |
| The Crusader          |       64 / 888 | 7.2% [4.9, 9.3]   |      70 |
| Light                 |       35 / 581 | 6.0% [0.9, 8.3]   |      28 |
| Missed                |       15 / 130 | 11.5% [5.7, 21.3] |      30 |
| All, unnamed included | 2,339 / 32,710 | 7.2% [6.7, 7.5]   |     123 |

- Every seal counted: a Judgement rolls once. Two rolls, one for Judgement and one for the seal's judgement, would give
  15.4%. The share reads under the stated 8%, which is not explained.
- Swift Judgement: 132 of 1,731 casts proc the emblem (7.6% [6.1, 9.2]), and 2,207 of 30,979 Judgements (7.1%
  [6.7, 7.5]). So the libram's silence on a Swift Judgement is its own.
- Justice: not settled, 0 of 5.
- Missed: the roll does not need the seal's judgement to land.
- Energetic Rod 18321: 43 of 653 such casts (6.6% [4.2, 8.8]) proc it, where one roll at its rate gives 5.1%. Fury's take
  35 of 501, and Wisdom's, Righteousness', Light's and the Crusader's 8 of 125. The Rod's proc is counted on its mana
  gain 1302191 in the same window.
- Prism of Duality 278304: it carries the mask and procs on 0 of 2,108 such casts, by 12 paladins. Its bolts fly, so the
  window for it is 1.3 s in place of 160 ms. A landing that deals no damage does not roll it (EV-0297), and Judgement 20271 deals none.

`pal_judge.py` in `requests/forever-umbrinoth-left-1230` in the log parser's folder runs it.

Draconic Infused Emblem:

1NfdgBDayj2nQXJx; 2F9qMy7HvfGd1zVn; 2d4Bczhq61MK7PDJ; 2z1xbFgaBNJMmq6G; 2zWKdFMng8PZBmrD; 329Vm7hAZnNdpqRH;
3CxqVwbgkv41MPZf; 3wxGCjcf6ZnyJMvW; 4Lt2kv6bQhpPVdBZ; 6ayGzCkcrQZ7djBW; 6b2Wk1C4HcQMXmRy; 6pKT8HAwV24yBkf7;
6qVDCtkrfdRXx4NJ; 6zydaDmbVqQXF8Jh; 7AXtH49JTkyZr3B6; 7DFyMvk48GWwBbC3; 7Y8zKARLNMag6nfC; 7fBAcxGd8NKn1VF4;
7nZAbHw4TfyL1rD9; 7wZKDyHB8PvTzrA3; 8MVJKxyqgL7G1z6Y; 9JAcqPr4bkZgD1NH; AhxF2ByRK1GjtDvr; BCvWphM4NwkxmaDy;
BFvhcMCb6NkrKw1p; BG9FCrkZtNhmHL8Q; BNXkJbZpPz1c3mKr; BNcMvWmJVd7D21n6; BWMfy2qX8PvzKZV6; BcLCKQJxHA2Nrpja;
CpfXGYTmAN2nH6J1; CxMj7hcgdPnHBDbR; DrVJXjFZGhpPMkn4; FAPtp1Wjbmvzq8KL; FBtGJpP1K8MAdymV; FHrJzL2NPkVgmbw9;
FmzYyd7A2BMWk18N; GD2AKTXzjgbZChna; GPw4BKQWMYgJdcCf; GR3tKVwrpYX41B89; Hm1WcZhRXjr9VLdT; HrKvzRLncbdGQk19;
J69vMH3aqYnXhCVr; JGaW9x8pn7CLdjkt; JvgRDCNzZQa79Vm6; KBxf264GpJQwhvNd; KJ63q1TmkhRrNc2C; KLH419fbzXDFCn2P;
KjNMGCvATPhzR3W4; KqMmDh96ZyjG7tCH; KzyRmZ1W2a6Lvdnw; L3TpFfvPg49DhMaj; L7dzNhv3QT9xb6BP; LA64NzrhV2jamKHG;
LTtKGpRkga9jw2yv; MLbcNXnzW2Y1qyw6; MpkQt8Pfy1W9HRL4; N8xjRcYM2vChW6mA; NBD7h6bqMvzJZmWg; NbVZynBcJ2qfpDhC;
Ndk2zyanY6GRvXbw; NgpLwm4yzxVbQBMh; NkVj6tFDyB2Pafb4; PKgrjbvkpyNYC8Jc; PQXgMG2fC7xawZKk; Pd4pRWmnc2yqXthj;
PtzTjYrwagmGqQh3; Q2cVaGYtwJhXdnAv; Q6VdpJMzBgqP2FYh; Q8d32LGzfyR4kgHw; QLFyPT1nDCdJtVvz; Qam7zwDjpNh82xWZ;
Qn2cfwTKgX8kDbLC; R8NcYdgJZxGTXPH4; RNzy9wVhPr6bfCqQ; RTQGH1nvMjcgCF4w; T8KvVNcnJqDMPp3R; TAv1cw287ZBKrkjJ;
TRdJp3WVnDKkLcmq; TmLAxcdYZyGghrn6; V7gzcJbtdDB94F8T; Vv1aCMBTGjrKPf6p; WjFf341A9nyXwBRq; WmDTfZt92n7h48dF;
X6hC4yTZH9Jr2kL1; XaG6nW9FfZj8wxB4; XcaJpVrdP9FnDZY6; Xcx432VWgMH7Lnkz; XfnCyMrvDhxZQc3A; Y2HVQDyaGTgFvJXr;
YMG3bg79ZfRczwdX; Yba3zj4CTh1AQmHL; Z2wqCH6gynLB8zt7; ZgWD2pTJHbnyfzc1; aPrbJAfXm7GCKFYL; aQ2qtPwcNpK39Trk;
adZH8cwYAxNL3BR1; aknBJfGz1yq7Mdtc; apm7AN2QhqxC3cLW; at6GY9mVXj7RMZhH; b7w43TKXPtnZypQJ; bTYjt4VR1KnFhwB9;
bX3PQMDZNAqc72ap; bfjQaNgLAGZ4nWBX; bwF7NHyqn4hQdzVx; c42T3fz6nAhLx1Fb; c8b7C9PmAKTBzXyN; cJYFTQWMhL4xjNGk;
cQfJFVy8AwrhTvDd; cbtAqnC398PrFmRX; cyLrkYRWfxC7P1Z9; czvC38QVwbGHfxjB; d1XZnxWJDGzFYtm6; dDzPGWTKFvXghMw9;
dWGa1VDPgK8x9Twh; daR38tFfgwXjJbWz; f82XGYW4b39ZqTDp; f9jZCyhYQgMLkav2; fK4wmJxWDyYXQtvd; fLtXHqhgP2K8AWCd;
fM8h3VLNKP4TkcpJ; fPjW4rHVbq8vJ6X2; fw1yQ9BNgCnRGDaW; gLxNZy3avYBPWR2t; gPRrMwfFpz2mdXqD; gbRtHqj1ZDTWwFVQ;
gy3dNHADV2FQ1waR; h29pgN7vMBYfHLP8; hMr8HnNTzLCcKkAg; haAPjZJnx3q8fX4z; hcnNXLK8v2WBfGmy; hxVKWr2Cnmk9DYj6;
jm8pfC21VtHygndP; k3y6M2HKPJrXNZaw; mFdKrCnHf7QNTqhc; mcGT4jBkgpz8JNdh; mgj98DnKpAPWGFNt; nAgPfyNVpGHM1q6L;
nyNB1kDxpvJPMTfr; pF3gjGLADJ21xfzW; phWzG8ay4TfdZKRv; pj2HPV4cFnwCMaTG; prb3qmjTR8MNtHyG; prfRayxXjAWGdH7g;
pvXj8PMkfncKg9RN; py2Qg8n4mj36kHVh; q1ZDLydCMB2QP9jg; qa9cPjyQKFHLvwkm; qd6Yx91fyAkaXtJv; rKbzcpZgYV2P3FvA;
rQDWqYwgfBKN7xck; rndHbAW3XZ6aR8Mt; rw9yRWCcJbHk3tTj; rz3QhC98DN6qnHgm; tnW4gv76ZTPfNRhJ; trRbhxd4qPWVAfcv;
txvLk3w9ZV7ap4PK; tzXpRf3cxQYL2ab7; v2fzrDXMKWtRQyBx; vRr9qmpzPh3fL7dD; vwc7MzRjWyk1dmT2; wC3LKbpjAx2Zgvt4;
xDkX16NLTnBpgMVH; yW7kXHKAN4vxRTpG; yqtZJXa14Pfbzx6M; z4TLPh1MRbk6Fcr7; zkt36Kbx1amqjTgy; zmG6jXxyprVDRqL8;
zy4rQxfRLYjKt69D.

Prism of Duality:

8aJCwvbMkDZTBNA3; D7rcQ8RJGdajYn3g; FnJR3XZbkDATycrH; KjNMGCvATPhzR3W4; L9RbMpAcFK8aBW6P; LfjgkAR8YdX61bGc;
QfHNpWX1z4wKyaRJ; RGV2WatZcPC8yzbF; RzVhqxv2XjyK9mTF; T6cV2d8xXGMrWBCQ; fMhB4bTqKcH3CGAw; hmAPHV2NCDZ7brMg;
jP816N7am4tkYKzZ; p28c6LxXtVNgWFjv; qCtfw2KL9Qmp3JTP; vA8jYhHzGWBD2xnP; xgMKtPbBYCAw7QZj; ymrN7tbWqan2FJVX.

Energetic Rod:

16tcfRBnFLXhjaMx; AXM3aNmR8rZ6DTGB; BfTh9Jy3nt1g8krH; FNR4xbcX8fgTGDzw; V4KLkcDFgZdjntTm; YL1QhPdBJagnAxZT;
bwv6AJLWm4CYtH1f; q1ZDLydCMB2QP9jg.
