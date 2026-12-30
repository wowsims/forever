# EV-0094: A harmful-spell-only proc mask procs at the spell's landing

- Claim: Libram of Divinity 23201's trigger 28853, whose proc mask is the harmful-spell bit alone (0x10000), procs when
  the Judgement lands, never when the Judgement itself is immune or evaded, and never off a Swift Judgement. Other items
  with that mask roll once on either Judgement, under every seal counted, unless they need damage.
- Sources: Warcraft Logs (forever.warcraftlogs.com), the wearer streams on disk of 466 paladins, counted by name, who
  wear the libram, in 498 reports listed with their fights under §Reports
- Game build: 1.60.1.70938 to 1.60.1.71619 by report start, as EV-0136 §Count of the 2026-11-05 to 2026-12-19 reports
  dates them, and 71619 from 2026-12-22 22:02 UTC: 70938 in 3 reports, 71139 in 82, 71309 in 36, 71346 in 70, 71427 in
  30, 71542 in 133 and 71619 in 144. The reports are other players', so the hotfix each player ran is not recorded
- Date: 2026-11-17 to 2026-12-29
- Pull request: #1869
- Later count: the heal's targets and amount, §Count of the 2026-12-09 to 2026-12-24 reports
- Later count: the roll on a Judgement by seal, §Count of the 2026-12-01 to 2026-12-29 reports

## Method

Count each wearer's Judgement 20271 casts, and its Swift Judgement 1310994 casts apart from them. Keep a cast only when
the wearer's combatantinfo shows the libram on both sides of it:

- The last combatantinfo up to 1 second after the cast is from the cast's own fight and lists the libram.
- The next combatantinfo in the report lists it too, or there is none.

If two reports hold one wearer at the same time, keep the casts of the report with more of them. Then leave out every
cast within 320 ms of another Judgement or Swift Judgement, since a heal could belong to either.

Read the cast's outcome from the wearer's Judgement events on the cast's target from 0 to 300 ms after the cast. Take
the first that fits:

1. Judgement avoided: a damage event of Judgement 20271 itself that was immune or evaded.
2. Landed with damage: a Judgement damage event that landed.
3. Landed as a debuff alone: a Judgement debuff applied or refreshed.
4. Seal's judgement avoided: the seal's judgement spell missed or was immune.
5. No outcome logged: none of these events.

Count a proc when the libram's heal 1302540 logs from 20 ms before to 300 ms after the cast. Give each share with a
95% interval that resamples the wearers. Give a row of no procs the Wilson 95% upper bound, and a row where every cast
procs the lower one. Split the casts at the 2026-12-08 21:00 UTC hotfix. Both halves read alike, so the table pools
them.

| Outcome of the cast                             |   Procs / casts | Share [95%]         | Wearers |
| ----------------------------------------------- | --------------: | ------------------- | ------: |
| Landed with damage                              | 81,877 / 81,896 | 99.98% [99.95, 100] |     447 |
| Landed as a debuff alone                        | 15,477 / 15,480 | 99.98% [99.96, 100] |     448 |
| Judgement 20271 immune                          |          0 / 82 | under 4.5%          |      36 |
| Judgement 20271 evaded                          |          0 / 20 | under 16.2%         |      14 |
| Seal's judgement missed, Judgement 20271 landed |       336 / 336 | over 98.8%          |     126 |
| Seal's judgement immune, Judgement 20271 landed |       111 / 111 | over 96.6%          |      21 |
| No outcome logged                               |       467 / 470 | 99.4% [98.5, 100]   |     144 |
| Swift Judgement, every outcome                  |       0 / 6,740 | under 0.06%         |     279 |

## Findings

- Libram of Divinity: a Judgement that lands procs it, 97,354 of 97,376.
- Libram of Divinity: a Judgement that is immune or evaded never procs it, 0 of 102 (under 3.7%).
- Libram of Divinity: a Judgement that lands procs it even when the seal's judgement spell does not land, 447 of 447.
- Libram of Divinity: a Judgement that lands as a debuff alone procs it as often as one that deals damage.
- Libram of Divinity: a Swift Judgement never procs it, 0 of 6,740.
- Libram of Divinity: the heal logs with the damage. When the damage logs 5 to 300 ms after the cast, the heal is within
  1 ms of the damage on 68,030 of 68,084 procs. It is within 1 ms of the cast on 1.
- Libram of Divinity: 25 casts that were not avoided show no heal within 300 ms.
    - On 10 the wearer dies 16 to 46 ms after the cast.
    - On 3 the fight ends within 32 ms of the cast.
    - 2 heal 303 and 1,088 ms after the cast, in the same millisecond as the Judgement's damage.
    - 10 are the last casts of one wearer's report, Dw61nxKFPkhpQbBH 53. The wearer changes relics through that raid, and
      no later combatantinfo shows which one they wear.
- Searing Dagger carries the same mask. It procs at the spell's landing and almost never off a missed or resisted cast
  (EV-0328).
- Soulrip Staff and Prism of Duality carry the same mask and roll for each enemy a harmful spell lands on (EV-0297).
- A missed or resisted spell almost never procs this mask (EV-0297, EV-0328).

## Reports

6jKThgnYda3NW1p2 54; GRYX7qpgh84fkwar 3,5,16; ZaJPCDqQYvt37TAr 3; nqPL19kyGD83ZhBc 15; qab9ZtVfnGh7FkcL 36; 8Tn671aFXJrjhdvL 2; dFNXc791mxnpMjfy 1; nKaAkbfm3vYg2LtQ 1,3; kTqZMVcnDKtm7YFC 2; 4T83rKFRnAwjWPYV 1; WZgxQqKcMmh9vYAw 1,4; MKRk1zqvXh6LbarC 1-2; aZ43PAtzGnycKqwN 3; CXWKTDAnBJr6PacM 1; NwPBL3nM9gcHfyF7 1,5; BpXVaAnDPryJKfL2 2; QrVFzLApyMbWjcnX 7-8; VqmQjrhvNZknWGdR 11,15; z4TLPh1MRbk6Fcr7 10; 8XmBgPjAGcN69rdq 1,4-5; JDY9vR13h7QPGbKF 3,5,7; nMkhgjFmb3fNVtG7 1; AvwX736f91pq4hLa 2; XaG6nW9FfZj8wxB4 2,4; YhdHNnRr6jtpQvJx 1; NG6QZcnj4kpHzd9W 2; Gq4JvwR6HKMrBVNY 2; Wh8GLxqgMm4HC7ZJ 1,3-4; gPRrMwfFpz2mdXqD 2; q1ZDLydCMB2QP9jg 2; KyawgJ8TmkxRhbZc 2; 6h3Q4wmNpgyzbrHT 4,7; v9zZh4QbnWX3YBKf 3; tNcW2mL3GXdFpw8q 1,3; A2VGkmD3zxLhYdJg 1; McPJtT2gBm6pxDjn 2; AgLywHThGrNKY7Qq 2; kYPyw9Z4qAJvL27T 1; cbtAqnC398PrFmRX 1; 2AnrHJRTBh1vVqgQ 1,4,6-7; VdXfv18Qhx46tzrY 1,4,6; RFD26JnpGfmYrbMN 43,45; fLtXHqhgP2K8AWCd 1,13,15; LqMNwPYJhtHAG2z4 1,3,5,7,9,11,13-14,16,18; YLMWaXG7A3984g6f 2; HngLjdvbQ1pRJ3Za 1; 3rN1kBmx9hMdtCXz 1; QqRFNBYT3KV7akPA 21; BkQaqA8hbJ1nDXrN 9,12; gpwrf7KTcMzDh19t 1,16-17,21; RtVa6GnBdTvJmhy1 1,3; pMxyL26aDR4G9Q1g 7,18; ZVTtbhfyA8jnw41q 6; pAYfky2cn6wW9bHV 1,3; Qa7xpg4zH9tJ2qYn 1,3,6; 9JAcqPr4bkZgD1NH 3-5; KhRvX9dMryYQ8T6c 1,5; CVD2j7bcGKaFzh4n 1,4,13,15-16,19; FPgxQMnWKzLYXfm1 1,3,8; r8f9gcN6djFCmbvR 2; ATL4GkPbj1JWQgZB 1,3,6,12; k8wLc3FA7nRrbYyz 31; VjN1rzgTnRYLt2GF 1,4,7,9,11; M2YBV1fZFTtm9nx7 2,7; wRTQnJf4hBWc3qPm 7; cRKwW4vp7FT9dH6f 1,8,20,26,35-37,41; cDWbq487zTgf1m6K 4,7; dZaQCBmn79VrXb38 7; rcmtKTgMPy7d8CHx 2; PqH3DVXbxztJ1dah 5; AbPpnmNfRxhtYDq7 2; PhdV7Fbj4vXAy9p8 1,10; Kbv3xajTLZwyd9k4 1; AavtkCjKqxz2f71J 5; Mq7TN8Rtc6BjrnQD 1,3; Y9Jk2Mta8K6rym4z 2,8; d1fXDLraH9kj7tVq 1-2,5; Wc6Zd1nbBAXMkzaF 9,13,15,19,21,23,42,46,59,61,64-65,68,71,74,76,78,81,83; ZbTYx9cp4LqjnQvK 1; KJ2ctjmgYvLxWTMA 3; Bng6hYGCvpkW93m2 33,35,37,40,42; RtMfzPmDHCpLABG3 1; 4F3PkYBwRWndC8am 6; nXF31HYKqD4ywA9Z 13,15,18,27; r7NgdJB8tRc6zV2L 2,6,9,13; BFDPXfnZkcwzLWpG 1,28,36; mdFDyYtcCKZqnBjM 1,3,5,8,11,15,30,32,42,47,51,54,56; LjVhard9RJAwtZmc 1; JkKm8RnbCQDW67r3 1; 3hPFDzywrLd9YvQM 46; wqTn9MdbH74zNhcC 38,41,50,89; A6dHRFXrP7W39Q4Y 4,6; g2tb1nw94Yca8zhX 2,4,6; TVRhMZXdBPGAqpKz 860; ZCh7dzwQj2bTFHqA 27,30,38; jG4NhvqQBAzXY612 55,57,63,68; Cb79m6HcGMFaYgJD 2; WJP8yK4wkYTCaVqZ 1,3-4,6; cq8RpXDxwhtTW2PF 1; 3PK18L24NdgHcDmB 1; kqBQrzwgph3RKfdX 6; LaQ7Pv91pjgktF63 1; cbGQPHVYfTWvCZLd 10; pW7Z4qra2LyDPtz1 1; ybvqM4AzZmQdjW2L 6-7,9; Taf2ykwh7FKQx9pb 3,7-8,16,22,24,26,28,39,49-51,53,58,61; g4yvVnHjJL6bm8tP 1,3,18; TNgF3GqZYL9mhBaj 3; vG6hx3ZVzAD7wabT 1,4,7; Y81kjgBDaw2X3GLm 3; t8MjPhAw1vbDVNBa 1,5,9,13,16-17,21,25,33,40-41,45; yaNHmnZzV8MjxLbq 2,5,16; ZF62NnvXdgyJ9Brm 1,3; Bj2YQ8tAgvFL6xyn 1-2,8,10,24; FWVZn4fGPm9DLcTR 6,8,10; hdr9pWf6jGxYDP3V 5,9,12; kwJBXFaNgxYHK7f1 1,4,8,11; 39MRdQH48VGbpgPX 13,15; 7YdPcVpKav6mHMgb 1,3,7,9,12,17; cyLrkYRWfxC7P1Z9 5; 4FcRgKTmP197AGfx 7,10,17; 6BdMfx4rjZJpAXWK 1,7,10; a7Hmntj2hZxkvLPA 1,6; RkLTaf8N7tmDQ4pF 1,3,6; 1vapVNXCbywjT3QD 2,7; Vnr28GM6KXHz7LaN 14,21-22,33-37,40,56-62,64,70-73,83,91; nzparC7htYGBVDfg 138,146-148; PNaVHZfq8WQyx7nF 60,62-63; vQCtLcPZTd4jAgDa 3,5-6,30,32-33,37,39-41,53,66,76,79,81,170,178-182,187-188,190-191,194-195,202-203,205,212,215-218; kTpGtWj9v16FVywM 4-7,14,24-30,32,34-35,42,45-51,62,77-79,92,103-104,107-108,111,121-124; rw9yRWCcJbHk3tTj 4-10,14; X3xBGD2ZY9M6rVjQ 19,21-22,36-37,66,70,88,95,98,102,105,111,120,123,141,162; anJw8pkZRrXFTz6L 2-4,11-13,16-17,19,21,24-26,28,36-43,45-47; 6rzDFxhRfCY4y7Gt 2-4,12-13,16,26-39; L29V4Q7A8DGYxjTJ 1-2,8,11,14,16-17,25-29,31,33,35-36,46,48,52; rvRJnxmDBQNAcWbZ 151,333-334,338,347-348,357,361,369; ZdTAmcKBayvQ2Yw7 1,3,7-8,13-15; jhk8bWRdfHLTMCQr 22-23,219,224,232,279; 2z1xbFgaBNJMmq6G 87-91,93,104-105,116-131,133-138; adZH8cwYAxNL3BR1 11-13,18-19,21,26,28,32-33,37-40,45-51,53-54,56; fcFCrAaPHWkx8vGD 16-20,31-33,36,44,47-48,75-79,82-85,88-89; 92hzVHY6FBctj1w7 22-23,36-38,49,52-55,58-61,95-97,111-113,115-116,121-122; yMjkGQBY1aKr4ngw 5-6,50,56-62,75-79,99-100,102,105,118-122; KnzwRBGQjFAPZahg 36-37,40,42-43,50,54-56; PYwCLMcq8TgJr1D6 11-14,16-24,32,34-37,42,44,46-53,55-59,62-73; 1BY7HkRDbmgwK6FN 8,20-22,26-28,31,43-46,54; xhJrfQM1Z8Tn9Wvc 76,82-86,96-106,111,113-114; LjZQJDBtaK713fN4 1; 6dzxnVX8bFaqhjGZ 5,7; G8rTYFVD2Z7PQKnh 1-27; WxvXmnFc4rqHACBh 7,10,12-14,21-22,26-44; Dj1Yr6ApcGtyWxVR 10-11,14,17,19-22,24-25,27; DLdRJMV6PTAwQpkv 3-6,13-14,20-21,25-29,31,37-40; abB74g23MD9NFhkW 12,16-18; MmyC89Th6LJzWYtr 1-2,10-13,15,19,21-23,25-26,32-34; rKbzcpZgYV2P3FvA 8,14,18-22,36-38,55-57,59; dKDtqW8Fk34QjNPX 25; xRFjWZqyVHJ64aGD 8-9,20-22,37,42; ZC1LYnmqVv9MPKNA 1,7,10,15-17,21,33-34,38,43,47-50,52-53; TPpJ9mrMcHGzb4Qj 8,14-15,22,24,32; pKDAmkXzZhfa6jLN 1; CBPQjxNfVWHTh7nD 2-7; YVA4xBXhrc2JMpka 9-11; n64DV9TkA8JLK71B 2; rPGHQb6wDpz7g2cv 1,7,9,17-18,23-25,31-32,40-41,45-48; KD2P3xcw1VXmBvg4 1-3; KzyRmZ1W2a6Lvdnw 21-23,25-27,29-32; Dw61nxKFPkhpQbBH 1,40-42,51-53; DWKtAMjGmw1xfJk6 5,17,19; BtHm381R9hkqMgTx 5,8; XqckprH4fGnmaNwM 11,24-28,37-38,45-49,61-62,65,67-69,71-72,74-76; dwYQqx3nJyMCgXzr 3,13-22,24-26,31-32,34-35,42-44,87,89-92,95,134,143,161,164-165,178-184,188,194,203; dvL3T7bcwBHD1nxy 51; HrKvzRLncbdGQk19 2,11-14,16-19,39-40; FNR4xbcX8fgTGDzw 34,38,43,46,49,52,55,58; VbMdxTnZHzmgQ8yt 2-3,6,24-27,40,48-51,108-110,117,120,122-123,133-135,143-148,153,161-162,168,172,176-177,183; FmzYyd7A2BMWk18N 18-19,29-31,34-35; GPJHtjFbpX9rxDKC 123; QThVAnNdRyf2tYkB 5,11,14,17,24-25,35,38,50-52,54; Lwa9QrKxTJG2vB6C 5-6,15-17,22-31,34-35; fqBHxLT9M6rGZnjh 9; aZTr4Qf1tByPMcGg 2-3,5,8,10-12,22,35,43-45,51-52,54,58-60; LTtKGpRkga9jw2yv 14; V6yWG2PJXFjtfN1v 1,8-10,15,23,30-36,42-45,50-71; hcnNXLK8v2WBfGmy 9,56,58-61,63-67,84-85; cB4wkmazgfjZDrdY 2-3,10; nwkbrf71ZWY4z8dA 1-4,13,21,25-28,44-45; 7Vj4ZAPbB3NFTzf6 55,57; PWGqNHrQXwRjD7F8 4-6,15-16,20-21,28-32; dt4Rp8Y2xgcyVGkw 1-3,5; WA2HTmQGNPxwhCLK 1-4,11-14,16,30-31,57,63,65,67,72,75,79-81,95,102,111,130,134,137-138,143,147,152,155,157,161; hRDLJntcH6YT1z9a 4-9,18-23,25-26,31-35,40,42-44,53,55; VCt4GZbp82nKDYxB 1,6-11,19-22,27-29; 13Tv8BgVrNfdPzq6 4,19,24-25,30,39,54-55,57,59,72-73,79,81,84-87,89,91,93; TR1pCvVKBhtZ43L2 14,32-33,41-47,57-58,60,68-73; DjnHCbNvTZahAMPp 7,19-20,41; D1Rb3LYWzK6Z9prV 1; JAQtRKMHpP2vrqDh 22-24,42,52-60; dXnrcMRmAfCV7J8w 1,3; bvB9pDzy3XrtA1Vg 3,7,12,18,20-22,31-33,38-39; fP17HDGdgtB4xL2Y 1-2,7,11-14,22-25,32-33,36,54,56,65,69,74,81,83,87,92,95,97-98; 29qgLtp7Bk4MrXbH 31-35; 8q3Z2w4rvRDWc6Hx 5,7,14,18-19,21; Hft2DPyCQvJBYkp9 1,13,20,26,33-35,37,39-41,44,52-55,59-60,63; PpdnMLWGx18CqtjB 7,19,24,36,45; k2vdrFjTpaMYnW7K 1,9,14,20,24-25,29,38-44,52; bVfg17cNKDWpRdqH 9-11,14,16-18,20-21,26-27; czJ2nXwYHWGqZj7P 1,6,14,25,33-34,37,45-49; cMBWq21JPnZ9p8mf 1,8-11,16-17,23,25,33,37-38; 39Px17vwVKnABbNf 1,7; zgnTbxfP8mMZqyLK 7,13-14; 39WxpZdHg64zh1wX 1-2,6,11,21-22,24-25,30-37; tPk9gxXFaV1KWZqb 14,23,34-35,42-47; GmCD1xQAcHRbZ7kL 1,6,11,17,23,28,33,38,43-45,49-55; Jm1p6tacGMjkKwVb 40-42,44-47,49-51,53-63; K7rtycAnZRhHMXqD 1,22,25,29-31,36,40-41,44,46,48-49,51,53-55,57-59,61; WCHL62kNDj4mMcFR 1-2; qfrR6kygHwNGnQV4 1-3,5-6; rxZXC7JQca4VftTy 1,9,14,22,28-30,32-33,41-42,47,53-54,329; HAqf7xpzNyWV8FJa 1; 4vd1fWAzBFCxDKrj 14,26-28,33-35; 9ZVF2mbfnKDhTHxy 3; 3X91CGPAf8dpF6NV 11-17,20-23,26,42,44-50,52-53,56,84; 9R8v3karhjZTnPMH 1,8,12,17,20,24-25,33-37,43,49; QaWN1yJBpMCwqRZV 9-17,20,24-26; wLZ3CJrNqTPhzVa8 1,6-7,11,13,24,29,36,40,47-49,52,54,56,60-62,65-67; wbhyHDtxF2CzqVQ3 60,64,69; f1HVd2bQ8JLMRYtF 7,12,19-26,29-32,34,36; PJckp6fbz1Gd39aL 1-3; 1ZFY6bcp2mLt7PAz 1,11,19-21,26-28,30-33,35-36,38-39,41-44; GjkAThZv4XVPf6qH 3; NBJbpWa9hxVTgmkw 1,7,11,15,21,26,31,35,41-42,46,48-51; Bd1XchaN3qVM9wn2 7-12,18,20-30,32-34,36; DYPbNxGa4nMh2ycg 6-7,15,17,22,26,34,41-44; 9cFgZq86Rka2DJAX 3; FxWRqnC6wbtDyK8g 4,11,14,22,29-30,36,47,56-57,62,64-69; frz6cLmGdHJpZP81 1,8-10,15,18,23,28-29,36-38,40-41,43,48,55; anPH8DCMJpV7BZwh 1-9; J3TCn9YqmHZcWFX6 36,46,56; RvKkh7QPanmCGLHV 24,33,46-47,56-57,64,77-79,81-83,90-93; 1mcvM9DZHz7dL2Xn 5,12,21,27,34,47-49,53-54; qCtfw2KL9Qmp3JTP 1,6,10,13-14,20,26,33,40,44,46-49,51; gAYq9VTM3mNLFX8Q 1-8,10-19,21-23; mzbncyFx7B4wR1Vf 1-8,10-19,21-23; KgBhxz3Njn78L1a9 3,9,18-21; Jp8BXcAYqZ9Wh6VH 6-11,16-24,26,28-29,31-32,35-37,39-40,44-48; L12kGNcCJhnPxTf3 1-2; YF2tqKbfABxChwNg 3; tvVqgrZCQNyM9wd4 1; dYzXVcmvHPA2ghjZ 1,9,14-15,22,28,34,39-40,42,53-54,56,67,69-70; mZ8vcp6YWHngXF7T 9,25,37,43,51,78-79,86-88,96,102-106; L1dg9vTxYF4kmfXt 12,26; AHydJQaMh4grFnZK 3,9-12; txcFDyBdwMRWZkLn 55,61,65,71,76,80,86,88; CNA8rwcHnVvKZM3W 1,6,10,16,20,26,30-31,38-40,47,52-57; 17HYrJhyqMARBtG6 4,6-7; 16tcfRBnFLXhjaMx 1; MyjpDFP9LmACf8vT 1,9-11,20-21,27,32,38-40,47,53,60; kXG9jWJmnKyh2DQa 1-5,11; qjcr39FaH1BA2gNP 8,13,19,29,41,48,51,65-66; McynPFpHZqjLCfXg 72,74-76; X4mCGRTbaDY2LdJ7 76; DNHAmf2raTGFhCQp 5; p7TfzxH8na2WMtBb 1,8-9,15,17,26-27,29,37,39; M9Bk3ctKY7NVPdh8 2,13,16-17,28,38; JKPDjXWpynAVvBfC 1-2; 2VHzNQRKt7n6JA1T 4,7; TV4ZqND6kAvaYPph 1,8,13,20,24,28,34,40,46-47,50-55,57-60; CMyAPpfxQvtzTBXH 7-13; maJBnfLDZtXy2Kz9 1,6,9,14,23,27,32,37,46-47,52-53,56-61,63-71; r8BhcvQ14mAC2fG3 7,12-14,16-24,26-32,34-35,37-49; 2WBq9FNaCG6TZQDn 463; 6A1LwbTDCNk9RjFf 4-8,23-25,29-31,33; MvmGnRzx8PTLV9y1 4,7-10,20; qfrzR9WKVFyk6TB7 13-20,22,34,36,38-41,43; Q1FVagx8mXDkdz4b 85,89,94,98,102,106,112,119,125-127,131,133-142; 49dVCMFtqwbkGaxA 1-8; Afj2xVdN6yvZ14qt 51,53,69-71; yfj91PCkaDqWZ2XJ 1-12; jfa9nzkhdB2Lv37W 1-2,5-17; aZNQxn6Gy123WVKA 6,15,19,25-26,41,57,61-62,69-76; y2FND9Cvdj1cZVBX 1-26; NgpLwm4yzxVbQBMh 1,6,11,15,21,27,32,36,40,45-46,48-51,53,55,57-59,63,66; cvMRn4QY9Z7DJBgy 9,15-16,23,28,33-34,36,39; AzPMT8gRZHrjq6Nd 1,10-11,18,23,27,35,40,44-45,47-49,51-52,54-57; pdxthYT4RbCyjgn6 1,7-13,19-27,29-31,37-39; 2gPnZmWz1q6pTVbR 1,3-4,9,13,17,20,25,31,36,39,41-44,46-52; yJaxznmRfkDtvr4H 1,8,17,24,29,42-43,48,54-61,69-72; RhALCPpZ31w9WXVY 4-5,15,27,31; 3nwzaHfrXjqDdChV 1,12-13,18-20,31,36,41-46; rdK7GnCv3qxDy8Yz 1-2,4-6,8-10,12,14; 3CZwQPBJt2bjvV7d 1,8,13,16,20,24,30,35-36,38-39,41,48-50,55-56; LC1tmbTGqrv9gwkx 6-7,13-14,18,20-21,23-24,27-35; LYZTtdv6cPBCnFJz 6,20-21; 6gdHqYQDnBz7fpA2 6,10,17,22,24,26,28-32,34-38; BLDXNCfGv7KxWjQk 1,7,10,16,26,30,35,41,49,52,54-64; bKgyTmnwVtNL6MA8 1,6,11,19-21,30,35,41,48,50,56-58,63-66; 7hqZNYLgaP1tfBXy 3,6,8,12,17,22,28,31,41,48,52,56,64-65,67; 8bxMa7D4wCtBGng9 9-10,13,15-16,18,20-22,24-26; 8PVWKvqNCHJ7ZdGX 16,18,20-21,24,26-27,29,31,33-34,36-38; CyKzkmfJb1NHhVM6 58; jm231dQ4AgRFfhNw 1,8,10,20-21,30,35,41,51,58,62; qhcPBYzXMVJQFyWm 1,3; bDWJ1Y9fHPBXKmj4 3; 8KM2w1QrGB3Fz9qp 1; MwWVAa8cKXbjt9vD 1,10,18,26,37,41-42,49,56-60,66-67,72-74,76-79; yPzLrg6D8dfm4FhM 1,5,10,14,18,25,28,33,40,45,47-51; tdPHq4xan2J1wWN7 1,7,11,17,21-22,26,31,35,40-42,48,51-58,60; HQ4zJKtvXab2fhck 1,5,9,14,23,29,36,46,54-56,61; y4acj9Y8dPHDQZ1r 27; 4RQ2cATd1a68Hn9M 791-794,796; zWJPXLZhV4gq3vxC 6,19,26-27,35-36,49; 1xnrVcP394kNBwLQ 1,14-15,28,38,41-43; m2JwnM3QyGdZY94h 3,12,17,22,27; zC7XAYPc6hpxvMLD 1-3; DX8TZaCfRtqFdzyV 6; 3FPjAgaQ4ntxZDKJ 1-2; vKmtHDdYQV2nMyXN 1,3-4,6-20,22-34; YJ7jRPGhKvVZ1LTa 1-2,4,6,11; 39B6qw8mr4FyYCnb 45,47-48; P79BjXdGmTZH6CA3 50; 1wNdR6jDKFYG3tnr 9-10,14,20-21,25-27,30,32-37; 9cvf6BxLhMmwz3Qt 79; qZAkfKt6BLrdPhRV 1,6,11,16,19,24,28-30,34,39-41,44-46,48; 7BkWJxKMrRCmqALa 6,12,19,30-31,37,55-56,58-60,69; rxPjnNXBWKkH36CJ 1,7-11; yzkHG1m3KpWVMDBa 1,8,10,15-16,18,23,27,32,40; VnrRjcYt84QhBmf9 1,8,13,17,19,26,28,36,42,62-64,68-69; rhgAt3zBknGcDTd1 2-4,11-12,19-20,26-28; QnjyhwXCAba4VMWr 5,9,14,22,26,31,36,38,45-46,50,52-55,58-65; W3ABnHFdG42LY9mg 1; fVgt4vnNcqd1yBzb 7-11,16,18-19,21,23-26,30-31,33-36,38,40,42; yqtZJXa14Pfbzx6M 138,140; ampN1BJLXj7Gk8wZ 1-22,24-29; 7dvHWZmXx94yBTtC 9,13,15,18,29-30,32-35,39-40,44-47,49-55,57; AHRJrXn1By7adYwc 1; 7t6azg4pjkwDfmnd 37,39,67-71,74; qdw6Kga4nFNz3T1v 6,17-18,23-24,32,42,53; K6AkxcY7CM3n4g9Q 1,7,13,19,21-22,30,35,37,42-43; DphZqWQMT2FxmaHX 3; 26q1nCmRcFkhrKNt 1,6,8,12,17,21,26,32,39-40,45,47-51,53-56; vCDH7RymzTPwMa6G 26,32-33; RypTQM6rxA4VJbcg 53; HKBmg4wnAGrNkW86 3-4; dDzPGWTKFvXghMw9 1,4,12,17,23,26,31,35,65,67; 7QtY9A1XxWpvnHaT 8; DpbZ1fTJ2YFWCAda 1,8,14,18,24,30,32-33,39-40; TNgmk6QXcVL9f8AW 1; mkHdqQK7r21Y8cwn 1,3; VwTvc1MYaHBrmX2j 1,6,10,13,19,24,28,35-36,42,46-47,49-50,52-58,60-64; Yy6tPkTHBJfdnz8A 7; 1PHMKQkAc2vLqbXJ 2,8,13,16,18,21,26,30; Qf7YAvVXt43ZTzCM 2; GD2AKTXzjgbZChna 29; 8b4zQGkwZp2hmvBt 1,5,9,14,18,23,27,32-33,41,46,48-54,56-59,61,63-64,67; bzZ9At4jK7hDJaPx 6,14,19,25,29,34,43,51,59-60,64,66-78; jXM18yrzdLf9tGpv 113,124,129,135,138,145,147; wYB629JnLFrfN8dC 76; 4KFrwC3pVNjamJx7 1,6,9,15,24,28,33,37,44-45,49,51-54,57; xD3CJfwpFP2dnzRv 45,47,64,68,78,82,84,91,100,102,104-105,107,109,112,115,119; kMGXd67HNJpwLthA 8,21,26,35,47-48,64-65,77,80; KRm8vtj12MVZghJ9 46; m72GNw6vVdraJkp4 56; j7MNgQZXpn3Vw61Y 7,18,31,36,45,56,58,60,67-68; 6b2Wk1C4HcQMXmRy 1,5,9,12,17,22,25,30,34,38-40,42,44; pQWGw1ZqCNnT4bcX 10,17,35-36,48,54-55,67-69,77-78; r3vPzmcqQd26tKb4 1-2,6,9,13,18,23,27,30,36,42,46-54,56; TpfFAQPWg8hb7C9k 1,3,6,10,15-16,21,26,30,33,38-39,42,44-48,50; Fcn39ZD7GmqACfRK 2,5-6,11,15,20,24,29,32,37,42,44-47,49-52; 98dQaWyGzKpTVAXB 1,6,10,17,26,49-51,55-56,58-59; wWCVApz9P7kMDraT 11,17-19,32,44-45,47,61-62,64; 6mRWcXFZpby3zjrf 45; VHFafdyjbnNMD21h 47; ZfxFMLmJacbwnQN7 1; VxR1w4yPaMZqThtn 7,16,18,27,35,41,53-54,59-60,66; 6vdKx2Xwhqy3DNWJ 1,6,12,21,24,31,39-40,48,50-51; f82XGYW4b39ZqTDp 1,4,8,13-14,20,25-26,30,35-36,46-48; hNKwVmAJvdRL3kBY 1,15,24-25,29-30; XDJvmrgLjFpHf19Y 59; C1AFqtDyj6WJmdTp 4-5; BWMfy2qX8PvzKZV6 1-4,6-7,17,23,28,37,43,48,55,67; QvK7zP3aRypBLtMq 1; LKvMJxTRaqB9Ct2h 2,7-8,15,22,29,34,39,45,47,54,60-68; kFmBLhpz9x1XftgN 1-2,9-10; ZzkDMxHT4G8FBngP 69; MkWtAm8g9DLvjJy1 57,181,273,417; 867PZYCjHVcTBzt3 4,6,8,29,39-40,42,48,52,61,67-68,72-73,79,82,89-92; byz4XAmLd7pHwtBM 1,7,11,15,20,25,31; 8MHmWKkA62zafJtj 2,6,10,16; TmVH8x2JgyqK4WFQ 1-3; HNrRJY3PDABvqVhW 42,45,51; xnHDkXdVgJm1bGBC 1,6,10,15,19,22,28-29,37,43-44,48,50,52-56,58-60,67-68,72,80,88,95,109-110,113-114; zbRcQHBJ84MZtP7w 19,35; KJYXt8ApZGW97kN3 2,8,12,18,22,26,31,41,51,56-58,60,63,65-66,68-69,71-77,95-97; bzkj8rmhQytPqRwA 41; 2pZVmDr1h7R3tB84 6,12,23,27,34,39,50-51,56,60-64,68,73,80,83,98; PTg8fGXYr4NWhjKA 2,11,16,21,26,29,37-38,45-46,48,55-58,63-65; gbRtHqj1ZDTWwFVQ 4-12; q4rfthwcQ1XMbRdz 5,7,9,11-12,14-18,20-30; N97B3vAyrg6R2zTF 1,7,11,16,18,26,30,37,45,51-54,60,62-65,67-71,74-75; WdxVg3XJ9KZFjPRL 86; nyNB1kDxpvJPMTfr 1,7,12,17,20,23,26-27,32,37,39,42,132-135,137-138,140; 7xXCaKZAzpgR9dhG 42-45; 7kQwbFzaCNXvnh9p 1; zMrkXhAdyV96nRTC 6,11-12,17,21,27,31-32,38,44-47,51,53,55-63; fqAMxwKcLnCBhg3H 1,6,11,16,21,24,29-30,34,39,43,45-46,48-49; hd3CYz1MP7kmytqv 8,14,22,34,45,64-67; 2XNHjRfTyJFtPawD 3; WpR6qaQBh9rKGyc2 9,15,25,36-37,49; nGhx2LWBkzaPgqHV 10; XnfKTcF7qLAbyW1B 2; NtQ79zCnL3aFRgbm 8,14,21,39,47,52,62,66-69,78-80; GmdDaTH9ZcnvK8jf 1-2; apm7AN2QhqxC3cLW 1-2,4-6; hPrnLNMwBc7Axp4Q 4,11,21,29,39,48,54-55,60-69,71-76; BqzNgjXTcHn1tP8k 1; nGLgZBYfwphm9Qx3 1; 49RWy3nVDJLBQHfj 52; F9gpz2GTPZJNxrYK 1,8,12,18,24,28,35,42,48,55-56; tZg6YL8GF1vVajzk 45-46; NPp6T2a9xfFwnmVG 2; rFqBThXjpWzaLRkb 1-3; b9dxwpTfJmaP16Rh 1; HBFQLkZyr73ADb8a 1-2; FqrHmAyW7La31RXQ 10-11; ZtFTGA4jw8LynpPv 1,5-6,8,13,16,20,26,31,35,37,42-43,45-46,48; brj34aXzfJcwmMHg 1,5,9,12,17,21,26,29,31,36,40,42,44-47,49-51; 6aqyCb1kpRYtdjhN 3; 4ptkxY1MmFvq3HhV 6,10,22,31,36,45-46,53; 836GNP2XLfCmthJM 10,14-15; pDTbPm2GCr3fBLzd 7,12,15,45-47,54-56,62-63; gCmjVRFcwGxdyh9n 1,10,14,22,26,29,34-35,45-46,54-55,60,62,64; DPGqv4hfw2ygHpxT 1,6,12,17,22,27,32,35-36,42,46,50,52-55; DWVJrQPmvaXnGgkM 8,16,20,29,36,45,50,55-58; KLGpnR72NgByaVZh 38; 43WbB1wkgJqF2drz 3; wC3LKbpjAx2Zgvt4 1-2; nVDzfMd9ajbJFTv3 1-2; J1VmzhtAQWaPBGx7 1-3; zN1vhnrJ8AyqZgTW 2,8,12,14,18,26,30-33,35; 1Q9y7tnf3FdbJjwH 1; QfHNpWX1z4wKyaRJ 3,7,9,11-14; KJgtw6VQYGDF2H8z 9-10,15,18,21; CWY6pPBdtGna8Jz7 1-3; kCbgtYTv9JR43qxQ 1; 6zydaDmbVqQXF8Jh 1; 329Vm7hAZnNdpqRH 1; mktnF6VhPCQAZjT7 1; mxTQHYqMtcBF7NJR 6,19,21,29,37; RdTHcyfNBFXpP7qk 1; czaYvR23TKG9P1Lg 1,5,8,12,17,21,26,29,34,38,40,42,44; RkN2c7whdAvGVmjQ 6-7,22,25,35-36; BCH3f9PzTV1akw4x 3-4,7,11-13; YjDc28XA43kqbRBV 18,24,31-34; WqAnVbBvJXKcaM6w 1,3-4; 4nzcLAp7XtCaFBKw 1; Q2cVaGYtwJhXdnAv 1; R8gpXGn6a9NDF27z 3; Ckw687jTXzZDLKAh 1,4,8,11,14,18,22,26,28,32,34,36-37; YXCv7GydkJj9x2Pm 1,6,12-13,19,26; gvaQ4KBYPFDAy6rt 3; 2LhXca3VMHgFABp1 1; 3AZpcHJMW1vwhKka 3; w4bznBCHDkF36aMv 1; 9HK1zkRhQVx63pZG 5,9,15,26,38-39,42,47-49; JY4QrzcCmWAKqBX3 7,29-30,34-38; BGJdt1NaqYrmZyVg 2-5,13-17,23; 962kqChGwMK8vJHF 1; KHnAvyYZj6kC7Lqt 1-6; g4n8yMtBFwGDjprR 2,4-9; krbPMBzyJqXCRVKp 3; Dj2QyHfTMmXbFkax 3; mHaGVL2v1CK3ZQtB 1,5,7,9,11-12; Nn6cD3BaWJ2QhZmw 1-2; cKWHMkaAzJ36Y9nr 1; j3fW6A8K2pZbHXQG 4; vVCdFHN2TmAnYX6a 4; aqd4AbLc39wkZgtz 18-23; M1CGbVTHxharyBWg 5,14; xZ96RKM1fbHLqTpF 4; dWn4Ph7m1Tg9qZ6b 1,3; krmztAvyCMKaxTP1 2; xrV2hgR1nb3Nkaj6 1-2; AXM3aNmR8rZ6DTGB 44; mAC84nLdTatWxH32 4-6; hvyWHMjCm2rtzd6N 13; n8P6wmxGJFLkHQKX 1-3; n3pfJTLX1G7rWq6H 4-7; g2R1XLQqKMdZv4mw 1-3; 8mA17f6rZcCWDNY2 1-3; j4nbyWRgf6mXVczD 2-3,5-17; LmFJyprhWfKBARQ8 1; h3YMZ4bkxRCvrHWX 16,18-20; JCb9YW3KxHnL6dX4 13,15; 2pbkKt6BX3GQmhJA 1-2,5-7; rZgPhGz9YjmN1FfB 7,9-10; ktcwHNmQ4ZMV8B3J 5,9,20,26,35; 48PFdvraHnjfgyp7 6

## Count of the 2026-12-09 to 2026-12-24 reports

- Sources: Warcraft Logs (forever.warcraftlogs.com), boss fights only: QtRyTH71xB4nZ6CG 1-6, 12 and 13;
  9kVPfLt7jyBmhGMZ 70, 72, 73 and 81-85, with a second wearer up to 83; YCLTrzxQ9nZPg3Hm 23 and 44; LZa72J6GrXwhyVxz 3,
  7, 15, 20 and 30; rBZCztYaVDf3Kd8A 6, 13, 19, 28, 36, 37, 43 and 44; MVJqN4pCaL1YT26w 1, 9, 10, 11, 15 and 16
- Game build: 1.60.1.71346 to 1.60.1.71619 by report start. The reports are other players', so the hotfix each player ran
  is not recorded
- Date: 2026-12-09 to 2026-12-24
- Pull request: #1854

Find the wearers in each fight's combatant info. Take the heals of 1302540 in the 300 ms after a Judgement cast as one
proc.

- Targets: 554 procs, 552 of them after a Judgement cast. The other two healed 14 and 25 ms into a fight, too early for a
  cast after the pull. A proc healed 1 to 6 units, 5 of them on 373 of the 554. The party's pets are among them.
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
