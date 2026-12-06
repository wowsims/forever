# EV-0252: A druid cast that Clearcasting makes free keeps Poised

- Claim: a Claw, Rake or Shred cast while the druid has Clearcasting (16870) and Poised (1328827) uses Clearcasting and
  keeps Poised, whether it hits or is missed, dodged or parried; the next energy ability uses Poised.
- Sources: 131 druid wearer event streams in 130 Warcraft Logs reports of the local corpus, 2026-11-25 01:50 to
  2026-12-02 09:02 UTC
- Game build: 1.60.1.71091 and 1.60.1.71139 by report date (71139 from 2026-11-25 19:14 UTC); the reports start after
  a server change between 01:10 and 01:50 UTC on 2026-11-25, and the hotfix each player ran is not recorded
- Date: 2026-11-25 to 2026-12-02
- Pull request: #1365

## Method

Count a cast only when the druid's Clearcasting is removed 0 to 120 ms after it and Poised is up. Count Poised as used
when its removal logs in the same window. Take the outcome from the cast's own damage event (hit, crit, glancing or
block against miss, dodge or parry). In the strict count, take only casts within 15 s of a Poised
gain. The reason is that a Poised removal that is not logged leaves the buff looking up for minutes.

| Cast with Clearcasting  | Poised used, strict | Poised used, all |
| ----------------------- | ------------------- | ---------------- |
| hit                     | 0 / 125             | 0 / 241          |
| missed, dodged, parried | 0 / 4               | 0 / 12           |

Run on casts without Clearcasting, the same method counts Poised used on 99.4 to 100% of Claw, Rake and Shred hits and
avoided casts. An avoided cast using Poised is EV-0035's claim.

The reports hold no Ravage, Pounce, Rip or Ferocious Bite cast with Clearcasting and Poised up. The sim applies the
rule to every cat ability Clearcasting makes free.
