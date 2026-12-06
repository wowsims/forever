# EV-0238: Blood Fury scales school spell damage

- Claim: Blood Fury (20572) raises the spell damage of a single school, such as +Fire or +Shadow spell damage on
  gear, by 10%, as it does spell damage of every school.
- Sources: two local combat logs with advanced logging, other players' casts seen from the same group: an orc warlock
  at level 27 and an orc mage at level 26 (2026-11-12 20:03 to 21:00 local time), and an orc warlock at level 31
  (2026-11-12 09:24 to 13:48 local time)
- Game build: 1.60.1.70888, after hotfix push 114024 (2026-11-12), relogged
- Date: 2026-11-12
- Pull request: #1310

## Method

Each damage event's second amount field is the hit before its crit bonus and before the target's damage taken
modifiers. Split it by whether the caster's Blood Fury was up (between its `SPELL_AURA_APPLIED` and
`SPELL_AURA_REMOVED`). Events within 0.5 s of either edge and partly resisted or absorbed events are left out. DoT ticks
are read when they land, since DoTs do not snapshot (R-0006). Only fixed-damage ticks and hits settle the question.
Their values hold to one integer outside Blood Fury, so a 10% spell power gain shows as a step of a known least size.

The level 27 warlock's gear (from `COMBATANT_INFO` and the sim's item database) carries 34 fire and 43 shadow spell
damage (Staff of Soran'ruk, Ephemeral Grips). Beside that, it carries 47 to 53 spell damage of every school. No other
spell power buff was up during its four Blood Fury windows. The level 31 warlock carries 30 shadow spell damage
(Necromancer Leggings, Orb of Dar'Orahil, Gravestone Scepter). Beside that, it carries at least 109 spell damage of
every school (its gear and Mystic Heavy Armor Kit).

The advanced log's `spellPower` field counts school spell damage (the level 26 mage logs 75: 65 spell damage plus
10 frost). It leaves percentage modifiers out. It never moves when Blood Fury lands, while attack power rises 10% on
the same events.

## Counts

| Caster       | Spell (school)                  | Coefficient | Outside Blood Fury | Inside Blood Fury |
| ------------ | ------------------------------- | ----------- | ------------------ | ----------------- |
| Warlock, L27 | Immolate rank 4 tick (fire)     | 0.13        | 30 (133 of 133)    | 32 (13 of 13)     |
| Warlock, L27 | Immolate rank 4 hit (fire)      | 0.2         | 77 (44 of 44)      | 79 (6 of 6)       |
| Warlock, L27 | Corruption rank 3 tick (shadow) | 0.2         | 45 (546 of 551)    | 47 (19 of 19)     |
| Warlock, L31 | Corruption rank 4 tick (shadow) | 0.2         | 66 (347 of 347)    | 70 (4 of 4)       |
| Warlock, L31 | Immolate rank 4 tick (fire)     | 0.13        | 33 (29 of 29)      | 35 (4 of 4)       |

The Immolate tick's step from 30 to 32 needs more than 1 point of damage. That is more than 7.7 fire spell damage at its
0.13 coefficient. 10% of the warlock's spell damage of every school is at most 5.3, which moves the tick to 30 or 31.
10% of its whole fire spell damage (34 plus that) is 8.1 to 8.7. The level 31 warlock's Corruption step from 66 to 70
needs more than 3 points, more than 13.6 shadow spell damage with Shadow Mastery's 10%. 10% of its spell damage of every
school is at most 12.8, and 10% of its whole shadow spell damage is at least 13.9.

Hits with a variance fit either reading and settle nothing:

- The level 27 warlock's Shadow Bolt (rank 5) reads 171.5 on 10 hits inside and 165.1 on 60 outside (+6.4 ± 1.4).
- The level 26 mage's Frostbolt (rank 5) reads 207.1 on 15 inside and 201.3 on 156 outside (+5.8 ± 1.3).
