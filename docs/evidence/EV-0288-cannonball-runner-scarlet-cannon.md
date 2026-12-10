# EV-0288: Cannonball Runner's Scarlet Cannon (11199)

- Claim: Cannonball Runner's 6251 puts up one Scarlet Cannon for 10 s that starts Cannon Fire 17501 within 0.8 s,
  hardcasts it for 1.0 s and starts the next one 0.6 s after each cast end, six casts a summon, and each cast lands on
  every enemy in its area for the spell's 85 to 139 Holy, twice that on Undead, with no crit bonus.
- Sources: the Warcraft Logs reports of the hunter log library in which a hunter wearing Cannonball Runner summons the
  cannon, 43 reports, 26 hunters, 189 summons: 1aqH87dcWVpCAR49 2NYzkZRLG98Ad3XJ Avb4ZFMdQYj6wfaN BhPbQ29FdWAkrR8t
  CqyAYjZfgTXt6c17 CwRq8LgZbADvXcHK DJvC7NkGn3HpPYhK DfTMrcFAzq9ayQKt FJT3mz9yRK2PgVkM FN8krKfCb3BXWmwV FQAvMGHDg71py2rB
  GMXVQBWT1Rw94mDN J6xKtDYPr3hG2BFZ JvfR7GK3BFyPQAgw KTcgdHnN2ajkFfXP N3nHF2GBgdT6qx1V PWzkYdMm9qxw3gaC Tg2zJMAW1Lrf4VQx
  VymMfq6Lt7pDYvxb W1fkP3b2thq9DYHF WNV2t9PaqjQGdBDc WNdAbx2t7KCkfRFD YGR7VPK1CQgc2Dnm bzwY28XH6Vfc4Zpg c6Kp8Lt7PVd9xTQX
  dDV48q1wzpvGRnk2 dXkQxA326n8mH79Y fTBkLPW4MY2zN8AJ gvWZG1cjrChKwdtz hc98g3LWa1wznbAf j19fr8FJwVYtdaL6 mGkNCyPt2cHbT8QF
  mR9k6PLdgMKqvXJy mXYTLpBg7Jt4vH3A nh16A8B9RrXNCWwG pNW7aGKnzHP1MftT rYhcR3zbKmCk4N6V thpfdBZg4C3nrzRY vJRg2N3A9W4jLCDm
  xL1RCknYWN4brG2j y7TJp42XGtDcRWbq zM4Dd8QKwBATnJR9 zcdXFhYfnRjLB2TA
- Game build: every build live from 2026-11-14 to 2026-12-05 by report date, 1.60.1.70938 to 1.60.1.71309. The
  hotfix each player ran is not recorded.
- Date: 2026-11-14 to 2026-12-05
- Pull request: not yet opened

## Method

Take each level 60 hunter's events with the trinket worn: the hunter's own and its cannon's. Count each run once.

1. Take each summon from the `summon` event of 6251. Its target is the cannon.
2. Take the cannon's 17501 events from the summon to 11 s after it.
3. Time the first `begincast` from the summon. Time each `cast` from its `begincast`, and each next `begincast` from
   the `cast` before it.
4. Count the `damage` events within 1.5 s of each `cast` as its hits.
5. Read each hit's outcome from `hitType`, its target's level from `itemLevel` on the target's resources, and its
   damage from `unmitigatedAmount`.
6. Read the Undead from the target's name (Skeletal, Risen, Cadaver, Corpse). The logs do not state creature types.

| Reading        | Measured                                                                                                                                                                             | Sim                                 |
| -------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ | ----------------------------------- |
| Casts a summon | 6 in 140 of the 189 summons, 5 in 11, 4 in 10, 3 in 5, 1 in 5 and none in 18                                                                                                         | 6                                   |
| First cast     | summon to the first `begincast` over 171 summons: p10 0.04, p25 0.17, median 0.40, p75 0.66, p90 0.77 s; 160 start within 0.9 s, about evenly over 0 to 0.8 s, and 7 start after 2 s | uniform 0 to 0.8 s after the summon |
| Hardcast       | 954 casts: p10 0.994, median 1.003, p90 1.016 s                                                                                                                                      | the spell's 1.0 s                   |
| Wait           | cast end to the next `begincast` over 857 gaps: p10 0.600, p25 0.606, median 0.616, p75 0.622, p90 0.632 s, mean 0.618 s                                                             | uniform 0.60 to 0.64 s              |
| Hits a cast    | over 958 casts: none 25, 1 384, 2 166, 3 188, 4 93, 5 45, 6 29, 7 21, 8 to 10 4                                                                                                      | every enemy, the AoE cap past 20    |
| Outcome        | 2,243 hits: 2,229 normal, 11 crits, 3 immune, no miss and no partial resist; 202 hits on level 61 targets, 172 on level 62 and 5 on level 63, no miss among them                     | every hit lands, none crits         |
| Crit damage    | the 11 crits read 99 to 117 on other targets and 196 to 278 on Undead, inside the normal hits' ranges                                                                                | none                                |
| Damage         | Rage Talon Dragonspawn 105 normal hits, 85 to 137; Blackhand Veteran 89, 85 to 139; Gordok Hound 42, 85 to 139                                                                       | 112, 24% either side: 85 to 139     |
| Damage, Undead | Skeletal Berserker 52 normal hits, 170 to 276; Risen Guard 47, 169 to 274; Mangled Cadaver 47, 170 to 276; Skeletal Guardian 38, 178 to 276                                          | 2 times as much: 170 to 278         |

- The logs do not say why 18 summons show no cast and 31 show fewer than 6.
- A few hits on other targets read up to 144. Damage taken debuffs on those targets were not checked.
- 1300668, the trinket's equip spell, is a dummy aura with base points 0 and no tooltip. Neither it nor 17501 states
  the factor on Undead.
