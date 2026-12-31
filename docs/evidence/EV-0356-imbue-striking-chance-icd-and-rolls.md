# EV-0356: Imbue Striking's chance, its ICD and which hits roll it

- Claim: Imbue Striking 1308935 rolls about its stated 20%, with its stated 5 s ICD, on each enemy a direct spell hits,
  each Arcane Missiles missile, each Flamestrike ground tick and the start of an Arcane Missiles or Blizzard channel,
  and never on a damage over time tick, a Blizzard pulse, a wand shot or a missed cast.
- Sources: Warcraft Logs (forever.warcraftlogs.com), 56 mages in 71 raid reports, listed with their boss fights under
  §Reports
- Game build: 1.60.1.71619 by report start. The reports are other players', so the hotfix each player ran is not
  recorded
- Date: 2026-12-30 to 2026-12-31
- Pull request: #1887

The game files state ProcChance 20, a 5 s ICD and the harmful-spell bit alone (0x10000) as the proc mask. The proc casts
Arcane Missile 1308937, a missile of 20 yd/s with a range of 30 yd. The scroll's tooltip reads "causing it to
occasionally unleash an Arcane Missile at targets you damage with a spell".

## Method

- Take the raid reports of the two days with at most 4 mages and Arcane Missile 1308937 in their ability list. Keep each
  mage with 25 or more of its damage events.
- Two members can log one raid, so keep a mage's fight once. Drop one with the same mage and boss that starts within
  2 minutes of a kept one by the wall clock.
- Take every rate from boss fights. §Trash fights says what trash is read for.
- Read a fight between the mage's first and last proc alone. The logs do not show whether the staff carries the imbue.
- The proc logs no cast, only its missile landing. Count a trigger only 5.05 s or more after the last proc landed. Give
  it a proc that lands in the 1.7 s after it.
- Possible trigger: a landed direct hit, an Arcane Missiles missile or a Flamestrike ground tick.
- Lone cast: a direct hit on one enemy with no other possible trigger within 1.7 s either side. The mage hits that enemy
  again 2 s or more later.
- Area cast or ground tick: the hits of one area spell within 30 ms, alone in the same way.
- Arcane Missiles channel: 3 or more missiles, with no direct hit in the 2.3 s before the first. It starts one missile
  interval before its first missile. An interval under 0.65 s is Missile Barrage's.
- Blizzard: read its cast event, alone in the same way. Count a pulse if it is 1.7 s or more from any Blizzard cast.
- Window: 1.7 s in which only one kind of event lands, and in the 1.7 s before it too.

The intervals are Wilson 95%.

## What rolls

| Roll                                              |       Procs | Rate               |
| ------------------------------------------------- | ----------: | ------------------ |
| Lone cast, every spell below                      | 499 / 2,812 | 17.7% [16.4, 19.2] |
| Lone Arcane Blast                                 | 210 / 1,197 | 17.5% [15.5, 19.8] |
| Lone Fire Blast                                   |   120 / 663 | 18.1% [15.4, 21.2] |
| Lone Pyroblast                                    |    90 / 500 | 18.0% [14.9, 21.6] |
| Lone Arcane Wrath                                 |    58 / 310 | 18.7% [14.8, 23.4] |
| Lone Fireball                                     |     13 / 98 | 13.3% [7.9, 21.4]  |
| Lone Scorch                                       |      4 / 29 | 13.8% [5.5, 30.6]  |
| Lone Frostbolt                                    |      3 / 12 | 25.0% [8.9, 53.2]  |
| Lone Frostfire Bolt                               |       1 / 3 | 33.3% [6.1, 79.2]  |
| Area cast on 1 enemy                              |      3 / 15 | 20.0% [7.0, 45.2]  |
| Area cast on 2 to 3 enemies                       |     12 / 43 | 27.9% [16.7, 42.7] |
| Area cast on 4 to 6 enemies                       |     26 / 56 | 46.4% [34.0, 59.3] |
| Area cast on 7 or more enemies                    |     44 / 57 | 77.2% [64.8, 86.2] |
| Arcane Explosion                                  |     37 / 76 | 48.7% [37.8, 59.7] |
| Flamestrike, its impact                           |     30 / 52 | 57.7% [44.2, 70.1] |
| Flamestrike, one ground tick                      |     14 / 39 | 35.9% [22.7, 51.6] |
| Frost Nova                                        |     13 / 30 | 43.3% [27.4, 60.8] |
| Cone of Cold                                      |       2 / 4 | 50.0% [15.0, 85.0] |
| Greater Cryoblast and Cryoblast, from scrolls     |       3 / 9 | 33.3% [12.1, 64.6] |
| Missile Barrage channel, any of its rolls         |   691 / 971 | 71.2% [68.2, 73.9] |
| Missile Barrage channel, its start                |   175 / 971 | 18.0% [15.7, 20.6] |
| Channel with missiles 1 s apart, any of its rolls |     23 / 32 | 71.9% [54.6, 84.4] |
| Channel with missiles 1 s apart, its start        |      1 / 32 | 3.1% [0.6, 15.7]   |
| Blizzard, its cast                                |      7 / 16 | 43.8% [23.1, 66.8] |

| Event                                        |      Procs | Rate             |
| -------------------------------------------- | ---------: | ---------------- |
| Window of damage over time ticks alone       |  5 / 1,231 | 0.4% [0.2, 0.9]  |
| Window of Ignite ticks alone                 |    0 / 262 | 0.0% [0.0, 1.4]  |
| Window of missed or resisted casts alone     |    0 / 182 | 0.0% [0.0, 2.1]  |
| Window of wand shots alone                   |    0 / 117 | 0.0% [0.0, 3.2]  |
| Window of damage the mage did not cast alone |     0 / 40 | 0.0% [0.0, 8.8]  |
| Window of white swings alone                 |     0 / 10 | 0.0% [0.0, 27.8] |
| Blizzard pulse, 1.7 s or more from a cast    |     0 / 92 | 0.0% [0.0, 4.0]  |
| Window with nothing landed                   | 11 / 4,946 | 0.2% [0.1, 0.4]  |

## Trash fights

A lone cast in trash fights reads 35 / 388, 9.0% [6.5, 12.3], half of the boss rate. The cause is not known. So trash
shows only whether something rolls, for what boss fights hold too little of. Drop a fight that overlaps a kept fight of
the same mage in another report by the wall clock.

| Boss and trash fights together             |   Procs | Rate               |
| ------------------------------------------ | ------: | ------------------ |
| Blizzard, its cast                         | 11 / 27 | 40.7% [24.5, 59.3] |
| Blizzard pulse, 1.7 s or more from a cast  | 0 / 154 | 0.0% [0.0, 2.4]    |
| Channel with missiles 1 s apart, its start |  5 / 43 | 11.6% [5.1, 24.5]  |
| Cone of Cold                               |   4 / 8 | 50.0% [21.5, 78.5] |
| Counterspell                               |   1 / 5 | 20.0% [3.6, 62.4]  |
| Polymorph                                  |   0 / 4 | 0.0% [0.0, 49.0]   |

## Findings

- ICD: of 5,967 gaps between two landings in a fight, 2 are under 4 s and 86 under 5 s. The two missiles' flights differ
  by up to 1.6 s.
- Chance: a Missile Barrage channel fires 4.6 missiles on average. At 20%, those and the start give 71%.
- Chance: a lone cast reads a little under 20%. A hit made with another staff between two procs lowers the count.
- Chance: some missiles land after the 1.7 s. With 3.2 s free of other triggers either side, 10 of 163 procs do. Counting
  them raises the rate from 17.3% to 18.5%.
- Area casts: the share rises with the enemies hit, so each enemy rolls. An enemy that dies before the missile lands
  logs no proc.
- Flamestrike: its ground ticks roll as its impact does.
- Blizzard: the cast rolls and the pulses do not. The first pulse comes 1 s after the cast, and 3 of the 11 missiles
  land before it.
- Arcane Missiles: the start of a Missile Barrage channel rolls. With missiles 1 s apart, 1 of 32 starts on bosses gives
  a proc, which is under 20%. One mage cast 14 of the 32. With trash it is 5 of 43, which fits 20%. EV-0219 finds that
  start rolling Kindling Stave, so the sim rolls both starts.
- Counterspell: one missile lands 509 ms after an interrupt, with no other trigger in the 1.7 s before it. One case gives
  no rate.
- Damage the mage did not cast: Fractured Soul, Power Overwhelming, Reeking Miasma, Soulrip and Thorns give none.
- Damage: of 6,519 procs 266 miss (4.1%), and 22.8% of the landed ones crit. The crits take the same crit damage bonus
  as Arcane Missiles.
- Not counted: Ice Lance and Goblin Sapper Charge never land alone, and no mage hit with Blast Wave.

## Examples

Each trigger is the only one in the 1.7 s before its missile lands. The times are from the start of the fight. The start
of the Arcane Missiles channel is where its Missile Barrage buff ends.

| Roll                       | Report           | Fight | Trigger      | Missile lands |
| -------------------------- | ---------------- | ----- | ------------ | ------------- |
| Arcane Blast               | 3ByzgAWHGJbrFf8j | 8     | 00:01:54.816 | 00:01:55.266  |
| Fire Blast                 | m4QDJYV37BpFXtvb | 31    | 00:01:06.564 | 00:01:07.050  |
| Pyroblast                  | aG6jdqpvZgkM1bVr | 2     | 00:01:26.612 | 00:01:27.068  |
| Arcane Wrath               | BZWNfmbhQFacd3y9 | 1     | 00:01:46.907 | 00:01:47.357  |
| Fireball                   | BZWNfmbhQFacd3y9 | 41    | 00:01:24.167 | 00:01:24.616  |
| Scorch                     | BrvYf3kRg6yqtNpj | 43    | 00:03:03.268 | 00:03:03.778  |
| Frostbolt                  | q8TyC4VcP2fpWHhv | 34    | 00:04:11.377 | 00:04:12.033  |
| Arcane Missiles, a missile | Z4rh3cLxTy72dHKb | 36    | 00:03:18.096 | 00:03:18.482  |
| Arcane Missiles, the start | 1fdmNCVP39FaZhTg | 12    | 00:00:34.656 | 00:00:36.177  |
| Arcane Explosion           | 2G7Qn4NxMCbZ3KBt | 9     | 00:02:25.643 | 00:02:26.114  |
| Flamestrike, its impact    | aqNYwKk8jF47RAXb | 44    | 00:01:36.035 | 00:01:36.500  |
| Flamestrike, a ground tick | BZWNfmbhQFacd3y9 | 1     | 00:01:58.064 | 00:01:58.536  |
| Frost Nova                 | F43CzLhHxgvXnf1k | 56    | 00:01:36.973 | 00:01:37.309  |
| Cone of Cold               | BZWNfmbhQFacd3y9 | 36    | 00:04:36.534 | 00:04:36.850  |
| Greater Cryoblast          | 2G7Qn4NxMCbZ3KBt | 13    | 00:01:11.766 | 00:01:12.210  |
| Blizzard, its cast (trash) | nqg94B7CyLXArjZt | 48    | 00:00:38.770 | 00:00:39.169  |
| Counterspell               | Z4rh3cLxTy72dHKb | 29    | 00:01:55.410 | 00:01:55.919  |

## Reports

1fdmNCVP39FaZhTg 2,9,12,16,18,23,25,27,37,43-44,48; 2FNr6hYLDpnJgT8M 27,32,49,51,61-62; 2G7Qn4NxMCbZ3KBt
1,7,9-10,12-13,15,18; 2dybkjMpvT1w93GJ 1; 3ByzgAWHGJbrFf8j 2-3,5-6,8; 3Hhf926QYBFVvWDk
2,6,10,13,17,21,24,27,31,34,36,39-41; 3p6DNjrP1qxGCLah 12,19,27,32,38,48,50,57; 43N6vkgJd1y7ZXrL
17,19,23,30,35,45,49,54,56; 6JrXaRYMtzPfWq3v 1; 6c8GvCkpJyw7XarK 1,5,10,14,19,21,23,27,32,35-37,39; 6nY7AgRNyC98Dzpb
2,6,11,18,22,28-29,33,36-39,41,43; 7cKLj8BYxAThVr6m 12; 8Kn4vG6FzRMwfDAk 1-2; BZWNfmbhQFacd3y9
1,8,11,14,17,22,26,30,36,40-41; BpbyNGgrq2f7amZQ 1,6,9,15,20,22,25,31,36,40,42,44,46; BrvYf3kRg6yqtNpj 43,49,51-52;
BthdKPR6xpVGCcQz 1-2; Bwa3HY47LDVvTRyz 21-22,28,35,39; CanqfwLmdpG3z2ZD 2; DhJM7X3LQ4cBafg8 14-15,17-19,32-38;
F43CzLhHxgvXnf1k 56,58-59; HpAVk6rxD13y2LF4 1; Hpd7ThKAxfLcmqw8 7,15,19,32,38,50,57,63; Hr9cJBqR2tGK3nAw 4-5;
JHf4wvxrRyLa6Dt2 1,5,8,15,26,32,36-38; JZfKPYcajbpDz9rM 1,5,9,14,16,21,25,28,33,37,39,41,44; Jk9nV3GPDQWcgmFX 3;
MV3zadtWfwD9cBXQ 10,20,29,33; N3F1MKYxkz6BqALH 3; NAYFXZ7gnpvVcBKq 3,8,12,17,23,28,31,34,41,44,49,51,53-54,57;
NTmQdtYwJL96gDzy 1-2; QFZ9PVA8fjxbc6wp 5-6; QhDjHyVY3vKLxgMW 13-14,18,21,23,28,31; VfrXQ6JYm1pwNc78
1,5,8,11,16,20,24,27,31,34,36-39,41; Y7VPT4MndctHa1yQ 2,6,9,14,18,21,26,32,37,41,45-51; Z4rh3cLxTy72dHKb
4,7,9-10,15,18,22-23,27,29-30,32,34,36,39-41; ZDmFQHghbXnTNdvp 1,3,7,14,17,19,23,26,32,35,37-38,40; Zjym3KkQqPzJXCgW
1; aCKrYFGQHLhVdxZ1 3,8,17,23,27,36,40,43; aG6jdqpvZgkM1bVr 1-2,11-15; aqNYwKk8jF47RAXb
1,5,8,11,14,19,23,34,39,41,43-45,47-48; cjpQCx68vzNb72m3 1; gJGvrhBK74nAz3kM 4,6,13,21,27,34,43,47,53,61-63;
gPn8c9JYhm1HjVbN 1; ghATQXxGmRJa84by 20,33,42,54,63,65-67,70; gtW1PTDBbCjhMHJy 1; j4C3HRkctaQdLNDy
4,6,10,12,14,16,19,23,27,31,35,37-38; jpz3Mc7aRFnNHdAX 1,5,8,12,16,21,25,30,34,38,40,42-43; jw3a6dHcpyADRtGm
1,5,8,12-14; m4QDJYV37BpFXtvb 1,4,6,9,12,17,20,24,28,31,35-38; mRwqZft1ckMnB7X4 17-18,24,30,33,40,49-59;
nJ6pzjVGPrRFQ1Wa 1-2,4,8,13,17,20,24,28,32,37,41,43-45,47-48; nQfPXB3KCm6JYvwj 1-2; nZQV7NcJYCmdaTt9
1,3,7,11,15,17,20,24,28,35,37,39,41-43; nqg94B7CyLXArjZt 9,17,28,41,54,58-59,65-67; p29Wxn8zcGvqPdFm 1;
q2AmvLBHfWP8gYhn 1,10,12,18,21,25,32,38-39,45,48,50-53; q8TyC4VcP2fpWHhv 19,27,34,41,65-66; qAjBzWd7T96Hr4Cy 1;
rjvbDNfBV82apyk3 63,71-72,78,82,87,102,105-112; rtzQR2jwPy4pgkZF 5,13,46,52-53,57-58,60; tH6fK7ACr4nZkMq3 1,8;
wfNzRa47n6vXyPmg 1,8,22,24-25,34; x8thF1P3gBQzkL9j 1,5,8,13,16,20,25,29,36,40,43-44,46-50; y36Cqam7VNpHBLkg
8,13,17-18; z2kb13DNwxm6HjVA 1,7; zBV2bTtxP8j46pJX 1,3,11,15,21,28,32; zvH3GypBmthnVgNr 1,6,10,13,18,23,27,33,38-39
