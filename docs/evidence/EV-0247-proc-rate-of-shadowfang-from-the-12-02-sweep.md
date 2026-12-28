# EV-0247: Proc rate of Shadowfang from the 2026-12-02 sweep

- Claim: Shadowfang procs Shadow Bolt at 1.95 PPM, priced on the weapon base speed of each hit that rolls it; the rate
  is observed.
- Sources: Warcraft Logs (forever.warcraftlogs.com, zone 3000), the reports and fights its section lists, from every
  wearer stream on disk for the weapon; 14 reports in all, of the count's 311
- Game build: 1.60.1.70938 to 1.60.1.71139 by report date (70959 from 2026-11-17 15:19 UTC, 71037 from 2026-11-20 18:23
  UTC, 71091 from 2026-11-24 15:21 UTC in the US and 2026-11-25 02:19 UTC in the EU, 71139 from 2026-11-25 19:14 UTC in
  the US and the EU); 243 reports of the count start after hotfix push 114313 (2026-11-20 23:47 UTC), 11 of them for
  Shadowfang, and 187 after 2026-11-24 01:00 UTC, 11 of them for Shadowfang. The sim's item database is 1.60.1.71139,
  push 114510; the hotfix each player ran is not recorded
- Date: 2026-11-13 to 2026-12-02
- Pull request: #1345

## Method

The count is EV-0234 §Method, run again by the automated sweep of 2026-12-02 11:26 UTC. It covers every wearer stream on
disk for four weapons:

- Shadowfang: here.
- Taran Icebreaker and Twilight Maul: their home is EV-0136.
- Glacial Blade: its home is EV-0183.

None of the four procs is a strike on the melee table. The analyzer is version 20, which takes the chance rise of the
swap drop back out of the read. EV-0177 §Count of the 2026-11-19 to 2026-12-01 reports states the rule and its check
against procs drawn at a known rate. Give a section's read with the rise taken out only where it differs from the read
after the drop. Compare them at the second decimal. Paladins count in a rate by EV-0155's and EV-0156's rolls (owner
ruling of 2026-11-23, EV-0184). That holds wherever their rate does not read apart from the other classes'. This count
keeps the sweep's rates instead, which leave paladins out (owner decision, PR #1302). Each weapon's section gives the
paladins' lone white swings of one-hand wearers as a check, which sets no rate. A check's "paladins in" read adds the
paladins' lone units at their rate. It counts as many rolling hits per lone unit as the other wearers' lone one-hand
white swings do. A check read on a window past 400 ms checks nothing (EV-0183 §Method). Leave out the whole of a druid
run that casts a form or a feral ability.

Scripts and inputs, in `forever-sweep-auto`: the run `runs/2026-12-02-1226`, whose `results.json` (`analyze.py` version
20, cache `cache_v18`) holds each weapon's count. Take the rate from each result's `all_hits`, matched on item and
`effect_spell`. Round it to the nearest 0.05 at full precision. The result's `ppm` sets no rate, even a lone-unit rate
with enough procs. Give a lone-unit rate from fewer than 5 wearers a Poisson interval on its procs.

Also split the count in each section at 2026-11-24 01:00 UTC, by report start. That is the 2026-11-23 hotfix ("Fixed an
issue where a few spells and abilities were causing more weapon procs than intended"). Take each side's read as its
runs' procs over their expected procs at 1 PPM. Take its interval from 2,000 bootstrap draws over runs, with a Poisson
interval beside it under 5 wearers. The script is `ev_sections.py` in the run, with report starts from the report index.
On each of the four weapons the two sides' intervals overlap. So each weapon takes the whole count's rate.

## Rate

Rate is the override row's rate. The one-hand white and specials columns give the read and, in parentheses, the procs.

| Weapon     | Item | Rate | Call     | All hits [95%]    | Procs / hits | Wearers | One-hand white | Specials   |
| ---------- | ---: | ---: | -------- | ----------------- | -----------: | ------: | -------------- | ---------- |
| Shadowfang | 1482 | 1.95 | observed | 1.93 [1.86, 1.97] |  801 / 9,239 |       5 | 2.04 (181)     | 1.94 (187) |

## Shadowfang (item 1482, spell 1292158): 1.95, observed

801 procs on 9,239 rolling hits, 5 wearers, 14 runs, in the main hand: all hits 1.93 [1.86, 1.97]. The read, 1.927, lies
0.002 over the edge between 1.9 and 1.95, and the interval holds both. The rate is all hits, which the one-hand white
and specials rates agree with. Observed: 5 wearers, of whom one rogue gives 5% of the hits, so the second class carries
no weight, and the read sits on the 1.9/1.95 edge. One-hand white: 2.04 [1.75, 2.36], 181 procs on 1,971 lone units, 3
wearers (a Poisson interval: under 5 wearers). Dual-wield white, which sets no rate: 0.92 [0.48, 1.61], 12 procs on 289
lone units, 3 wearers (a Poisson interval: under 5 wearers). Specials: 1.94 [1.68, 2.10], 187 procs on 2,140 lone units,
5 wearers. Two-roll abilities, priced as one roll: 1.85, 1 proc on 12 lone units (Execute), left out of the rate. Its 3
paladin wearers, in reports 9ZxjQHA7VavNtpT4 4, h7nvgWkjYN6watz8 1 and rawLFfRq1h47KtC8 1, give no lone-unit rate, so
the count holds no paladin check. Travel time: the proc lands a median 151 ms after its hit, 98th percentile 366 ms,
window [-20, 376] ms (263 isolated hits). Lone units are isolated on the hit's own target. Dropping the swapped
stretches (8.9 active minutes, 2% of hits, in 1 run) moved the read from 1.89 to 1.93. Reports from 2026-11-17 to
2026-12-02.

Across the 2026-11-23 hotfix, which sets no rate:

- The reports before 2026-11-24 01:00 UTC read 1.96 [1.92, 2.01] (Poisson [1.72, 2.22]: under 5 wearers), 237 procs, 1
  wearer.
- The reports from then on read 1.91 [1.84, 2.00] (Poisson [1.76, 2.08]: under 5 wearers), 564 procs, 4 wearers.

| Class   | Wearers | Procs |  Hits |  PPM |
| ------- | ------: | ----: | ----: | ---: |
| Warrior |       4 |   762 | 8,764 | 1.93 |
| Rogue   |       1 |    39 |   475 | 1.82 |

Reports and fights: 2tqaBTv8WxL4APk3 1-4; AV1zTavcBCJx2Kpm 1-2; D4W9YNQAfZj67abX 1-3; F21G7zcLnZtjqh8X 1-3;
JDwAjGY3vMLmFa1P 1-2; KtCLXc89TmRk2jaV 1-4; Pr62YGBxpFQ4fWAj 1-5; aWcM21XRj8DbvtPC 1; hL3KvFkVCtpRNfHw 1;
jya9TVzkCwX74L3x 1-2; p4jWTQCZFxm2BGY7 3-5, 7-15; rWBmvP13XFZ6DfkH 1; tnPx369dqmLVbDkZ 1-5; xtpq4ynwcAvmKkPV 1-3.
