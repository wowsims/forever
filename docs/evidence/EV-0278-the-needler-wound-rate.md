# EV-0278: The Needler's Wound proc rate

- Claim: The Needler (13060) procs Wound (16405) at 2.6 PPM over its landed main-hand hits priced at 2.2 s, for every wearer (owner ruling, 2026-12-08).
- Sources: Warcraft Logs reports on forever.warcraftlogs.com, zone 3000, 68 reports with The Needler in a player's gear. They hold 50 counted runs (49 paladins, 1 hunter, 43 wearers), 1 repeated run and 17 druid runs left out. Reports and fights below.
- Game build: 1.60.1.70959 to 1.60.1.71309, taken from each report's start time against the US version file (table below). The logs ran on the live hotfix state of each report date. No patch note changed Wound or The Needler in that time.
- Date: report start times from 2026-11-18 18:13 UTC to 2026-12-08 00:45 UTC.
- Pull request: #1471

Wound is a melee-defense strike of 75 physical damage. Hanzo Sword (8190) carries the same spell and is a separate row with its own rate. No counted wearer holds a Hanzo Sword or any off-hand item. The Needler is a two-hander, so no hand split enters the count.

## Method

Take every zone 3000 report that lists The Needler (13060) in a player's gear. Take each wearer's events from the report's stream (every event with the wearer as source). Run `forever-sweep-auto/analyze.py` version 21 (2026-12-03) with paladins counted. Count a paladin as EV-0155 and EV-0156 roll the paladin's hits.

- Count one run per player and report. Count the same run once when two reports hold it (same name, starts within 2 minutes).
- Leave out druids in Cat or Bear Form. They swing the paw, not the weapon. All 17 druid runs are in a form.
- Count a proc as a damage event of Wound on a target. Join events of one proc within 50 ms.
- Count each landed main-hand hit as one roll, priced at the weapon's 2.2 s. The hits are white swings, Holy Strike, Seal of Righteousness and Seal of Fury hits, and Windfury Totem hits.
- Count the Wound hit that a main-hand white swing casts as one more roll (the chain, EV-0145). Count the procs that roll brings. Wound lands with its swing, so no chain proc is left out.
- Leave out Judgement of Command and every proc from 20 ms before to 50 ms after it (EV-0155). The count holds reports from before hotfix push 114399.
- Leave out killing blows. A proc that lands on the target logs almost never on one.
- Leave out stretches of over 300 s of activity with no proc where 5 or more were due (a swapped-out weapon). Removing such stretches raises the computed rate even when no weapon was swapped. Take that rise back out.
- Read the rate of all hits as procs divided by the sum of 2.2 s / 60 over every counted roll.
- Read the lone white rate over landed white swings. Take only swings with no other event of the wearer within the proc's window [-10, 100] ms. Count a proc in the window once. A lone swing rolls exactly once, so no roll table enters it.
- Draw the interval as a 2,000-draw bootstrap over wearers (resample wearers, not hits). Draw the Poisson interval as the exact interval of the proc count.

## Rates

| Rate                          | Wearers | Procs |  Rolls |  PPM | Bootstrap 95% | Poisson 95%  | Chance per roll [Wilson] |
| ----------------------------- | ------: | ----: | -----: | ---: | ------------- | ------------ | ------------------------ |
| All hits, 2.2 s main hand     |      43 | 7,205 | 75,897 | 2.59 | [2.53, 2.65]  | [2.53, 2.65] | 9.49% [9.29%, 9.70%]     |
| All hits, paladins only       |      42 | 7,202 | 75,814 | 2.59 | [2.54, 2.65]  | [2.53, 2.65] | 9.50%                    |
| Lone white swings             |      43 |   291 |  2,912 | 2.73 | [2.48, 2.92]  | [2.42, 3.06] | 9.99% [8.96%, 11.14%]    |
| All hits before the swap drop |      43 | 7,205 | 78,563 | 2.50 | not drawn     | not drawn    | not drawn                |

- All hits: 3 PPM is 11.0% per roll at 2.2 s. The all-hits interval and the Wilson chance interval both exclude it.
- Lone white swings: 3 PPM sits inside the Poisson interval and just outside the bootstrap interval.
- The two rates overlap, so the all-hits rate stands. It rounds to 2.60 PPM, 9.5% per roll.
- Swap drop: it removed 4 runs' stretches (96.8 active minutes, 2,666 rolls, 3.4% of all). The rise the drop causes by chance alone reads 0, so none is taken back.

## Rolls by kind

| Kind of roll                               |  Rolls |
| ------------------------------------------ | -----: |
| White swing                                | 30,156 |
| Seal of Righteousness and Seal of Fury hit | 30,890 |
| Holy Strike and other melee abilities      |  7,463 |
| Wound hit that a white swing cast (chain)  |  3,543 |
| Windfury Totem hit                         |  3,845 |

- Holy Strike: it rolls once. Lone Holy Strikes proc 451 times in 4,723 units (9.55%), 0.96 of the lone white chance.
- Seal of Righteousness: each hit rolls once. A white swing with one Seal of Righteousness hit beside it has a Wound in 17.7% of 11,817 units. Two rolls at the lone white chance of 9.99% give 19.0%.
- Seal of Fury: each hit rolls once. The 11 runs with Seal of Fury on over 20% of their white swings read 2.52 on all hits. The 37 runs without it read 2.61. If Seal of Fury rolled twice, the first group would read 2.17. If it rolled nothing, 3.01. A white swing with one Seal of Fury hit beside it has a Wound in 17.6% of 364 units. An isolated read of the Wound right after the hit alone gave 20.1% of 1,380 hits. That read is not explained.
- Chain: it exists. 262 of 3,228 landed white swings with a Wound (8.1%) log a second Wound within 3 ms. A first Wound follows 9.4% of all landed white swings.
- Specials of other classes: the only hunter run lists 23 lone Raptor Strikes with no proc. That sample is too small to read.
- Judgement of Command: it rolls and stays out of the rate. 58 procs in 539 lone units (10.8%, 1.08 of the white chance), reports before and after push 114399 together.
- Consecration, Holy Shock, Hammer of Wrath, Exorcism and Judgement of Righteousness: they roll nothing. Their lone units hold 0 procs in 110,931, 3,071, 1,609, 529 and 4,864. Judgement of the Crusader's landing holds 1 in 344.

## Splits

- The table counts paladins only: 49 runs, 7,202 procs and 75,814 rolls.

| Game build   | Wearers | Runs | Procs |  Rolls |  PPM | Bootstrap 95%        |
| ------------ | ------: | ---: | ----: | -----: | ---: | -------------------- |
| 1.60.1.70959 |       3 |    3 |   405 |  4,567 | 2.42 | Poisson [2.19, 2.67] |
| 1.60.1.71037 |      10 |   10 | 1,229 | 12,698 | 2.64 | [2.54, 2.77]         |
| 1.60.1.71091 |       4 |    4 |   352 |  3,670 | 2.62 | Poisson [2.35, 2.90] |
| 1.60.1.71139 |      19 |   20 | 3,177 | 33,043 | 2.62 | [2.55, 2.71]         |
| 1.60.1.71309 |      10 |   12 | 2,039 | 21,836 | 2.55 | [2.44, 2.65]         |

- The build of a run is the version file's build at the report's start in the US region. The EU can differ by up to a day.
- Hotfix periods: reports before the 2026-11-23 hotfix (2026-11-24 01:00 UTC) read 2.57 on 11 wearers. Reports to push 114399 (2026-11-25 01:15 UTC) read 2.57 on 4 wearers. Later reports read 2.60 on 30 wearers.
- Runs: the 49 runs with at least 5 weapon minutes read 2.06 to 3.06 PPM each. The 45 with at least 20 weapon minutes have the median 2.62.

## Check on druids

- Druids in a form: 17 runs of 17 druids, left out of the rate. Price each white swing at the paw's speed (Cat 1.0 s, Bear 2.5 s).
- Cat Form: 633 procs on 15,333 white swings (4.13% [3.82%, 4.45%]), 2.48 PPM at 1.0 s.
- Bear Form: 573 procs on 5,923 white swings (9.67% [8.95%, 10.45%]), 2.32 PPM at 2.5 s.
- Both are paw rates. A druid in a form rolls only on the paw's white swing, so every proc of the run counts against those swings. They are the only count of a class other than paladins. Druids in a form stay out of the weapon rate.
- Cat and Bear read 2.48 [2.29, 2.67] and 2.32 [2.15, 2.51] (Wilson). Both sit below 3 PPM.

## Findings

- The Needler: Wound procs at 2.59 PPM [2.53, 2.65] on all hits (7,205 procs, 75,897 rolls, 43 wearers). The lone white rate reads 2.73 [2.48, 2.92] (291 procs, 2,912 swings).
- The Needler: no build reads 3. The builds with 10 or more wearers read 2.55 to 2.64. The 3-wearer build 1.60.1.70959 reads 2.42.
- The Needler: wearers are paladins, apart from one hunter run of 3 procs on 83 rolls. No class other than paladins checks the rate.
- The Needler: the rate is observed, since no class other than paladins checks it.
- The Needler: Hanzo Sword shares Wound and has its own rate (EV-0136).
- Druid paw swings: they proc at 2.3 to 2.5 PPM priced at the paw's speed. They are the only count of a class other than paladins.

## Reports and fights

Counted runs (fights where The Needler is worn): qa8wcv4jLYZpGARK 5-9; ZM2PjyvY7WDRAgzr 1; DyMmJxc4t9pw6PAz 20; FQ8z7pvRdACD6Vkm 2, 4-5; pgDx8fcB3mNRwbnY 53-55; CBapmvy3Rn4JbKYt 9-12, 14-15; XQmMHk8y1JxC7Kq3 1-5; nJMdXtpBjZcLx2h4 8, 10-18, 20, 23-24, 26, 28, 30-31, 35-39, 42-44, 46-47, 49, 52-56; DVJNHq2rBQnRTcxY 2; gRrPYMv7waz4jQKb 1-3; j1wLM7DfW4ptTarH 14-22; gmfpNjd3zBwkr64b 10-14, 16-26, 28-32, 34-37; Dk9nht8jaqMC7JBV 4; xbRZTD2aYhHFXmGB 1-6; 3pcvPTyHXMzQkga6 3; 1rHf72FJjaRyhZCG 1; DcXfK2MmZgyR6wpq 12-20, 22-28; mP3QtgH1yVkBfhpN 4-10; Q8P6hjt3knpf91JM 1-14; G7VP9rCmMd3nNtJW 7-8; LdVWyCjXHwmDqGRt 5; Vk1pntZPL8qvazHj 1, 3-14; RYp2JAbBLkn38vdm 2-6; wnVqHrZJ9xaTb4Xz 9-12; Pvq4r2ZkmcaKb69Q 1-11; j921rnFGyYBRNgxZ 1; gCz93HpRnvqdhMmK 1; PRYgcWZDXVQhzfnT 2; L9kjGRqygJBtaAFQ 11-14; cq8nX9y1M7FtbpLw 1; VcZfyb8nrWNg6qAt 2-3; T6H9tZYFqBj18hDL 1-2; cFJxzwhg2aKHZdXm 2-3; 6AzZfp8KcR7hraDb 1-7; r7NgdJB8tRc6zV2L 2-18; qYv7V4LCAdWwXxFy 1; zJ8WfhQ2YZPLNxyw 8-9; yWfH6zkN4wKZ9YgA 2-26; vCx8r9mf7T2qwHFz 1-10; hbNkLnfT2mdyVZ9F 1-8; g2tb1nw94Yca8zhX 2-3; g4yvVnHjJL6bm8tP 1-19; nk2bJ4zWCd6NZh7F 2-6, 8; KmXq3rQ9v7WaTwD4 1-3; GR3tKVwrpYX41B89 11-13, 15-17; FWVZn4fGPm9DLcTR 7-10; hdr9pWf6jGxYDP3V 5-9, 11-13; B8z6x1P7Z2wdbWv9 18-22; fK7NdTDGmzbAaJtH 17-21; cyLrkYRWfxC7P1Z9 5-6, 8.

Repeated run, counted once: X8xk6GqCPML3YjcR (the run of qa8wcv4jLYZpGARK).

Druid runs left out (in a form): grGwHvTLXyZtn46x, gPJ8dmTFfMDA9ZKB, h9pXB42dvAjn3gNr, nVZhm8vgDHQtRzfX, pYjRLTk3B8VzZFC1, NaKdFqzjW71AD2vw, RdahHBxMA4g1Qb2w, ZQrbw84hkmMHtcKC, nFjAzxwL1C2pGmRv, 7Y81qgrzHBbJdcKN, Azvn3aYhtHFxKGcd, bQm6WYF8dxMr3kgj, pYZL3QBH9a4vqjWb, F9WKhnxw14Nk2XBr, KArP76TcJVBjvkga, FqgGdQYcDjJvbny9, D7pRq6hNayMQWg9X.
