# EV-0025: Blade of Eternal Darkness procs on cast time

- Claim: Blade of Eternal Darkness 17780 procs 1.8 times a minute on the cast time of the cast that launched each landed
  harmful spell, at least 1.5 s, whether or not the spell deals damage; damage over time ticks, Ignite, wand shots and
  Hellfire Effect, a spell fired as a proc, never roll. An area channel's cast landing on each enemy is priced on 1 s,
  as EV-0115 measures for Moonshadow Stave on Hurricane. An Arcane Missiles channel rolls it at its start, priced as an
  instant, and on each missile's landing.
- Sources: Warcraft Logs Nq3C7bVGnvmyh2Pw, cvRTFb1qhGBKNkCD and JK1z96cCrj28tpBV, Forever dungeon reports of one mage;
  Pjd9MWAXgCYTcn7Z fights 244, 245, 247 and 248 and VRrgQJFbdXckaZq7 fights 1 and 2, of two warlocks;
  NTJzVdMZBQDaqG83 fight 2, of a priest; the combat log of the warlock in VRrgQJFbdXckaZq7, Maraudon, 2026-11-17, level
  not recorded; the combat log WoWCombatLog-111826_152912.txt of a level 60 warlock, Stratholme, 2026-11-18
- Game build: the mage reports not recorded; the warlock and priest reports 1.60.1.70938 by report date; the Maraudon
  log 1.60.1, hotfix not recorded; the Stratholme log 1.60.1.70959, on the newest hotfix before the session, relogged
- Date: 2026-11-14 for the mage reports and Pjd9MWAXgCYTcn7Z; 2026-11-17 for VRrgQJFbdXckaZq7, NTJzVdMZBQDaqG83 and the
  Maraudon log; 2026-11-18 for the Stratholme log
- Pull request: #1007; the harmful spells that deal no damage, #1097; Hellfire and the Stratholme log, #1110
- Later count: what Arcane Missiles rolls, §Count of the 2026-11-11 to 2026-12-01 reports

On the three mage reports, combatant info confirms the blade in the main hand in 12 fights. The other fights with
procs are inferred from those procs. Tie each of the 554 procs to the event at its timestamp.

| Trigger                                                                                                   | Procs |
| --------------------------------------------------------------------------------------------------------- | ----: |
| AoE casts (Arcane Explosion 192, Flamestrike first hit 45, Frost Nova 11, Cone of Cold 6)                 |   256 |
| Single-target casts (Arcane Wrath 45, Fire Blast 34, Arcane Blast 32, Fireball 18, Pyroblast 5, Scorch 5) |   145 |
| Flamestrike's periodic spell 1279990                                                                      |    75 |
| Arcane Missiles missiles                                                                                  |    58 |
| Counterspell and mixed                                                                                    |    20 |
| DoT ticks (0 of 488), Ignite (0 of 377), wand Shoot (0 of 132)                                            |     0 |

An area spell rolls once for each target. On short-tier AoE the per-landing rate rises with the targets hit:

- 1 target: 3.8%.
- 3 targets: 14.0%.
- 4 targets: 20.0%.
- 9 or more targets: 44.3%.

A roll of 4.7% per target predicts 4.7%, 13.4%, 17.5% and 44.8%. One roll per landing predicts a flat 17.5%.
Log-likelihood is -1420 per target against -1578 per landing.

The chance follows the cast time. Single-target landings proc at these rates:

- Instants and triggered spells: 4.4% (93 of 2119).
- 1.5 s casts: 3.4% (29 of 842).
- Casts of about 2.95 s: 9.3% (60 of 644).
- Pyroblast cut to 1.48 s by Heating Up: 2.1% (3 of 140).
- Arcane Wrath with Presence of Mind: 4.0% (2 of 50), against 9.0% hardcast.

The fit is 1.80 per minute (1.65 to 1.96). Against one flat chance per target, the likelihood-ratio statistic is 35.2
(p about 3e-9). The blade's weapon speed is 1.5 s. If a manager priced each hit on the main hand's speed, every hit
would read 4.5%. The 3 s tier rules that out. Fitted per tier, the rate is:

- 4.5% (4.1 to 5.0) on instants, triggered spells and 1.5 s casts.
- 9.1% (7.5 to 10.9) on 3 s casts.

Harmful spells that deal no damage also rolled in game. Counterspell rolled 5 of 92. Such spells made 5 of the 554
procs. The section below has the other classes' casts. Misses are undetermined, since the sample has 2 true misses or
full resists, so only landed spells roll.

The cast-time fit rests on one player and mage spells only. Only two cast-time levels exist (about 1.5 s and 2.95 s), so
a two-tier rule fits as well as the proportional one. Haste is unmeasured. One low-level fight (Scarlet Monastery
Library) has 2 procs against 7.5 expected.

The mana each proc restores, a full resist included, is the reading of #1001 on the same reports (EV-0108).

## Harmful spells that deal no damage

Credit each proc to the wearer's own event logged 0 to 45 ms before its mana gain. Do this in the warlock and priest
reports. Credit a damage event first where there is one. Most of the warlocks' procs come off a curse or a damage over
time effect that lands with no direct damage.

| Trigger                      | Pjd9MWAXgCYTcn7Z | VRrgQJFbdXckaZq7 | NTJzVdMZBQDaqG83 |
| ---------------------------- | ---------------: | ---------------: | ---------------: |
| Corruption cast              |               11 |                  |                  |
| Bane of Agony cast           |                7 |                  |                  |
| Wrack cast                   |                5 |                2 |                  |
| Curse of Recklessness cast   |                4 |                  |                  |
| Siphon Life cast             |                2 |                  |                  |
| Curse of the Elements cast   |                2 |                  |                  |
| Rain of Fire cast            |                1 |                  |                  |
| Shadow Bolt damage           |                2 |                2 |                  |
| Immolate damage              |                1 |                1 |                  |
| Holy Nova damage             |                  |                  |                5 |
| Mind Vision cast on an enemy |                  |                  |                3 |
| Shadow Word: Pain cast       |                  |                  |                1 |
| Procs                        |               35 |                5 |                9 |

The combat log of the warlock in VRrgQJFbdXckaZq7 shows both Wrack procs, at 11:47:28.977 and 11:51:09.444.
Each is logged 16 ms after the SPELL_CAST_SUCCESS and SPELL_AURA_APPLIED of Wrack 1316697 on the target. No damage
event lies between.

On the two warlock reports, a landing is a cast of one of the spells below. Count a cast only when its debuff is applied
or refreshed on the target within 300 ms after it. Leave out resists, immunities and evades. Count a landing as a proc
when the mana gain is logged 0 to 45 ms after the debuff. Every one of these casts is instant. Corruption's start and
end are logged at most 1 ms apart.

| Spell                 | Landings | Procs | Rate |
| --------------------- | -------: | ----: | ---: |
| Wrack                 |      280 |     7 | 2.5% |
| Corruption            |      268 |    12 | 4.5% |
| Bane of Agony         |      221 |     7 | 3.2% |
| Curse of Recklessness |       81 |     4 | 4.9% |
| Curse of the Elements |       58 |     2 | 3.4% |
| Siphon Life           |       55 |     2 | 3.6% |
| All                   |      963 |    34 | 3.5% |

The 34 procs in 963 landings, 3.5% (2.5 to 4.9), sit 1.5 standard deviations under the 4.5% that 1.8 per minute gives an
instant. The sample cannot tell the two apart. One proc counts for Corruption here and for Immolate's damage in the
table above, since both landed in the same millisecond.

## Hellfire and the Stratholme log

The Stratholme log holds one hour and 15 procs. Count a landing as on the two warlock reports above. Use the log's
SPELL_CAST_SUCCESS and SPELL_AURA_APPLIED or SPELL_AURA_REFRESH lines on one target. A Shadow Bolt or Hellfire Effect
hit is a SPELL_DAMAGE line on an enemy. Credit each proc to the landing or hit logged 0 to 45 ms before its mana gain.
That leaves one Corruption proc, logged 50 ms after its debuff, uncredited.

| Spell                    | Landings | Procs | Rate |
| ------------------------ | -------: | ----: | ---: |
| Wrack                    |       85 |     6 | 7.1% |
| Corruption               |       72 |     4 | 5.6% |
| Bane of Agony            |       62 |     2 | 3.2% |
| Siphon Life              |       46 |     1 | 2.2% |
| Shadow Bolt              |       22 |     1 | 4.5% |
| Hellfire Effect, per hit |     3027 |     0 |   0% |

These four spells proc 13 of 265 here (4.9%). With the six in the table above, they proc 47 of 1228 (3.8%), against the
4.5% of an instant. Shadow Trance made 21 of the 23 Shadow Bolt casts instant. Shadow Bolt's one proc came off an
instant.

Hellfire's channel fires Hellfire Effect 11682 at every enemy nearby each second. Its 3027 hits on enemies over 106
channels procced nothing. At 4.5% a hit, about 125 procs were predicted once the 0.1 s cooldown is counted. Hellfire
Effect's row lacks the Not a Proc attribute, so it is a spell fired as a proc. Arcane Missiles' missiles 10274 and
25346 carry that attribute. Their channel's periodic aura fires them each second, as Hellfire's channel fires Hellfire
Effect. Flamestrike's periodic spell 1279990 carries that attribute too. The missiles and Flamestrike's periodic
spell both proc it on the mage reports.

## Count of the 2026-11-11 to 2026-12-01 reports

- Count: what Arcane Missiles rolls
- Sources: Warcraft Logs (forever.warcraftlogs.com, zone 3000), the stream of every mage wearer with a lone channel
  start: 4xfPVgmr6KqYHcW7, BKRPYgQ2jpkH3GyL, FJGmYcp1ajCVdv2R, HamPZrtQVg4xfzWT, JK1z96cCrj28tpBV, Nq3C7bVGnvmyh2Pw,
  QjwpA7DPVfCZKkMy, ZC4r7ywYqMdgxpnf, bD4AfYM1QHdJpWac, cvRTFb1qhGBKNkCD, rQcmf2q3M1JNp7xz, tdgRQcrLDf7qbWjY
- Game build: 1.60.1.70888 to 1.60.1.71139 by report date, with the date each build went live in EV-0243; the hotfix
  each player ran is not recorded
- Date: 2026-11-11 to 2026-11-28
- Pull request: #1368

An Arcane Missiles channel logs nothing as it starts. Each missile logs a cast and, 0.1 to 1.5 s later, its landing. A
channel is a run of two or more missile casts no more than 1.1 s apart. EV-0098 times the start of a channel. The start
sits 1 s before the first missile, or 0.5 s before it when the missiles come under 0.75 s apart (Missile Barrage). A
start counts when the mage has no landing, heal or other cast of its own in the 1.5 s before the first missile. Count a
start as a proc when the proc logs 1.4 s to 0.1 s before the first missile. Leave out a proc that has a landing of the
mage in the 60 ms before it. Count a missile when no other landing of the mage comes within 400 ms of it. Count a
missile as a proc when the proc logs within 60 ms after it. Count each wearer's whole report, not only the fights its
combatant info shows the item in. Count a report's repeated events once. Time a proc by Engulfing Shadows' mana gain,
which logs at the roll. Leave out the bolt's damage, which lands later.

| Roll          | Counted                                             | Procs | Rate |
| ------------- | --------------------------------------------------- | ----: | ---: |
| Channel start | 199 lone starts: 2 plain, 197 under Missile Barrage |    11 | 5.5% |
| Missile       | 3,059 lone missiles                                 |   119 | 3.9% |

All 11 start procs log within 30 ms of the start. An instant-priced roll is 4.5%.
