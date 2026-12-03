# EV-0252: A druid cast that Clearcasting makes free keeps Poised

- Claim: a Claw, Rake or Shred cast while the druid has Clearcasting (16870) and Poised (1328827) uses Clearcasting and
  keeps Poised, whether it hits or is missed, dodged or parried; the next energy ability uses Poised.
- Sources: 131 druid wearer event streams in 130 Warcraft Logs reports of the local corpus, 2026-11-25 01:50 to
  2026-12-02 09:02 UTC
- Game build: not recorded; the reports start after a server change between 01:10 and 01:50 UTC on 2026-11-25
- Date: 2026-11-25 to 2026-12-02
- Pull request: not recorded

## Method

A cast counts when the druid's Clearcasting is removed 0 to 120 ms after it and Poised is up. Poised counts as used
when its removal logs in the same window. The outcome is the cast's own damage event (hit, crit, glancing or block
against miss, dodge or parry). The strict count takes only casts within 15 s of a Poised gain, since a Poised removal
that is not logged leaves the buff looking up for minutes.

| Cast with Clearcasting  | Poised used, strict | Poised used, all |
| ----------------------- | ------------------- | ---------------- |
| hit                     | 0 / 125             | 0 / 241          |
| missed, dodged, parried | 0 / 4               | 0 / 12           |

Without Clearcasting the same reports show Claw, Rake and Shred using Poised on 99.4 to 100% of hits and avoided
casts.
