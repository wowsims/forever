# EV-0271: Proc rate of Treant's Bane

- Claim: Treant's Bane procs Treant Slayer at 2.05 PPM, priced on the weapon base speed of each hit that rolls it; the
  rate is measured.
- Sources: Warcraft Logs (forever.warcraftlogs.com, dungeons and the raids of zones 3001 to 3003), the 140 reports from
  2026-11-24 01:00 UTC on that show a Treant's Bane wearer; §Rate gives the reports with the most procs
- Game build: 1.60.1.71139 to 1.60.1.71346 by report date (71309 from 2026-12-05 00:57 UTC, 71346 from 2026-12-09 00:58
  UTC); the hotfix each player ran is not recorded
- Date: 2026-11-28 to 2026-12-14
- Pull request: #1573

## Method

The game files give the item a chance-on-hit effect with no proc row, so the rate comes from logs alone. Count it by
EV-0136 §Count of the 2026-11-24 to 2026-12-14 reports. Price each roll at the two-hander's 2.7 s.

## Rate

12,441 procs on 135,980 rolling hits, 52 wearers, 142 runs, in the main hand: all hits 2.033 [2.000, 2.067].

- Rate: all hits, which the one-hand white and specials rates agree with.
- The rate rests on the point estimate. The interval's low end, 2.000, and the read before the swap drop, 2.023, sit
  under 2.025, the edge between 2.0 and 2.05.
- Paladins count. They read 1.993 [1.930, 2.052], 3,946 procs, 16 wearers. The other classes read 2.052 [2.017,
  2.092], 8,495 procs, 36 wearers. The two overlap.
- One-hand white: 2.040 [1.972, 2.114], 2,384 procs on 25,969 lone units, 52 wearers. Without paladins it reads 2.039
  [1.967, 2.114], 2,227 procs on 24,270 lone units, 36 wearers.
- Specials: 2.068 [1.927, 2.218], 914 procs on 9,820 lone units, 51 wearers.
- Paladins' lone units: one-hand white 2.053 [1.825, 2.396], 157 procs on 1,699, and specials 2.116 [1.733, 2.364], 256
  procs on 2,688.
- Direct: window [-10, 100] ms, median 0 ms, 98th percentile 1 ms, 1,797 isolated hits.
- Swapped stretches: dropping them (19.5 active minutes, 0.5% of hits, in 3 runs) moved the read from 2.023 to 2.033.
- Players who proc Treant Slayer with no gear showing the weapon add 2 wearers. With them the read is 2.035 [2.004,
  2.067].
- Reports: 140, on builds 71139, 71309 and 71346, most of them 71346. Procs from 2026-11-28 to 2026-12-14.

| Class   | Wearers | Procs |   Hits |   PPM |
| ------- | ------: | ----: | -----: | ----: |
| Shaman  |      27 | 6,818 | 73,394 | 2.064 |
| Paladin |      16 | 3,946 | 43,990 | 1.993 |
| Warrior |       5 |   959 | 10,882 | 1.958 |
| Hunter  |       4 |   718 |  7,714 | 2.068 |

The hunters' read takes a Poisson interval, [1.920, 2.225], since they are under 5 wearers.

Reports and fights, the 10 with the most procs: 149gfPFAxyk7BKDL 1-29, 31-42, 44-45, 47-54, 56-61, 63, 65;
4YdRpafMb79kAvF2 1-5, 7-41; 7gF6GjxCNTXyLMva 1-11, 13-16, 18-19, 21-24, 26-33, 35-47, 62-63; JpVM1h4jTWdmYNbB 2-9;
KFn9jGJDp3dkPrVA 1, 3, 5-28, 30, 32-48, 50-52, 54-79; Mw31ZdRfyY7hvJmj 1-2, 4-14, 16-20, 22-32, 35-36, 39-43, 46-48,
50-52; NtCRGdDZgJBHc9xf 1-34, 36-43, 45-57; RBhPZk3KrqbN8zDW 4, 6-14, 16-18, 20-24, 26-28, 30-42, 44-45, 47-71, 73-91;
fRz1QaCHXFAZnV3r 3-4, 30, 43-44, 51-52, 54-66, 68, 70-72, 91, 102, 105-106, 108-113, 118, 126-127, 129, 132-133,
138-139, 141-144, 147-148, 159, 162, 183-184, 192; r6KTLdhcAPHMYGaw 2, 4-5, 8-9, 11-13, 19, 21, 24-26, 28, 30, 32,
35-36, 39-48, 50-51, 53-59, 61-72.
