# EV-0047: Shield Block's last charge and its aura's removal, and shield spikes proc on every block

- Claim: Shield Block's aura goes a median 1 ms after its last charge, and the extra blocks after that charge land 0 to
  2 ms after it; Mithril Shield Spike and Aegis of the Scarlet Commander's Scarlet Retribution proc on nearly every
  block with no internal cooldown.
- Sources: combat logs of a protection warrior at levels 41 to 43 with a StatLedger and a ThreatLog; report codes not
  recorded
- Game build: 1.60.1.70862
- Date: 2026-11-08 to 2026-11-09
- Pull request: #919
- Later count: Aegis of the Scarlet Commander's Scarlet Retribution on blocks, §Count of the 2026-11-13 to 2026-12-19
  reports

## Shield Block's last charge

| Reading                              | Measured                                                                           |
| ------------------------------------ | ---------------------------------------------------------------------------------- |
| Extra blocks after the last charge   | 19 of 20 came 0 to 2 ms after it, the other at 24 ms (the aura's removal at 25 ms) |
| Aura removal                         | a median 1 ms after the last charge                                                |
| Swings logged before the removal     | blocked 16 of 16                                                                   |
| Swings within 5 ms after the removal | blocked 5 of 15                                                                    |

The counts of used-up auras that took extra blocks, and the batch rule the sim follows, are #914's (EV-0004).

## Shield spikes

Mithril Shield Spike and Aegis of the Scarlet Commander's Scarlet Retribution dealt their damage on nearly every block.
The rows state 5 s in RecoveryTime. That is the cooldown on casting the aura, a cast an item never makes. §Count of the
2026-11-13 to 2026-12-19 reports counts Aegis of the Scarlet Commander.

| Reading                  | Mithril Shield Spike |
| ------------------------ | -------------------- |
| Full blocks that proc    | 1064 of 1069         |
| Partial blocks that proc | 510 of 512           |

Of 1658 spike gaps, 1178 were under 5 s and 67 under 10 ms. In game the spike damage is logged 90 to 210 ms after the
block.

## Count of the 2026-11-13 to 2026-12-19 reports

- Sources: Warcraft Logs (forever.warcraftlogs.com, zones 3000 to 3003), every report on disk whose gear snapshots show
  a wearer of Aegis of the Scarlet Commander; 78 reports
- Game build: 1.60.1.70938 to 1.60.1.71542 by report start, as EV-0136 §Count of the 2026-11-05 to 2026-12-19 reports
  dates them. The reports are other players', so the hotfix each player ran is not recorded
- Date: 2026-11-14 to 2026-12-19
- Pull request: #1720

Run EV-0322 §Method for hits taken on Aegis of the Scarlet Commander's Scarlet Retribution 1293539. Its row states a
`ProcChance` of 100, no rate and no cooldown.

- Blocks: 39,526 of 41,547 blocks proc (95.1% [93.2, 96.7]) on 74 wearers, the median wearer 98.2%.
- Kinds: partial blocks read 95.1% (31,142 of 32,740), full blocks 98.0% (7,768 of 7,925) and ranged partial blocks
  99.0% (573 of 579).
- Time since the last proc: blocks within 20 s of it read 96.5 to 96.9%, those 20 s or more after it 77.2% (2,711 of
  3,512).
- Other hits taken: landed melee hits read 0.10% (57 of 59,382) and spells 0.70% (66 of 9,480).
- Wearers: 63 warriors and 11 paladins with blocks. Warriors read 95.5% (32,221 of 33,734) and paladins 93.5% (7,305 of
  7,813).

The script is `taken.py` in `requests/forever-nonfinal-1219/analysis/spells-taken` in the log parser's folder, and its
output `out/taken_7726.txt`.
