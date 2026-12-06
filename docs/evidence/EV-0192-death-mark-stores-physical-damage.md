# EV-0192: What Death Mark stores

- Claim: Death Mark stores the rogue's physical damage, Garrote's and Rupture's at twice the share, and none of the
  poisons', Fiery Weapon's, Touch of the Grave's or Windfury Totem's hits.
- Sources: combat log `WoWCombatLog-112426_191754`, one level 60 rogue, three Scholomance runs
- Game build: 1.60.1.71091; the hotfix push and whether the player relogged after it not recorded
- Date: 2026-11-24 19:17 to 23:25 UTC−5 (2026-11-25 00:17 to 04:25 UTC)
- Pull request: #1219
- Later count: Windfury Totem hits, the stored share and the payout, §Count of the 2026-12-05 log

The rogue is a Forsaken wielding a sword in the main hand and an axe in the off hand, both with Fiery Weapon. Instant
Poison is on the main hand and Deadly Poison on the off hand. The talent set is read from the casts each set alone has,
and the ranks from the log's combatant info. The first run is combat. The second is subtlety with Death Mark and Coup de
Grace 3/3. The third is combat until it turns subtlety again.

## Death Mark

- Count: §Count of the 2026-12-05 log

Each mark's payout is the one Death Mark tick. It is set against the damage the rogue dealt the marked target from the
mark's landing to that tick. That damage is the amount with its absorbed part, split into three kinds:

- Physical: white swings and specials.
- Bleeds: Garrote and Rupture.
- Magic: Instant Poison, Deadly Poison, Fiery Weapon and Touch of the Grave.

The stored amount is 12% of that damage per combo point times Coup de Grace's 1.2, with each kind weighted. Of 67 marks
with a payout, the 43 whose payout sits below 0.9 times the cap before crit are fitted, so the cap cannot bind.

| Weights (physical, magic, bleeds) | Payout / stored, median | Interquartile range |
| --------------------------------- | ----------------------- | ------------------- |
| 1, 0, 2                           | 1.000                   | 0.868 to 1.001      |
| 1, 1, 2                           | 0.818                   | 0.717 to 0.886      |
| 1, 1, 1                           | 0.968                   | 0.799 to 1.169      |
| 1, 0, 1                           | 1.237                   | 1.005 to 1.414      |

A free least-squares fit reads physical ×0.818, magic ×0.067 and bleeds ×2.153, with a median residual of 6.5%. With
the weights 1, 0, 2, 16 of the 43 payouts sit within 1% of the stored amount. With 1, 1, 2 and with 1, 1, 1 none does,
and with 1, 0, 1 two do. The payout's base amount equals its amount (median 0.999), so it takes no modifier of its own.
Under 1, 0, 2, 19 payouts read below 0.95 of the stored amount and 4 above 1.05. The physical damage here holds a
shaman's Windfury Totem hits, which Death Mark does not store (§Count of the 2026-12-05 log). They are the likely
reason for the low ones.

## Count of the 2026-12-05 log

- Sources: combat log `WoWCombatLog-120526_154628`, one level 60 rogue, five Upper Blackrock Spire runs; the two
  subtlety runs with Death Mark, Coup de Grace 3/3 and a shaman's Windfury Totem in the group
- Game build: 1.60.1.71309, on hotfix push 114715; whether the player relogged after it not recorded
- Date: 2026-12-05 15:46 to 20:06 UTC−5 (2026-12-05 20:46 to 2026-12-06 01:06 UTC)
- Pull request: #1431

The method is the one above, with Windfury Totem's hits (10610) apart from the rogue's other physical damage. Of 72
marks, 63 paid out. The other 9 targets died before the 6 s. The payout comes 5.98 to 6.02 s after the mark, never crits
(0 of 63) and equals its base amount. Of the 63, 54 sit below the cap. The fits below take the 15 marks whose payout
sits below 0.9 times the cap.

| Weights                                     | Payout / stored, median | Within 2 of stored |
| ------------------------------------------- | ----------------------- | ------------------ |
| Physical 1 with Windfury Totem, bleeds 2    | 1.000                   | 9 of 15            |
| Physical 1 without Windfury Totem, bleeds 2 | 1.000                   | 13 of 15           |
| Physical 1, bleeds 2, magic 1               | 0.949                   | 2 of 15            |
| Physical 1 without Windfury Totem, bleeds 1 | 1.285                   | 1 of 15            |

A free fit reads:

- White swings 0.985.
- Specials 1.013.
- Windfury Totem hits 0.003 (95% range −0.108 to 0.374).
- Bleeds 2.008.
- Poisons 0.005.
- Fiery Weapon −0.077.

Over all 54 payouts below the cap, 38 match the stored amount without Windfury Totem within 2. Their median payout /
stored is 1.0000, 95% range 0.9999 to 1.0001. Of the 28 marks below the cap with a Windfury Totem hit in the window, 18
match exactly without the hits and none with them. Extra swings of Hand of Justice and Flurry Axe are stored as white
swings (4 exact marks hold one). Without Coup de Grace's 1.2 no payout matches. The payouts left over sit beside a hit
at the mark's own instant or at the payout's, stored in some marks and not in others.
