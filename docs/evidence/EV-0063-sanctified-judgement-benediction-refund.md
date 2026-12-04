# EV-0063: Sanctified Judgement refunds a share of what the judged seal cost

- Claim: Sanctified Judgement refunds 20/40/60% of the mana the judged seal cost after Benediction's cut, at a 100%
  chance at 3/3, and the refund fires on the cast, missed judgements included.
- Sources: a log reported on Discord, then measured in game on one character at every Benediction rank with Sanctified
  Judgement 3/3
- Game build: not recorded
- Date: not recorded
- Pull request: #507
- Later count: the refund's size, §Count of the 2026-12-03 to 2026-12-04 reports

The chance and the refund on a missed judgement come from the in-game measurement. The game has only been measured with
Benediction as the seal's cost cut.

## Count of the 2026-12-03 to 2026-12-04 reports

- Sources: Warcraft Logs (forever.warcraftlogs.com, zone 3000), every report with a Sanctified Judgement refund to a
  paladin with Benediction from 2026-12-03 20:53 UTC on: 702 reports (US 416, EU 274, KR 11, TW 1) and 861
  characters, all fights; the switch is dated from every report with a paladin from 2026-12-01 on
- Game build: 1.60.1.71139 in every region, after the 2026-12-03 hotfix, which reached EU and US realms between 20:51
  and 20:52 UTC; whether each player relogged is not recorded, and the switch shows mid-session
- Date: 2026-12-03 20:53 to 2026-12-04 11:20 UTC
- Pull request: not recorded

Each refund (spell 1311077, a mana energize) was matched to the last seal with a flat mana cost the player cast before
it (Seal of Justice and Seal of Martyrdom cost a share of base mana and are skipped) and held against
three readings of the seal's base cost: the share of the base cost, the share with Benediction's cut added on, and the
share with the cut taken off. A refund matches a reading within 1 mana, since the log holds whole numbers. Only players
whose report shows one talent set are counted, so a talent swap cannot put a refund under the wrong rank; refunds with
waste and second copies of play logged in two reports are left out. Without Benediction the three readings are the
same number. The refunds that fit no reading follow a Seal of Justice or Seal of Martyrdom, or fit 90% of another
seal's cost, a seal cast the log does not show.

Up to 20:50 UTC the refunds at Benediction 1/5 to 5/5 matched the cut added on, and from 20:53 the cut taken off. EU
and US switched within the same two minutes, except in report HpdFhbwKXTvxBWPz (US), whose refunds switch at 20:37.

| Sanctified Judgement | Benediction | Refunds | Cut taken off | Base cost | Cut added on |
| -------------------- | ----------- | ------: | ------------: | --------: | -----------: |
| 1/3                  | 5/5         |     550 |           549 |        18 |            4 |
| 2/3                  | 3/5         |     159 |           159 |         0 |            0 |
| 2/3                  | 5/5         |     610 |           606 |        22 |            0 |
| 3/3                  | 1/5         |   3,710 |         3,706 |         0 |            0 |
| 3/3                  | 2/5         |     970 |           970 |         0 |            0 |
| 3/3                  | 3/5         |   1,694 |         1,675 |         2 |            0 |
| 3/3                  | 4/5         |   1,587 |         1,579 |         0 |            0 |
| 3/3                  | 5/5         | 130,779 |       130,318 |        18 |            2 |

A refund that fits two readings counts under both, so a row can sum past its refunds. Sanctified Judgement 1/3 and 2/3
at Benediction 1/5 are left out: there the three readings sit within 1 mana of each other.
