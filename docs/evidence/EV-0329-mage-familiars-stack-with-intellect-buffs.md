# EV-0329: The mage familiars stack with the other Intellect buffs and replace each other

- Claim: the Intellect of Cat Familiar (1302303) stacks with Arcane Brilliance, Arcane Intellect, Elixir of Intellect
  and Headmaster's Charge, and Rat Familiar (1296202), Frog Familiar (1302285) and Cat Familiar replace each other.
- Sources: combat log of a level 60 mage in a raid, 2026-12-17 19:08 to 23:47 local time (UTC-6); checked in game by
  the owner, no log
- Game build: 1.60.1.71542, the build that went live 2026-12-18 00:58 UTC, which a boss reset picked up before the log
- Date: 2026-12-17 for the log, 2026-12-20 for the in-game check
- Pull request: not recorded
- Later count: the elixir, Arcane Intellect and the familiars, §Count of the 2026-12-20 in-game check

Read the mage's Intellect off each `COMBATANT_INFO` line, which the log writes at every encounter start. Take which
buffs were up from the `SPELL_AURA_APPLIED` and `SPELL_AURA_REMOVED` lines on the mage before it, since the line's own
aura list leaves out Cat Familiar. Leave out a line whose gear differs from the others: the mage's Spirit read 229 on
every line counted. Greater Blessing of Kings was up on every line counted.

| Intellect buffs up                                   | Lines | Intellect |
| ---------------------------------------------------- | ----- | --------- |
| Arcane Brilliance                                    | 4     | 457       |
| Arcane Brilliance and Cat Familiar                   | 13    | 471       |
| Arcane Brilliance, Cat Familiar, Headmaster's Charge | 3     | 496       |
| Cat Familiar and Headmaster's Charge                 | 1     | 458       |

- Cat Familiar: beside Arcane Brilliance it adds 14 Intellect, its 12 under the mage's percent Intellect bonuses.
- Headmaster's Charge (18264, 20 Intellect): beside Arcane Brilliance and Cat Familiar it adds 25 more.
- Arcane Brilliance (31 Intellect): beside Cat Familiar and Headmaster's Charge it adds 38.
- Cat Familiar: it drops on death with Arcane Brilliance, and the mage cast it again 66 times across the raid.

## Count of the 2026-12-20 in-game check

- Sources: checked in game by the owner, no log
- Game build: 1.60.1.71542, the live build on 2026-12-20
- Date: 2026-12-20
- Pull request: not recorded

The owner cast the buffs one at a time and read which stayed up.

- Scroll of Intellect: it cannot be used while Arcane Intellect is up.
- Elixir of Intellect: with Arcane Intellect off, it goes up beside Cat Familiar. Arcane Intellect cast again removes
  the elixir's buff and leaves Arcane Intellect and Cat Familiar up.
- Rat, Frog and Cat Familiar: each one cast replaces the one up before it, whichever was first.
