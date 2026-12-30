# EV-0348: Proc rate of Left Tusk of Umbrinoth

- Claim: Left Tusk of Umbrinoth (item 278990) procs 1309321 at about 2.15 per minute on cast time, at least 1.5 s, on each
  harmful spell of the wearer that lands on a Demon, though the logs do not yet tell it from a flat chance per landing.
- Sources: Warcraft Logs (forever.warcraftlogs.com), 9 wearers in the reports under §Reports, and a combat log of a
  level 60 Shadow priest on the Hederine demons of Winterspring, 2026-12-29 14:31 to 15:01 (UTC-5)
- Game build: 1.60.1.71619, by report region and start time. The logs are other players', so the hotfix each ran on is
  not recorded
- Date: 2026-12-23 to 2026-12-29
- Pull request: #1864

The game files give the trigger 1309320 a 100 ms ICD and no rate. The tooltip names Demons, which no field of the trigger
does.

## Method

1. Take the fights whose own gear snapshot shows the trinket, and the fights between two such snapshots in a row. Most
   wearers put it on for one boss at a time.
2. Take the landings on Demons: Umbrinoth and his adds (Fel Imps, Felhunters, Enraged Felguards), Ravus, Darlissa,
   felhounds, infernals and Hederine demons.
3. Count a roll for each landing of a spell the wearer cast in the 3 s before it. A landing is direct damage, or a debuff
   applied or refreshed. Leave out ticks, misses, resists and immunes.
4. Count every damage event of 1309321 as a proc, a missed one included.
5. The proc is a missile (35 yards a second), and lands 0.1 to 1 s after its hit, 0.5 s in the median. Share each proc
   among the landings on its own target in the 1.5 s before it. Weight them by the delays and chances the fit settles on.
6. Leave out a landing within 100 ms after one that procced. Leave out one whose target the wearer never touches again
   1.3 s or more later, since it may have died before the missile landed.
7. Price each roll on the time from its `begincast` to its `cast`, at least 1.5 s and at most the spell's base cast time.
8. Fit the casters alone: the mages, warlocks and priests, and the shaman who casts at range. Take the interval from 400
   draws that resample the wearers.

`rolls.py` and `fit.py` in `requests/forever-umbrinoth-left-1230` in the log parser's folder run it.

## Rate

216 procs in 10 logs. The casters' 198 procs split into 177 on 3,231 landings of cast spells, 3,096 of them outside
the ICD, and the rest. Flamestrike's burn takes 10.0, targets that may have died 8.0 and Blizzard's pulses 1.2. Two match
no landing on their target. The fit reads 2.153. The second table counts the 3,096.

| Read as                       | Casters           | All wearers       |
| ----------------------------- | ----------------- | ----------------- |
| Procs per minute on cast time | 2.15 [1.79, 2.46] | 2.08 [1.69, 2.35] |
| Flat chance per landing       | 5.7% [4.8, 6.6]   | 5.5% [4.5, 6.3]   |

| Cast time          | Landings | Procs in the fit | Chance |
| ------------------ | -------: | ---------------: | -----: |
| Instant or channel |    2,342 |            130.7 |   5.6% |
| To 1.5 s           |      384 |             16.2 |   4.2% |
| 1.5 to 2.2 s       |      245 |             14.9 |   6.1% |
| Over 2.2 s         |      125 |             14.9 |  11.9% |

- Second count: EV-0321's method on the same rolls gives the casters 2.14 [1.91, 2.38] on 190 procs. Its window is
  [-20, 1300] ms, and it matches no targets and applies no ICD.
- Lone landings: 29 procs on 705 landings with no other landing on the target within 1.5 s give 1.57 [1.05, 2.26], a
  Poisson interval.
- Rate or chance: open. Cast time fits better by 3.4 [-1.4, 10.1] in log-likelihood here, and by -0.1 [-5.5, 4.9] in the
  second count.

## What rolls

The counts leave out landings inside the ICD. Arcane Explosion's and the pulses' count every landing.

- Demons alone: all 216 procs landed on Demons. 4,456 landings of cast spells on other creatures gave none, 2,660 of
  them by one mage in a Hyjal Summit raid.
- A curse that deals no damage: 2 procs follow the 15 landings of Curse of the Elements, with no other landing on the
  target in the 1.5 s before either.
- Area spells: Arcane Explosion rolls on each enemy it hits (14.9 procs on 398 landings).
- Flamestrike's burn 1279990 rolls (10.0 on 240), and its debuff 1314281 does not (0 on 100).
- Blizzard rolls as it is cast. Two procs land 849 and 981 ms after the cast, before its first pulse, with nothing else
  of the mage's on the target.
- Consecration rolls as it is cast. Two procs land 166 and 280 ms after the cast, on the debuff it applies then.
- Pulses: the 770 later pulses of the two spells take none.
- Judgement 20271 and Swift Judgement 1310994 roll once each, whatever the seal, as EV-0094 reads this proc mask. The
  paladin's 83 casts take 4.9 procs, where the rate expects 4.5. One proc has only a Judgement of Righteousness and a
  white swing on the target in the 1.5 s before it.
- What rolls nothing: Ignite (505 landings), Fire Nova (527), Hellfire's pulses (161), Shadow Weaving (265), Fire
  Vulnerability (217), white swings (603) and Windfury hits.

## Damage

- Spell power: none is added. Hits read 368 to 416 in `unmitigatedAmount` for the mages, the shamans and the paladin,
  which is 1309321's own range.
- Damage bonuses: the wearer's apply. The two warlocks read 423 to 479, which is 1.15 times as much. The Shadow priest
  reads 454 to 502.
- Hit table: 26 crits and 6 misses in the 203 procs of the reports.

## Reports

Each code holds one wearer, with the fights that hold a proc. `7wFQZ4rcj2gTvyRL` and `aGxzDjWAZ3f27kQn` are the same mage.

- `CrVjHgRhAGpcQNya` 44, 50 (mage)
- `7wFQZ4rcj2gTvyRL` 38, 43, 47, 48 (mage)
- `Nb2p863DdQv1kqWy` 49 (mage)
- `KZ3RCLbBNnmYaAkW` 28, 37 (warlock)
- `ncr1K4YLRDzk6v7G` 40, 46, 47 (warlock)
- `CDzdaLNtwPyMA1Xx` 41 (priest)
- `6LFx17CJgfTbkmqp` 36, 37, 50 to 54 (shaman)
- `mkTNJHARGbZWPFch` 62, 73 (shaman, in melee)
- `A46wGZtrXWY7q2Ha` 42 to 44 (paladin)
- `aGxzDjWAZ3f27kQn` 9 to 44 (mage, Hyjal Summit, no proc)
