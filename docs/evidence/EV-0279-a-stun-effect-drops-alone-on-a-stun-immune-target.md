# EV-0279: A stun effect drops alone on a stun-immune target, and the spell's damage lands

- Claim: a stun-immune target drops only a stun that sits on one effect of a spell (SpellEffect.EffectMechanic 12, spell
  Mechanic 0), and takes the spell's damage, while a stun on the spell itself (SpellCategories.Mechanic 12) makes the
  whole cast immune (EV-0088).
- Sources: Warcraft Logs reports on forever.warcraftlogs.com, zone 3000: QAgrxLyh1CVwcf6k, gmXwaKBfrC7V3jFL,
  zr7FWcyTxXRMVqwn, zNDcfg3x8R9ParwW, gBDMLv8J1K7nqkpd, 9Nn3zRw4YBa2gjGK, m8GqNRa9DCgkbVKT, cKzpbBGTj17vNZJH and
  6Ab23vqJ9z1pRmH8 for Smite Demon, and 50 reports for the controls
- Game build: the Smite Demon reports ran on 1.60.1.70938, 70959 and 71139. The control reports' builds are not looked
  up. The logs ran on the live hotfix state of each date.
- Date: 2026-11-11 to 2026-12-07
- Pull request: not opened yet

Count the damage, miss, immune and debuff events of each spell cast by players and pets on NPCs, with duplicates
removed (report G7X1CkT8z6PrfjWM repeats events under several fight ids). A Smite Demon stun aura is an applydebuff or
refreshdebuff of 13907 on the same target within 150 ms of the damage. A target is stun-immune when spells with
Mechanic 12 (Hammer of Justice, Kidney Shot, Cheap Shot, Charge Stun, Bash, Concussion Blow, Starfire Stun, Blackout,
Intimidation, Stun 429147) come back immune (hit type 10, 0 damage) on it and none applies. All 9 corpus reports
listing 13907 were queried report-wide, miss and immune events included. No Smite Demon event is immune, a miss or a
resist. Aura logging works on these bosses (Sunder Armor, Thunder Clap and Judgement debuffs show).

## Smite Demon 13907 on stun-immune bosses

| Target                | Damage | Stun aura | Mechanic-12 immunes / applies | Reports                                                                                |
| --------------------- | ------ | --------- | ----------------------------- | -------------------------------------------------------------------------------------- |
| Zevrim Thornhoof      | 4      | 0         | 14 / 0                        | QAgrxLyh1CVwcf6k fight 3 (3), gmXwaKBfrC7V3jFL fight 19 (1)                            |
| Alzzin the Wildshaper | 3      | 0         | 10 / 0                        | QAgrxLyh1CVwcf6k 3, gmXwaKBfrC7V3jFL 19 and 21                                         |
| Immol'thar            | 2      | 0         | 6 / 0                         | QAgrxLyh1CVwcf6k 8 (immunes from zr7FWcyTxXRMVqwn, zNDcfg3x8R9ParwW, gBDMLv8J1K7nqkpd) |
| Varrox Bleakhoof      | 3      | 0         | 4 / 0                         | 9Nn3zRw4YBa2gjGK 12 (2), m8GqNRa9DCgkbVKT 2 (1)                                        |
| Lord Vyletongue       | 1      | 0         | 2 / 0                         | 6Ab23vqJ9z1pRmH8 1 (immunes from cKzpbBGTj17vNZJH and 6Ab23vqJ9z1pRmH8)                |

13 of 13 boss events are hits or crits of 84 to 162 damage with no stun aura. On ordinary demons (Legashi, Wildspawn,
Putridus mobs, Doomguard Minion, Bloodhound, Atal'ai Slave, Pusillin) 55 of 55 damage events come with the stun aura.

## Control: spell-level stun, 50 reports from 2026-11-11 to 2026-12-07

| Spell                            | On stun-immune targets                                                                                                                                                            | On stunnable targets                       |
| -------------------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------ |
| Intercept Stun 20253/20614/20615 | 110 of 110 immune with 0 damage, on 17 bosses (The Beast 70, Gyth 7, General Drakkisath 3, Alzzin 1, Baron Rivendare 1, Darkmaster Gandling 1, Warchief Rend Blackhand 1, others) | 397 damage events with the aura, 1 without |
| Thorium Grenade 19769            | 4 of 4 immune with 0 damage (General Drakkisath, Warpwood Crusher, Impaan the Imprisoner, Lord Valthalak)                                                                         | 268 damage events with the aura            |
| Iron Grenade 4068                | 3 of 3 immune (Baron Rivendare, Kormok, Corrupted Spirit)                                                                                                                         | 398 damage events with the aura            |

## Second witness

Iron and Thorium Grenade's stun effect carries EffectMechanic 14 (gouge). Rage Talon Fire Tongue and Rage Talon Captain
come back immune to Gouge 3 and 1 times while stuns apply on them 244 and 118 times. On these two the grenades did
damage 5 of 5 times each with no stun aura. The witness is moderate: grenade damage without the aura also shows on some
stunnable targets (Halycon 1, Pusillin 1, Rage Talon Dragon Guard 8).

## Findings

- Effect-level stun: a stun-immune target refuses the stun and takes the spell's damage. Smite Demon did damage 13 of 13
  times with no aura.
- Spell-level stun: the whole cast comes back immune, damage included (EV-0088). Intercept Stun, Thorium Grenade and
  Iron Grenade hold in Forever.
- Smite Demon is the only player spell with an effect-level stun that hit a stun-immune target in the corpus.
- No level 63 raid or world boss fight is in the corpus, so the count covers dungeon bosses only.
- Freezing Band's Freeze 18798 (EffectMechanic 13) never hit a stun-immune target, so it is not counted.
