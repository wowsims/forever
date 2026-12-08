# EV-0088: Throwing an explosive keeps the swing timer, and stun explosives come back immune on raid bosses

- Claim: an explosive throw leaves the melee swing timer running, so the next swing lands on its old schedule and a swing
  due during the cast lands in it; no swing landing in a dynamite or grenade cast was a queued attack; and Iron and
  Thorium Grenade and Crystal Charge (Era logs), whose spells state the stun mechanic, come back immune on a stun-immune
  target, their damage included, while dynamite and sapper charges, which state no mechanic, hit the same bosses.
- Sources: Forever combat logs of every explosive thrown by a player who was meleeing (six throwers across five logs);
  Warcraft Logs from outside Forever: Classic Era Molten Core and Blackwing Lair (for the queue, 50 reports, warrior
  throws, duplicate events removed), a Fresh Naxxramas report, and TBC Hyjal and Black Temple; report codes not recorded;
  for Crystal Charge, 680 Classic Era reports (partition 1) from the warrior rankings of Molten Core, Blackwing Lair and
  Onyxia, which also held Ahn'Qiraj and Zul'Gurub fights; the boss uses are in vanilla.warcraftlogs.com reports
  RfPqh4CzT7KL1Hya, KPmgfYj98dDTvXhB, 21CRNrbfYQVw8jmy, tcn4wx3fZjJTWpAX, na1kZpYgwhKc84Gq, 1tFjmXy4h6z7BrgQ,
  yBb79RcN3kMYzv26, PB47WjbYtNXDcr3z and RHmhDMLPfnvykB2J
- Game build: not recorded for the Forever logs; not Forever for the rest
- Date: the Forever logs dated 2026-10-01 to 2026-10-12 in their names, and one named WoWCombatLog-091826_120108; the
  reports from outside Forever are not recorded, and the Crystal Charge reports were fetched on 2026-11-29
- Pull request: #783

## The swing timer and the queue

Check each throw against two models. In one the timer runs on (next swing = last swing + weapon speed). In the
other the cast restarts it (cast end + weapon speed). The explosive rows carry no Do Not Reset Combat Timers (attributes
word 2 0x20000).
So the sim had reset the swing on every throw.

| Log                                       | Explosive         | Throws | Error if the timer runs on                            | Error if the cast resets it |
| ----------------------------------------- | ----------------- | ------ | ----------------------------------------------------- | --------------------------- |
| WoWCombatLog-091826_120108                | Rough Copper Bomb | 13     | 10 within plus or minus 0.03 s, 3 at +0.73 to +0.98 s | -0.29 to -3.67 s            |
| 2026-10-12 mage log, fof frostbite        | Iron Grenade      | 3      | -0.08, -0.08, +0.57 s                                 | -1.42 to -2.79 s            |
| 2026-10-01 warrior log, 99 AP at level 13 | Rough Dynamite    | 2      | +0.04, +0.02 s                                        | -1.85, -1.89 s              |
| same log, a second thrower                | Rough Dynamite    | 1      | +0.08 s                                               | -1.83 s                     |
| 2026-10-08 mage log, fof frostbite        | Rough Copper Bomb | 1      | +0.03 s                                               | -2.47 s                     |
| 2026-10-12 warrior log, sword spec        | Large Copper Bomb | 1      | -0.01 s                                               | -1.52 s                     |

No throw reset the swing. Six had a white swing land inside the 1 s cast, so the cast does not hold the swing
either. The three late swings (+0.6 to +1.0 s) fit neither model. None is early. Sapper charges and instant explosives
are not measured, since the logs hold no melee thrower of them.

A combat log does not show the queue.
In the Classic Era logs, no swing that lands during an explosive's cast is a queued attack.
A warrior's Heroic Strike or Cleave share over the same fights is 8 to 29%:

| Explosive       | Throws | Swings during the cast | Of them Heroic Strike or Cleave | Expected if the queue survived |
| --------------- | ------ | ---------------------- | ------------------------------- | ------------------------------ |
| Dense Dynamite  | 314    | 226                    | 0                               | about 59                       |
| Solid Dynamite  | 34     | 23                     | 0                               | about 6                        |
| Iron Grenade    | 30     | 16                     | 0                               | about 5                        |
| Thorium Grenade | 9      | 5                      | 0                               | about 0                        |
| Heavy Dynamite  | 3      | 1                      | 0                               | about 0                        |

No warrior threw a bomb in the sample. After a Dense Dynamite throw, the first swing is a queued attack 18% of the
time. After the instant Goblin Sapper Charge (438 throws), it is about as often, 19%. Players queue again at once, so
the logs cannot tell a dropped queue from a held one, nor what the sapper does. The rule that dynamite, grenades and
bombs drop the queue and the sapper charge keeps it is the owner's ruling.

## Stun explosives on stun-immune targets

| Reading                                                        | Measured                  |
| -------------------------------------------------------------- | ------------------------- |
| Thorium Grenade on bosses                                      | 7 of 7 immune, 0 damage   |
| Iron Grenade and Thorium Grenade on stun-immune Naxxramas mobs | 5 of 5 immune             |
| Crystal Charge on raid bosses (Era)                            | 17 of 17 immune, 0 damage |
| Crystal Charge on adds in the same boss fights (Era)           | 67 of 68 landed, 1 resist |

Of the 680 Era reports, 35 used Crystal Charge (spell 15239). A boss throw shows as hit type 10 (immune) with 0 damage.
The 17 boss uses:

- Garr 2.
- Golemagg 1.
- Sulfuron Harbinger 2.
- Gehennas 1.
- Razorgore 1.
- Broodlord Lashlayer 1.
- Chromaggus 1.
- Nefarian 1.
- C'Thun 2.
- Eye of C'Thun 1.
- Fankriss 1.
- Viscidus 1.
- Hakkar 1.
- High Priest Thekal 1.

Count the adds that landed at least once:

- Bone Construct 40 uses of 385 to 516.
- Yauj Brood 12 of 13 up to 828 and one full resist.
- Flamewaker Healer 5.
- The Broodlord whelps 4 (200 to 495).
- The Twin Emperors' bugs 2.
- The Zul'Gurub tigers 2.
- Zealot Lor'Khan and Zealot Zath 1 each.

The Molten Core adds (Firesworn, Core Rager, Flamewaker, Flamewaker Elite and
Flamewaker Priest, 26 uses) and the Globs of Viscidus (4) came back immune. Those mobs are immune to fire or to stuns,
which the logs do not tell apart.

The level at which targets are stun-immune by default (63) is the owner's ruling.

### Count of the 2026-11-11 to 2026-12-07 reports

- Sources: Warcraft Logs reports on forever.warcraftlogs.com, zone 3000, report codes not recorded
- Game build: not recorded, on the live hotfix of each date
- Date: 2026-11-11 to 2026-12-07
- Pull request: #1479

The method of EV-0279.

| Spell                 | On stun-immune targets                                                                                    | On stunnable targets            |
| --------------------- | --------------------------------------------------------------------------------------------------------- | ------------------------------- |
| Thorium Grenade 19769 | 4 of 4 immune with 0 damage (General Drakkisath, Warpwood Crusher, Impaan the Imprisoner, Lord Valthalak) | 268 damage events with the aura |
| Iron Grenade 4068     | 3 of 3 immune with 0 damage (Baron Rivendare, Kormok, Corrupted Spirit)                                   | 398 damage events with the aura |
